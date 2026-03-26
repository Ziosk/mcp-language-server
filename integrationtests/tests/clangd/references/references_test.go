package references_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/clangd/internal"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// TestFindReferences tests the FindReferences tool with C++ symbols
// that have references across different files
func TestFindReferences(t *testing.T) {
	suite := internal.GetTestSuite(t)

	// Cross-file references require ALL source files to be opened and indexed.
	// 60s gives generous headroom since clangd must process every file.
	ctx, cancel := context.WithTimeout(suite.Context, 60*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, []string{
		"src/main.cpp",
		"src/helper.cpp",
		"src/types.cpp",
		"src/consumer.cpp",
		"src/another_consumer.cpp",
		"src/clean.cpp",
	})

	tests := []struct {
		name          string
		symbolName    string // The symbol to find references for. For methods, use Class::Method.
		fileHint      string // File where the symbol definition is likely located (optional, can speed up).
		lineHint      int    // Line number where the symbol is used/defined (optional, for focusing search).
		colHint       int    // Column number (optional).
		expectedText  string // Text expected in one of the reference locations.
		expectedFiles int    // Minimum number of files where references should be found.
		snapshotName  string
	}{
		{
			name:          "Function with references across files",
			symbolName:    "helperFunction", // used in main.cpp, consumer.cpp. Clangd seems to treat definitations as declarations, so the definition in helper.cpp is not included.
			fileHint:      "src/helper.cpp",
			lineHint:      7, // Definition line
			colHint:       6,
			expectedText:  "main.cpp", // Expect a reference in main.cpp
			expectedFiles: 2,          // main.cpp, consumer.cpp
			snapshotName:  "helper-function-references",
		},
		{
			name:          "Function with reference in same file",
			symbolName:    "foo_bar", // Defined and used in main.cpp
			fileHint:      "src/main.cpp",
			lineHint:      5, // Definition line
			colHint:       6,
			expectedText:  "main.cpp",
			expectedFiles: 1, // main.cpp (definition and usage)
			snapshotName:  "foobar-function-references",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var result string
			// Poll until clangd's background index resolves cross-file references.
			found := common.Poll(ctx, 500*time.Millisecond, func() bool {
				r, err := tools.FindReferences(ctx, suite.Client, tc.symbolName)
				if err != nil {
					return false
				}
				result = r
				return strings.Contains(r, tc.expectedText) &&
					countFilesInResult(r, suite.WorkspaceDir) >= tc.expectedFiles
			})
			if !found {
				t.Fatalf("References for %s never met expectations. Last result:\n%s",
					tc.symbolName, result)
			}

			common.SnapshotTest(t, "clangd", "references", tc.snapshotName, result)
		})
	}
}

// countFilesInResult counts unique source files mentioned in the references output.
// It normalizes all paths to forward slashes for cross-platform consistency.
func countFilesInResult(result string, workspaceDir string) int {
	fileMap := make(map[string]bool)

	normalizedWorkspaceDir := filepath.ToSlash(workspaceDir)

	for _, line := range strings.Split(result, "\n") {
		normalized := filepath.ToSlash(strings.TrimSpace(line))
		if !strings.Contains(normalized, ".cpp") && !strings.Contains(normalized, ".hpp") {
			continue
		}
		if strings.Contains(normalized, normalizedWorkspaceDir) {
			relPath, err := filepath.Rel(normalizedWorkspaceDir, normalized)
			if err == nil {
				fileMap[filepath.ToSlash(relPath)] = true
			}
		}
	}
	return len(fileMap)
}
