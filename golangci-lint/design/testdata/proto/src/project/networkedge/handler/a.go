// Package handler is a gRPC handler the repository declares to be its
// network edge.
package handler

import v1 "project/api/types/v1"

func Handle(req *v1.Status) *v1.Pair { return &v1.Pair{A: req.Count} }
