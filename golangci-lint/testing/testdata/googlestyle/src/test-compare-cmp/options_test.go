package compare

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
)

var protoOpts = []cmp.Option{protocmp.Transform()}

var plainOpts = []cmp.Option{option()}

func protoOption() cmp.Option { return protocmp.Transform() }

func TestOptions(t *testing.T) {
	m, n := &Message{}, &Message{}
	_ = cmp.Diff(m, n, protoOpts...)
	opts := cmp.Options{protocmp.Transform()}
	_ = cmp.Diff(m, n, opts)
	var built []cmp.Option
	built = append(built, protocmp.Transform())
	_ = cmp.Equal(m, n, built...)
	_ = cmp.Diff(m, n, protoOption())
	_ = cmp.Diff(m, n, plainOpts...) // want `compare protocol buffer messages with protocmp.Transform\(\)`
	other := cmp.Options{option()}
	_ = cmp.Diff(m, n, other) // want `compare protocol buffer messages with protocmp.Transform\(\)`
}

func diffMessages(m, n *Message, opts ...cmp.Option) string { return cmp.Diff(m, n, opts...) }
