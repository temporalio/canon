package adapter

import (
	"context"
	"errors"
	"fmt"
)

func replacement(ctx context.Context, run func(context.Context) error) error {
	if err := run(ctx); err != nil {
		return errors.New("request failed") // want "replacement error may hide context cancellation"
	}
	return nil
}

func formatted(ctx context.Context, run func(context.Context) (int, error)) (int, error) {
	n, err := run(ctx)
	if nil != err {
		fmt.Println("request failed")
		return 0, fmt.Errorf("request %d failed", n) // want "replacement error may hide context cancellation"
	}
	return n, nil
}

func canary(ctx context.Context, deployed func(context.Context) (bool, error)) error {
	ready, err := deployed(ctx)
	if err != nil || !ready {
		return errors.New("canary deployment unavailable") // want "replacement error may hide context cancellation"
	}
	return nil
}

func directCancellation(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("request %%w failed") // want "replacement error may hide context cancellation"
	}
	return nil
}

func wrapped(ctx context.Context, run func(context.Context) error) error {
	if err := run(ctx); err != nil {
		return fmt.Errorf("request: %[1]w", err)
	}
	return nil
}

func retained(ctx context.Context, run func(context.Context) error) error {
	if err := run(ctx); err != nil {
		if state := ctx.Err(); state != nil {
			return state
		}
		return errors.New("request failed")
	}
	return nil
}

func localFailure(ctx context.Context, validate func() error) error {
	if err := validate(); err != nil {
		return errors.New("invalid arguments")
	}
	return ctx.Err()
}

func disconnected(ctx context.Context, run func(context.Context) error, other error) error {
	// The analyzer traces the error tested by the condition. This branch can
	// still discard cancellation from run when other is non-nil.
	if err := run(ctx); other != nil {
		return errors.New("unrelated failure")
	} else {
		return err
	}
}
