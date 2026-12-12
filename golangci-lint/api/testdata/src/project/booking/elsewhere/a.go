// Package elsewhere declares a type with the configured type's name in
// another package, which the rule does not confuse with it.
package elsewhere

// Booking is not the configured type.
type Booking struct{ GuestID string }

func read(r Booking) string { return r.GuestID }
