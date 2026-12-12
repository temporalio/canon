package wrapextra

import (
	"fmt"

	"wrapdep"
)

func f() error {
	if err := wrapdep.NewNotFound("x"); err != nil {
		return err
	}
	if err := fmt.Errorf("x"); err != nil {
		return err
	}
	if err := wrapdep.Load(); err != nil {
		return err // want "error from wrapdep.Load returned without context"
	}
	return nil
}
