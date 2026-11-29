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

func TestInvalidResponseEnvelopes(t *testing.T) {
	for _, tc := range []struct{ name, fields, want string }{
		{"both", `"result":"0x940","error":{"code":-32000,"message":"failed"}`, "both result and error"},
		{"null error with result", `"result":"0x940","error":null`, "both result and error"},
		{"null error", `"error":null`, "invalid JSON-RPC error object"},
		{"missing code", `"error":{"message":"failed"}`, "invalid JSON-RPC error object"},
		{"missing message", `"error":{"code":-32000}`, "invalid JSON-RPC error object"},
		{"noninteger code", `"error":{"code":1.5,"message":"failed"}`, "invalid JSON-RPC error object"},
		{"null message", `"error":{"code":-32000,"message":null}`, "invalid JSON-RPC error object"},
		{"valid error", `"error":{"code":-32000,"message":"unavailable"}`, "RPC error -32000: unavailable"},
		{"neither", `"extra":true`, "missing result"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,%s}`, tc.fields)
			}))
			defer srv.Close()
			got := NewClient(time.Second).Check(context.Background(), srv.URL)
			if got.Healthy || !strings.Contains(got.Error, tc.want) {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}
