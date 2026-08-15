package hdr

import (
	"net/http"
	"testing"
)

func TestCloneIndependent(t *testing.T) {
	h := http.Header{"X-A": []string{"a"}}
	c := Clone(h)
	c["X-A"][0] = "b"
	if h.Get("X-A") != "a" {
		t.Fatalf("original mutated: %v", h)
	}
}
