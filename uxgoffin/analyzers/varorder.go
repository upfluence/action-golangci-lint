package analyzers

import (
	"bytes"
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const (
	msgVarOutOfOrder = "var block must group zero-value declarations first, " +
		"then a blank line, then initialized declarations"
	msgVarMissingBlank = "var block must separate zero-value and initialized " +
		"declarations with a blank line"
)

var VarOrder = &analysis.Analyzer{
	Name:     "varorder",
	Doc:      "enforces zero-value declarations first, blank line, then initialized declarations in var blocks",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runVarOrder,
}

// varBlock is a parenthesized var declaration split by whether each spec has
// an initializer.
type varBlock struct {
	decl       *ast.GenDecl
	zeroSpecs  []*ast.ValueSpec
	initSpecs  []*ast.ValueSpec
	outOfOrder bool
}

func runVarOrder(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	for gd := range inspector.All[*ast.GenDecl](insp) {
		if vb, ok := parseVarBlock(gd); ok {
			checkVarBlock(pass, vb)
		}
	}

	return nil, nil //nolint:nilnil // analysis.Analyzer with nil ResultType must return nil, nil
}

// parseVarBlock reports false for blocks the rule does not cover: non-var or
// unparenthesized declarations and blocks without both kinds of spec.
func parseVarBlock(gd *ast.GenDecl) (varBlock, bool) {
	if gd.Tok != token.VAR || !gd.Lparen.IsValid() {
		return varBlock{}, false
	}

	vb := varBlock{decl: gd}

	for _, s := range gd.Specs {
		vs := s.(*ast.ValueSpec)

		if len(vs.Values) > 0 {
			vb.initSpecs = append(vb.initSpecs, vs)

			continue
		}

		vb.outOfOrder = vb.outOfOrder || len(vb.initSpecs) > 0
		vb.zeroSpecs = append(vb.zeroSpecs, vs)
	}

	return vb, len(vb.zeroSpecs) > 0 && len(vb.initSpecs) > 0
}

func checkVarBlock(pass *analysis.Pass, vb varBlock) {
	if vb.outOfOrder {
		reportSpecs(pass, misplacedSpecs(vb), msgVarOutOfOrder, regroupVarFix(pass, vb))

		return
	}

	lastZero := vb.zeroSpecs[len(vb.zeroSpecs)-1]
	firstInit := vb.initSpecs[0]

	if lineOf(pass, specStart(firstInit))-lineOf(pass, specEnd(lastZero)) > 1 {
		return
	}

	var fixes []analysis.SuggestedFix

	if specsOnOwnLines(pass, vb.decl) {
		fixes = []analysis.SuggestedFix{
			blankLineInsert(specStart(firstInit), "insert blank line between zero-value and initialized declarations"),
		}
	}

	reportSpecs(pass, []*ast.ValueSpec{lastZero, firstInit}, msgVarMissingBlank, fixes)
}

// reportSpecs reports msg on each spec, so the action's added-line filter
// keeps the diagnostic whichever spec the pull request added. Only the first
// diagnostic carries the fixes, so applying fixes edits the block once.
func reportSpecs(pass *analysis.Pass, specs []*ast.ValueSpec, msg string, fixes []analysis.SuggestedFix) {
	for i, vs := range specs {
		diag := analysis.Diagnostic{Pos: vs.Pos(), End: vs.End(), Message: msg}

		if i == 0 {
			diag.SuggestedFixes = fixes
		}

		pass.Report(diag)
	}
}

// misplacedSpecs returns the specs that must move: initialized specs above
// the last zero-value spec and zero-value specs below the first initialized
// one.
func misplacedSpecs(vb varBlock) []*ast.ValueSpec {
	var (
		misplaced []*ast.ValueSpec

		lastZero  = vb.zeroSpecs[len(vb.zeroSpecs)-1].Pos()
		firstInit = vb.initSpecs[0].Pos()
	)

	for _, s := range vb.decl.Specs {
		vs := s.(*ast.ValueSpec)
		initAbove := len(vs.Values) > 0 && vs.Pos() < lastZero
		zeroBelow := len(vs.Values) == 0 && vs.Pos() > firstInit

		if initAbove || zeroBelow {
			misplaced = append(misplaced, vs)
		}
	}

	return misplaced
}

// regroupVarFix rewrites the block body with zero-value specs first, or
// returns no fix when canRegroup rejects the block.
func regroupVarFix(pass *analysis.Pass, vb varBlock) []analysis.SuggestedFix {
	if !canRegroup(pass, vb) {
		return nil
	}

	indent, ok := lineIndent(pass, specStart(vb.zeroSpecs[0]))

	if !ok {
		return nil
	}

	zeros, ok := renderSpecs(pass, vb.zeroSpecs, indent)

	if !ok {
		return nil
	}

	inits, ok := renderSpecs(pass, vb.initSpecs, indent)

	if !ok {
		return nil
	}

	f := pass.Fset.File(vb.decl.Lparen)
	bodyStart := f.LineStart(f.Line(vb.decl.Lparen) + 1)
	closingIndent, _ := lineIndent(pass, vb.decl.Rparen)

	return []analysis.SuggestedFix{{
		Message: "group zero-value declarations before initialized declarations",
		TextEdits: []analysis.TextEdit{{
			Pos:     bodyStart,
			End:     vb.decl.Rparen,
			NewText: slices.Concat(zeros, []byte("\n"), inits, closingIndent),
		}},
	}}
}

// canRegroup reports whether moving whole spec lines is safe: each spec has
// lines of its own, every comment moves with a spec, and no spec refers to a
// name that another spec of the block declares.
func canRegroup(pass *analysis.Pass, vb varBlock) bool {
	return specsOnOwnLines(pass, vb.decl) &&
		!hasDetachedComment(pass, vb.decl) &&
		!hasInternalReference(vb.decl)
}

func specsOnOwnLines(pass *analysis.Pass, gd *ast.GenDecl) bool {
	prevLine := lineOf(pass, gd.Lparen)

	for _, s := range gd.Specs {
		vs := s.(*ast.ValueSpec)

		if lineOf(pass, specStart(vs)) <= prevLine {
			return false
		}

		prevLine = lineOf(pass, specEnd(vs))
	}

	return lineOf(pass, gd.Rparen) > prevLine
}

// hasInternalReference reports whether a spec's type or initializer uses a
// name declared by another spec of the block. In function scope, reordering
// those specs changes which declaration the name refers to.
func hasInternalReference(gd *ast.GenDecl) bool {
	declared := make(map[string]bool)

	for _, s := range gd.Specs {
		for _, n := range s.(*ast.ValueSpec).Names {
			declared[n.Name] = true
		}
	}

	for _, s := range gd.Specs {
		vs := s.(*ast.ValueSpec)

		if refersTo(vs.Type, declared) || slices.ContainsFunc(vs.Values, func(e ast.Expr) bool { return refersTo(e, declared) }) {
			return true
		}
	}

	return false
}

func refersTo(node ast.Node, names map[string]bool) bool {
	found := false

	if node == nil {
		return false
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && names[id.Name] {
			found = true
		}

		return !found
	})

	return found
}

