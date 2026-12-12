package wraperrors

import "os"

func kept(name string) (int, error) {
	f, err := os.Open(name)
	if err != nil {
		return 0, err // want "error from os.Open returned without context; wrap it"
	}
	_ = f
	return 1, nil
}

func suppressed(name string) (int, error) {
	f, err := os.Open(name)
	if err != nil {
		return 0, err //nolint:wrapcheck // the caller names the file
	}
	_ = f
	return 1, nil
}
