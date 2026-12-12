package exportedlib_test

import (
	"testing"

	"package-unexported-default/exportedlib"
)

func ExternalHelper() {} // want `nothing outside the package uses ExternalHelper; unexport it`

func TestX(t *testing.T) { exportedlib.ExportedHelper(); _ = exportedlib.Shared }

type Fixture struct{}
