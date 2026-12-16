package clean

type chain struct{}

func (c chain) Open() { c.first(); Middle(c); c.last() }

func (c chain) first() { dispatch(c) }

func dispatch(c chain) { c.nested() }

func (chain) nested() {}

func (chain) last() {}

func (chain) fromOutside() {}

func Middle(c chain) { c.fromOutside() }
