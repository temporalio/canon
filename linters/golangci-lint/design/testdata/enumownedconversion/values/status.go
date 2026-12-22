package status

import "errors"

type Kind string

const (
	Ready Kind = "ready"
	Busy  Kind = "busy"
)

func ParseKind(value string) (Kind, error) {
	kind := Kind(value)
	switch kind {
	case Ready, Busy:
		return kind, nil
	default:
		return "", errors.New("unknown kind")
	}
}

type OtherKind string

const (
	Active OtherKind = "active"
	Idle   OtherKind = "idle"
)

type Priority int

const Low Priority = iota

func ParsePriority(value int) (Priority, bool) {
	priority := Priority(value)
	return priority, priority == Low
}

type Bytes int64

const KiB Bytes = 1024

type Distance int64

const Meter Distance = 1
const Kilometer Distance = 1000

// Label accepts values from callers.
//
//canon:open-enum
type Label string

const (
	Short Label = "short"
	Long  Label = "long"
)

type (
	// Code accepts values from callers.
	//
	//canon:open-enum
	Code int
)

const (
	CodeA, CodeB Code = 1, 2
)

const (
	Off Generated = 0
	On  Generated = 1
)
