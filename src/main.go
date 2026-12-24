package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"tailscale.com/tsnet"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &tsnet.Server{
		Hostname: envOr("TS_HOSTNAME", "tsnet-app"),
		Dir:      envOr("TS_STATE_DIR", "/var/lib/tsnet"),
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	defer srv.Close()

	listener, err := srv.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("start tsnet listener: %v", err)
	}
	defer listener.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("Hello from tsnet!\n"))
	})

	httpServer := &http.Server{Handler: mux}
	go func() {
		<-ctx.Done()
		_ = httpServer.Shutdown(context.Background())
	}()

	log.Printf("serving HTTP on the tailnet at %s:8080", srv.Hostname)
	if err := httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve HTTP: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
