package protocopy

import "example.com/pb"

func kept(m pb.Message) {} // want "pb.Message is a message copied by value"

func suppressed(m pb.Message) {} //nolint:govet // a snapshot for a test
