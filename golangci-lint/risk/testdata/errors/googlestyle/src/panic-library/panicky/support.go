package panicky

import "testing"

// Environment is shared test code: it imports testing, runs only in tests,
// and is not library code.
type Environment struct{ t *testing.T }

func (e Environment) mustLoad(path string) []byte {
	data, err := load(path)
	if err != nil {
		panic(err)
	}
	return data
}

func marshal(path string) []byte {
	data, err := load(path)
	if err != nil {
		panic("marshaling failed: " + err.Error())
	}
	return data
}
