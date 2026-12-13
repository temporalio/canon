package rejectsmalformed

import "errors"

type Key struct{ n int }

func pair() (*Key, error) { return nil, nil }

func NewKey(n int) (*Key, error) {
	if n < 0 {
		return nil, errors.New("negative")
	}
	if n == 0 {
		return &Key{}, errors.New("zero")
	}
	if n == 1 {
		k := &Key{n}
		return k, errors.New("one") // want "return nil or an empty value with an error"
	}
	if n == 2 {
		return (nil), (errors.New("paren"))
	}
	f := func() (int, error) { return 1, errors.New("x") }
	_ = f
	return &Key{n: n}, nil
}

func NewSingle() (*Key, error) { return pair() }

func NewNoErr() *Key { return &Key{} }
