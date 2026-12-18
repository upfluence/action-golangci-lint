package analyzers

import (
	"bytes"
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
)

func lineOf(pass *analysis.Pass, pos token.Pos) int {
	return pass.Fset.Position(pos).Line
}

func spansLines(pass *analysis.Pass, start, end token.Pos) bool {
	return lineOf(pass, start) != lineOf(pass, end)
}

// commentsBetween returns the comment groups within [start, end] in the file
// containing start. End positions in go/ast are exclusive, so comments touching
// either token boundary belong to the gap.
func commentsBetween(pass *analysis.Pass, start, end token.Pos) []*ast.CommentGroup {
	var groups []*ast.CommentGroup

	for _, cg := range enclosingFile(pass, start).Comments {
		if cg.Pos() >= start && cg.End() <= end {
			groups = append(groups, cg)
		}
	}

	return groups
}

// nodeGap returns the last line occupied by above (including trailing block
// comments) and the visual start of below (including contiguous comments
// directly above it).
func nodeGap(pass *analysis.Pass, above, below ast.Node) (int, token.Pos) {
	comments := commentsBetween(pass, above.End(), below.Pos())
	aboveLine := lineOf(pass, above.End())

	for _, cg := range comments {
		if lineOf(pass, cg.Pos()) > aboveLine {
			break
		}

		aboveLine = max(aboveLine, lineOf(pass, cg.End()))
	}

	start := below.Pos()

	for _, cg := range slices.Backward(comments) {
		if lineOf(pass, cg.Pos()) <= aboveLine || lineOf(pass, start)-lineOf(pass, cg.End()) > 1 {
			break
		}

		start = cg.Pos()
	}

	return aboveLine, start
}

func enclosingFile(pass *analysis.Pass, pos token.Pos) *ast.File {
	for _, file := range pass.Files {
		if file.FileStart <= pos && pos <= file.FileEnd {
			return file
		}
	}

	return &ast.File{}
}

func readFileRange(pass *analysis.Pass, start, end token.Pos) ([]byte, bool) {
	f := pass.Fset.File(start)

	if f == nil {
		return nil, false
	}

	data, err := pass.ReadFile(f.Name())

	if err != nil {
		return nil, false
	}

	startOff, endOff := f.Offset(start), f.Offset(end)

	if endOff < startOff || endOff > len(data) {
		return nil, false
	}

	return bytes.Clone(data[startOff:endOff]), true
}

// lineIndent returns the leading whitespace of the line holding pos.
func lineIndent(pass *analysis.Pass, pos token.Pos) ([]byte, bool) {
	f := pass.Fset.File(pos)

	if f == nil {
		return nil, false
	}

	line, ok := readFileRange(pass, f.LineStart(f.Line(pos)), pos)

	if !ok {
		return nil, false
	}

	return line[:len(line)-len(bytes.TrimLeft(line, " \t"))], true
}

// separateFix makes a blank line appear above start, which follows a node
// ending on prevLine. When both share a line, the fix also breaks that line.
func separateFix(pass *analysis.Pass, start token.Pos, prevLine int, message string) analysis.SuggestedFix {
	if lineOf(pass, start) == prevLine {
		return analysis.SuggestedFix{
			Message:   message,
			TextEdits: []analysis.TextEdit{{Pos: start, End: start, NewText: []byte("\n\n")}},
		}
	}

	f := pass.Fset.File(start)

	return blankLineInsert(f.LineStart(f.Line(start)), message)
}

// reportBoundary reports msg on both nodes of a spacing violation, so the
// action's added-line filter keeps it whichever node the pull request added.
// Only the first diagnostic carries the fix, so the fix applies once.
func reportBoundary(pass *analysis.Pass, above, below ast.Node, msg string, fix analysis.SuggestedFix) {
	pass.Report(analysis.Diagnostic{Pos: below.Pos(), End: below.End(), Message: msg, SuggestedFixes: []analysis.SuggestedFix{fix}})
	pass.Report(analysis.Diagnostic{Pos: above.Pos(), End: above.End(), Message: msg})
}

func blankLineInsert(pos token.Pos, message string) analysis.SuggestedFix {
	return analysis.SuggestedFix{
		Message:   message,
		TextEdits: []analysis.TextEdit{{Pos: pos, End: pos, NewText: []byte("\n")}},
	}
}
