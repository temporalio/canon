package forward

import (
	"context"

	"example.org/project/feature/component/logic"
	"example.org/project/feature/internal/domain/signatures"
)

func Forward(ctx context.Context) {
	logic.Take(ctx)
	signatures.Ignore(ctx) // want "consumes a context \\(argument to signatures.Ignore\\)"
	_ = ctx.Done()         // want "consumes a context \\(ctx.Done\\)"
}
