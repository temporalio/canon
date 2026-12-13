package clockinjected

import (
	"context"
	. "time"
)

// dotted names the time functions without their package.
func (c *component) dotted(ctx context.Context) Duration {
	deadline, _ := ctx.Deadline()
	callTime := Now()
	return Until(deadline) + deadline.Sub(callTime)
}
