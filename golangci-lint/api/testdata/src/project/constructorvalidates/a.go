package constructorvalidates

type Key struct{ n int }

func (k Key) Validate() error { return check(k.n) }

func check(n int) error { return nil }

func Validate() error { return nil }

func NewKey(n int) (Key, error) {
	k := Key{n}
	if err := k.Validate(); err != nil {
		return Key{}, err
	}
	return k, nil
}

func NewKeyShared(n int) (Key, error) {
	if err := check(n); err != nil {
		return Key{}, err
	}
	return Key{n}, nil
}

func NewKeyUnchecked(n int) (Key, error) { // want `NewKeyUnchecked must call Key.Validate\(\) or share its checks`
	func() {}()
	return Key{n}, nil
}

func NewKeyNoErr(n int) Key { return Key{n} }

type Plain struct{}

func NewPlain() (Plain, error) { return Plain{}, nil }

type Other struct{}

func (o *Other) Validate() error { return nil }
