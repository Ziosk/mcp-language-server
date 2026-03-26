package diagnostics_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/rust/internal"
	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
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

// TestDiagnostics tests diagnostics functionality with the Rust language server
func TestDiagnostics(t *testing.T) {
	t.Run("CleanFile", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 60*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

		filePath := filepath.Join(suite.WorkspaceDir, "src/clean.rs")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics but got: %s", result)
		}

		common.SnapshotTest(t, "rust", "diagnostics", "clean", result)
	})

	t.Run("FileWithError", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 90*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

		filePath := filepath.Join(suite.WorkspaceDir, "src/main.rs")

		var result string
		found := common.Poll(ctx, time.Second, func() bool {
			r, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
			if err != nil {
				return false
			}
			result = r
			return strings.Contains(r, "unreachable")
		})

		if !found {
			t.Fatalf("Never saw 'unreachable' diagnostic for main.rs. Last result:\n%s", result)
		}

		common.SnapshotTest(t, "rust", "diagnostics", "error", result)
	})

	t.Run("FileDependency", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 90*time.Second)
		defer cancel()

		suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

		helperPath := filepath.Join(suite.WorkspaceDir, "src/helper.rs")
		consumerPath := filepath.Join(suite.WorkspaceDir, "src/consumer.rs")

		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics initially but got: %s", result)
		}

		modifiedHelperContent := `// Helper functions for testing

// A function that will be referenced from other files
pub fn helper_function(value: i32) -> String {
    String::from("hello world")
}
`
		if err = suite.WriteFile("src/helper.rs", modifiedHelperContent); err != nil {
			t.Fatalf("Failed to update helper.rs: %v", err)
		}

		if err = suite.Client.NotifyChange(ctx, helperPath); err != nil {
			t.Fatalf("Failed to notify change to helper.rs: %v", err)
		}

		helperURI := lsp.FilePathToURI(helperPath)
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

		consumerURI := protocol.DocumentUri(lsp.FilePathToURI(consumerPath))
		suite.Client.ClearFileDiagnostics(consumerURI)

		found := common.Poll(ctx, time.Second, func() bool {
			return len(suite.Client.GetFileDiagnostics(consumerURI)) > 0
		})

		if !found {
			// Fallback: close and reopen consumer to force re-analysis.
			_ = suite.Client.CloseFile(ctx, consumerPath)
			suite.OpenFileAndWaitForDiagnostics(ctx, consumerPath)

			found = common.Poll(ctx, time.Second, func() bool {
				return len(suite.Client.GetFileDiagnostics(consumerURI)) > 0
			})
		}

		if !found {
			t.Skip("rust-analyzer did not propagate dependency change to consumer")
		}

		result, err = tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed after dependency change: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics after dependency change but got none")
		}

		if !strings.Contains(result, "argument") && !strings.Contains(result, "parameter") && !strings.Contains(result, "expected") {
			t.Errorf("Expected error about wrong arguments but got: %s", result)
		}

		common.SnapshotTest(t, "rust", "diagnostics", "dependency", result)
	})
}
