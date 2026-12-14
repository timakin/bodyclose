package a

import (
	"io"
	"net/http"
)

func issue77ConstantBranch() {
	var body io.ReadCloser
	if true {
		resp, err := http.Get("http://example.invalid/")
		if err != nil {
			return
		}
		body = resp.Body
	}
	defer body.Close()
}

func issue77GuardedBranch(request bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/")
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		body.Close()
	}
}

func issue77ReadWithoutClose(request bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		body.Read(nil)
	}
}

func issue77CloseOnDifferentReceiver(request bool, other interface{ Close(io.ReadCloser) error }) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		other.Close(body)
	}
}

func issue77AmbiguousReceiver(request bool, other io.ReadCloser) {
	body := other
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		body.Close()
	}
}

func issue77Loop(urls []string) {
	var body io.ReadCloser
	for _, url := range urls {
		resp, err := http.Get(url) // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil {
		defer body.Close()
	}
}

func issue77UnconditionalRequest(assign bool) {
	resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
	if err != nil {
		return
	}
	var body io.ReadCloser
	if assign {
		body = resp.Body
	}
	if body != nil {
		defer body.Close()
	}
}

func issue77ConditionalClose(request, closeBody bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
	}
	if body != nil && closeBody {
		defer body.Close()
	}
}

func issue77ReturnBeforeJoin(request, skip bool) {
	var body io.ReadCloser
	if request {
		resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
		if err != nil {
			return
		}
		body = resp.Body
		if skip {
			return
		}
	}
	if body != nil {
		body.Close()
	}
}

func issue77RetryBeforeAssignment(request bool) {
	var body io.ReadCloser
	if request {
		for i := 0; ; i++ {
			resp, err := http.Get("http://example.invalid/") // want "response body must be closed"
			if err != nil {
				return
			}
			if i == 0 {
				continue
			}
			body = resp.Body
			break
		}
	}
	if body != nil {
		body.Close()
	}
}
