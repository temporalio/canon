package actionablelogsname

import "os"

// Tests may read the command line: they are not the package's production code.
var _ = os.Args[1]
