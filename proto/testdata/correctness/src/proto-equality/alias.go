package protoeq

import "example.com/pb"

// differenceFor is given both projections and one of them, and asks which
// one it was given.
func differenceFor(config, failover, original, changed *pb.Message) *pb.Message {
	actual := config
	if original == config {
		actual = changed
	}
	if changed == failover { // want "== on messages compares pointers"
		return failover
	}
	return actual
}

func projections(config, failover, fresh *pb.Message) {
	require := func(projection, changed *pb.Message) {
		_ = differenceFor(config, failover, projection, changed)
	}
	for _, projection := range []*pb.Message{config, failover} {
		require(projection, fresh)
	}
	var unbound func(*pb.Message)
	unbound(config)
	_ = differenceFor(config, failover, config, fresh)
}

// sameAs is called with the same pointer twice somewhere, and calls
// itself.
func sameAs(a, b *pb.Message) bool {
	if a == b {
		return true
	}
	return sameAs(b, a)
}

func compareAll(x, y *pb.Message) bool {
	return sameAs(x, x) && assertEqual(x, y) && assertEqual(x, clone(y))
}

// assertEqual is given different messages: comparing their pointers is a
// mistake.
func assertEqual(want, got *pb.Message) bool {
	return want == got // want "== on messages compares pointers"
}
func clone(m *pb.Message) *pb.Message { return m }
