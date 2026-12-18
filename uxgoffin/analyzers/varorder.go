package analyzers

import (
	"bytes"
	"go/ast"
	"go/token"
	"maps"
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
	pkgLevel   bool
}

func runVarOrder(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	pkgDecls := packageLevelDecls(pass)

	for gd := range inspector.All[*ast.GenDecl](insp) {
		if vb, ok := parseVarBlock(gd); ok {
			vb.pkgLevel = pkgDecls[gd]
			checkVarBlock(pass, vb)
		}
	}

	return nil, nil //nolint:nilnil // analysis.Analyzer with nil ResultType must return nil, nil
}

func packageLevelDecls(pass *analysis.Pass) map[*ast.GenDecl]bool {
	decls := make(map[*ast.GenDecl]bool)

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok {
				decls[gd] = true
			}
		}
	}

	return decls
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
	zeroLine, initStart := nodeGap(pass, lastZero, firstInit)

	if lineOf(pass, initStart)-zeroLine > 1 {
		return
	}

	var fixes []analysis.SuggestedFix

	if specsOnOwnLines(pass, vb.decl) {
		fixes = []analysis.SuggestedFix{
			separateFix(
				pass,
				initStart,
				zeroLine,
				"insert blank line between zero-value and initialized declarations",
			),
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

	return []analysis.SuggestedFix{
		{
			Message: "group zero-value declarations before initialized declarations",
			TextEdits: []analysis.TextEdit{
				{
					Pos:     bodyStart,
					End:     vb.decl.Rparen,
					NewText: slices.Concat(zeros, []byte("\n"), inits, closingIndent),
				},
			},
		},
	}
}

// canRegroup reports whether moving whole spec lines is safe: each spec has
// lines of its own, every comment moves with a spec, and every name keeps
// referring to the same declaration.
func canRegroup(pass *analysis.Pass, vb varBlock) bool {
	raw, ok := readFileRange(pass, vb.decl.Lparen, vb.decl.Rparen)

	// Go strips carriage returns from comment text, so ast.Comment.End can fall
	// short of the closing delimiter in CRLF files.
	if !ok || bytes.IndexByte(raw, '\r') != -1 {
		return false
	}

	return specsOnOwnLines(pass, vb.decl) &&
		!hasDetachedComment(pass, vb.decl) &&
		(vb.pkgLevel || keepsBindings(vb))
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

// keepsBindings reports whether regrouping keeps every name in the block
// referring to the same declaration. Inside a block, a spec sees the names of
// the specs above it, and any other name refers to an outer declaration. So
// the regrouped order is safe when, for each spec, the set of block names
// declared above it that it uses stays the same.
func keepsBindings(vb varBlock) bool {
	regrouped := slices.Concat(vb.zeroSpecs, vb.initSpecs)
	original := make([]*ast.ValueSpec, 0, len(vb.decl.Specs))

	for _, s := range vb.decl.Specs {
		original = append(original, s.(*ast.ValueSpec))
	}

	for _, vs := range original {
		if !maps.Equal(visibleUses(vs, original), visibleUses(vs, regrouped)) {
			return false
		}
	}

	return true
}

// visibleUses returns the names that vs uses and that a spec above vs in
// order declares.
func visibleUses(vs *ast.ValueSpec, order []*ast.ValueSpec) map[string]bool {
	above := make(map[string]bool)

	for _, other := range order[:slices.Index(order, vs)] {
		for _, n := range other.Names {
			above[n.Name] = true
		}
	}

	used := make(map[string]bool)

	for _, e := range append([]ast.Expr{vs.Type}, vs.Values...) {
		collectUses(e, above, used)
	}

	return used
}

func collectUses(node ast.Node, names, used map[string]bool) {
	if node == nil {
		return
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			collectUses(sel.X, names, used)

			return false
		}

		if id, ok := n.(*ast.Ident); ok && names[id.Name] {
			used[id.Name] = true
		}

		return true
	})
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
