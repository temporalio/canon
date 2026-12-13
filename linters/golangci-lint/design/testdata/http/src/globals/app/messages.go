package app

import "example.com/pb"

// Protocol buffer messages are data, however they are held.
var (
	details      = pb.Encode("details")
	asInterface  pb.Message = pb.Encode("details")
	manyMessages []*pb.Payloads
	reflector    = &pb.Reflector{} // want "reflector is a package-level dependency"
	taker        = &pb.Taker{}     // want "taker is a package-level dependency"
)
