//go:build !ignore

// Package reorder holds a sample ledger.
package reorder

import "time" // An import comment.

const (
	// earliest starts the first sequence.
	earliest = iota
	later
)

// These types describe the ledger.
type ( // want "split this type declaration"
	// Label names an entry.
	Label string

	// Ledger holds the opening date.
	Ledger struct{ start time.Time } // A field in the original block.
) // End of type declarations.

func (Ledger) Open() {}

const ( // want "const block belongs in the single const declaration"
	// first starts a new sequence.
	first = iota
	second
	third = 3 * iota
	fourth
)

// These bounds check that merging preserves explicit and implicit iota values.
type _ [-(earliest*earliest + (later-1)*(later-1) + first*first + (second-1)*(second-1) + (third-6)*(third-6) + (fourth-9)*(fourth-9))]struct{}

// This footer stays at the end.
