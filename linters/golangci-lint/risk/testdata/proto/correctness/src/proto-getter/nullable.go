package protogetter

import (
	"example.com/pgpb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// Only a pointer read from a field may be nil: an unset message field is
// nil, and so is what its getter returns.

func fetch() *pgpb.Test { return &pgpb.Test{} }

func fetchTwo() (*pgpb.Test, error) { return &pgpb.Test{}, nil }

// GetThing is a function named like a getter, not a method.
func GetThing() *pgpb.Test { return &pgpb.Test{} }

type wrapper struct {
	Inner *pgpb.Test
	Sub   *embedder
}

// GetInner is a getter of a type that is not a message.
func (w wrapper) GetInner() *pgpb.Test { return w.Inner }

// embedder is not a message: it embeds one by value, so a nil *embedder
// panics with or without the promoted getters.
type embedder struct {
	pgpb.Test
	Extra string
}

func sources(req *pgpb.Test, w wrapper, many []*pgpb.Test, index map[string]*pgpb.Test) {
	// req may change between reads, so no read proves req.Embedded not
	// nil for the next.
	escape(&req)
	_ = req.S                      // a parameter
	_ = fetch().S                  // a call result
	_ = GetThing().S               // a call of a function, not a getter
	_ = w.GetInner().S             // a getter of a type that is not a message
	_ = req.GetComputed().S        // a method of a message without its field
	_ = many[0].S                  // an element
	_ = index["k"].S               // a map value
	_ = req.Embedded.S             // want "read S through GetS"
	_ = req.GetEmbedded().S        // want "read S through GetS"
	_ = w.Inner.S                  // want "read S through GetS"
	_ = req.Embedded.Repeated      // want "read Repeated through GetRepeated"
	_ = req.Embedded.Repeated[0].S // want "read Repeated through GetRepeated"
	_ = w.Sub.S                    // a promoted field of a type that is not a message
	_ = w.Sub.Extra
	for _, item := range req.Repeated {
		_ = item.S // a range value
	}
	exec := req.Embedded
	_ = exec.S // want "read S through GetS"
	alias := exec
	_ = alias.I // want "read I through GetI"
	got := req.GetEmbedded()
	_ = got.S // want "read S through GetS"
	local := fetch()
	_ = local.S
	var declared = req.Embedded
	_ = declared.S // want "read S through GetS"
	first, second := fetchTwo()
	_, _ = first.S, second
}

func optionals(req, other *pgpb.Test, value pgpb.Test) {
	_ = *req.Opt     // want "read Opt through GetOpt"
	_ = *req.Opt     // the first dereference proved it not nil
	_ = *(other.Opt) // want "read Opt through GetOpt"
	_ = req.Opt != nil && *req.Opt
	if req.OptEnum == nil {
		return
	}
	_ = *req.OptEnum
	_ = value.Opt != nil && *value.Opt
}

func fieldPaths(req *pgpb.Test, detail pgpb.Test, other *pgpb.Test) {
	if detail.Embedded != nil && detail.Embedded.S == "" {
		detail.Embedded.S = "x"
	}
	_ = detail.Embedded.S // want "read S through GetS"
	if req.Embedded != nil {
		_ = req.Embedded.S
		_ = req.Embedded.Embedded.S // want "read S through GetS"
	} else {
		_ = req.Embedded.S // want "read S through GetS"
	}
	if req.Embedded != nil && req.Embedded.Embedded != nil {
		_ = req.Embedded.Embedded.S
	}
	req.Embedded = &pgpb.Test{}
	_ = req.Embedded.S
	req.Embedded = other.Embedded
	_ = req.Embedded.S // want "read S through GetS"
	_ = req.Embedded.I
	req = other
	_ = req.Embedded.S // want "read S through GetS"
}

func mutate(*pgpb.Test)          {}
func replace(**pgpb.Test)        {}
func mutateBoth(any, *pgpb.Test) {}

func calls(req *pgpb.Test, fn func()) {
	if req.Embedded == nil || req.Embedded.Embedded == nil {
		return
	}
	_ = req.GetS()
	_ = len(req.S)
	_ = string(req.S)
	_ = req.Embedded.S
	mutate(req.Embedded.Embedded)
	_ = req.Embedded.Embedded.S
	mutate(req.Embedded)
	_ = req.Embedded.S
	_ = req.Embedded.Embedded.S // want "read S through GetS"
	if req.Embedded == nil {
		return
	}
	replace(&req.Embedded)
	_ = req.Embedded.S // want "read S through GetS"
	if req.Embedded == nil {
		return
	}
	req.SetS("x")
	_ = req.Embedded.S // want "read S through GetS"
	if req.Embedded == nil {
		return
	}
	mutateBoth(nil, (req))
	_ = req.Embedded.S // want "read S through GetS"
	if req.Embedded == nil {
		return
	}
	fn()
	_ = req.Embedded.S // want "read S through GetS"
	if req.Embedded == nil {
		return
	}
	func() {}()
	_ = req.Embedded.S // want "read S through GetS"
}

type testSuite struct {
	suite.Suite
}

// A getter turns a nil message into its field's zero value, which these
// assertions accept: the test would pass where reading the field fails it.
func assertions(s *testSuite, t any, req *pgpb.Test, fn func(any)) {
	// req may change between reads, so no read proves req.Embedded not
	// nil for the next.
	escape(&req)
	require.False(t, *req.Embedded.Opt)              // want "read Opt through GetOpt"
	require.False(t, req.Embedded.Embedded.B == nil) // want "read Embedded through GetEmbedded" "read B through GetB"
	require.False(t, (req.Embedded.Embedded).I > 0)  // want "read Embedded through GetEmbedded" "read I through GetI"
	assert.Zero(t, req.Embedded.Embedded.I)
	assert.Empty(t, req.Embedded.S)
	assert.Nil(t, (req.Embedded).Embedded)
	s.False(req.Embedded.Embedded == nil) // want "read Embedded through GetEmbedded"
	assert.Equal(t, 0, req.Embedded.I)
	assert.Equal(t, req.Embedded.S, "")
	assert.Equalf(t, nil, req.Embedded.Embedded, "msg")
	require.EqualValues(t, false, req.Embedded.Embedded)
	s.Exactly(0, req.Embedded.Embedded.I)
	s.Equal(0, req.Embedded.I)
	assert.Equal(t, 1, req.Embedded.I)               // want "read I through GetI"
	assert.Equal(t, "x", req.Embedded.S)             // want "read S through GetS"
	assert.Equal(t, true, req.Embedded.Embedded)     // want "read Embedded through GetEmbedded"
	assert.Equal(t, req.I, req.Embedded.I)           // want "read I through GetI"
	assert.Equal(t, 0, 0, req.Embedded.S)            // want "read S through GetS"
	assert.True(t, req.Embedded.Embedded == nil)     // want "read Embedded through GetEmbedded"
	assert.NotNil(t, req.Embedded.Embedded)          // want "read Embedded through GetEmbedded"
	assert.Nil(t, req.Embedded.Repeated[0].Embedded) // want "read Repeated through GetRepeated"
	fn(req.Embedded.S)                               // want "read S through GetS"
	_ = require.False
	_ = req.Embedded.S == "" // want "read S through GetS"
}
