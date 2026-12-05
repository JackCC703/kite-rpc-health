package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRPCResponseSizeBoundary(t *testing.T) {
	const limit = 1 << 20
	const valid = `{"jsonrpc":"2.0","id":1,"result":"0x940"}`
	for _, size := range []int{limit - 1, limit, limit + 1} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			body := valid + strings.Repeat(" ", size-len(valid))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer srv.Close()
			got, err := NewClient(5*time.Second).call(context.Background(), srv.URL, "eth_chainId")
			if size <= limit {
				if err != nil || got != KiteTestnetChainID {
					t.Fatalf("got %d, %v", got, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "response too large") {
				t.Fatalf("expected oversized response error, got %v", err)
			}
		})
	}
}
