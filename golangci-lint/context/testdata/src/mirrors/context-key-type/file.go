//lint:file-ignore SA1029 deliberate shared keys
package contextkey

import "context"

func staticcheckFile(ctx context.Context) {
	_ = context.WithValue(ctx, "k", 1)
}
