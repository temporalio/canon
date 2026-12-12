package protoimport

import (
	"fmt"
	"rpc/callbacks"

	v1 "project/api/types/v1" // want "only edge packages and convert.go import proto package project/api/types/v1"
)

var _ = fmt.Sprint

var _ v1.Status

var _ = callbacks.Module
