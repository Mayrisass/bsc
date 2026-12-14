// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library, licensed under the LGPLv3.

package webacy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/rpc"
)

const address = "0x0fa09c3a328792253f8dee7116848723b72a6d2e"

func TestScreenWallet(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "GET" || r.URL.Path != "/addresses/"+address || r.URL.Query().Get("chain") != "bsc" || r.Header.Get("x-api-key") != "secret" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
		}
		fmt.Fprint(w, `{"overallRisk":100,"issues":[{"tags":[{"key":"HACK"}]}],"extra":true}`)
	}))
	defer srv.Close()
	api := New("secret")
	api.base = srv.URL
	result, err := api.ScreenWallet(context.Background(), address)
	if err != nil || !strings.Contains(string(result), `"extra":true`) {
		t.Fatalf("unexpected result %s, %v", result, err)
	}
	if _, err := api.ScreenWallet(context.Background(), "../../bad"); err == nil || calls != 1 {
		t.Fatalf("invalid address made a request or succeeded: %v, calls=%d", err, calls)
	}
}

func TestScreenWalletErrors(t *testing.T) {
	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{202, `{}`, "pending"}, {401, `secret`, "401"}, {429, `secret`, "429"},
		{500, `secret`, "500"}, {200, `not json`, "invalid"}, {200, `null`, "invalid"},
		{200, strings.Repeat("x", maxResponseSize+1), "too large"},
	} {
		t.Run(fmt.Sprintf("%d-%s", tc.status, tc.want), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()
			api := New("secret")
			api.base = srv.URL
			_, err := api.ScreenWallet(context.Background(), address)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestCancellationAndRedirect(t *testing.T) {
	var redirected bool
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected = true }))
	defer dest.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dest.URL, http.StatusFound)
	}))
	defer srv.Close()
	api := New("secret")
	api.base = srv.URL
	if _, err := api.ScreenWallet(context.Background(), address); err == nil || redirected {
		t.Fatal("redirect followed or accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := api.ScreenWallet(ctx, address); err == nil {
		t.Fatal("cancelled request succeeded")
	}
}

func TestJSONRPC(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"overallRisk":42,"issues":[]}`)
	}))
	defer upstream.Close()
	api := New("secret")
	api.base = upstream.URL
	server := rpc.NewServer()
	defer server.Stop()
	if err := server.RegisterName("webacy", api); err != nil {
		t.Fatal(err)
	}
	client := rpc.DialInProc(server)
	defer client.Close()
	var result map[string]interface{}
	if err := client.Call(&result, "webacy_screenWallet", address); err != nil {
		t.Fatal(err)
	}
	if result["overallRisk"] != float64(42) {
		t.Fatalf("unexpected RPC result: %#v", result)
	}
	if err := client.Call(&result, "webacy_screenWallet", "invalid"); err == nil {
		t.Fatal("invalid address succeeded over RPC")
	}
}
