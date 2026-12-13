// Package importcore is not declared to be the network edge.
package importcore

import v1 "project/api/types/v1" // want "only edge packages and convert.go import proto package project/api/types/v1"

func Handle(req *v1.Status) *v1.Pair { return &v1.Pair{A: req.Count} }
