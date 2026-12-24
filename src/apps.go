package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var (
	appName   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	deviceTag = regexp.MustCompile(`^tag:[a-zA-Z][a-zA-Z0-9-]*$`)
)

func parseAppAccess(value string) (map[string][]string, error) {
	var access map[string][]string
	if value == "" {
		return access, nil
	}
	if err := json.Unmarshal([]byte(value), &access); err != nil {
		return nil, fmt.Errorf("parse APP_ACCESS: %w", err)
	}
	if access == nil {
		return nil, fmt.Errorf("APP_ACCESS must be an object mapping app names to device tags")
	}
	for app, tags := range access {
		if !appName.MatchString(app) {
			return nil, fmt.Errorf("invalid app name %q in APP_ACCESS", app)
		}
		for _, tag := range tags {
			if !deviceTag.MatchString(tag) {
				return nil, fmt.Errorf("invalid device tag %q for app %q in APP_ACCESS", tag, app)
			}
		}
	}
	return access, nil
}

func authorizeApps(access map[string][]string, lookupTags func(context.Context, string) ([]string, error), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app := r.PathValue("name")
		if !appName.MatchString(app) || r.URL.EscapedPath() != "/apps/"+app {
			http.NotFound(w, r)
			return
		}
		allowed := access[app]
		if len(allowed) != 0 {
			tags, err := lookupTags(r.Context(), r.RemoteAddr)
			if err == nil && slices.ContainsFunc(tags, func(tag string) bool { return slices.Contains(allowed, tag) }) {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "Forbidden", http.StatusForbidden)
	})
}

func appProxy(socketPath string) *httputil.ReverseProxy {
	target := &url.URL{Scheme: "http", Host: "node"}
	dialer := &net.Dialer{}
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, "unix", socketPath)
			},
		},
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			for header := range r.Out.Header {
				if strings.HasPrefix(strings.ToLower(header), "tailscale-") {
					r.Out.Header.Del(header)
				}
			}
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Node worker unavailable", http.StatusServiceUnavailable)
		},
	}
}
