package lockorder

import "sync"

type pair struct{ a, b, c sync.Mutex }

func (p *pair) both() { // want `both takes locks p.a, p.b without documenting the lock order`
	p.a.Lock()
	p.b.Lock()
	p.a.Lock()
	p.b.Unlock()
	p.a.Unlock()
}

// documented takes the locks in lock order: a before b.
func (p *pair) documented() {
	p.a.Lock()
	defer p.a.Unlock()
	p.b.Lock()
	defer p.b.Unlock()
}

func (p *pair) one() {
	p.a.Lock()
	p.a.Unlock()
}

func (p *pair) sequential() {
	p.a.Lock()
	p.a.Unlock()
	p.b.Lock()
	p.b.Unlock()
}

func (p *pair) releasedInBranch(found bool) {
	p.a.Lock()
	if !found {
		p.a.Unlock()
		p.b.Lock()
		return
	}
	p.a.Unlock()
	p.b.Lock()
}

func (p *pair) heldAfterBranch(found bool) { // want `heldAfterBranch takes locks p.a, p.b`
	p.a.Lock()
	if found {
		p.a.Unlock()
	}
	p.b.Lock()
}

func (p *pair) releasedInBoth(found bool) {
	p.a.Lock()
	if found {
		p.a.Unlock()
	} else {
		p.a.Unlock()
	}
	p.b.Lock()
}

func (p *pair) takenInElse(found bool) { // want `takenInElse takes locks p.a, p.b`
	if found {
		return
	} else if !found {
		p.a.Lock()
	}
	p.b.Lock()
}

func (p *pair) bothReturn(found bool) {
	p.a.Lock()
	if found {
		p.a.Unlock()
		return
	} else {
		p.a.Unlock()
		panic("no")
	}
}

func (p *pair) inLoop(items []int) { // want `inLoop takes locks p.a, p.b, p.c`
	for range items {
		p.a.Lock()
		p.b.Lock()
		p.b.Unlock()
		p.a.Unlock()
	}
	for i := 0; i < len(items); i++ {
		p.c.Lock()
		{
			p.a.Lock()
			p.a.Unlock()
		}
		p.c.Unlock()
	}
}

func (p *pair) branches(kind any, ch chan int) {
	switch kind.(type) {
	case int:
		p.a.Lock()
		p.a.Unlock()
	}
	switch {
	case kind == nil:
		p.b.Lock()
		p.b.Unlock()
		break
	}
	select {
	case <-ch:
		p.c.Lock()
		p.c.Unlock()
	}
loop:
	for {
		p.a.Lock()
		p.a.Unlock()
		continue loop
	}
}

func (p *pair) closures() {
	first := func() {
		p.a.Lock()
		defer p.a.Unlock()
	}
	second := func() {
		p.b.Lock()
		defer p.b.Unlock()
	}
	first()
	second()
	p.c.Lock()
	go func() {
		p.a.Lock()
		p.a.Unlock()
	}()
	p.c.Unlock()
}

func (p *pair) nestedClosure() { // want `nestedClosure takes locks p.a, p.b`
	run := func() {
		p.a.Lock()
		p.b.Lock()
		p.b.Unlock()
		p.a.Unlock()
	}
	run()
}

func (p *pair) endings(found bool, ch chan int) {
	if found {
	}
	if found {
		println(found)
	}
	if found {
		<-ch
	}
}
