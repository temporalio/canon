package failuremessage

import "testing"

func helper(t *testing.T) { t.Error("not checked outside tests") }
