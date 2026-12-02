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
