package directives

// Boundaries are validated by the caller.
//nolint
// nolint
//nolint:errcheck,gosec
//nolint:errcheck //
//nolint:errcheck reason=" "
// want +1 "nolint reason needs at least three words"
//nolint:errcheck reason="already closed"
// want +1 "explain why the suppression is safe"
//nolint:errcheck reason="legacy from old callers"
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck reason="TODO(lee): replace this branch"
//nolint:errcheck reason="TODO(lee): https://example.com/issues/1" // TODO

// want +1 "nolint reason needs at least three words"
//nolint:errcheck // caller closes
// want +1 "nolint reason needs at least three words"
// nolint // caller closes
// want +1 "nolint reason needs at least three words"
//nolint:errcheck,gosec // caller closes
// want +1 "nolint reason needs at least three words"
//nolint:errcheck // safe ! ?
// want +1 "nolint reason needs at least three words"
// nolint: errcheck , gosec // caller closes

// want +1 "explain why the suppression is safe"
//nolint:errcheck //   Existing Usage in every caller
// want +1 "explain why the suppression is safe"
//nolint:errcheck //   LEGACY handling from old callers

// want +1 "a TODO reason needs a tracker link: TODO\\(name\\): https://\\.\\.\\.; otherwise say why the suppression is needed"
//nolint:errcheck // TODO
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // FIXME when the cache is removed
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // FIXME(lee): https://example.com/issues/1
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // TODO(lee): replace this branch
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // TODO(): https://example.com/issues/1
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // TODO(lee): ftp://example.com/issues/1
// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // TODO(lee): see https://example.com/issues/1

// want +1 "a TODO reason needs a tracker link"
//nolint:errcheck // reason="TODO(lee): replace this branch"

//nolint // caller closes rows
// nolint // intentional: rows are closed by the caller
//nolint:errcheck,gosec // Boundaries are validated by the caller.
// nolint:errcheck,gosec // Boundaries are validated by the caller.
//nolint:errcheck // TODO(lee): https://example.com/issues/1
//nolint:errcheck // TODO(lee): http://example.com/issues/1
//nolint:errcheck,gosec reason="the caller closes rows"
//nolint reason="the caller closes rows"
//nolint:errcheck reason="TODO(lee): https://example.com/issues/1"
//nolint:errcheck// intentional: the caller closes rows
//nolint:errcheck reason="the caller closes \"rows\""

// nolintlint checks directives.
//nolintlint:errcheck // TODO
//nolint_extra:errcheck // TODO
// This sentence mentions nolint and shows //nolint:errcheck // TODO inline.
/*
This is a block comment.
//nolint:errcheck // TODO
*/
/*nolint:errcheck // TODO */

func mentions() {
	_ = "//nolint:errcheck"
	// want +1 "nolint reason needs at least three words"
	_ = 1 //nolint:errcheck // already checked
}
