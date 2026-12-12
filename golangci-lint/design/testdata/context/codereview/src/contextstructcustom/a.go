package contextstructcustom

import "context"

type S struct {
	custom       context.Context
	lifecycleCtx context.Context // want "do not store context.Context in struct field lifecycleCtx"
}
