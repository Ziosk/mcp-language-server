package diagnostics_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/go/internal"
	"github.com/isaacphi/mcp-language-server/internal/lsp"
	"github.com/isaacphi/mcp-language-server/internal/protocol"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// TestDiagnostics tests diagnostics functionality with the Go language server
func TestDiagnostics(t *testing.T) {
	t.Run("CleanFile", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		filePath := filepath.Join(suite.WorkspaceDir, "clean.go")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics but got: %s", result)
		}

		common.SnapshotTest(t, "go", "diagnostics", "clean", result)
	})

	t.Run("FileWithError", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
		defer cancel()

		filePath := filepath.Join(suite.WorkspaceDir, "main.go")
		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, filePath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics but got none")
		}

		if !strings.Contains(result, "unreachable") {
			t.Errorf("Expected unreachable code error but got: %s", result)
		}

		common.SnapshotTest(t, "go", "diagnostics", "unreachable", result)
	})

	// FileDependency verifies that modifying a helper file causes gopls to report
	// errors in files that depend on it.
	t.Run("FileDependency", func(t *testing.T) {
		suite := internal.GetTestSuite(t)

		ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
		defer cancel()

		helperPath := filepath.Join(suite.WorkspaceDir, "helper.go")
		consumerPath := filepath.Join(suite.WorkspaceDir, "consumer.go")

		// Open both files and wait for gopls to process them.
		suite.OpenFilesAndWaitForDiagnostics(ctx, []string{"helper.go", "consumer.go"})

		result, err := tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed: %v", err)
		}

		if !strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected no diagnostics initially but got: %s", result)
		}

		// Modify helper.go so it now requires a parameter, breaking consumer.go.
		modifiedHelperContent := `package main

// HelperFunction now requires an int parameter
func HelperFunction(value int) string {
	return "hello world"
}
`
		if err = suite.WriteFile("helper.go", modifiedHelperContent); err != nil {
			t.Fatalf("Failed to update helper.go: %v", err)
		}

		if err = suite.Client.NotifyChange(ctx, helperPath); err != nil {
			t.Fatalf("Failed to notify change to helper.go: %v", err)
		}

		helperURI := fmt.Sprintf("file://%s", helperPath)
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

		// Register the waiter BEFORE closing/reopening so we cannot miss the notification.
		consumerURI := protocol.DocumentUri(lsp.FilePathToURI(consumerPath))
		diagCh := suite.Client.PrepareWaitForDiagnostics(consumerURI)

		if err = suite.Client.CloseFile(ctx, consumerPath); err != nil {
			t.Fatalf("Failed to close consumer.go: %v", err)
		}
		if err = suite.Client.OpenFile(ctx, consumerPath); err != nil {
			t.Fatalf("Failed to reopen consumer.go: %v", err)
		}

		// Wait for gopls to re-analyze consumer.go after the dependency changed.
		select {
		case <-diagCh:
		case <-ctx.Done():
			t.Fatal("Timed out waiting for diagnostics on consumer.go after dependency change")
		}

		result, err = tools.GetDiagnosticsForFile(ctx, suite.Client, consumerPath, 2, true)
		if err != nil {
			t.Fatalf("GetDiagnosticsForFile failed after dependency change: %v", err)
		}

		if strings.Contains(result, "No diagnostics found") {
			t.Errorf("Expected diagnostics after dependency change but got none")
		}

		if !strings.Contains(result, "argument") && !strings.Contains(result, "parameter") {
			t.Errorf("Expected error about wrong arguments but got: %s", result)
		}

		common.SnapshotTest(t, "go", "diagnostics", "dependency", result)
	})
}
