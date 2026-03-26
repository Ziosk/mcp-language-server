package hover_test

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

// TestHover tests hover functionality with the Rust language server
func TestHover(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 60*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

	tests := []struct {
		name           string
		file           string
		line           int
		column         int
		expectedText   string
		unexpectedText string
		snapshotName   string
	}{
		{
			name:         "Struct",
			file:         "src/types.rs",
			line:         13,
			column:       12,
			expectedText: "TestStruct",
			snapshotName: "struct-type",
		},
		{
			name:         "StructMethod",
			file:         "src/types.rs",
			line:         27,
			column:       15,
			expectedText: "method",
			snapshotName: "struct-method",
		},
		{
			name:         "Trait",
			file:         "src/types.rs",
			line:         33,
			column:       12,
			expectedText: "TestInterface",
			snapshotName: "trait-type",
		},
		{
			name:         "Constant",
			file:         "src/types.rs",
			line:         4,
			column:       12,
			expectedText: "TEST_CONSTANT",
			snapshotName: "constant",
		},
		{
			name:         "Variable",
			file:         "src/types.rs",
			line:         7,
			column:       12,
			expectedText: "TEST_VARIABLE",
			snapshotName: "variable",
		},
		{
			name:         "Function",
			file:         "src/types.rs",
			line:         81,
			column:       8,
			expectedText: "test_function",
			snapshotName: "function",
		},
		{
			name:           "NoHoverInfo",
			file:           "src/types.rs",
			line:           1,
			column:         1,
			unexpectedText: "fn",
			snapshotName:   "no-hover-info",
		},
		{
			name:           "OutsideFile",
			file:           "src/types.rs",
			line:           1000,
			column:         1,
			unexpectedText: "fn",
			snapshotName:   "outside-file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filePath := filepath.Join(suite.WorkspaceDir, tt.file)

			if tt.expectedText != "" {
				var result string
				found := common.Poll(ctx, 500*time.Millisecond, func() bool {
					r, err := tools.GetHoverInfo(ctx, suite.Client, filePath, tt.line, tt.column)
					if err != nil || r == "" {
						return false
					}
					result = r
					return strings.Contains(r, tt.expectedText)
				})
				if !found {
					t.Fatalf("Hover at %s:%d:%d never contained %q. Last result:\n%s",
						tt.file, tt.line, tt.column, tt.expectedText, result)
				}
				common.SnapshotTest(t, "rust", "hover", tt.snapshotName, result)
			} else {
				result, err := tools.GetHoverInfo(ctx, suite.Client, filePath, tt.line, tt.column)
				if err != nil {
					if tt.name == "OutsideFile" {
						common.SnapshotTest(t, "rust", "hover", tt.snapshotName, err.Error())
						return
					}
					t.Fatalf("GetHoverInfo failed: %v", err)
				}
				if tt.unexpectedText != "" && strings.Contains(result, tt.unexpectedText) {
					t.Errorf("Expected hover info NOT to contain %q but it was found: %s",
						tt.unexpectedText, result)
				}
				common.SnapshotTest(t, "rust", "hover", tt.snapshotName, result)
			}
		})
	}
}
