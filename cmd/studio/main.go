package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"software-studio/internal/server"
	"software-studio/internal/store"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := store.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer db.Close()
	addr := env("STUDIO_ADDR", "127.0.0.1:8080")
	setupToken := os.Getenv("STUDIO_SETUP_TOKEN")
	if file := os.Getenv("STUDIO_SETUP_TOKEN_FILE"); file != "" {
		contents, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read administrator setup token file: %w", err)
		}
		setupToken = strings.TrimSpace(string(contents))
	}
	if setupToken != "" && len(setupToken) < 32 {
		return fmt.Errorf("STUDIO_SETUP_TOKEN must contain at least 32 characters")
	}
	secureCookies := os.Getenv("STUDIO_SECURE_COOKIES") == "true"
	h := server.NewWithAuth(db, env("STUDIO_WEB_DIR", "web/dist"), server.AuthOptions{SetupToken: setupToken, SecureCookies: secureCookies})
	defer h.Close()
	h.StartExperiments()
	needsSetup, err := db.AuthNeedsBootstrap(context.Background())
	if err != nil {
		return fmt.Errorf("check administrator setup: %w", err)
	}
	if needsSetup {
		log.Printf("Create the first administrator in the browser using this setup token: %s", h.SetupToken())
	}
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	stop, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer done()
	serverError := make(chan error, 1)
	go func() {
		serverError <- srv.ListenAndServe()
	}()
	log.Printf("LCE Studio v0.8.1 listening at %s (authenticated shared workspace)", server.AddrForLog(addr))
	select {
	case <-stop.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
			_ = srv.Close()
		}
	case err := <-serverError:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server: %w", err)
		}
	}
	return nil
}
