package testing

import (
	"strings"
	"testing"

	"time"

	"go.temporal.io/testx/parallelsuite"
)

type testconventionsSuite struct {
	parallelsuite.Suite[*testconventionsSuite]
}

func TestTestconventions(t *testing.T) {
	parallelsuite.Run(t, &testconventionsSuite{})
}

func (s *testconventionsSuite) TestDurationText() {
	t := s.T()
	tests := []struct {
		data    string
		want    duration
		wantErr string
	}{
		{data: `3m`, want: duration(3 * time.Minute)},
		{data: `90s`, want: duration(90 * time.Second)},
		{data: `3`, wantErr: `parsing duration "3"`},
		{data: `soon`, wantErr: `parsing duration "soon"`},
	}
	for _, test := range tests {
		s.Run(test.data, func(s *testconventionsSuite) {
			t := s.T()
			var got duration
			err := got.UnmarshalText([]byte(test.data))
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if test.wantErr == "" && err != nil || !strings.Contains(gotErr, test.wantErr) {
				t.Errorf("UnmarshalText(%s) error = %v, want one containing %q", test.data, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("UnmarshalText(%s) = %v, want %v", test.data, time.Duration(got), time.Duration(test.want))
			}
		})
	}
	if text, err := duration(3 * time.Minute).MarshalText(); err != nil || string(text) != "3m0s" {
		t.Errorf("MarshalText() = %q, %v, want 3m0s", text, err)
	}
}
