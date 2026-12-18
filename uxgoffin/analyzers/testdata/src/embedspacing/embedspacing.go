package embedspacing

import (
	"io"
	"sync"
)

type Good struct {
	sync.Mutex

	count int
}

type GoodNoEmbed struct {
	a int
	b int
}

type GoodOnlyEmbeds struct {
	sync.Mutex
	io.Reader
}

type Bad struct {
	sync.Mutex // want `separated from embedded types`
	count int  // want `separated from embedded types`
}

type BadMultipleEmbeds struct {
	sync.Mutex
	io.Reader // the source // want `separated from embedded types`
	// count is documented
	count int // want `separated from embedded types`
}

type BadLaterEmbed struct {
	id int

	sync.Mutex // want `separated from embedded types`
	count int  // want `separated from embedded types`
}

type BadSameLine struct{ sync.Mutex; count int } // want `separated from embedded types` `separated from embedded types`

type BadBlockComment struct {
	sync.Mutex // want `separated from embedded types`
	/* note
	continued */ count int // want `separated from embedded types`
}
