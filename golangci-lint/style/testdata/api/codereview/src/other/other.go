package other

var Value = 1

// Request is a small request type passed by pointer by convention.
type Request struct{ ID int }

// Store is implemented in other packages.
type Store interface {
	Get(request *Request) int
}

// Message stands in for a type the protocol buffer compiler generated.
type Message struct{ runID string }

// GetRunId is a generated getter.
func (m *Message) GetRunId() string { return m.runID }

// Generic is a generic interface.
type Generic[T any] interface {
	Get(request *T) int
}

// Identified is implemented in other packages.
type Identified interface {
	GetUserId() string
}

// Limiter is implemented in other packages.
type Limiter interface {
	Limit(limit *int) int
}
