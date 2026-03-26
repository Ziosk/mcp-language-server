package diagnostics_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/typescript/internal"
	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

var allTSFiles = []string{
	"main.ts",
	"helper.ts",
	"consumer.ts",
	"another_consumer.ts",
	"clean.ts",
}

// TestDiagnostics tests diagnostics functionality with the TypeScript language server
func TestDiagnostics(t *testing.T) {
	t.Run("CleanFile", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allTSFiles)

		filePath := filepath.Join(suite.WorkspaceDir, "clean.ts")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics but got: %s", result)
		}

		common.SnapshotTest(t, "typescript", "diagnostics", "clean", result)
	})

	t.Run("FileWithError", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 120*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allTSFiles)

		fileContent := `
// File with a type error
function errorFunction(x: number): string {
  return x; // Error: Type 'number' is not assignable to type 'string'
}

const result = errorFunction(42);
console.log(result);
`
		if err := suite.WriteFile("error.ts", fileContent); err != nil {
			t.Fatalf("Failed to create error.ts: %v", err)
		}

		testFilePath := filepath.Join(suite.WorkspaceDir, "error.ts")
		suite.OpenFileAndWaitForDiagnostics(ctx, testFilePath)

		errorURI := protocol.DocumentUri(lsp.FilePathToURI(testFilePath))
		found := common.Poll(ctx, time.Second, func() bool {
			for _, d := range suite.Client.GetFileDiagnostics(errorURI) {
				if strings.Contains(d.Message, "Type 'number' is not assignable to type 'string'") {
					return true
				}
			}
			return false
		})

		if !found {
			t.Fatalf("Never saw expected type error in publishDiagnostics for error.ts")
		}

		result, err := tools.FormatDiagnosticsFromCache(ctx, suite.Client, testFilePath, 2, true)
		if err != nil {
			t.Fatalf("FormatDiagnosticsFromCache failed: %v", err)
		}

		common.SnapshotTest(t, "typescript", "diagnostics", "type-error", result)
	})

	t.Run("FileDependency", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 120*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allTSFiles)

		helperPath := filepath.Join(suite.WorkspaceDir, "helper.ts")
		consumerPath := filepath.Join(suite.WorkspaceDir, "consumer.ts")

		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics initially but got: %s", result)
		}

		consumerURI := protocol.DocumentUri(lsp.FilePathToURI(consumerPath))
		diagCh := suite.Client.PrepareWaitForDiagnostics(consumerURI)

		modifiedHelperContent := `// Helper functions and types that are used across files

// SharedFunction with references across files - now requires a parameter
export function SharedFunction(required: string): string {
  return "helper function: " + required;
}

// SharedInterface with methods
export interface SharedInterface {
  getName(): string;
  getValue(): number;
}

// SharedClass implementing the interface
export class SharedClass implements SharedInterface {
  private name: string;

  constructor(name: string) {
    this.name = name;
  }
  
  getName(): string {
    return this.name;
  }
  
  getValue(): number {
    return 42;
  }
  
  helperMethod(): void {
    console.log("Helper method called");
  }
}

// SharedType referenced across files
export type SharedType = string | number;

// SharedConstant referenced across files
export const SharedConstant = "SHARED_VALUE";

// SharedEnum referenced across files
export enum SharedEnum {
  ONE = "one",
  TWO = "two",
  THREE = "three"
}`

		if err = suite.WriteFile("helper.ts", modifiedHelperContent); err != nil {
			t.Fatalf("Failed to update helper.ts: %v", err)
		}

		helperURI := lsp.FilePathToURI(helperPath)
		if err = suite.Client.NotifyChange(ctx, helperPath); err != nil {
			t.Fatalf("Failed to notify change to helper.ts: %v", err)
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

		select {
		case <-diagCh:
		case <-ctx.Done():
			t.Fatalf("Timed out waiting for first publishDiagnostics on consumer after dependency change")
		}

		found := common.Poll(ctx, 500*time.Millisecond, func() bool {
			return len(suite.Client.GetFileDiagnostics(consumerURI)) > 0
		})
		if !found {
			t.Fatalf("Consumer never received non-empty diagnostics after dependency change")
		}

		result, err = tools.FormatDiagnosticsFromCache(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("FormatDiagnosticsFromCache failed after dependency change: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics after dependency change but got none")
		}

		expectedErrorPhrases := []string{
			"argument", "parameter", "expected", "required", "call",
		}

		phraseFound := false
		for _, phrase := range expectedErrorPhrases {
			if strings.Contains(strings.ToLower(result), phrase) {
				phraseFound = true
				break
			}
		}

		if !phraseFound {
			t.Errorf("Expected error about arguments/parameters but got: %s", result)
		}

		common.SnapshotTest(t, "typescript", "diagnostics", "dependency", result)
	})
}
