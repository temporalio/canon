package goroutinestops

import "fmt"

func spin() {
	for {
	}
}

func f(done chan struct{}, n int) {
	go func() { // want "goroutine loops forever with no way out; give it a stop condition"
		for {
		}
	}()
	go func() {
		for {
			select {
			case <-done:
				return
			}
		}
	}()
	go func() {
	outer:
		for {
			break outer
		}
	}()
	go func() {
		for {
			goto end
		}
	end:
		return
	}()
	go func() {
		for {
			break
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			continue
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			select {
			case <-done:
				break
			}
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			for {
				break
			}
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			switch n {
			case 1:
				break
			}
		}
	}()
	go func() { // want "goroutine loops forever"
		for {
			func() { return }()
			func() {
				for {
					break
				}
			}()
		}
	}()
	go spin() // want "goroutine loops forever"
	fn := func() {}
	go fn()
	go fmt.Println()
	go func() {
		for i := 0; i < 1; i++ {
		}
	}()
}
