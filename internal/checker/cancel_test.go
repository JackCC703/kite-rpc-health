package checker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCanceledComparisonPreservesEndpointDiagnostics(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	endpoints := make([]string, 20)
	for i := range endpoints {
		endpoints[i] = srv.URL
	}
	report := NewClient(time.Second).Compare(ctx, endpoints, 0, 5)
	if report.Healthy || report.ReferenceBlock != nil || len(report.Results) != len(endpoints) {
		t.Fatalf("unexpected report: %+v", report)
	}
	for i, result := range report.Results {
		if result.RPCURL != endpoints[i] || result.Healthy || !strings.Contains(result.Error, context.Canceled.Error()) {
			t.Fatalf("unexpected result %d: %+v", i, result)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("canceled checks must not send HTTP requests")
	}
}

func TestCancelInFlightCheck(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer srv.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan Result, 1)
	go func() { done <- NewClient(10*time.Second).Check(ctx, srv.URL) }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request never reached server")
	}
	cancel()
	select {
	case result := <-done:
		if result.Healthy || !strings.Contains(result.Error, context.Canceled.Error()) {
			t.Fatalf("unexpected result: %+v", result)
		}
	case <-time.After(3 * time.Second):
		t.Fatal(errors.New("canceled request did not return promptly"))
	}
}
