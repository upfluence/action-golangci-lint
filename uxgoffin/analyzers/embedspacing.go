package analyzers

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var EmbedSpacing = &analysis.Analyzer{
	Name:     "embedspacing",
	Doc:      "requires a blank line between embedded struct fields and named struct fields",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runEmbedSpacing,
}

func runEmbedSpacing(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	for st := range inspector.All[*ast.StructType](insp) {
		checkEmbedSpacing(pass, st.Fields.List)
	}

	return nil, nil //nolint:nilnil // analysis.Analyzer with nil ResultType must return nil, nil
}

// checkEmbedSpacing checks every place where an embedded field is followed by
// a named field.
func checkEmbedSpacing(pass *analysis.Pass, fields []*ast.Field) {
	for i := 1; i < len(fields); i++ {
		embed, named := fields[i-1], fields[i]

		if len(embed.Names) == 0 && len(named.Names) > 0 {
			checkFieldGap(pass, embed, named)
		}
	}
}

func checkFieldGap(pass *analysis.Pass, embed, named *ast.Field) {
	embedLine := lineOf(pass, fieldEnd(embed))
	namedStart := fieldStart(named)

	if lineOf(pass, namedStart)-embedLine > 1 {
		return
	}

	reportBoundary(
		pass,
		embed,
		named,
		"struct fields must be separated from embedded types by a blank line",
		separateFix(pass, namedStart, embedLine, "insert blank line after embedded types"),
	)
}

func fieldStart(field *ast.Field) token.Pos {
	if field.Doc != nil {
		return field.Doc.Pos()
	}

	return field.Pos()
}

func fieldEnd(field *ast.Field) token.Pos {
	if field.Comment != nil {
		return field.Comment.End()
	}

	return field.End()
}
