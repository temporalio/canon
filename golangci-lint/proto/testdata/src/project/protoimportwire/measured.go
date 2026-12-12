package protoimportwire

import (
	"google.golang.org/protobuf/proto"

	v1 "project/api/wire/v1"
)

// Fits measures links against a limit.
func Fits(links []*v1.Link, limit int) bool {
	n := 0
	for _, l := range links {
		n += proto.Size(l)
	}
	return n <= limit
}
