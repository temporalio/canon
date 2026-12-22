package caller

import (
	"example.org/enumfixture/external"
	state "example.org/enumfixture/values"
)

func conversions(value string, number int, kind state.Kind, other state.OtherKind) {
	_ = state.Kind("future")
	_ = state.Kind(kind)
	_ = state.Kind(other)      // want "unchecked conversion to status\\.Kind; use status\\.ParseKind \\(enum_owned_conversion\\)"
	_ = state.OtherKind(kind)  // want "unchecked conversion to status\\.OtherKind; add a constructor in package status that validates the value \\(enum_owned_conversion\\)"
	_ = state.Priority(number) // want "unchecked conversion to status\\.Priority; use status\\.ParsePriority \\(enum_owned_conversion\\)"
	_ = state.Label(value)
	_ = state.Code(number)
	_ = state.Generated(number)
	_ = external.Phase(value)
	_, _ = state.ParseKind(value)
}
