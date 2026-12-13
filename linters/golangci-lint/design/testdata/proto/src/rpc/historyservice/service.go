// Package historyservice stands in for a generated gRPC service package.
package historyservice

import "context"

type GetStateRequest struct{ ID string }

func (*GetStateRequest) ProtoReflect() any { return nil }

type GetStateResponse struct{ State string }

func (*GetStateResponse) ProtoReflect() any { return nil }

// Info is a message no service method takes or returns.
type Info struct{ ID string }

func (*Info) ProtoReflect() any { return nil }

type HistoryServiceServer interface {
	GetState(context.Context, *GetStateRequest) (*GetStateResponse, error)
}

// HistoryServiceClient is not a server.
type HistoryServiceClient interface {
	Describe(context.Context, *Info) (*Info, error)
}

const Version = 1
