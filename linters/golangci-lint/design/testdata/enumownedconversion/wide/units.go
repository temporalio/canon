package wide

import "example.org/enumfixture/values"

func units(value int64) {
	_ = status.Bytes(value)    // want "unchecked conversion to status\\.Bytes; add a constructor in package status that validates the value \\(enum_owned_conversion\\)"
	_ = status.Distance(value) // want "unchecked conversion to status\\.Distance; add a constructor in package status that validates the value \\(enum_owned_conversion\\)"
}
