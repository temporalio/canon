package caller_test

import (
	"testing"

	"example.org/enumfixture/values"
)

func TestConversion(t *testing.T) {
	value := t.Name()
	_ = status.Kind(value) // want "unchecked conversion to status\\.Kind; use status\\.ParseKind \\(enum_owned_conversion\\)"
	_ = status.Kind("invalid")
}
