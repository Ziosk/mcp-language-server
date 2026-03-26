package rename_symbol_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/python/internal"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// TestRenameSymbol tests the RenameSymbol functionality with the Python language server
func TestRenameSymbol(t *testing.T) {
	t.Run("SuccessfulRename", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, []string{"helper.py", "consumer.py"})

		filePath := filepath.Join(suite.WorkspaceDir, "helper.py")
		result, err := tools.RenameSymbol(ctx, suite.Client, filePath, 8, 1, "UPDATED_CONSTANT")
		if err != nil {
			t.Fatalf("RenameSymbol failed: %v", err)
		}

		if !strings.Contains(result, "Successfully renamed symbol") {
			t.Errorf("Expected success message but got: %s", result)
		}

		if !strings.Contains(result, "occurrences") {
			t.Errorf("Expected multiple occurrences to be renamed but got: %s", result)
		}

		common.SnapshotTest(t, "python", "rename_symbol", "successful", result)

		fileContent, err := suite.ReadFile("helper.py")
		if err != nil {
			t.Fatalf("Failed to read helper.py: %v", err)
		}
		if !strings.Contains(fileContent, "UPDATED_CONSTANT") {
			t.Errorf("Expected to find renamed constant 'UPDATED_CONSTANT' in helper.py")
		}

		consumerContent, err := suite.ReadFile("consumer.py")
		if err != nil {
			t.Fatalf("Failed to read consumer.py: %v", err)
		}
		if !strings.Contains(consumerContent, "UPDATED_CONSTANT") {
			t.Errorf("Expected to find renamed constant 'UPDATED_CONSTANT' in consumer.py")
		}
	})

	t.Run("SymbolNotFound", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		filePath := filepath.Join(suite.WorkspaceDir, "clean.py")
		suite.OpenFileAndWaitForDiagnostics(ctx, filePath)

		simpleContent := `"""A simple Python file for testing."""

def dummy_function():
    """This is a dummy function."""
    pass
`
		if err := suite.WriteFile("position_test.py", simpleContent); err != nil {
			t.Fatalf("Failed to create position_test.py: %v", err)
		}

		testFilePath := filepath.Join(suite.WorkspaceDir, "position_test.py")
		suite.OpenFileAndWaitForDiagnostics(ctx, testFilePath)

		result, err := tools.RenameSymbol(ctx, suite.Client, testFilePath, 4, 1, "NewName")

		if err == nil {
			if !strings.Contains(result, "0 occurrences") {
				t.Errorf("Expected 0 occurrences or error for non-existent symbol, but got: %s", result)
			}
			common.SnapshotTest(t, "python", "rename_symbol", "not_found", result)
		} else {
			errorMessage := err.Error()
			if !strings.Contains(errorMessage, "failed to rename") &&
				!strings.Contains(errorMessage, "not found") &&
				!strings.Contains(errorMessage, "cannot rename") {
				t.Errorf("Expected error message about failed rename but got: %s", errorMessage)
			}
			common.SnapshotTest(t, "python", "rename_symbol", "not_found", errorMessage)
		}
	})
}
