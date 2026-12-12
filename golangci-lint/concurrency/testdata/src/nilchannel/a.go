package nilchannel

type holder struct{ field int }

func f(h holder) {
	var ch chan int
	ch <- 1        // want "ch is a nil channel; using it blocks forever"
	<-ch           // want "ch is a nil channel"
	for range ch { // want "ch is a nil channel"
	}
	var assigned chan int
	assigned = make(chan int)
	assigned <- 1
	var addressed chan int
	_ = &addressed
	<-addressed
	var buffered = make(chan int, 1)
	buffered <- 1
	var count int
	count++
	var first, second chan int
	<-first // want "first is a nil channel"
	_ = second
	h.field = 1
	<-make(chan int)
	const (
		c1 = iota
		c2
	)
	_ = &h.field
}
