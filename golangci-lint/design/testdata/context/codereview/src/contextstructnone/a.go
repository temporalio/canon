// Package contextstructnone does not import context, so no field can hold
// one.
package contextstructnone

type S struct{ name string }
