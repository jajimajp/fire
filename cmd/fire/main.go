package main

import "os"
import "go/ast"
import "go/format"
import "go/parser"
import "go/token"
import "golang.org/x/tools/go/ast/astutil"

func main() {
	src := `
package main
import "github.com/jajimajp/fire"
func Initialize() Book {
	fire.Build(
		NewBook,
	)
	return nil
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		panic(err)
	}
	if f.Decls == nil {
		return
	}
	for _, d := range f.Decls {
		build(d)
	}

	astutil.DeleteImport(fset, f, "github.com/jajimajp/fire")

	if err := format.Node(os.Stdout, fset, f); err != nil {
		panic(err)
	}
}

// build replaces fire.Build(...) call into injected statements
// (destructive assignment)
// This does nothing if `n` is not *ast.FuncDecl.
func build(n ast.Node) {
	fd, ok := n.(*ast.FuncDecl)
	if !ok {
		return
	}

	// This should be set by fire.Build(...) before encountering return.
	var retStmt ast.Stmt

	f := func(c *astutil.Cursor) bool {
		stmt, ok := c.Node().(ast.Stmt)
		if !ok {
			return true
		}

		if isFireBuildStmt(stmt) {
			assignStmt := &ast.AssignStmt{
				Lhs: []ast.Expr{&ast.Ident{Name: "res"}},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.Ident{Name: "NewBook"}}},
			}
			c.Replace(assignStmt)
			retStmt = &ast.ReturnStmt{
				Results: []ast.Expr{&ast.Ident{Name: "res"}},
			}
			return true
		}

		if _, ok := stmt.(*ast.ReturnStmt); ok && retStmt != nil {
			c.Replace(retStmt)
		}

		return true
	}

	_ = astutil.Apply(fd, f, nil)
}

func isFireBuildStmt(s ast.Stmt) bool {
	es, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}

	ce, ok := es.X.(*ast.CallExpr)
	if !ok {
		return false
	}

	se, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	id, ok := se.X.(*ast.Ident)
	if !ok {
		return false
	}
	if id.Name != "fire" {
		return false
	}

	return se.Sel.Name == "Build"
}
