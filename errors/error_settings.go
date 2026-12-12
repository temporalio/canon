package errors

const source = "Dave Cheney"

const idHandleOnce = "handle-errors-once"

const idWrapErrors = "wrap-errors"

const idNoErrorText = "no-error-text-inspection"

const idNoSentinels = "no-exported-sentinel-errors"

const idAssertBehaviour = "assert-error-behaviour"

// wrapSettings configures the wrap errors rule, as wrapcheck's settings of
// the same names do.
type wrapSettings struct {
	// IgnoreSigs lists substrings of function signatures, as
	// types.Func.String prints them, whose errors may be returned as they
	// are: functions that construct or wrap errors. Setting it replaces the
	// defaults.
	IgnoreSigs []string `json:"ignoreSigs"`
	// ExtraIgnoreSigs lists more such substrings, kept with IgnoreSigs.
	ExtraIgnoreSigs []string `json:"extraIgnoreSigs"`
}

// defaultIgnoreSigs are wrapcheck's default ignored signatures: the
// functions that construct or wrap errors.
func defaultIgnoreSigs() []string {
	return []string{".Errorf(", "errors.New(", "errors.Unwrap(", "errors.Join(", ".Wrap(", ".Wrapf(", ".WithMessage(", ".WithMessagef(", ".WithStack("}
}
