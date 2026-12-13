package server

import (
	"fmt"

	v1 "project/api/types/v1"
)

func Exported(p *v1.Status) {} // unflagged "Exported exposes a proto type outside the network edge; use a POGO"

func Slice() []*v1.Status { return nil } // unflagged "Slice exposes"

func Mapped(m map[string]*v1.Status) {} // unflagged "Mapped exposes"

func Keyed(m map[*v1.Status]int) {} // unflagged "Keyed exposes"

func Arr(a [2]*v1.Status) {} // unflagged "Arr exposes"

func Ch(c chan *v1.Status) {} // unflagged "Ch exposes"

func unexported(p *v1.Status) {}

func Plain(n int) string { return "" }

func NoResults() {}

type T struct{}

func (t *T) M(p *v1.Status) {} // unflagged "M exposes"

type t struct{}

func (x *t) M(p *v1.Status) {}

type API interface {
	Get() *v1.Status // unflagged "API.Get exposes a proto type"
	Plain() int
	fmt.Stringer
}

type api interface{ Get() *v1.Status }

type Alias = int
