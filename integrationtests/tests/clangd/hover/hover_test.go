package hover_test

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

// TestHover tests hover functionality with the Clangd language server
func TestHover(t *testing.T) {
	tests := []struct {
		name           string
		file           string
		extraFiles     []string // additional files to open so clangd has full context
		line           int
		column         int
		expectedText   string
		unexpectedText string
		snapshotName   string
	}{
		{
			name:         "Class",
			file:         "src/consumer.cpp",
			line:         7,
			column:       7,
			expectedText: "class TestClass",
			snapshotName: "class-type",
		},
		{
			name:         "Method in Class",
			file:         "src/consumer.cpp",
			line:         14,
			column:       10,
			expectedText: "public: void method(int param)",
			snapshotName: "class-method",
		},
		{
			name:         "Variable",
			file:         "src/helper.cpp",
			line:         5,
			column:       5,
			expectedText: "int TEST_VARIABLE",
			snapshotName: "variable",
		},
		{
			name:         "Function in main.cpp",
			file:         "src/main.cpp",
			line:         14,
			column:       6,
			expectedText: "function foo_bar",
			snapshotName: "function-main",
		},
		{
			name:         "Function definition in helper.cpp",
			file:         "src/main.cpp",
			extraFiles:   []string{"src/helper.cpp"},
			line:         11,
			column:       7,
			expectedText: "function helperFunction",
			snapshotName: "function-definition-cpp",
		},
		{
			name:           "NoHoverInfoComment",
			file:           "src/main.cpp",
			line:           4,
			column:         1,
			unexpectedText: "void",
			snapshotName:   "no-hover-info-comment",
		},
		{
			name:           "OutsideFile",
			file:           "src/main.cpp",
			line:           1000,
			column:         1,
			unexpectedText: "void",
			snapshotName:   "outside-file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suite := internal.GetTestSuite(t)

			ctx, cancel := context.WithTimeout(suite.Context, 15*time.Second)
			defer cancel()

			// Open the primary file plus any extra dependencies.
			filesToOpen := []string{tt.file}
			filesToOpen = append(filesToOpen, tt.extraFiles...)
			suite.OpenFilesAndWaitForDiagnostics(ctx, filesToOpen)

			filePath := filepath.Join(suite.WorkspaceDir, tt.file)

			result, err := tools.GetHoverInfo(ctx, suite.Client, filePath, tt.line, tt.column)
			if err != nil {
				if tt.name == "OutsideFile" || strings.HasPrefix(tt.name, "NoHoverInfo") {
					snapshotContent := "No hover information expected or error occurred."
					if err != nil {
						snapshotContent = err.Error()
					} else if result != "" {
						snapshotContent = result
					}
					common.SnapshotTest(t, "clangd", "hover", tt.snapshotName, snapshotContent)
					return
				}
				t.Fatalf("GetHoverInfo failed for %s: %v. Result: %s", tt.name, err, result)
			}

			if tt.expectedText != "" && !strings.Contains(result, tt.expectedText) {
				t.Errorf("Test %s: Expected hover info to contain %q but got: %s", tt.name, tt.expectedText, result)
			}

			if tt.unexpectedText != "" && strings.Contains(result, tt.unexpectedText) {
				t.Errorf("Test %s: Expected hover info NOT to contain %q but it was found: %s", tt.name, tt.unexpectedText, result)
			}

			common.SnapshotTest(t, "clangd", "hover", tt.snapshotName, result)
		})
	}
}
