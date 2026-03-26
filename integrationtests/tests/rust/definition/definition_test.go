package definition_test

import (
	"context"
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

// TestReadDefinition tests the ReadDefinition tool with various Rust type definitions
func TestReadDefinition(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 60*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, allRustFiles)

	tests := []struct {
		name         string
		symbolName   string
		expectedText string
		snapshotName string
	}{
		{
			name:         "Function",
			symbolName:   "foo_bar",
			expectedText: "fn foo_bar()",
			snapshotName: "foobar",
		},
		{
			name:         "Struct",
			symbolName:   "TestStruct",
			expectedText: "struct TestStruct",
			snapshotName: "struct",
		},
		{
			name:         "Method",
			symbolName:   "method",
			expectedText: "fn method(&self)",
			snapshotName: "method",
		},
		{
			name:         "Trait",
			symbolName:   "TestInterface",
			expectedText: "trait TestInterface",
			snapshotName: "interface",
		},
		{
			name:         "Type",
			symbolName:   "TestType",
			expectedText: "type TestType",
			snapshotName: "type",
		},
		{
			name:         "Constant",
			symbolName:   "TEST_CONSTANT",
			expectedText: "const TEST_CONSTANT",
			snapshotName: "constant",
		},
		{
			name:         "Variable",
			symbolName:   "TEST_VARIABLE",
			expectedText: "static TEST_VARIABLE",
			snapshotName: "variable",
		},
		{
			name:         "Function2",
			symbolName:   "test_function",
			expectedText: "fn test_function()",
			snapshotName: "function",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var result string
			found := common.Poll(ctx, 500*time.Millisecond, func() bool {
				r, err := tools.ReadDefinition(ctx, suite.Client, tc.symbolName)
				if err != nil {
					return false
				}
				result = r
				return strings.Contains(r, tc.expectedText)
			})
			if !found {
				t.Fatalf("Definition for %s never contained %q. Last result:\n%s",
					tc.symbolName, tc.expectedText, result)
			}

			common.SnapshotTest(t, "rust", "definition", tc.snapshotName, result)
		})
	}
}
