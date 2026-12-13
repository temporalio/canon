package main // want "no test calls run; drive the program through it end to end"

import "testing"

func TestHelper(t *testing.T) {
	if helper() != 1 {
		t.Fail()
	}
}
