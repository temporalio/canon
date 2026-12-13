package httpsyntax

import (
	"github.com/temporalio/canon/internal/syntax"
)

func HandlerType() syntax.Qualified { return syntax.Qualified{Package: NetHTTP, Name: "Handler"} }

func RequestType() syntax.Qualified { return syntax.Qualified{Package: NetHTTP, Name: RequestSuffix} }
