package analyzers

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var SingleLineFunc = &analysis.Analyzer{
	Name:     "singlelinefunc",
	Doc:      "reports function and method signatures broken across multiple lines",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runSingleLineFunc,
}

func runSingleLineFunc(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	for decl := range inspector.All[*ast.FuncDecl](insp) {
		checkSignature(pass, decl.Name.Name, decl.Recv, decl.Type)
	}

	for iface := range inspector.All[*ast.InterfaceType](insp) {
		checkInterfaceMethods(pass, iface.Methods.List)
	}

	return nil, nil //nolint:nilnil // analysis.Analyzer with nil ResultType must return nil, nil
}

func checkInterfaceMethods(pass *analysis.Pass, methods []*ast.Field) {
	for _, method := range methods {
		ft, ok := method.Type.(*ast.FuncType)

		if ok && len(method.Names) > 0 {
			checkSignature(pass, method.Names[0].Name, nil, ft)
		}
	}
}

func checkSignature(pass *analysis.Pass, name string, recv *ast.FieldList, ft *ast.FuncType) {
	if !spansLines(pass, ft.Pos(), ft.End()) {
		return
	}

	pass.Report(analysis.Diagnostic{
		Pos:            ft.Pos(),
		End:            ft.End(),
		Message:        "function or method signature " + name + " must be on a single line",
		SuggestedFixes: collapseSignatureFix(pass, recv, ft),
	})
}

// collapseSignatureFix joins each multi-line field list of the signature onto
// one line, copying every field from source. It returns no fix when the
// signature holds a comment or a field type that spans lines itself, because
// neither has a lossless single-line form.
func collapseSignatureFix(pass *analysis.Pass, recv *ast.FieldList, ft *ast.FuncType) []analysis.SuggestedFix {
	if len(commentsBetween(pass, ft.Pos(), ft.End())) > 0 {
		return nil
	}

	var edits []analysis.TextEdit

	for _, fl := range []*ast.FieldList{recv, ft.TypeParams, ft.Params, ft.Results} {
		edit, ok := collapseFieldList(pass, fl)

		if !ok {
			return nil
		}

		edits = append(edits, edit...)
	}

	if len(edits) == 0 {
		return nil
	}

	return []analysis.SuggestedFix{{Message: "collapse signature onto a single line", TextEdits: edits}}
}

// collapseFieldList returns the edit that puts fl on one line, or no edit
// when fl already is. It reports false when fl cannot be collapsed.
func collapseFieldList(pass *analysis.Pass, fl *ast.FieldList) ([]analysis.TextEdit, bool) {
	if fl == nil || !spansLines(pass, fl.Pos(), fl.End()) {
		return nil, true
	}

	// Without parentheses the list is a single result type spanning lines.
	if !fl.Opening.IsValid() {
		return nil, false
	}

	text, ok := renderFields(pass, fl.List)

	if !ok {
		return nil, false
	}

	return []analysis.TextEdit{{Pos: fl.Opening + 1, End: fl.Closing, NewText: []byte(text)}}, true
}

func renderFields(pass *analysis.Pass, fields []*ast.Field) (string, bool) {
	parts := make([]string, 0, len(fields))

	for _, field := range fields {
		part, ok := renderField(pass, field)

		if !ok {
			return "", false
		}

		parts = append(parts, part)
	}

	return strings.Join(parts, ", "), true
}

func renderField(pass *analysis.Pass, field *ast.Field) (string, bool) {
	if spansLines(pass, field.Type.Pos(), field.Type.End()) {
		return "", false
	}

	typ, ok := readFileRange(pass, field.Type.Pos(), field.Type.End())

	if !ok {
		return "", false
	}

	if len(field.Names) == 0 {
		return string(typ), true
	}

	names := make([]string, 0, len(field.Names))

	for _, n := range field.Names {
		names = append(names, n.Name)
	}

	return strings.Join(names, ", ") + " " + string(typ), true
}
