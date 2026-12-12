package goroutinectx

import (
	"context"

	"example.com/goro"
)

type comp struct {
	lifecycleCtx context.Context
	pool         *goro.Pool
	saved        context.Context
}

func (c *comp) run(ctx context.Context) {}

func (c *comp) good() { go c.run(c.lifecycleCtx) }

func (c *comp) derived() {
	ctx, cancel := context.WithCancel(c.lifecycleCtx)
	defer cancel()
	c.saved = c.lifecycleCtx
	unrelated := 1
	_ = unrelated
	go c.run(ctx)
}

func (c *comp) bad() {
	go c.run(context.Background()) // want "goroutine does not receive the component's lifecycleCtx"
}

func (c *comp) pooled() {
	c.pool.Submit(func() { c.run(context.TODO()) }) // want "goroutine does not receive the component's lifecycleCtx"
}

func (c *comp) pooledGood() {
	c.pool.Submit(func() { c.run(c.lifecycleCtx) })
}

func (c *comp) others(err error, shape interface{ Area() }) {
	func() {}()
	_ = err.Error()
	shape.Area()
}

type plain struct{}

func (p *plain) start() { go func() {}() }

func (c *comp) badDerived() {
	ctx := context.Background()
	go c.run(ctx) // want "goroutine does not receive the component's lifecycleCtx"
}

// usesField reads the component's lifecycleCtx through the receiver.
func (c *comp) usesField() {
	<-c.lifecycleCtx.Done()
}

// ignoresField runs without the lifecycle.
func (c *comp) ignoresField() {}

type stopper struct {
	lifecycleCtx    context.Context
	lifecycleCancel context.CancelFunc
	pool            *goro.Pool
	onClose         func(*stopper)
}

func (s *stopper) Stop() { s.lifecycleCancel() }

func (s *stopper) loop() { <-s.lifecycleCtx.Done() }

func (s *stopper) idle() {}

func (c *comp) throughReceiver() {
	go c.usesField()
	go c.ignoresField() // want "goroutine does not receive the component's lifecycleCtx"
	go func() {}()      // want "goroutine does not receive the component's lifecycleCtx"
}

func (s *stopper) start() {
	go s.loop()
	s.pool.Submit(s.loop)
	s.pool.Submit(s.idle) // want "goroutine does not receive the component's lifecycleCtx"
	defer func() {
		go s.Stop()
	}()
	go fmtSprint() // want "goroutine does not receive the component's lifecycleCtx"
}

func fmtSprint() {}

func (s *stopper) stopping(closing bool) {
	go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
	if closing {
		s.lifecycleCancel()
		if s.onClose != nil {
			go s.onClose(s)
		}
		func() {
			go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
		}()
	}
	go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
	switch {
	case closing:
		s.lifecycleCancel()
		go s.idle()
	}
	select {
	default:
		go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
		s.lifecycleCancel()
		go s.idle()
	}
	cancel := s.lifecycleCancel
	cancel()
	go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
	_ = s.lifecycleCtx.Err()
	go s.idle() // want "goroutine does not receive the component's lifecycleCtx"
}
