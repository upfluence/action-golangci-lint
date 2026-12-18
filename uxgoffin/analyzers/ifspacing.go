package analyzers

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var IfSpacing = &analysis.Analyzer{
	Name:     "ifspacing",
	Doc:      "requires a blank line above an if statement unless it opens its block",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runIfSpacing,
}

func runIfSpacing(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	for block := range inspector.All[*ast.BlockStmt](insp) {
		checkIfSpacing(pass, block.List)
	}

	for clause := range inspector.All[*ast.CaseClause](insp) {
		checkIfSpacing(pass, clause.Body)
	}

	for clause := range inspector.All[*ast.CommClause](insp) {
		checkIfSpacing(pass, clause.Body)
	}

	return nil, nil //nolint:nilnil // analysis.Analyzer with nil ResultType must return nil, nil
}

func checkIfSpacing(pass *analysis.Pass, stmts []ast.Stmt) {
	for i := 1; i < len(stmts); i++ {
		if ifStmt, ok := stmts[i].(*ast.IfStmt); ok {
			checkIfPrecededByBlank(pass, stmts[i-1], ifStmt)
		}
	}
}

func checkIfPrecededByBlank(pass *analysis.Pass, prev ast.Stmt, ifStmt *ast.IfStmt) {
	prevLine := lineOf(pass, prev.End())
	start := ifStart(pass, prev, ifStmt)

	if lineOf(pass, start)-prevLine > 1 {
		return
	}

	reportBoundary(
		pass,
		prev,
		ifStmt,
		"if statement must be separated from the statement above by a blank line",
		separateFix(pass, start, prevLine, "insert blank line above if statement"),
	)
}

// ifStart returns where the if statement visually starts: the first line of
// the comments directly above it, or the if itself. A blank line or the
// previous statement's line ends the comments that belong to the if.
func ifStart(pass *analysis.Pass, prev ast.Stmt, ifStmt *ast.IfStmt) token.Pos {
	prevLine := lineOf(pass, prev.End())
	start := ifStmt.Pos()

	for _, cg := range slices.Backward(commentsBetween(pass, prev.End(), ifStmt.Pos())) {
		if lineOf(pass, cg.Pos()) <= prevLine || lineOf(pass, start)-lineOf(pass, cg.End()) > 1 {
			break
		}

		start = cg.Pos()
	}

	return start
}
