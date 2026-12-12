package strconverr

import "strconv"

func f(s string) int {
	n, _ := strconv.Atoi(s) // want "strconv.Atoi error is ignored"
	m, _ := strconv.Atoi(s) //nolint:errcheck // validated by the caller
	return n + m
}
