package app

import (
	"context"
	"encoding/json"
	"net/http"

	"valid/claims"
)

// TokenClaims implements claims.Claims, whose Valid returns an error.
type TokenClaims struct{ Subject string }

func (TokenClaims) Valid() error { return nil }

// pointerClaims implements claims.Claims through its pointer.
type pointerClaims struct{}

func (*pointerClaims) Valid() error { return nil }

// localValidator is an interface of this package, which can rename it.
type localValidator interface{ Valid() bool }

type Token struct{ Exp int } // want "Token.Valid should be Valid\\(ctx context.Context\\) map\\[string\\]string"

func (t Token) Valid() bool { return t.Exp > 0 }

var _ localValidator = Token{}

// mismatched has a Valid named like the interface's but another signature.
type mismatched struct{} // want "mismatched.Valid should be"

func (mismatched) Valid() string { return "" }

func parse(r *http.Request) error { return claims.Parse(r.Header.Get("Authorization"), TokenClaims{}) }

// PairRequest is decoded from the result of a call returning two values.
type PairRequest struct{ Name string } // want "PairRequest should validate itself"

func pair() ([]byte, *PairRequest) { return nil, nil }

// TupleSentRequest is encoded from the result of a call returning three values.
type TupleSentRequest struct {
	Name string `json:"name"`
}

func indentArgs() (TupleSentRequest, string, string) { return TupleSentRequest{}, "", " " }

func one() *PairRequest { return nil }

func handlePair(w http.ResponseWriter, r *http.Request) {
	_ = json.Unmarshal(pair())
	_, _ = json.MarshalIndent(indentArgs())
	_, _ = json.Marshal(one())
	_ = context.Background()
}
