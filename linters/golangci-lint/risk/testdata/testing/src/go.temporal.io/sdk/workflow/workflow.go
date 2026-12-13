package workflow

import "time"

type Context interface{}

type Future interface {
	Get(ctx Context, valuePtr any) error
}

func Sleep(ctx Context, d time.Duration) error { return nil }

func NewTimer(ctx Context, d time.Duration) Future { return nil }
