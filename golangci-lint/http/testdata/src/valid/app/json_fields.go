package app

import "encoding/json"

type InputRequest struct { // want "InputRequest should validate itself"
	Name string `json:"name"`
}

type customEncoder struct{ Input InputRequest }

func (customEncoder) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }

type PointerEncoderRequest struct { // want "PointerEncoderRequest should validate itself"
	Name string `json:"name"`
}

type pointerEncoder struct{ Input PointerEncoderRequest }

func (*pointerEncoder) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }

type ValueEncoderRequest struct {
	Name string `json:"name"`
}

type valueEncoder struct{ Input ValueEncoderRequest }

func (*valueEncoder) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }

type CustomDecodeRequest struct{ Name string }

type CustomContainerRequest struct{ Input CustomDecodeRequest } // want "CustomContainerRequest should validate itself"

func (*CustomContainerRequest) UnmarshalJSON([]byte) error { return nil }

type TextEncodedRequest struct { // want "TextEncodedRequest should validate itself"
	Name string `json:"name"`
}

type textEncoder struct{ Input TextEncodedRequest }

func (textEncoder) MarshalText() ([]byte, error) { return []byte("encoded"), nil }

type TextDecodedRequest struct{ Name string }

type textDecoder struct{ Input TextDecodedRequest }

func (*textDecoder) UnmarshalText([]byte) error { return nil }

type ShadowedRequest struct { // want "ShadowedRequest should validate itself"
	Name string `json:"name"`
}

type shadowedFields struct{ Input ShadowedRequest }

type AmbiguousRequest struct{ Name string }

type firstFields struct{ Input AmbiguousRequest }
type secondFields struct{ Input AmbiguousRequest }

type TaggedRequest struct{ Name string } // want "TaggedRequest should validate itself"
type UntaggedRequest struct{ Name string }

type taggedFields struct {
	Input TaggedRequest `json:"Input"`
}
type untaggedFields struct{ Input UntaggedRequest }

func handleJSONFields(data []byte) {
	_, _ = json.Marshal(customEncoder{})
	_, _ = json.Marshal([]pointerEncoder{{}})
	_, _ = json.Marshal(valueEncoder{})
	_ = json.Unmarshal(data, &CustomContainerRequest{})
	_, _ = json.Marshal(textEncoder{})
	_ = json.Unmarshal(data, &textDecoder{})
	_, _ = json.Marshal(struct {
		shadowedFields
		Input string
	}{})
	_ = json.Unmarshal(data, &struct {
		firstFields
		secondFields
	}{})
	_ = json.Unmarshal(data, &struct {
		taggedFields
		untaggedFields
	}{})
}
