package rename_symbol_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/rust/internal"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

var allRustFiles = []string{
	"src/main.rs",
	"src/types.rs",
	"src/helper.rs",
	"src/consumer.rs",
	"src/another_consumer.rs",
	"src/clean.rs",
}

// TestRenameSymbol tests the RenameSymbol functionality with the Rust language server
func TestRenameSymbol(t *testing.T) {
	t.Run("SuccessfulRename", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

		typesPath := filepath.Join(suite.WorkspaceDir, "src/types.rs")
		result, err := tools.RenameSymbol(ctx, suite.Client, typesPath, 78, 13, "UPDATED_CONSTANT")
		if err != nil {
			t.Fatalf("RenameSymbol failed: %v", err)
		}

		if !strings.Contains(result, "Successfully renamed symbol") {
			t.Errorf("Expected success message but got: %s", result)
		}

		if !strings.Contains(result, "occurrences") {
			t.Errorf("Expected multiple occurrences to be renamed but got: %s", result)
		}

		common.SnapshotTest(t, "rust", "rename_symbol", "successful", result)

		fileContent, err := suite.ReadFile("src/types.rs")
		if err != nil {
			t.Fatalf("Failed to read types.rs: %v", err)
		}
		if !strings.Contains(fileContent, "UPDATED_CONSTANT") {
			t.Errorf("Expected to find renamed constant 'UPDATED_CONSTANT' in types.rs")
		}

		consumerContent, err := suite.ReadFile("src/consumer.rs")
		if err != nil {
			t.Fatalf("Failed to read consumer.rs: %v", err)
		}
		if !strings.Contains(consumerContent, "UPDATED_CONSTANT") {
			t.Errorf("Expected to find renamed constant 'UPDATED_CONSTANT' in consumer.rs")
		}
	})

	t.Run("SymbolNotFound", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

		simpleContent := `// A simple Rust file for testing

fn dummy_function() {
    // This is a dummy function
}
`
		if err := suite.WriteFile("src/position_test.rs", simpleContent); err != nil {
			t.Fatalf("Failed to create position_test.rs: %v", err)
		}

		testFilePath := filepath.Join(suite.WorkspaceDir, "src/position_test.rs")
		suite.OpenFileAndWaitForDiagnostics(ctx, testFilePath)

		result, err := tools.RenameSymbol(ctx, suite.Client, testFilePath, 4, 1, "NewName")

		if err == nil {
			if !strings.Contains(result, "0 occurrences") {
				t.Errorf("Expected 0 occurrences or error for non-existent symbol, but got: %s", result)
			}
			common.SnapshotTest(t, "rust", "rename_symbol", "not_found", result)
		} else {
			errorMessage := err.Error()
			if !strings.Contains(errorMessage, "failed to rename") &&
				!strings.Contains(errorMessage, "not found") &&
				!strings.Contains(errorMessage, "cannot rename") {
				t.Errorf("Expected error message about failed rename but got: %s", errorMessage)
			}
			common.SnapshotTest(t, "rust", "rename_symbol", "not_found", errorMessage)
		}
	})
}
