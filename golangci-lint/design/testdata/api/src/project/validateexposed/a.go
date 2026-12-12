package validateexposed

import (
	"errors"
	"fmt"
	"os"
)

type Key struct{ Name string }

func NewKey(s string) (*Key, error) { // want `NewKey validates Key; expose the same check as Key.Validate\(\) error`
	if s == "" {
		return nil, errors.New("empty")
	}
	return &Key{}, nil
}

type Wrapped struct{ Name string }

func NewWrapped(err error) (*Wrapped, error) { return nil, fmt.Errorf("wrap: %w", err) }

type Formatted struct{ Name string }

func NewFormatted(n int) (*Formatted, error) { return nil, fmt.Errorf("bad %d", n) } // want "NewFormatted validates Formatted"

type Valid struct{ Name string }

func (Valid) Validate() error { return nil }

func NewValid() (Valid, error) { return Valid{}, errors.New("x") }

type IO struct{ Name string }

func NewIO() (*IO, error) { return nil, os.ErrNotExist }

type Dyn struct{ Name string }

func NewDyn(format string) (*Dyn, error) { return nil, fmt.Errorf(format) }

func other() error { return nil }

type Other struct{ Name string }

func NewOther() (*Other, error) { return nil, other() }

type Fn struct{ Name string }

func NewFn(g func() error) (*Fn, error) { return nil, g() }

type NoErr struct{ Name string }

func NewNoErr() *NoErr { return nil }

type Bare struct{ Name string }

func NewBare() (b *Bare, err error) { return }

// Client checks its dependencies, not a value's invariants.
type Client struct{ Name string }

type Config struct{ Path string }

func NewClient(config *Config, logger *Config) (*Client, error) {
	if config == nil {
		return nil, errors.New("config is nil")
	}
	if logger == nil {
		return nil, fmt.Errorf("logger is nil")
	}
	return &Client{}, nil
}

// Exporter loses the cause of a failure, but validates nothing.
type Exporter struct{ Name string }

func NewExporter(dial func() error) (*Exporter, error) {
	if err := dial(); err != nil {
		return nil, errors.New("failed to create client")
	}
	return &Exporter{}, nil
}

// Namespace rejects an input that cannot form a well-formed value.
type Namespace struct{ Name string }

func NewNamespace(config *Config, names map[string]int) (*Namespace, error) { // want "NewNamespace validates Namespace"
	if config.Path == "" {
		return nil, errors.New("path is empty")
	}
	return &Namespace{}, nil
}

type Limit struct{ Name string }

func NewLimit(n int, max *int) (*Limit, error) { // want "NewLimit validates Limit"
	local := max
	if local == nil {
		return nil, errors.New("no max")
	}
	if n != 0 {
		return nil, errors.New("n is set")
	}
	if n < 0 {
		return nil, errors.New("negative")
	}
	return &Limit{}, nil
}

type Count struct{ Name string }

func NewCount(c *Config) (*Count, error) { // want "NewCount validates Count"
	if c != nil {
		return nil, errors.New("config given")
	}
	return &Count{}, nil
}

// HTTPClient's fields are all private: it changes only through its own
// methods, and has nothing for a caller to re-check.
type HTTPClient struct {
	base
	service string
}

type base struct{ caller func() }

func NewHTTPClient(service string) (*HTTPClient, error) {
	if service == "" {
		return nil, errors.New("empty service")
	}
	return &HTTPClient{service: service}, nil
}

// Promoted embeds a private struct whose exported field callers can set.
type Promoted struct {
	settings
}

type settings struct{ Limit int }

func NewPromoted(limit int) (*Promoted, error) { // want "NewPromoted validates Promoted"
	if limit < 0 {
		return nil, errors.New("negative limit")
	}
	return &Promoted{}, nil
}

// Opaque embeds a non-struct type, whose name is private.
type Opaque struct {
	level
	count int
}

type level int

func NewOpaque(n int) (*Opaque, error) {
	if n < 0 {
		return nil, errors.New("negative")
	}
	return &Opaque{count: n}, nil
}

// Settings embeds an exported struct: the embedded field itself is exported.
type Settings struct{ Inner }

type Inner struct{ limit int }

func NewSettings(n int) (*Settings, error) { // want "NewSettings validates Settings"
	if n < 0 {
		return nil, errors.New("negative")
	}
	return &Settings{}, nil
}
