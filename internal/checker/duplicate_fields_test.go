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

func TestRejectDuplicateRPCFields(t *testing.T) {
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":2,"id":1,"result":"0x940"}`,
		`{"jsonrpc":"2.0","id":1,"result":"0x1","result":"0x940"}`,
		`{"jsonrpc":"1.0","jsonrpc":"2.0","id":1,"result":"0x940"}`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		_, err := NewClient(time.Second).call(context.Background(), srv.URL, "eth_chainId")
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Errorf("body %s: expected duplicate field error, got %v", body, err)
		}
	}
}

func TestRejectDuplicateRPCErrorFields(t *testing.T) {
	for _, object := range []string{
		`{"code":-1,"code":-2,"message":"failure"}`,
		`{"code":-1,"message":"first","Message":"second"}`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"error":`+object+`}`)
		}))
		_, err := NewClient(time.Second).call(context.Background(), srv.URL, "eth_chainId")
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Errorf("expected duplicate field error, got %v", err)
		}
	}
}
