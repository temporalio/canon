package uncheckedclose

import "os"

func kept(f *os.File) {
	f.Close() // want "the error from Close can report lost writes"
}

func suppressed(f *os.File) {
	f.Close() //nolint:errcheck // the data is already synced
}
