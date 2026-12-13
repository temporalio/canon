package synchronous

func Watch() <-chan int { // want "Watch returns a channel and starts a goroutine"
	ch := make(chan int)
	go func() { ch <- 1 }()
	return ch
}

func Sync() chan int { return make(chan int) }

func Go() int {
	go func() {}()
	return 0
}

func NoResults() {}

var x int
