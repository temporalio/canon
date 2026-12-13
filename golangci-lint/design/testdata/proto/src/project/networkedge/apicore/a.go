// Package apicore is not declared to be the network edge.
package apicore

import v1 "project/api/types/v1"

func Handle(req *v1.Status) *v1.Pair { return &v1.Pair{A: req.Count} } // want "Handle exposes a proto type"
