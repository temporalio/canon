// Package callbacks is hand-written: its state machine embeds a message
// but declares none.
package callbacks

import v1 "project/api/types/v1"

type Callback struct{ *v1.Status }

var Module = 1
