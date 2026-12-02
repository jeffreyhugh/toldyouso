package middlewares

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func SetCSP(e *core.RequestEvent) error {
	if !strings.HasPrefix(e.Request.URL.Path, "/_") {
		e.Response.Header().Del("X-Frame-Options")
		e.Response.Header().Add("Content-Security-Policy", "frame-ancestors https://boredbutton.com https://*.boredbutton.com")
	}

	return e.Next()
}
