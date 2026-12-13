package server

import (
	_ "project/comp/client"
	_ "project/other/server" // want "one component's server must not import another's"
)
