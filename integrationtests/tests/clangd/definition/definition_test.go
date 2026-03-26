package definition_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/isaacphi/mcp-language-server/integrationtests/tests/clangd/internal"
	"github.com/isaacphi/mcp-language-server/integrationtests/tests/common"
	"github.com/isaacphi/mcp-language-server/internal/tools"
)

// allSourceFiles lists every .cpp file in the clangd workspace so clangd indexes
// all symbols, not just the ones in main.cpp.
var allSourceFiles = []string{
	"src/main.cpp",
	"src/helper.cpp",
	"src/types.cpp",
	"src/consumer.cpp",
	"src/another_consumer.cpp",
	"src/clean.cpp",
}

// TestReadDefinition tests the ReadDefinition tool with various C++ type definitions
func TestReadDefinition(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 30*time.Second)
	defer cancel()

	// Open every source file and block until clangd has processed each one.
	// This replaces the old fixed sleep and ensures symbols across all files are indexed.
	suite.OpenFilesAndWaitForDiagnostics(ctx, allSourceFiles)

	tests := []struct {
		name         string
		symbolName   string
		expectedText string
		snapshotName string
	}{
		{
			name:         "Function",
			symbolName:   "foo_bar",
			expectedText: "void foo_bar()",
			snapshotName: "foobar",
		},
		{
			name:         "Class",
			symbolName:   "TestClass",
			expectedText: "class TestClass",
			snapshotName: "class",
		},
		{
			name:         "Method",
			symbolName:   "method",
			expectedText: "void method(int param)",
			snapshotName: "method",
		},
		{
			name:         "Struct",
			symbolName:   "TestStruct",
			expectedText: "struct TestStruct",
			snapshotName: "struct",
		},
		{
			name:         "Type",
			symbolName:   "TestType",
			expectedText: "using TestType",
			snapshotName: "type",
		},
		{
			name:         "Constant",
			symbolName:   "TEST_CONSTANT",
			expectedText: "const int TEST_CONSTANT",
			snapshotName: "constant",
		},
		{
			name:         "Variable",
			symbolName:   "TEST_VARIABLE",
			expectedText: "int TEST_VARIABLE",
			snapshotName: "variable",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tools.ReadDefinition(ctx, suite.Client, tc.symbolName)
			if err != nil {
				t.Fatalf("Failed to read definition: %v", err)
			}

			if !strings.Contains(result, tc.expectedText) {
				t.Errorf("Definition does not contain expected text: %s\nGot: %s", tc.expectedText, result)
			}

			common.SnapshotTest(t, "clangd", "definition", tc.snapshotName, result)
		})
	}
}

func TestReadDefinitionInAnotherFile(t *testing.T) {
	suite := internal.GetTestSuite(t)

	ctx, cancel := context.WithTimeout(suite.Context, 20*time.Second)
	defer cancel()

	suite.OpenFilesAndWaitForDiagnostics(ctx, allSourceFiles)

	tests := []struct {
		name         string
		symbolName   string
		expectedText string
		snapshotName string
	}{
		{
			name:         "Function",
			symbolName:   "helperFunction",
			expectedText: "void helperFunction()",
			snapshotName: "helperFunction",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tools.ReadDefinition(ctx, suite.Client, tc.symbolName)
			if err != nil {
				t.Fatalf("Failed to read definition: %v", err)
			}

			if !strings.Contains(result, tc.expectedText) {
				t.Errorf("Definition does not contain expected text: %s\nGot: %s", tc.expectedText, result)
			}

			common.SnapshotTest(t, "clangd", "definition", tc.snapshotName, result)
		})
	}
}
