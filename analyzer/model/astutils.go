package model

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/manuelarte/testcomments/analyzer/symbols"
)

func isTestFunction(info *types.Info, funcDecl *ast.FuncDecl) (bool, string) {
	testPrefix := "Test"

	if !strings.HasPrefix(funcDecl.Name.Name, testPrefix) {
		return false, ""
	}

	if funcDecl.Type.Params != nil && len(funcDecl.Type.Params.List) != 1 {
		return false, ""
	}

	param := funcDecl.Type.Params.List[0]
	if !symbols.IsTestingT(info, param) {
		return false, ""
	}

	return true, param.Names[0].Name
}

func isMapOrSliceCompositeLit(expr ast.Expr) *ast.CompositeLit {
	if compositeLit, ok := expr.(*ast.CompositeLit); ok {
		switch compositeLit.Type.(type) {
		case *ast.MapType, *ast.ArrayType:
			return compositeLit
		default:
			return nil
		}
	}

	return nil
}

func isNotBlankIdent(expr ast.Expr) (*ast.Ident, bool) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return nil, false
	}

	if ident.Name == "_" {
		return nil, false
	}

	return ident, true
}
