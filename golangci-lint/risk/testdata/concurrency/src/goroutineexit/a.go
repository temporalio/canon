package goroutineexit

import "fmt"

type server struct{ done chan struct{} }

func (s *server) run() {
	for {
		select {
		case <-s.done:
			return
		}
	}
}

func worker() {
	for {
	}
}

func makeFunc() func() { return func() {} }

func f(s *server, ch chan int) {
	go func() { // want "goroutine loops forever"
		for {
			ch <- 1
			println()
			s.run()
		}
	}()
	go worker() // want "goroutine loops forever"
	go s.run()
	go func() {
		for {
			if <-ch == 0 {
				break
			}
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			select {
			case <-ch:
				break
			}
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			switch {
			default:
				break
			}
		}
	}()
	go func() {
	outer:
		for {
			select {
			case <-ch:
				break outer
			}
		}
	}()
	go func() {
		for {
			goto done
		}
	done:
	}()
	go func() { // want "goroutine loops forever"
		for {
			panic("x")
		}
	}()
	go func() {
		for i := 0; i < 3; i++ {
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			func() { return }()
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			continue
		}
	}()
	go fmt.Println()
	go (func() {})()
	go makeFunc()()
	go func() {
		for range ch {
		}
	}()
}
