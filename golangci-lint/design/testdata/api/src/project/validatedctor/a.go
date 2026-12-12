package validatedctor

import "bytes"

type Key struct{ n int }

func (k Key) Validate() error { return nil }

func NewKey(n int) Key { return Key{n} } // want `NewKey builds a validated type; return \(Key, error\)`

func NewKeyChecked(n int) (Key, error) { return Key{n}, nil }

func NewKeyPair(n int) (Key, int) { return Key{n}, 0 } // want "NewKeyPair builds a validated type"

type Plain struct{}

func NewPlain() *Plain { return nil }

type Weird struct{}

func (w Weird) Validate(x int) error { return nil }

func NewWeird() Weird { return Weird{} }

type Weird2 struct{}

func (Weird2) Validate() int { return 0 }

func NewWeird2() Weird2 { return Weird2{} }

type Weird3 struct{}

func (Weird3) Validate() (error, error) { return nil, nil }

func NewWeird3() Weird3 { return Weird3{} }

type Iface interface{}

func NewIface() Iface { return nil }

func NewInt() int { return 0 }

func NewBuffer() *bytes.Buffer { return nil }

func (k Key) NewKey() Key { return k }

func MakeKey() Key { return Key{} }

func NewNone() {}
