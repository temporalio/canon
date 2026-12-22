package narrow

import "example.org/enumfixture/values"

func units(value int64) {
	_ = status.Bytes(value)
	_ = status.Distance(value)
}
