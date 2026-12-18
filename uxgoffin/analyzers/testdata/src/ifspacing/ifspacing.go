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
