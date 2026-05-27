package check

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
)

func indent(s, with string) (r string) { _ = "STUB: not implemented"; return "" }

func printLine(filename string, line int) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Comments leave \n at the end.

type linePrinter struct {
	config *printer.Config
	fset   *token.FileSet
	fnode  *ast.File
	line   int
	output bytes.Buffer
	stmt   ast.Stmt
}

func (lp *linePrinter) emit() bool { _ = "STUB: not implemented"; return false }

func (lp *linePrinter) printWithComments(n ast.Node) { _ = "STUB: not implemented"; return }

// The printer will not include the comment if it starts past
// the node itself. Trick it into printing by overlapping the
// slash with the end of the statement.

func (lp *linePrinter) Visit(n ast.Node) (w ast.Visitor) {
	_ = "STUB: not implemented"
	return *new(ast.Visitor)
}

// Print the innermost statement containing the line.

func (lp *linePrinter) trim(n ast.Node) bool { _ = "STUB: not implemented"; return false }

func (lp *linePrinter) trimBlock(stmt *ast.BlockStmt) *ast.BlockStmt {
	_ = "STUB: not implemented"
	return nil
}

func (lp *linePrinter) trimList(stmts []ast.Stmt) []ast.Stmt { _ = "STUB: not implemented"; return nil }

func (lp *linePrinter) emptyStmt(n ast.Node) *ast.ExprStmt { _ = "STUB: not implemented"; return nil }

func (lp *linePrinter) emptyBlock(n ast.Node) *ast.BlockStmt { _ = "STUB: not implemented"; return nil }
