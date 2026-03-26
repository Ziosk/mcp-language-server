package rename_symbol_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/typescript/internal"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

var allTSFiles = []string{
	"main.ts",
	"helper.ts",
	"consumer.ts",
	"another_consumer.ts",
	"clean.ts",
}

// TestRenameSymbol tests the RenameSymbol functionality with the TypeScript language server
func TestRenameSymbol(t *testing.T) {
	t.Run("SuccessfulRename", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allTSFiles)

		helperPath := filepath.Join(suite.WorkspaceDir, "helper.ts")
		result, err := tools.RenameSymbol(ctx, suite.Client, helperPath, 39, 14, "UpdatedConstant")
		if err != nil {
			t.Fatalf("RenameSymbol failed: %v", err)
		}

		if !strings.Contains(result, "Successfully renamed symbol") {
			t.Errorf("Expected success message but got: %s", result)
		}

		if !strings.Contains(result, "occurrences") {
			t.Errorf("Expected multiple occurrences to be renamed but got: %s", result)
		}

		common.SnapshotTest(t, "typescript", "rename_symbol", "successful", result)

		fileContent, err := suite.ReadFile("helper.ts")
		if err != nil {
			t.Fatalf("Failed to read helper.ts: %v", err)
		}
		if !strings.Contains(fileContent, "UpdatedConstant") {
			t.Errorf("Expected to find renamed constant 'UpdatedConstant' in helper.ts")
		}

		consumerContent, err := suite.ReadFile("consumer.ts")
		if err != nil {
			t.Fatalf("Failed to read consumer.ts: %v", err)
		}
		if !strings.Contains(consumerContent, "UpdatedConstant") {
			t.Errorf("Expected to find renamed constant 'UpdatedConstant' in consumer.ts")
		}
	})

	t.Run("SymbolNotFound", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allTSFiles)

		simpleContent := `// A simple TypeScript file for testing

function dummyFunction(): void {
    // This is a dummy function
}
`
		if err := suite.WriteFile("position_test.ts", simpleContent); err != nil {
			t.Fatalf("Failed to create position_test.ts: %v", err)
		}

		testFilePath := filepath.Join(suite.WorkspaceDir, "position_test.ts")
		suite.OpenFileAndWaitForDiagnostics(ctx, testFilePath)

		result, err := tools.RenameSymbol(ctx, suite.Client, testFilePath, 4, 1, "NewName")

		if err == nil {
			if !strings.Contains(result, "0 occurrences") {
				t.Errorf("Expected 0 occurrences or error for non-existent symbol, but got: %s", result)
			}
			common.SnapshotTest(t, "typescript", "rename_symbol", "not_found", result)
		} else {
			errorMessage := err.Error()
			if !strings.Contains(errorMessage, "failed to rename") &&
				!strings.Contains(errorMessage, "not found") &&
				!strings.Contains(errorMessage, "cannot rename") {
				t.Errorf("Expected error message about failed rename but got: %s", errorMessage)
			}
			common.SnapshotTest(t, "typescript", "rename_symbol", "not_found", errorMessage)
		}
	})
}
