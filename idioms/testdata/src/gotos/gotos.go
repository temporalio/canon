package gotos

func loop(n int) int {
	i := 0
again:
	if i < n {
		i++
		goto again // want `goto`
	}
	for {
		break
	}
	return i
}
