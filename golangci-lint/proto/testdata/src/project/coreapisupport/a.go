package coreapisupport

import (
	"testing"

	v1 "project/api/types/v1"
)

// RandomStatus builds test data: test support is not core API.
func RandomStatus(t *testing.T) *v1.Status { return &v1.Status{} }
