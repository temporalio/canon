package contextkey

import "context"

type key struct{}

type Exported string

func f(ctx context.Context) {
	_ = context.WithValue(ctx, key{}, 1)
	_ = context.WithValue(ctx, &key{}, 1)
	_ = context.WithValue(ctx, "k", 1)           // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, Exported("k"), 1) // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, struct{}{}, 1)    // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, any("k"), 1)      // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, (any)(key{}), 1)
	_ = context.WithValue(ctx, string("k"), 1) // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, len("k"), 1)    // want "context key should have an unexported named type"
	_ = context.Background()
	call := func() {}
	call()
	func() {}()
	_ = generic[int](1)
}

// forward passes on a key its callers chose; the key's dynamic type is
// decided where it is defined.
func forward(ctx context.Context, key any, value any) context.Context {
	return context.WithValue(ctx, key, value)
}

// forwardError passes on a key of another interface type.
func forwardError(ctx context.Context, key error) context.Context {
	return context.WithValue(ctx, key, 1)
}

// forwardTyped passes on a key of a type parameter.
func forwardTyped[K comparable](ctx context.Context, key K) context.Context {
	return context.WithValue(ctx, key, 1)
}

func generic[T any](v T) T { return v }

func tupleContextKey(args func() (context.Context, any, any)) context.Context {
	return context.WithValue(args())
}
