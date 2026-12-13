package worker

// Registry registers workflows and activities with a worker.
type Registry interface {
	RegisterWorkflow(w any)
	RegisterWorkflowWithOptions(w any, options RegisterOptions)
	RegisterActivity(a any)
	RegisterActivityWithOptions(a any, options RegisterOptions)
	Start() error
}

// RegisterOptions name a registration.
type RegisterOptions struct{ Name string }
