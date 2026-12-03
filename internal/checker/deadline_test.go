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

func TestOverallDeadlineAcrossRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Method string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Method == "eth_chainId" {
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x940"}`)
			return
		}
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	result := NewClient(5*time.Second).Check(ctx, srv.URL)
	if result.Healthy || result.ChainID != 2368 || !strings.Contains(result.Error, "deadline exceeded") {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestComparisonDeadlinePreservesCompletedResults(t *testing.T) {
	fast := serverFor("0x940", "0x64")
	defer fast.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer slow.Close()
	endpoints := []string{fast.URL}
	for range 15 {
		endpoints = append(endpoints, slow.URL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	report := NewClient(5*time.Second).Compare(ctx, endpoints, 0, 5)
	if report.Healthy || report.ReferenceBlock == nil || *report.ReferenceBlock != 100 || len(report.Results) != len(endpoints) {
		t.Fatalf("unexpected comparison: %+v", report)
	}
	if r := report.Results[0]; !r.Healthy || r.RPCURL != fast.URL || r.BlockNumber != 100 || r.Lag == nil || *r.Lag != 0 {
		t.Fatalf("completed endpoint lost: %+v", r)
	}
	for i, r := range report.Results[1:] {
		if r.Healthy || r.RPCURL != endpoints[i+1] || r.Lag != nil || !strings.Contains(r.Error, context.DeadlineExceeded.Error()) {
			t.Fatalf("unexpected timed-out endpoint %d: %+v", i+1, r)
		}
	}
}
