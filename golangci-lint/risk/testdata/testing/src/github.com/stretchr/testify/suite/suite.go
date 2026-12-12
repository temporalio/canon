package suite

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type Suite struct {
	*require.Assertions
	t *testing.T
}

func (s *Suite) T() *testing.T { return s.t }

func (s *Suite) Assert() *assert.Assertions { return nil }

func Run(t *testing.T, s any) {}
