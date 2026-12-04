package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRPCDoesNotFollowRedirects(t *testing.T) {
	var calls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()
	for _, status := range []int{301, 302, 303, 307, 308} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, status)
		}))
		result := NewClient(time.Second).Check(context.Background(), srv.URL)
		srv.Close()
		if result.Healthy || !strings.Contains(result.Error, "HTTP status") {
			t.Fatalf("unexpected redirect result for %d: %+v", status, result)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("redirect target received %d requests", calls.Load())
	}
}
