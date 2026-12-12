package contextstruct

import "context"

type kept struct {
	ctx context.Context // want "do not store context.Context in struct field ctx"
}

type suppressed struct {
	ctx context.Context //nolint:containedctx // a request-scoped value
}

var _, _ = kept{}, suppressed{}
