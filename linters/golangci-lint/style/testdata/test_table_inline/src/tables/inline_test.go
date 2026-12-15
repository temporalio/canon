package tables

import "testing"

type testCase struct{ input int }

type testCases []testCase

func TestShortDeclaration(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		t.Log(tc.input)
	}
}

func TestAnonymousStruct(t *testing.T) {
	var cases = []struct{ input string }{
		// Keep this comment with the case.
		{input: "one"},
	}

	// Keep this comment before the loop.
	for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		t.Log(tc.input)
	}
}

func TestMap(t *testing.T) {
	cases := map[string]testCase{"one": {input: 1}}
	for name, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		t.Log(name, tc.input)
	}
}

func TestNamedSlice(t *testing.T) {
	cases := testCases{{input: 1}}
	for i := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		t.Log(i)
	}
}

func TestShadowedVariable(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		cases := tc.input
		t.Log(cases)
	}
}

func TestNestedFunction(t *testing.T) {
	t.Run("nested", func(t *testing.T) {
		cases := []testCase{{input: 1}}
		for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
			t.Log(tc.input)
		}
	})
}

func TestDeclarationComment(t *testing.T) {
	var cases = /* Keep this comment with the declaration. */ []testCase{{input: 1}}
	for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
		t.Log(tc.input)
	}
}

func TestSwitchCase(t *testing.T) {
	switch t.Name() {
	case "TestSwitchCase":
		cases := []testCase{{input: 1}}
		for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
			t.Log(tc.input)
		}
	default:
	}
}

func TestSelectCase(t *testing.T) {
	select {
	default:
		cases := []testCase{{input: 1}}
		for _, tc := range cases { // want `^\[canon/style\] inline the test cases into the range clause: for _, tc := range \[\]T\{\.\.\.\}$`
			t.Log(tc.input)
		}
	}
}
