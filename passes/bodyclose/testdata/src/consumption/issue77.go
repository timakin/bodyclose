package consumption

import (
	"io"
	"net/http"
)

func issue77Consumed(request bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/")
		if err != nil {
			return
		}
		io.Copy(io.Discard, resp.Body)
		body = resp.Body
	}
	if body != nil {
		defer body.Close()
	}
}

func issue77Unconsumed(request bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed and consumed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		defer body.Close()
	}
}
