package strconverr

import "strconv"

func a(s string) int {
	n, _ := strconv.Atoi(s)                // want "strconv.Atoi error is ignored"
	strconv.ParseBool(s)                   // want "strconv.ParseBool error is ignored"
	var m, _ = strconv.ParseInt(s, 10, 64) // want "strconv.ParseInt error is ignored"
	_, _ = strconv.Atoi(s)                 // want "strconv.Atoi error is ignored"
	v, err := strconv.Atoi(s)
	_ = err
	var w, err2 = strconv.Atoi(s)
	_ = err2
	q := strconv.Itoa(n)
	strconv.Itoa(1)
	_ = strconv.Quote(q)
	x := len(s)
	g := func() {}
	g()
	return int(m) + v + w + x + must(strconv.Atoi(s))
}

func must(n int, err error) int { return n }
