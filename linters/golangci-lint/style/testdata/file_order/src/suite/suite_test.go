package suite_test

import "testing"

type fake struct{}

func (fake) Check() {}

type suite struct{}

func (suite) Run() {}

func TestSuite(t *testing.T) { suite{}.Run() } // want "test entry TestSuite belongs after type suite"

func Example() {}

func TestMain(m *testing.M) { m.Run() } // want "entry point TestMain belongs after the type blocks and before the other functions"

func TestPlain(t *testing.T) {}

func BenchmarkPlain(b *testing.B) {}

func FuzzPlain(f *testing.F) {}
