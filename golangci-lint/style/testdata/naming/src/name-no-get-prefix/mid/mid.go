// Package mid imports far, so getters reaches far only through it.
package mid

import "name-no-get-prefix/far"

// Hold keeps a far.Faraway.
type Hold struct {
	Value far.Faraway
}
