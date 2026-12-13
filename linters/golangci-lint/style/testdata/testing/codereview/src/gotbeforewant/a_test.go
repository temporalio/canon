package gotbeforewant

import "testing"

func TestOrder(t *testing.T) {
	t.Errorf("want %d, got %d", 1, 2) // want "report got before want"
	t.Errorf("got %d, want %d", 2, 1)
	t.Errorf("Want only %d", 1)
	t.Error(1, "want x got y") // want "report got before want"
	t.Errorf("got only %d", 1)
}

func TestLegends(t *testing.T) {
	t.Errorf("F() mismatch (-want +got):\n%s", "d")
	t.Errorf("F() mismatch (+got -want):\n%s", "d")
	t.Errorf("F() mismatch (-got, +want):\n%s", "d")
	t.Errorf("(want %d) got %d", 1, 2)                      // want "report got before want"
	t.Errorf("(-want) got %d", 2)                           // want "report got before want"
	t.Errorf("(-want +got +got) %s", "d")                   // want "report got before want"
	t.Errorf("(*want +got) %s", "d")                        // want "report got before want"
	t.Errorf("(-want +gotten) %s", "d")                     // want "report got before want"
	t.Errorf("(-want +got %s", "d")                         // want "report got before want"
	t.Errorf("(x) (-want +got) then want then got %s", "d") // want "report got before want"
}
