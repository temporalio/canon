package testing

import (
	"regexp"
)

// fixedPort matches an address with a fixed, non-zero port of two to five
// digits, on localhost, a loopback or unspecified address, or no host, at the
// start of the text or after "//": an address a test could listen on.
var fixedPort = regexp.MustCompile(`(?:^|//)(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])?:[1-9][0-9]{1,4}(?:$|/)`)
