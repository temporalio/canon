package testing

import (
	"go/build/constraint"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.temporal.io/testx/parallelsuite"
)

type buildConstraintSuite struct {
	parallelsuite.Suite[*buildConstraintSuite]
}

func TestBuildConstraints(t *testing.T) {
	parallelsuite.Run(t, &buildConstraintSuite{})
}

func (s *buildConstraintSuite) TestRequiresTag() {
	s.Require().False(constraintRequiresTag(nil, "integration"))
	for expression, want := range map[string]bool{
		"integration":                       true,
		"!integration":                      false,
		"integration && !race":              true,
		"integration || linux":              false,
		"(integration || linux) && !linux":  true,
		"(integration || linux) && !darwin": false,
		"!(linux || !integration)":          true,
		"linux && !linux":                   true,
	} {
		s.Run(expression, func(s *buildConstraintSuite) {
			expr, err := constraint.Parse("//go:build " + expression)
			s.Require().NoError(err)
			s.Require().Equal(want, constraintRequiresTag(expr, "integration"))
		})
	}
}

func (s *buildConstraintSuite) TestRequiresTagManyTags() {
	for _, tc := range []struct {
		name       string
		prefix     string
		otherCount int
		want       bool
	}{
		{"required", "integration && ", 40, true},
		{"optional", "integration || ", 64, false},
	} {
		s.Run(tc.name, func(s *buildConstraintSuite) {
			tags := make([]string, tc.otherCount)
			for i := range tags {
				tags[i] = "tag" + strconv.Itoa(i)
			}
			expr, err := constraint.Parse("//go:build " + tc.prefix + "(" + strings.Join(tags, " || ") + ")")
			s.Require().NoError(err)

			result := make(chan bool, 1)
			go func() { result <- constraintRequiresTag(expr, "integration") }()
			select {
			case got := <-result:
				s.Require().Equal(tc.want, got)
			case <-time.After(time.Second):
				s.Require().FailNow("constraintRequiresTag exceeded one second")
			}
		})
	}
}
