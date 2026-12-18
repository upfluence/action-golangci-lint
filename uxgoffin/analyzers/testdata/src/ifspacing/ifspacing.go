package ifspacing

import "os"

func good() error {
	_, err := os.Open("x")

	if err != nil {
		return err
	}

	return nil
}

func firstInBlock(ok bool) {
	if ok {
		println()
	}
}

func elseIf(a, b bool) {
	if a {
		println()
	} else if b {
		println()
	}
}

func detachedComment() error {
	_, err := os.Open("x")
	// about the open, not the check

	if err != nil {
		return err
	}

	return nil
}

func errCheck() error {
	_, err := os.Open("x") // want `separated from the statement above`
	if err != nil {        // want `separated from the statement above`
		return err
	}

	return nil
}

func trailingComment() error {
	_, err := os.Open("x") // want `separated from the statement above`
	if err != nil {        // want `separated from the statement above`
		return err
	}

	return nil
}

func leadingComment() error {
	_, err := os.Open("x") // want `separated from the statement above`
	// check the open
	if err != nil { // want `separated from the statement above`
		return err
	}

	return nil
}

func inCase(x int) {
	switch x {
	case 1:
		y := x        // want `separated from the statement above`
		if y > 0 { // want `separated from the statement above`
			println()
		}
	default:
	}
}

func sameLine() {
	x := 1; if x > 0 { // want `separated from the statement above` `separated from the statement above`
		println()
	}
}

func labeledIf() {
	x := 1 // want `separated from the statement above`
retry: // want `separated from the statement above`
	if x > 0 {
		x--
		goto retry
	}
}

func labeledIfSameLine() {
	x := 1; retry: if x > 0 { // want `separated from the statement above` `separated from the statement above`
		x--
		goto retry
	}
}

func labeledIfWithComment() {
	x := 1 // want `separated from the statement above`
	// loop guard
retry: // want `separated from the statement above`
	if x > 0 {
		x--
		goto retry
	}
}

func stackedLabelsIf() {
	x := 1 // want `separated from the statement above`
outer: // want `separated from the statement above`
inner:
	if x > 0 {
		x--
		goto outer
	}

	goto inner
}

func labeledIfFirstInBlock(x int) {
retry:
	if x > 0 {
		x--
		goto retry
	}
}

func labeledNonIf() {
	x := 1
loop:
	for x > 0 {
		x--
		goto loop
	}
}

func trailingMultilineComment(ok bool) {
	// want +1 `separated from the statement above`
	x := 1 /* first line
	second line */
	if ok { // want `separated from the statement above`
		_ = x
	}
}

func trailingMultilineCommentSameLine(ok bool) {
	// want +1 `separated from the statement above`
	x := 1; /* first line
	second line */ if ok { // want `separated from the statement above`
		_ = x
	}
}

func trailingMultilineCommentWithLeading(ok bool) {
	// want +1 `separated from the statement above`
	x := 1 /* first line
	second line */
	// about the if
	if ok { // want `separated from the statement above`
		_ = x
	}
}

func trailingMultilineCommentSpaced(ok bool) {
	x := 1 /* first line
	second line */

	if ok {
		_ = x
	}
}

func trailingCommentNoSpace(ok bool) {
	// want +1 `separated from the statement above`
	x := 1/* first line
	second line */
	if ok { // want `separated from the statement above`
		_ = x
	}
}
