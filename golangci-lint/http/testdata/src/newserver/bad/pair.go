package bad

import "net/http"

type pair struct{}

func (pair) unrelated() {}

func init2() (http.Handler, error) { return nil, nil }
