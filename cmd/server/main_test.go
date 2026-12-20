package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

func TestHealthcheck(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusFound, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/healthz" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if status == http.StatusFound {
					w.Header().Set("Location", "/")
				}
				w.WriteHeader(status)
			}))
			defer server.Close()
			_, port, err := net.SplitHostPort(server.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("PORT", port)
			err = run(context.Background(), zerolog.Nop(), true)
			if (err == nil) != (status == http.StatusOK) {
				t.Fatalf("status %d, error %v", status, err)
			}
		})
	}
}
