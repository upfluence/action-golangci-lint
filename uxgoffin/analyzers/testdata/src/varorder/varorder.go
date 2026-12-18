package varorder

var n = 42

var (
	pkgZero int

	pkgInit = 1
)

var (
	pkgRef  = &pkgLater // want `group zero-value`
	pkgLater int        // want `group zero-value`
)

func good() {
	var (
		campaignIDs []int64
		streamIDs   []int64

		seen = make(map[int64]bool)
	)

	_, _, _ = campaignIDs, streamIDs, seen
}

func onlyZero() {
	var (
		a int
		b int
	)

	_, _ = a, b
}

func missingBlank() {
	var (
		campaignIDs []int64                // want `separate zero-value`
		seen        = make(map[int64]bool) // want `separate zero-value`
	)

	_, _ = campaignIDs, seen
}

func outOfOrder() {
	var (
		seen = make(map[int64]bool) // want `group zero-value`
		// campaignIDs collects ids
		campaignIDs []int64 // want `group zero-value`
		streamIDs   []int64 // want `group zero-value`
	)

	_, _, _ = campaignIDs, streamIDs, seen
}

func outOfOrderTail() {
	var (
		campaignIDs []int64

		seen      = make(map[int64]bool) // want `group zero-value`
		streamIDs []int64 // want `group zero-value`
	)

	_, _, _ = campaignIDs, streamIDs, seen
}

func outOfOrderDetachedComment() {
	var (
		seen = make(map[int64]bool) // want `group zero-value`

		// detached

		campaignIDs []int64 // want `group zero-value`
	)

	_, _ = campaignIDs, seen
}

func outOfOrderShadowing() {
	var (
		x = n // want `group zero-value`
		n int // want `group zero-value`
	)

	_, _ = x, n
}

func outOfOrderOneLine() {
	var (a = 1; b int) // want `group zero-value` `group zero-value`

	_, _ = a, b
}

func missingBlankOneLine() {
	var (a int; b = 1) // want `separate zero-value` `separate zero-value`

	_, _ = a, b
}

func outOfOrderInitRef() {
	var (
		a = 3     // want `group zero-value`
		c int     // want `group zero-value`
		b = a + c
	)

	_ = b
}

func outOfOrderOpeningBlockComment() {
	var ( /* note
		continues */
		a = 1 // want `group zero-value`
		b int // want `group zero-value`
	)

	_, _ = a, b
}

func outOfOrderUsesEarlierZero() {
	var (
		clock   int
		storage = &clock // want `group zero-value`
		mux     string   // want `group zero-value`
	)

	_, _ = storage, mux
}

func outOfOrderSelectorSameName() {
	type holder struct{ x int }

	h := holder{}

	var (
		val = h.x // want `group zero-value`
		x   int   // want `group zero-value`
	)

	_, _ = val, x
}

func outOfOrderClosingComment() {
	var (
		a = 1 // want `group zero-value`
		b int // want `group zero-value`
	/* keep */)

	_, _ = a, b
}

func missingBlankBlockComment() {
	var (
		a int // want `separate zero-value`
		/* note
		continued */ b = 1 // want `separate zero-value`
	)

	_, _ = a, b
}
