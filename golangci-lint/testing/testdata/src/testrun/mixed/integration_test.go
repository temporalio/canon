//go:build integration

package main

import (
	"context"
	"testing"
)

func TestRun(t *testing.T) {
	if run(context.Background()) != 0 {
		t.Fail()
	}
}
