package diagnostics_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/python/internal"
	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// TestDiagnostics tests diagnostics functionality with the Python language server
func TestDiagnostics(t *testing.T) {
	t.Run("CleanFile", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		filePath := filepath.Join(suite.WorkspaceDir, "clean.py")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics but got: %s", result)
		}

		common.SnapshotTest(t, "python", "diagnostics", "clean", result)
	})

	t.Run("FileWithErrors", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		filePath := filepath.Join(suite.WorkspaceDir, "error_file.py")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics but got none")
		}

		if !strings.Contains(result, "Type") && !strings.Contains(result, "type") &&
			!strings.Contains(result, "undefined") && !strings.Contains(result, "Undefined") {
			t.Errorf("Expected type errors or undefined variable errors but got: %s", result)
		}

		common.SnapshotTest(t, "python", "diagnostics", "errors", result)
	})

	t.Run("FileDependency", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
		defer cancel()

		helperPath := filepath.Join(suite.WorkspaceDir, "helper.py")
		consumerPath := filepath.Join(suite.WorkspaceDir, "consumer_clean.py")

		// Open both files and wait for the server to process them.
		suite.OpenFilesAndWaitForDiagnostics(ctx, []string{"helper.py", "consumer_clean.py"})

		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics initially but got: %s", result)
		}

		modifiedHelperContent := `"""Helper module that provides utility functions."""

from typing import List, Dict


def helper_function(name: str, age: int) -> str:
    """A helper function that formats a greeting message.
    
    Args:
        name: The name to greet
        age: The age of the person
        
    Returns:
        A formatted greeting message
    """
    return f"Hello, {name}! You are {age} years old."


def get_items() -> List[str]:
    """Get a list of sample items.
    
    Returns:
        A list of sample strings
    """
    return ["apple", "banana", "orange", "grape"]`

		if err = suite.WriteFile("helper.py", modifiedHelperContent); err != nil {
			t.Fatalf("Failed to update helper.py: %v", err)
		}

		helperURI := fmt.Sprintf("file://%s", helperPath)
		if err = suite.Client.NotifyChange(ctx, helperPath); err != nil {
			t.Fatalf("Failed to notify change to helper.py: %v", err)
		}

		fileChangeParams := protocol.DidChangeWatchedFilesParams{
			Changes: []protocol.FileEvent{
				{
					URI:  protocol.DocumentUri(helperURI),
					Type: protocol.FileChangeType(protocol.Changed),
				},
			},
		}
		if err = suite.Client.DidChangeWatchedFiles(ctx, fileChangeParams); err != nil {
			t.Fatalf("Failed to send DidChangeWatchedFiles: %v", err)
		}

		// Poll until the server propagates the breaking change to consumer_clean.py.
		consumerURI := protocol.DocumentUri(lsp.FilePathToURI(consumerPath))
		suite.Client.ClearFileDiagnostics(consumerURI)

		found := common.Poll(ctx, 500*time.Millisecond, func() bool {
			return len(suite.Client.GetFileDiagnostics(consumerURI)) > 0
		})

		if !found {
			// Force a re-open as a fallback to trigger re-analysis.
			_ = suite.Client.CloseFile(ctx, consumerPath)
			suite.OpenFileAndWaitForDiagnostics(ctx, consumerPath)
		}

		result, err = tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed after dependency change: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics after dependency change but got none")
		}

		if !strings.Contains(result, "argument") && !strings.Contains(result, "parameter") &&
			!strings.Contains(result, "missing") && !strings.Contains(result, "required") {
			t.Errorf("Expected error about wrong arguments but got: %s", result)
		}

		common.SnapshotTest(t, "python", "diagnostics", "dependency", result)
	})
}
