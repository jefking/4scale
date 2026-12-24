package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"tailscale.com/tsnet"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	access, err := parseAppAccess(os.Getenv("APP_ACCESS"))
	if err != nil {
		return err
	}
	workDir, err := os.MkdirTemp("", "4scale-")
	if err != nil {
		return fmt.Errorf("create Node worker directory: %w", err)
	}
	defer os.RemoveAll(workDir)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	worker := exec.CommandContext(workerCtx, "node", "runtime/worker.mjs", "apps", workDir)
	worker.Stdout, worker.Stderr = os.Stdout, os.Stderr
	worker.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "TS_AUTHKEY=")
	})
	// Give npm and its install scripts the same process group as the worker.
	worker.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	worker.Cancel = func() error {
		err := syscall.Kill(-worker.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	if err := worker.Start(); err != nil {
		return fmt.Errorf("start Node worker: %w", err)
	}
	workerDone := make(chan struct{})
	var workerErr error
	go func() {
		workerErr = worker.Wait()
		close(workerDone)
	}()
	defer func() {
		stopWorker()
		<-workerDone
	}()

	srv := &tsnet.Server{
		Hostname: envOr("TS_HOSTNAME", "tsnet-app"),
		Dir:      envOr("TS_STATE_DIR", "/var/lib/tsnet"),
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	defer srv.Close()

	listener, err := srv.Listen("tcp", ":8080")
	if err != nil {
		return fmt.Errorf("start tsnet listener: %w", err)
	}
	defer listener.Close()

	localClient, err := srv.LocalClient()
	if err != nil {
		return fmt.Errorf("open tsnet local client: %w", err)
	}
	lookupTags := func(ctx context.Context, remoteAddr string) ([]string, error) {
		caller, err := localClient.WhoIs(ctx, remoteAddr)
		if err != nil || caller == nil || caller.Node == nil {
			return nil, err
		}
		return caller.Node.Tags, nil
	}
	proxy := appProxy(filepath.Join(workDir, "worker.sock"))
	defer proxy.Transport.(*http.Transport).CloseIdleConnections()

	mux := http.NewServeMux()
	mux.Handle("/apps/{name}", authorizeApps(access, lookupTags, proxy))
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("Hello from tsnet!\n"))
	})

	httpServer := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
		}
	}()
	serveDone := make(chan error, 1)
	log.Printf("serving HTTP on the tailnet at %s:8080", srv.Hostname)
	go func() { serveDone <- httpServer.Serve(listener) }()

	select {
	case <-ctx.Done():
		return nil
	case <-workerDone:
		if workerErr == nil {
			return errors.New("Node worker exited unexpectedly")
		}
		return fmt.Errorf("Node worker exited: %w", workerErr)
	case err := <-serveDone:
		return fmt.Errorf("serve HTTP: %w", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
