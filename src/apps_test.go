package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorizeApps(t *testing.T) {
	access, err := parseAppAccess(`{"hello":["tag:reader","tag:admin"],"echo":["tag:writer"]}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		path   string
		tags   []string
		err    error
		status int
	}{
		{name: "allowed", path: "/apps/hello", tags: []string{"tag:other", "tag:admin"}, status: http.StatusNoContent},
		{name: "untagged", path: "/apps/hello", status: http.StatusForbidden},
		{name: "different app", path: "/apps/echo", tags: []string{"tag:admin"}, status: http.StatusForbidden},
		{name: "missing rule", path: "/apps/slug", tags: []string{"tag:admin"}, status: http.StatusForbidden},
		{name: "lookup failure", path: "/apps/hello", err: errors.New("lookup failed"), status: http.StatusForbidden},
		{name: "noncanonical path", path: "/apps/%68ello", tags: []string{"tag:admin"}, status: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			const remoteAddr = "100.64.0.2:9876"
			lookup := func(_ context.Context, address string) ([]string, error) {
				if address != remoteAddr {
					t.Errorf("lookup address = %q, want %q", address, remoteAddr)
				}
				return test.tags, test.err
			}
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})
			mux := http.NewServeMux()
			mux.Handle("/apps/{name}", authorizeApps(access, lookup, next))
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			request.RemoteAddr = remoteAddr
			request.Header.Set("X-Forwarded-For", "100.64.0.3")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status || called != (test.status == http.StatusNoContent) {
				t.Errorf("status = %d, handler called = %t, want status %d", response.Code, called, test.status)
			}
		})
	}
}