func renderSpecs(pass *analysis.Pass, specs []*ast.ValueSpec, indent []byte) ([]byte, bool) {
	var buf bytes.Buffer

	for _, vs := range specs {
		src, ok := readFileRange(pass, specStart(vs), specEnd(vs))

		if !ok {
			return nil, false
		}

		buf.Write(indent)
		buf.Write(src)
		buf.WriteByte('\n')
	}

	return buf.Bytes(), true
}

func hasDetachedComment(pass *analysis.Pass, gd *ast.GenDecl) bool {
	attached := make(map[*ast.CommentGroup]bool, len(gd.Specs)*2)

	for _, s := range gd.Specs {
		vs := s.(*ast.ValueSpec)
		attached[vs.Doc] = true
		attached[vs.Comment] = true
	}

	lparenLine := lineOf(pass, gd.Lparen)

	for _, cg := range commentsBetween(pass, gd.Lparen, gd.Rparen) {
		onOpeningLine := lineOf(pass, cg.Pos()) == lparenLine && lineOf(pass, cg.End()) == lparenLine

		if !attached[cg] && !onOpeningLine {
			return true
		}
	}

	return false
}

func specStart(vs *ast.ValueSpec) token.Pos {
	if vs.Doc != nil {
		return vs.Doc.Pos()
	}

	return vs.Pos()
}

func specEnd(vs *ast.ValueSpec) token.Pos {
	if vs.Comment != nil {
		return vs.Comment.End()
	}

	return vs.End()
}
