package coreapi

import (
	"context"
	"fmt"
	"rpc/historyservice"

	v1 "project/api/types/v1"
)

func Exported(p *v1.Status) {} // want "Exported exposes a proto type outside the network edge; use a POGO"

func Slice() []*v1.Status { return nil } // want "Slice exposes"

func Mapped(m map[string]*v1.Status) {} // want "Mapped exposes"

func Keyed(m map[*v1.Status]int) {} // want "Keyed exposes"

func Arr(a [2]*v1.Status) {} // want "Arr exposes"

func Ch(c chan *v1.Status) {} // want "Ch exposes"

func unexported(p *v1.Status) {}

func Plain(n int) string { return "" }

func NoResults() {}

type T struct{}

func (t *T) M(p *v1.Status) {} // want "M exposes"

type t struct{}

func (x *t) M(p *v1.Status) {}

type API interface {
	Get() *v1.Status // want "API.Get exposes a proto type"
	Plain() int
	fmt.Stringer
}

type api interface{ Get() *v1.Status }

type Alias = int

// GetState implements the service's RPC: it builds the response.
func GetState(ctx context.Context, id string) (*historyservice.GetStateResponse, error) {
	return nil, nil
}

func Handle(req *historyservice.GetStateRequest) {}

func Describe(info *historyservice.Info) {} // want "Describe exposes"

func Mixed(req *historyservice.GetStateRequest, p *v1.Status) {} // want "Mixed exposes"

func ManyResponses() []*historyservice.GetStateResponse { return nil } // want "ManyResponses exposes"

type Service interface {
	GetState(req *historyservice.GetStateRequest) *historyservice.GetStateResponse
}
