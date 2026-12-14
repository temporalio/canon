package tables

import "testing"

var packageCases = []testCase{{input: 1}}

func loadCases() []testCase { return []testCase{{input: 1}} }

func TestPackageVariable(t *testing.T) {
	other := []testCase{{input: 2}}
	for _, tc := range packageCases {
		t.Log(tc.input, other)
	}
}

func TestUseAfterLoop(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases {
		t.Log(tc.input)
	}
	t.Log(len(cases))
}

func TestSecondLoop(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases {
		t.Log(tc.input)
	}
	for _, tc := range cases {
		t.Log(tc.input)
	}
}

func TestHelperArgument(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases {
		t.Log(tc.input)
		printCases(t, cases)
	}
}

func printCases(t *testing.T, cases []testCase) { t.Log(cases) }

func TestClosureCapture(t *testing.T) {
	cases := []testCase{{input: 1}}
	for _, tc := range cases {
		t.Run("capture", func(t *testing.T) {
			t.Log(tc.input, cases)
		})
	}
}

func TestIndex(t *testing.T) {
	cases := []testCase{{input: 1}}
	for i := range cases {
		t.Log(cases[i])
	}
}

func TestInterveningStatement(t *testing.T) {
	cases := []testCase{{input: 1}}
	t.Log("start")
	for _, tc := range cases {
		t.Log(tc.input)
	}
}

func TestDifferentBlock(t *testing.T) {
	cases := []testCase{{input: 1}}
	{
		for _, tc := range cases {
			t.Log(tc.input)
		}
	}
}

func TestCallInitializer(t *testing.T) {
	cases := loadCases()
	for _, tc := range cases {
		t.Log(tc.input)
	}
}

func TestMakeInitializer(t *testing.T) {
	var cases = make([]testCase, 1)
	for _, tc := range cases {
		t.Log(tc.input)
	}
}

func TestOtherRangeExpressions(t *testing.T) {
	for _, tc := range loadCases() {
		t.Log(tc.input)
	}
	holder := struct{ cases []testCase }{cases: []testCase{{input: 1}}}
	for _, tc := range holder.cases {
		t.Log(tc.input)
	}
	for _, tc := range []testCase{{input: 1}} {
		t.Log(tc.input)
	}
}

func TestRangeAssignment(t *testing.T) {
	var tc testCase
	cases := []testCase{{input: 1}}
	for _, tc = range cases {
		t.Log(tc.input)
	}
}

func TestRangeWithoutVariables(t *testing.T) {
	cases := []testCase{{input: 1}}
	for range cases {
		t.Log("case")
	}
}

func TestArray(t *testing.T) {
	cases := [1]testCase{{input: 1}}
	for _, tc := range cases {
		t.Log(tc.input)
	}
}
