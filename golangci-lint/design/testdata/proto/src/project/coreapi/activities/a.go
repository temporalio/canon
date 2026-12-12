package activities

import (
	"context"

	"go.temporal.io/sdk/worker"

	v1 "project/api/types/v1"
)

// Activities are registered with a Temporal worker: their parameters and
// results are the payloads the service carries, the network edge.
type Activities struct{}

func (a *Activities) Sync(ctx context.Context, in *v1.Status) (*v1.Status, error) { return in, nil }

// VersionActivities are registered by value with options.
type VersionActivities struct{}

func (VersionActivities) Describe(ctx context.Context, in *v1.Status) error { return nil }

// Helpers are not registered.
type Helpers struct{}

func (h *Helpers) Build(in *v1.Status) {} // want "Build exposes a proto type"

func Workflow(ctx context.Context, in *v1.Status) error { return nil }

func NamedWorkflow(ctx context.Context, in *v1.Status) error { return nil }

func Single(ctx context.Context, in *v1.Status) error { return nil } // want "Single exposes a proto type"

func Unregistered(in *v1.Status) {} // want "Unregistered exposes a proto type"

// Other has a method registered on its own, not the whole type.
type Other struct{}

func (o *Other) Run(ctx context.Context, in *v1.Pair) error { return nil }

func (o *Other) Skip(in *v1.Pair) {} // want "Skip exposes a proto type"

// Local has a Register method of its own, not the SDK's.
type Local struct{}

func (Local) RegisterActivity(a any) {}

func ViaLocal(in *v1.Pair) {} // want "ViaLocal exposes a proto type"

func Register(r worker.Registry, l Local) {
	r.RegisterActivity(&Activities{})
	r.RegisterActivityWithOptions(VersionActivities{}, worker.RegisterOptions{Name: "v"})
	r.RegisterWorkflow(Workflow)
	r.RegisterWorkflowWithOptions(NamedWorkflow, worker.RegisterOptions{Name: "w"})
	o := &Other{}
	r.RegisterActivity(o.Run)
	r.RegisterActivity(func(ctx context.Context) error { return nil })
	_ = r.Start()
	l.RegisterActivity(ViaLocal)
	register(Single)
}

func register(f any) {}
