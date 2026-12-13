package foreign

import (
	"errors"
	"net/http"

	"newserver/cfg"
)

func NewServer() http.Handler {
	mux := http.NewServeMux()
	_ = cfg.Addr // want "NewServer should take cfg.Addr as an argument instead of reading a package-level variable"
	_ = cfg.Addr
	_ = http.DefaultClient // want "NewServer should take http.DefaultClient as an argument"
	_ = cfg.Name           // a constant
	_ = cfg.ErrMissing     // a sentinel error
	_ = errors.Is(nil, http.ErrServerClosed)
	return mux
}
