package protoimportwire

import (
	other "project/api/types/v1" // want "only edge packages and convert.go import proto package project/api/types/v1"
	v1 "project/api/wire/v1"
)

// Linked measures a link read from a holder.
func Linked(h *v1.Holder, s *other.Status) int { return h.GetLink().Size() + len(s.Name) }
