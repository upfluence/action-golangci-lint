package singlelinefunc

import "context"

func Good(ctx context.Context, id int64) (string, error) {
	return "", nil
}

/* want "function or method signature Bad must be on a single line" */ func Bad(
	ctx context.Context,
	id int64,
) (string, error) {
	return "", nil
}

type Store struct{}

/* want "function or method signature BadMethod must be on a single line" */ func (s *Store) BadMethod(
	ctx context.Context,
	id int64,
) (
	[]string,
	error,
) {
	return nil, nil
}

/* want "function or method signature Generic must be on a single line" */ func Generic[
	K comparable,
	V any,
](m map[K]V) []K {
	return nil
}

/* want "function or method signature NestedFunc must be on a single line" */ func NestedFunc(fn func(
	ctx context.Context,
	id int64,
) error) {
}

/* want "function or method signature Commented must be on a single line" */ func Commented(
	ctx context.Context, // the request context
) {
}

/* want "function or method signature Tagged must be on a single line" */ func Tagged(
	v struct{ A int `json:"a"` },
	id int64,
) {
}

/* want "function or method signature MultiLineStruct must be on a single line" */ func MultiLineStruct(v struct {
	A int `json:"a"`
}) {
}

/* want "function or method signature BadRecv must be on a single line" */ func (
	s *Store,
) BadRecv() {
}

/* want "function or method signature BareResult must be on a single line" */ func BareResult() interface {
	Close() error
} {
	return nil
}

type Reader interface {
	GoodIface(ctx context.Context, id int64) error
	/* want "function or method signature BadIface must be on a single line" */ BadIface(
		ctx context.Context,
		id int64,
	) error
}
