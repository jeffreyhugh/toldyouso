package hooks

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/parnurzeal/gorequest"
)

const TRENDS_SCRIPT = "https://trends.jh.ms/script.js"
const TRENDS_SEND = "https://trends.jh.ms/api/send"

func GetTrends(e *core.RequestEvent) error {
	req := gorequest.New().Get(TRENDS_SCRIPT)
	resp, body, errs := req.EndBytes()
	if len(errs) != 0 {
		return errors.Join(errs...)
	}

	return e.Blob(200, resp.Header.Get("Content-Type"), body)
}

func PostTrends(e *core.RequestEvent) error {
	req := gorequest.New().Post(TRENDS_SEND)
	for header, content := range e.Request.Header {
		if len(content) < 1 {
			continue
		}

		if header == "Accept-Encoding" {
			continue
		}

		req = req.Set(header, content[0])
	}

	req.Set("X-Real-Ip", e.RealIP())

	payload := make(map[string]any)
	e.BindBody(&payload)

	req = req.Set("Content-Type", "application/json").Send(payload)
	resp, body, errs := req.EndBytes()
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return e.Blob(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}
