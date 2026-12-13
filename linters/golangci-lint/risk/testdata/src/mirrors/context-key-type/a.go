package contextkey

import "context"

func f(ctx context.Context) {
	_ = context.WithValue(ctx, "k", 1) // want "context key should have an unexported named type"
	_ = context.WithValue(ctx, "k", 1) //nolint:revive // a shared key
}

func staticcheckLine(ctx context.Context) {
	//lint:ignore SA10* deliberate shared key
	_ = context.WithValue(ctx, "k", 1)

	//lint:ignore SA1019 a different check
	_ = context.WithValue(ctx, "k", 1) // want "context key should have an unexported named type"
}
