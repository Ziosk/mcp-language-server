package references_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/typescript/internal"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// TestFindReferences tests the FindReferences tool with TypeScript symbols
// that have references across different files
func TestFindReferences(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, []string{
		"main.ts",
		"helper.ts",
		"consumer.ts",
		"another_consumer.ts",
	})

	tests := []struct {
		name          string
		symbolName    string
		expectedText  string
		expectedFiles int
		snapshotName  string
	}{
		{
			name:          "Function with references across files",
			symbolName:    "SharedFunction",
			expectedText:  "ConsumerFunction",
			expectedFiles: 2,
			snapshotName:  "shared-function",
		},
		{
			name:          "Function with reference in same file",
			symbolName:    "TestFunction",
			expectedText:  "main()",
			expectedFiles: 1,
			snapshotName:  "test-function",
		},
		{
			name:          "Class with references across files",
			symbolName:    "SharedClass",
			expectedText:  "SharedClass",
			expectedFiles: 2,
			snapshotName:  "shared-class",
		},
		{
			name:          "Method with references across files",
			symbolName:    "helperMethod",
			expectedText:  "helperMethod",
			expectedFiles: 1,
			snapshotName:  "class-method",
		},
		{
			name:          "Interface with references across files",
			symbolName:    "SharedInterface",
			expectedText:  "SharedInterface",
			expectedFiles: 2,
			snapshotName:  "shared-interface",
		},
		{
			name:          "Interface method with references",
			symbolName:    "getName",
			expectedText:  "getName",
			expectedFiles: 2,
			snapshotName:  "interface-method",
		},
		{
			name:          "Constant with references across files",
			symbolName:    "SharedConstant",
			expectedText:  "SharedConstant",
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
		{
			name:          "Enum with references across files",
			symbolName:    "SharedEnum",
			expectedText:  "SharedEnum",
			expectedFiles: 2,
			snapshotName:  "shared-enum",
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
					countFilesInResult(r) >= tc.expectedFiles
			})
			if !found {
				t.Fatalf("References for %s never met expectations. Last result:\n%s",
					tc.symbolName, result)
			}

			common.SnapshotTest(t, "typescript", "references", tc.snapshotName, result)
		})
	}
}

// countFilesInResult counts the number of unique files mentioned in the result
func countFilesInResult(result string) int {
	fileMap := make(map[string]bool)

	for line := range strings.SplitSeq(result, "\n") {
		if strings.Contains(line, "workspace") && strings.Contains(line, ".ts") {
			if !strings.Contains(line, "References in File") && !strings.Contains(line, "Symbol:") {
				fileMap[line] = true
			}
		}
	}

	return len(fileMap)
}
