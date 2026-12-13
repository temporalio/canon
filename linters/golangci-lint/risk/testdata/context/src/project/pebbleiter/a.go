package pebbleiter

import (
	"context"

	"github.com/cockroachdb/pebble"
)

type local struct{}

func (local) NewIter(options any) {}

func f(ctx context.Context, db *pebble.DB, l local, err error) {
	_, _ = db.NewIter(nil) // want "use NewIterWithContext so the iteration honors the deadline"
	_, _ = db.NewIterWithContext(ctx, nil)
	l.NewIter(nil)
	_ = err.Error()
	func() {}()
}
