package protoimportwire

import v1 "project/api/wire/v1" // want "only edge packages and convert.go import proto package project/api/wire/v1"

// URL only reads a link.
func URL(l *v1.Link) string { return l.URL }
