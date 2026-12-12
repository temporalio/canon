package ctorgo

import "context"

type Worker struct{ cancel context.CancelFunc }

func NewWorker(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go poll(ctx)
	go func() { <-ctx.Done() }()
	return worker
}

func (w *Worker) Stop() { w.cancel() }

func NewWorkerWithUnrelatedContext(parent context.Context) *Worker {
	_, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go poll(parent) // want "NewWorkerWithUnrelatedContext starts a goroutine"
	return worker
}

func NewWorkerWithIgnoredDone(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go func() { // want "NewWorkerWithIgnoredDone starts a goroutine"
		_ = ctx.Done()
		select {}
	}()
	return worker
}

func NewWorkerWithBlockedDone(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go func() { // want "NewWorkerWithBlockedDone starts a goroutine"
		<-ctx.Done()
		select {}
	}()
	return worker
}

func NewWorkerWithDiscardedCancel(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	_ = &Worker{cancel: cancel}
	go poll(ctx) // want "NewWorkerWithDiscardedCancel starts a goroutine"
	return &Worker{cancel: func() {}}
}

func NewWorkerWithOverwrittenCancel(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	worker.cancel = func() {}
	go poll(ctx) // want "NewWorkerWithOverwrittenCancel starts a goroutine"
	return worker
}

func NewWorkerWithReassignedContext(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	ctx = parent
	go poll(ctx) // want "NewWorkerWithReassignedContext starts a goroutine"
	return worker
}

func NewWorkerWithCancellationCase(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{}
	worker.cancel = cancel
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
		}
	}()
	return worker
}

func NewWorkerWithNonExitingCase(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	go func() { // want "NewWorkerWithNonExitingCase starts a goroutine"
		for {
			select {
			case <-ctx.Done():
				break
			}
		}
	}()
	return worker
}

func NewWorkerWithPriorBlock(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	blocked := make(chan struct{})
	go func() { // want "NewWorkerWithPriorBlock starts a goroutine"
		<-blocked
		<-ctx.Done()
	}()
	return worker
}

func NewWorkerWithReplacedInstance(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{}
	worker.cancel = cancel
	worker = &Worker{cancel: func() {}}
	go poll(ctx) // want "NewWorkerWithReplacedInstance starts a goroutine"
	return worker
}

func NewWorkerWithCancelOverwrittenByAlias(parent context.Context) *Worker {
	ctx, cancel := context.WithCancel(parent)
	worker := &Worker{cancel: cancel}
	alias := worker
	alias.cancel = func() {}
	go poll(ctx) // want "NewWorkerWithCancelOverwrittenByAlias starts a goroutine"
	return worker
}
