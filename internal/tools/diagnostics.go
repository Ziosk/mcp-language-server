package tools

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
)

// GetDiagnosticsForFile retrieves diagnostics for a specific file from the language server
func GetDiagnosticsForFile(ctx context.Context, client *lsp.Client, filePath string, contextLines int, showLineNumbers bool) (string, error) {
	// Override with environment variable if specified
	if envLines := os.Getenv("LSP_CONTEXT_LINES"); envLines != "" {
		if val, err := strconv.Atoi(envLines); err == nil && val >= 0 {
			contextLines = val
		}
	}

	uri := protocol.DocumentUri(lsp.FilePathToURI(filePath))

	// Clear stale cached diagnostics so we only return fresh results.
	client.ClearFileDiagnostics(uri)

	// Register the waiter BEFORE triggering analysis so a fast server cannot
	// publish diagnostics between the trigger and the Wait call.
	waitCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	diagCh := client.PrepareWaitForDiagnostics(uri)

	if client.IsFileOpen(filePath) {
		err := client.NotifyChange(ctx, filePath)
		if err != nil {
			return "", fmt.Errorf("could not refresh file: %v", err)
		}
	} else {
		err := client.OpenFile(ctx, filePath)
		if err != nil {
			return "", fmt.Errorf("could not open file: %v", err)
		}
	}

	select {
	case <-diagCh:
		// Push diagnostics arrived — read the cache immediately before
		// any subsequent notifications (e.g. from a watcher-triggered
		// rebuild) can overwrite it.
	case <-waitCtx.Done():
		toolsLogger.Warn("Timed out waiting for diagnostics on %s", filePath)
		// Fallback: try pull diagnostics for servers that support it.
		pullParams := protocol.DocumentDiagnosticParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
		}
		_, err := client.Diagnostic(ctx, pullParams)
		if err != nil {
			toolsLogger.Debug("Pull diagnostics not supported: %v", err)
		}
	}

	diagnostics := client.GetFileDiagnostics(uri)

	return formatDiagnosticsReport(ctx, client, filePath, uri, diagnostics, contextLines, showLineNumbers)
}

// FormatDiagnosticsFromCache formats diagnostics already stored on the client from
// publishDiagnostics, without clearing the cache or requesting a refresh. Use after
// polling GetFileDiagnostics when pull diagnostics (textDocument/diagnostic) is
// unavailable or flaky.
func FormatDiagnosticsFromCache(ctx context.Context, client *lsp.Client, filePath string, contextLines int, showLineNumbers bool) (string, error) {
	if envLines := os.Getenv("LSP_CONTEXT_LINES"); envLines != "" {
		if val, err := strconv.Atoi(envLines); err == nil && val >= 0 {
			contextLines = val
		}
	}

	uri := protocol.DocumentUri(lsp.FilePathToURI(filePath))
	diagnostics := client.GetFileDiagnostics(uri)

	return formatDiagnosticsReport(ctx, client, filePath, uri, diagnostics, contextLines, showLineNumbers)
}

func formatDiagnosticsReport(
	ctx context.Context,
	client *lsp.Client,
	filePath string,
	uri protocol.DocumentUri,
	diagnostics []protocol.Diagnostic,
	contextLines int,
	showLineNumbers bool,
) (string, error) {
	if len(diagnostics) == 0 {
		return "No diagnostics found for " + filePath, nil
	}

	// Format file header
	fileInfo := fmt.Sprintf("%s\nDiagnostics in File: %d\n",
		filePath,
		len(diagnostics),
	)

	// Create a summary of all the diagnostics
	var diagSummaries []string
	var diagLocations []protocol.Location

	for _, diag := range diagnostics {
		severity := getSeverityString(diag.Severity)
		location := fmt.Sprintf("L%d:C%d",
			diag.Range.Start.Line+1,
			diag.Range.Start.Character+1)

		summary := fmt.Sprintf("%s at %s: %s",
			severity,
			location,
			diag.Message)

		// Add source and code if available
		if diag.Source != "" {
			summary += fmt.Sprintf(" (Source: %s", diag.Source)
			if diag.Code != nil {
				summary += fmt.Sprintf(", Code: %v", diag.Code)
			}
			summary += ")"
		} else if diag.Code != nil {
			summary += fmt.Sprintf(" (Code: %v)", diag.Code)
		}

		diagSummaries = append(diagSummaries, summary)

		// Create a location for this diagnostic to use with line ranges
		diagLocations = append(diagLocations, protocol.Location{
			URI:   uri,
			Range: diag.Range,
		})
	}

	// Format content with context
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return fileInfo + "\nError reading file: " + err.Error(), nil
	}

	lines := strings.Split(string(fileContent), "\n")

	// Collect lines to display
	var linesToShow map[int]bool
	if contextLines > 0 {
		// Use GetLineRangesToDisplay for context
		linesToShow, err = GetLineRangesToDisplay(ctx, client, diagLocations, len(lines), contextLines)
		if err != nil {
			// If error, just show the diagnostic lines
			linesToShow = make(map[int]bool)
			for _, diag := range diagnostics {
				linesToShow[int(diag.Range.Start.Line)] = true
			}
		}
	} else {
		// Just show the diagnostic lines
		linesToShow = make(map[int]bool)
		for _, diag := range diagnostics {
			linesToShow[int(diag.Range.Start.Line)] = true
		}
	}

	// Convert to line ranges
	lineRanges := ConvertLinesToRanges(linesToShow, len(lines))

	// Format with diagnostics summary in header
	result := fileInfo
	if len(diagSummaries) > 0 {
		result += strings.Join(diagSummaries, "\n") + "\n"
	}

	// Format the content with ranges
	if showLineNumbers {
		result += "\n" + FormatLinesWithRanges(lines, lineRanges)
	}

	return result, nil
}

func getSeverityString(severity protocol.DiagnosticSeverity) string {
	switch severity {
	case protocol.SeverityError:
		return "ERROR"
	case protocol.SeverityWarning:
		return "WARNING"
	case protocol.SeverityInformation:
		return "INFO"
	case protocol.SeverityHint:
		return "HINT"
	default:
		return "UNKNOWN"
	}
}
