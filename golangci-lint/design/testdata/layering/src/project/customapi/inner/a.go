package inner

import (
	_ "project/api/thing" // want "project/customapi must not import project/api/thing without explicit approval"
	_ "project/customapi/peer"
	_ "projectx/outside"
)
