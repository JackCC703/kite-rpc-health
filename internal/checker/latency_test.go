package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLatencyLimitBoundary(t *testing.T) {
	for _, tc := range []struct {
		name           string
		elapsed, limit time.Duration
		unhealthy      bool
	}{
		{"disabled", time.Hour, 0, false},
		{"below", time.Millisecond, 2 * time.Millisecond, false},
		{"equal", time.Millisecond, time.Millisecond, false},
		{"above by nanosecond", time.Millisecond + time.Nanosecond, time.Millisecond, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkLatency(tc.elapsed, tc.limit); (err != nil) != tc.unhealthy {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func delayedRPC(t *testing.T, delay time.Duration, height string, fail bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		if fail {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		// Decode the method rather than relying on request order.
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		switch req.Method {
		case "eth_chainId":
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x940"}`)
		case "eth_blockNumber":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":%q}`, height)
		default:
			t.Errorf("unexpected method %s", req.Method)
			w.WriteHeader(400)
		}
	}))
}

func TestLatencyLimitPreservesDiagnostics(t *testing.T) {
	srv := delayedRPC(t, 30*time.Millisecond, "0x12", false)
	defer srv.Close()
	c := NewClient(time.Second)
	r := c.CheckWithLimits(context.Background(), srv.URL, 0, 0, 10*time.Millisecond)
	if r.Healthy || r.BlockNumber != 18 || r.ChainID != 2368 || r.LatencyMS < 10 || !strings.Contains(r.Error, "exceeds maximum") {
		t.Fatalf("unexpected result: %+v", r)
	}
	if r := c.Check(context.Background(), srv.URL); !r.Healthy {
		t.Fatalf("disabled limit rejected endpoint: %+v", r)
	}
}

func TestLatencyLimitPreservesRPCError(t *testing.T) {
	srv := delayedRPC(t, 20*time.Millisecond, "0x12", true)
	defer srv.Close()
	r := NewClient(time.Second).CheckWithLimits(context.Background(), srv.URL, 0, 0, time.Millisecond)
	if r.Healthy || !strings.Contains(r.Error, "HTTP status 503") {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestComparisonExcludesSlowReference(t *testing.T) {
	fast := delayedRPC(t, 0, "0x12", false)
	defer fast.Close()
	slow := delayedRPC(t, 250*time.Millisecond, "0xff", false)
	defer slow.Close()
	r := NewClient(2*time.Second).CompareWithLimits(context.Background(), []string{fast.URL, slow.URL}, 0, 5, 0, 400*time.Millisecond)
	if r.Healthy || r.ReferenceBlock == nil || *r.ReferenceBlock != 18 || !r.Results[0].Healthy || r.Results[1].Healthy || r.Results[1].Lag != nil {
		t.Fatalf("unexpected result: %+v", r)
	}
}
