package app

import (
	"context"
	"encoding/json"
	"net/http"
)

var _ http.Handler

type LoginRequest struct{ Name string }

func (LoginRequest) Valid(ctx context.Context) map[string]string { return nil }

type SignupRequest struct { // want "SignupRequest should validate itself with Valid\\(ctx context.Context\\) map\\[string\\]string"
	Name string `json:"name"`
}

type pointerRequest struct{}

func (*pointerRequest) Valid(ctx context.Context) map[string]string { return nil }

type boolValid struct{} // want "boolValid.Valid should be Valid\\(ctx context.Context\\) map\\[string\\]string"

func (boolValid) Valid() bool { return true }

type twoParams struct{} // want "twoParams.Valid should be"

func (twoParams) Valid(ctx context.Context, strict int) map[string]string { return nil }

type wrongParam struct{} // want "wrongParam.Valid should be"

func (wrongParam) Valid(n int) map[string]string { return nil }

type wrongResult struct{} // want "wrongResult.Valid should be"

func (wrongResult) Valid(ctx context.Context) map[string]int { return nil }

type twoResults struct{} // want "twoResults.Valid should be"

func (twoResults) Valid(ctx context.Context) (map[string]string, error) { return nil, nil }

type CountRequest int

type FieldRequest struct{ Valid bool } // want "FieldRequest should validate itself"

type Response struct{}

type validator interface {
	Valid(ctx context.Context) map[string]string
}

// DecodedRequest is decoded by a json.Decoder.
type DecodedRequest struct{ Name string } // want "DecodedRequest should validate itself"

// GenericRequest is decoded by a generic helper given the request.
type GenericRequest struct{ Name string } // want "GenericRequest should validate itself"

// OutgoingRequest is built and sent by this program, never decoded.
type OutgoingRequest struct{ Name string }

type internalRequest struct{ name string }

type yamlRequest struct {
	Name string `yaml:"name"`
}

type ConvertRequest struct{ Name string }

func decode[T any](r *http.Request) (T, error) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	return v, err
}

func convert[T any](n int) T {
	var v T
	return v
}

type codec struct{}

func (codec) decode(r *http.Request) {}

func handle(w http.ResponseWriter, r *http.Request, data []byte) {
	var decoded DecodedRequest
	_ = json.NewDecoder(r.Body).Decode(&decoded)
	_ = json.Unmarshal(data, &FieldRequest{})
	var m map[string]string
	_ = json.Unmarshal(data, &m)
	_, _ = decode[GenericRequest](r)
	_, _ = (decode[int])(r)
	_ = convert[ConvertRequest](1)
	codec{}.decode(r)
	func(*http.Request) {}(r)
	_, _, _ = OutgoingRequest{}, internalRequest{}, yamlRequest{}
}

type multi[K comparable, V any] struct{ Value V }

func decodeMulti[K comparable, V any](r *http.Request) (multi[K, V], error) {
	var value multi[K, V]
	err := json.NewDecoder(r.Body).Decode(&value)
	return value, err
}

func handleMulti(r *http.Request) { _, _ = decodeMulti[string, MultiRequest](r) }

// MultiRequest is decoded by a helper with two type parameters.
type MultiRequest struct{ Name string } // want "MultiRequest should validate itself"

// SentRequest has json tags and is encoded: the program sends it.
type SentRequest struct {
	Name string `json:"name"`
}

// IndentedRequest is encoded with MarshalIndent.
type IndentedRequest struct {
	Name string `json:"name"`
}

// StreamedRequest is encoded with an Encoder.
type StreamedRequest struct {
	Name string `json:"name"`
}

// EchoedRequest is encoded but also decoded: the program receives it.
type EchoedRequest struct { // want "EchoedRequest should validate itself"
	Name string `json:"name"`
}

func send(w http.ResponseWriter, r *http.Request) {
	_, _ = json.Marshal(SentRequest{})
	_, _ = json.MarshalIndent(&IndentedRequest{}, "", " ")
	_ = json.NewEncoder(w).Encode(StreamedRequest{})
	_, _ = json.Marshal(1)
	_, _ = json.Marshal(EchoedRequest{})
	_ = json.NewDecoder(r.Body).Decode(&EchoedRequest{})
}
