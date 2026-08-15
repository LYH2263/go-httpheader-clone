package hdr

import "net/http"

func Clone(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, v := range h {
		out[k] = v // BUG: share slice
	}
	return out
}
