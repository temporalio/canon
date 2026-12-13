package pebble

import "context"

type DB struct{}

type Iterator struct{}

func (d *DB) NewIter(options any) (*Iterator, error) { return nil, nil }

func (d *DB) NewIterWithContext(ctx context.Context, options any) (*Iterator, error) { return nil, nil }

func (d *DB) Get(key []byte) ([]byte, error) { return nil, nil }

func (d *DB) Set(key, value []byte, options any) error { return nil }

func (d *DB) Delete(key []byte, options any) error { return nil }
