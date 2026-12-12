package domain

import (
	"example.com/dep"
	"example.com/dep2"
	"example.com/dep3"
	"example.com/domain/inner"
)

type Service interface { // want `domain declaration Service exposes types from example.com/dep`
	Do(dep.Thing) error
}

type Plain struct{ Name string }

type hidden struct{ t dep.Thing }

type Holder struct{ t dep2.Other } // want `domain declaration Holder exposes types from example.com/dep` `domain declaration Holder exposes types from example.com/dep2`

func (Holder) Get() dep.Thing { return dep.Thing{} }

func (Holder) get() dep3.X { return dep3.X{} }

func New(dep.Thing) Plain { return Plain{} } // want `domain declaration New exposes types from example.com/dep`

var Default dep.Thing // want `domain declaration Default exposes types from example.com/dep`

const Answer = 42

type Alias = dep.Thing // want `domain declaration Alias exposes types from example.com/dep`

func helper(dep.Thing) {}

func Inner() inner.X { return inner.X{} } // want `domain declaration Inner exposes types from example.com/domain/inner`

var _ = hidden{}
