package pebblewrapper

import (
	"context"

	"github.com/cockroachdb/pebble"
)

func get(ctx context.Context, db *pebble.DB, key []byte) ([]byte, error) { // want "Pebble get, set and delete take no context; drop ctx"
	return db.Get(key)
}

func iterate(ctx context.Context, db *pebble.DB) {
	_, _ = db.NewIterWithContext(ctx, nil)
	_, _ = db.Get(nil)
}

func set(db *pebble.DB) error { return db.Set(nil, nil, nil) }

func plain(ctx context.Context) {}

func blank(_ context.Context, n int, db *pebble.DB) { _ = db.Delete(nil, nil) } // want "drop _"
