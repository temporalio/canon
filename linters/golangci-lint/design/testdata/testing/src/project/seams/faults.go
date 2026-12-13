package seams

type FaultInjector interface { // want "inject faults with a failpoint instead of interface FaultInjector"
	Inject() error
}

type (
	Reader interface{ Read() }

	chaosMonkey interface{} // want "instead of interface chaosMonkey"

	errorInjector interface{} // want "instead of interface errorInjector"

	injectFailures interface{} // want "instead of interface injectFailures"

	defaultFaults interface{} // want "instead of interface defaultFaults"

	// FailureConverter handles failures; it does not inject them.
	FailureConverter interface{ Convert(error) error }

	// hookInjector injects test hooks, not faults.
	hookInjector interface{ InjectHook(func()) }

	// DefaultProvider mentions a default, not a fault.
	DefaultProvider interface{ Provide() }
)

type failureMode struct{}
