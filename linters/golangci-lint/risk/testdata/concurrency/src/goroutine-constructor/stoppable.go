package ctorgo

import (
	"context"
	"time"
)

// Pool's workers exit on stopCh, which Stop closes.
type Pool struct {
	work   chan func()
	stopCh chan struct{}
	other  chan struct{}
}

func NewPool() *Pool {
	p := &Pool{work: make(chan func()), stopCh: make(chan struct{}), other: make(chan struct{})}
	go p.loop()
	go func() {
		select {
		case <-p.stopCh:
		case f := <-p.work:
			f()
		}
	}()
	go p.drain() // want `NewPool starts a goroutine; let the caller start it`
	go func() {  // want `NewPool starts a goroutine; let the caller start it`
		<-p.work
	}()
	go time.Sleep(time.Second) // want `NewPool starts a goroutine; let the caller start it`
	return p
}

func (p *Pool) loop() {
	for {
		select {
		case <-p.stopCh:
			return
		case f := <-p.work:
			f()
		}
	}
}

// drain waits on other, which no method closes.
func (p *Pool) drain() { <-p.other }

func (p *Pool) Stop() { close(p.stopCh) }

// closeOther is not a method, so it is no way to stop a Pool.
func closeOther(p *Pool) { close(p.other) }

// Scheduler's metrics goroutine ends when InitiateShutdown cancels stopCtx.
type Scheduler struct {
	stopCtx  context.Context
	stopFn   context.CancelFunc
	tick     func()
	tickCtx  context.Context
	otherCtx context.Context
}

func NewScheduler(parent context.Context) *Scheduler {
	stopCtx, stopFn := context.WithCancel(context.Background())
	tickCtx := parent
	s := &Scheduler{stopCtx: stopCtx, stopFn: stopFn, tickCtx: tickCtx, tick: func() {}}
	s.otherCtx, _ = context.WithCancel(parent)
	go s.export()
	go func() { // want `NewScheduler starts a goroutine; let the caller start it`
		<-s.tickCtx.Done()
	}()
	go func() { // want `NewScheduler starts a goroutine; let the caller start it`
		<-s.otherCtx.Done()
	}()
	go func() { // want `NewScheduler starts a goroutine; let the caller start it`
		s.tick()
		run()
		_ = s.stopCtx.Err()
	}()
	return s
}

func (s *Scheduler) export() {
	<-s.stopCtx.Done()
}

func (s *Scheduler) InitiateShutdown() {
	s.stopFn()
	s.tick()
	_ = map[string]int{"x": 1}
}

// Gate's goroutine is a literal that loops until Close closes closeCh.
type Gate struct{ closeCh chan struct{} }

func NewGate() *Gate {
	g := &Gate{}
	g.closeCh = make(chan struct{})
	go func() {
	loop:
		for {
			select {
			case <-g.closeCh:
				break loop
			}
		}
	}()
	return g
}

func (g *Gate) Close() { close(g.closeCh) }
