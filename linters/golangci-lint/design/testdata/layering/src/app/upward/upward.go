package upward

import "api/svc" // want `app/upward, in layer app, imports api/svc from the higher layer api`

var Value = svc.Value
