package checks

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/manuelarte/testcomments/analyzer/model"
)

// IdentifyFunction check that the failure messages in t.Errorf/Fatalf contain the function name.
type IdentifyFunction struct {
	category string
}

// NewIdentifyFunction creates a new IdentifyFunction.
func NewIdentifyFunction() IdentifyFunction {
	return IdentifyFunction{
		category: "Identify The Function",
	}
}

// Check checks that the failure messages in t.Errorf/Fatalf follow the format expected.
func (c IdentifyFunction) Check(pass *analysis.Pass, testFunc model.TestFunction) {
	for _, testBlock := range testFunc.TestPartBlocks() {
		if isGoCmpComparison(pass.TypesInfo, testBlock.TestedFunc().CallExpr()) {
			continue
		}

		if containsFunctionName(testBlock) {
			continue
		}

		msg := fmt.Sprintf(
			"Failure message does not contain the tested function name: %q",
			testBlock.TestedFunc().FunctionName(),
		)
		diag := analysis.Diagnostic{
			Pos:      testBlock.TErrorCallExpr().CallExpr().Pos(),
			End:      testBlock.TErrorCallExpr().CallExpr().End(),
			Category: c.category,
			Message:  msg,
			URL:      "https://github.com/manuelarte/testcomments/tree/main?tab=readme-ov-file#identify-the-function",
		}
		pass.Report(diag)
	}
}

func isGoCmpComparison(info *types.Info, call *ast.CallExpr) bool {
	var ident *ast.Ident

	switch fun := call.Fun.(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return false
	}

	fn, ok := info.Uses[ident].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() {
		return false
	}

	const cmpPath = "github.com/google/go-cmp/cmp"

	path := fn.Pkg().Path()

	return (path == cmpPath || strings.HasSuffix("/"+path, "/vendor/"+cmpPath)) &&
		(fn.Name() == "Equal" || fn.Name() == "Diff")
}

// containsFunctionName returns whether the failure message contains the function name.
func containsFunctionName(t model.TestPartBlock) bool {
	currentFailureMessage := t.TErrorCallExpr().FailureMessage()

	unquoted, err := strconv.Unquote(currentFailureMessage)
	if err != nil {
		// It's not a string literal that can be unquoted, maybe a raw string literal.
		// We'll check the content as is.
		unquoted = currentFailureMessage
	}

	funName := t.TestedFunc().FunctionName()

	return containsFunctionNameString(funName, unquoted)
}

func containsFunctionNameString(functionName, failureMessage string) bool {
	// Extract the last part of the function name (in case it's a selector expression like "test.YourFunction")
	parts := strings.Split(functionName, ".")
	lastFunctionName := parts[len(parts)-1]

	// Check if the failure message contains the full function name
	if strings.Contains(failureMessage, functionName) {
		return true
	}

	// Check if the failure message contains just the last part
	if strings.Contains(failureMessage, lastFunctionName) {
		// If the function name has multiple parts (has a selector), we need to be more careful
		// We should reject if there's a different selector in the message
		if len(parts) > 1 {
			// Check if there's a selector expression in the message
			// Pattern: something.lastFunctionName where something is not the expected selector
			pattern := `\w+\.` + regexp.QuoteMeta(lastFunctionName)
			if matched, _ := regexp.MatchString(pattern, failureMessage); matched {
				// There's a selector expression in the message, check if it matches the expected one
				expectedPrefix := strings.Join(parts[:len(parts)-1], ".")
				// Check if the expected prefix is in the message
				return strings.Contains(failureMessage, expectedPrefix+"."+lastFunctionName)
			}
		}

		return true
	}

	return false
}
