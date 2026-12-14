package model

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNewCompareFunction(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		code      string
		isCompare bool
	}{
		"Simple bool compare": {
			code: `
package main
func Compare(a, b MyStruct) bool {
	return a == b
}
`,
			isCompare: true,
		},
		"Simple bool compare with !=": {
			code: `
package main
func Compare(a, b MyStruct) bool {
	return a != b
}
`,
			isCompare: true,
		},
		"Not compare": {
			code: `
package main
func Compare(a, b MyStruct) bool {
	return true
}
`,
			isCompare: false,
		},
		"Compare with reflect": {
			code: `
package main
import "reflect"
func Compare(a, b MyStruct) bool {
	return reflect.DeepEqual(a, b)
}
`,
			isCompare: true,
		},
		"Compare with cmp.Diff": {
			code: `
package main
import "github.com/google/go-cmp/cmp"
func Compare(a, b MyStruct) bool {
	return cmp.Diff(a, b) == ""
}
`,
			isCompare: false,
		},
		"Compare with cmp.Equal": {
			code: `
package main
import "github.com/google/go-cmp/cmp"
func Compare(a, b MyStruct) bool {
	return cmp.Equal(a, b)
}
`,
			isCompare: false,
		},
		"TestingsT compare": {
			code: `
package main
import "testing"
func Compare(t *testing.T, a, b MyStruct) {
	if a != b {
		t.Errorf("error")
	}
}
`,
			isCompare: true,
		},
		"TestingsT not compare": {
			code: `
package main
import "testing"
func Compare(t *testing.T, a, b MyStruct) {
	t.Log("logging")
}
`,
			isCompare: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()

			file, err := parser.ParseFile(fset, "", test.code+"\ntype MyStruct int\n", parser.ParseComments)
			if err != nil {
				t.Fatalf("parser.ParseFile() error = %v", err)
			}

			var funcDecl *ast.FuncDecl

			ast.Inspect(file, func(n ast.Node) bool {
				if x, ok := n.(*ast.FuncDecl); ok {
					funcDecl = x
				}

				return true
			})

			if funcDecl == nil {
				t.Fatal("funcDecl is nil")
			}

			info := &types.Info{
				Types: make(map[ast.Expr]types.TypeAndValue),
				Uses:  make(map[*ast.Ident]types.Object),
			}

			config := types.Config{Importer: testImporter{fallback: importer.Default()}}
			if _, checkErr := config.Check("main", fset, []*ast.File{file}, info); checkErr != nil {
				t.Fatalf("type checking: %v", checkErr)
			}

			_, got := NewCompareFunction(info, funcDecl)
			if got != test.isCompare {
				t.Errorf("NewCompareFunction() = %v, want %v", got, test.isCompare)
			}
		})
	}
}

type testImporter struct {
	fallback types.Importer
}

func (i testImporter) Import(path string) (*types.Package, error) {
	if path != "github.com/google/go-cmp/cmp" {
		pkg, err := i.fallback.Import(path)
		if err != nil {
			return nil, fmt.Errorf("import %q: %w", path, err)
		}

		return pkg, nil
	}

	pkg := types.NewPackage(path, "cmp")
	anyType := types.NewInterfaceType(nil, nil).Complete()

	params := types.NewTuple(types.NewVar(token.NoPos, pkg, "x", anyType), types.NewVar(token.NoPos, pkg, "y", anyType))
	for _, result := range []struct {
		name string
		typ  types.Type
	}{{"Equal", types.Typ[types.Bool]}, {"Diff", types.Typ[types.String]}} {
		results := types.NewTuple(types.NewVar(token.NoPos, pkg, "", result.typ))
		sig := types.NewSignatureType(nil, nil, nil, params, results, false)
		pkg.Scope().Insert(types.NewFunc(token.NoPos, pkg, result.name, sig))
	}

	pkg.MarkComplete()

	return pkg, nil
}
