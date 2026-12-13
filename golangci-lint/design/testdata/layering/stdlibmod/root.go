// Package stdlibmod is the domain.
package stdlibmod

import _ "example.com/stdlibmod/sub" // want "root domain package imports example.com/stdlibmod/sub; it may import only the standard library"
