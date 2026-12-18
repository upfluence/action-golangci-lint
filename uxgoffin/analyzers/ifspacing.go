package analyzers

import (
	"go/ast"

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
		if isIfStmt(stmts[i]) {
			checkIfPrecededByBlank(pass, stmts[i-1], stmts[i])
		}
	}
}

func isIfStmt(stmt ast.Stmt) bool {
	for {
		switch s := stmt.(type) {
		case *ast.IfStmt:
			return true
		case *ast.LabeledStmt:
			stmt = s.Stmt
		default:
			return false
		}
	}
}

func checkIfPrecededByBlank(pass *analysis.Pass, prev, stmt ast.Stmt) {
	prevLine, start := nodeGap(pass, prev, stmt)

	if lineOf(pass, start)-prevLine > 1 {
		return
	}

	reportBoundary(
		pass,
		prev,
		stmt,
		"if statement must be separated from the statement above by a blank line",
		separateFix(pass, start, prevLine, "insert blank line above if statement"),
	)
}
