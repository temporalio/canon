package shell

import "context"

func Take(context.Context) {}

func Supply() context.Context { return context.Background() }

type Port interface {
	Take(context.Context)
}
