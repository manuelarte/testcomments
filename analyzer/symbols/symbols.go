// Package symbols resolves package functions and types using Go type information.
package symbols

import (
	"go/ast"
	"go/types"
	"strings"
)

const (
	GoCmp   = "github.com/google/go-cmp/cmp"
	Reflect = "reflect"
	Testing = "testing"
)

// IsPackageFunction reports whether call invokes a package-level function.
func IsPackageFunction(info *types.Info, call *ast.CallExpr, pkgPath, name string) bool {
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

	return ok && fn.Pkg() != nil && fn.Parent() == fn.Pkg().Scope() &&
		samePackage(fn.Pkg().Path(), pkgPath) && fn.Name() == name
}

// IsTestingT reports whether the field is a named parameter of type *testing.T.
func IsTestingT(info *types.Info, field *ast.Field) bool {
	if len(field.Names) == 0 {
		return false
	}

	ptr, ok := types.Unalias(info.TypeOf(field.Type)).(*types.Pointer)
	if !ok {
		return false
	}

	named, ok := types.Unalias(ptr.Elem()).(*types.Named)

	return ok && named.Obj().Pkg() != nil &&
		samePackage(named.Obj().Pkg().Path(), Testing) && named.Obj().Name() == "T"
}

func samePackage(path, expected string) bool {
	return path == expected || strings.HasSuffix("/"+path, "/vendor/"+expected)
}
