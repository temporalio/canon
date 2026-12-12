package whitebox

import "testing"

func TestField(t *testing.T) {
	t.Parallel()
	c := &Counter{}
	c.Add()
	if c.count != 1 {
		t.Fatal("count")
	}
}
