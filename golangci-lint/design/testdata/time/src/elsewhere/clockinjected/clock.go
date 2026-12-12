package clockinjected

import "time"

// Now holds no clock: no test asked to control its time.
func Now() time.Time { return time.Now() }
