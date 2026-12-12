package exportedsentinels

import (
	"errors"
	"fmt"
)

type codeError struct{}

func (codeError) Error() string { return "" }

var ErrNotFound = errors.New("not found") // want "exported sentinel error ErrNotFound is API; expose behaviour instead"

var errHidden = errors.New("x")

var Count int

var ErrCustom error = fmt.Errorf("x") // want "exported sentinel error ErrCustom is API"

var Placeholder error // want "exported sentinel error Placeholder is API"

var ErrCode = codeError{} // want "exported sentinel error ErrCode is API"
