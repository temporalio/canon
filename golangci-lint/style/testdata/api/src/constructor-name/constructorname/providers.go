package constructorname

import "go.uber.org/fx"

type Registry struct{}
type Buffer struct{}
type TokenToken struct{}
type Worker struct{}

var NewRegistry = "cache"

func NewLocal() *Registry    { return &Registry{} } // want "NewLocal returns Registry; name it NewLocalRegistry"
func NewRemote() *TokenToken { return &TokenToken{} }
func NewDefault() *Buffer    { return &Buffer{} }
func NewBackground() *Worker { return &Worker{} }

var Providers = fx.Provide(NewDefault, fx.Annotate(NewBackground), NewShared)

type Pool struct{}

func NewShared() *Pool { return &Pool{} } // want "NewShared returns Pool; name it NewPool"

var _ = NewShared()

type Store struct{}

func NewOdd() *Store { return &Store{} } // want "NewOdd returns Store; name it NewStore"

var _ = fx.Annotate(NewOdd)

func NewUninstalled() *Store { return &Store{} } // want "NewUninstalled returns Store; name it NewStore"

var _ = (fx.Provide(NewUninstalled))
