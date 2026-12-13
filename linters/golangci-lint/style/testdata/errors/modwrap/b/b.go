package b

import (
	"os"

	"example.com/modwrap"
	"example.com/modwrap/a"
	"example.com/modwrapper"
)

func sibling() error {
	if _, err := a.Get(); err != nil {
		return err
	}
	return nil
}

func root() error {
	if err := modwrap.Root(); err != nil {
		return err
	}
	return nil
}

func otherModule() error {
	if err := modwrapper.Fetch(); err != nil {
		return err // want "error from modwrapper.Fetch returned without context; wrap it"
	}
	return nil
}

func standardLibrary() error {
	if _, err := os.Open("x"); err != nil {
		return err // want "error from os.Open returned without context"
	}
	return nil
}

func localInterface(getter a.ReadGetter) error {
	if err := getter.Get(); err != nil {
		return err
	}
	return nil
}

func embeddedInterface(getter a.ReadGetter) error {
	if _, err := getter.Read(nil); err != nil {
		return err // want "error from io.Read returned without context"
	}
	return nil
}
