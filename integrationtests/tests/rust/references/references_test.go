package references_test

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

// TestFindReferences tests the FindReferences tool with Rust symbols
// that have references across different files
func TestFindReferences(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 60*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

	tests := []struct {
		name          string
		symbolName    string
		expectedText  string
		expectedFiles int
		snapshotName  string
	}{
		{
			name:          "Function with references across files",
			symbolName:    "helper_function",
			expectedText:  "helper_function",
			expectedFiles: 2,
			snapshotName:  "helper-function",
		},
		{
			name:          "Function with reference in same file",
			symbolName:    "foo_bar",
			expectedText:  "main()",
			expectedFiles: 1,
			snapshotName:  "foobar-function",
		},
		{
			name:          "Struct with references across files",
			symbolName:    "SharedStruct",
			expectedText:  "consumer_function",
			expectedFiles: 2,
			snapshotName:  "shared-struct",
		},
		{
			name:          "Method with references across files",
			symbolName:    "method",
			expectedText:  "method",
			expectedFiles: 1,
			snapshotName:  "struct-method",
		},
		{
			name:          "Interface with references across files",
			symbolName:    "SharedInterface",
			expectedText:  "iface",
			expectedFiles: 2,
			snapshotName:  "shared-interface",
		},
		{
			name:          "Interface method with references",
			symbolName:    "get_name",
			expectedText:  "get_name",
			expectedFiles: 2,
			snapshotName:  "interface-method",
		},
		{
			name:          "Constant with references across files",
			symbolName:    "SHARED_CONSTANT",
			expectedText:  "SHARED_CONSTANT",
			expectedFiles: 2,
			snapshotName:  "shared-constant",
		},
		{
			name:          "Type with references across files",
			symbolName:    "SharedType",
			expectedText:  "SharedType",
			expectedFiles: 2,
			snapshotName:  "shared-type",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var result string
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

			common.SnapshotTest(t, "rust", "references", tc.snapshotName, result)
		})
	}
}

// countFilesInResult counts unique source files mentioned in the references output.
func countFilesInResult(result string, workspaceDir string) int {
	fileMap := make(map[string]bool)
	normalizedWorkspaceDir := filepath.ToSlash(workspaceDir)

	for _, line := range strings.Split(result, "\n") {
		normalized := filepath.ToSlash(strings.TrimSpace(line))
		if !strings.Contains(normalized, ".rs") {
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
