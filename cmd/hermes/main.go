// Command hermes serves the Hermes family list app.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/paakaer/hermes"
	"github.com/paakaer/hermes/internal/auth"
	"github.com/paakaer/hermes/internal/store"
	"github.com/paakaer/hermes/internal/web"
)

func main() {
	// `hermes --version` is the only argument the program knows: everything else
	// is set with environment variables. The release workflow uses it to check
	// that a build starts and carries the version it is published under.
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Println("hermes " + hermes.Version())
		return
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("hermes stopped", "err", err)
		os.Exit(1)
	}
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func run(log *slog.Logger) error {
	addr := env("HERMES_ADDR", ":8080")
	baseURL := strings.TrimRight(env("HERMES_BASE_URL", "http://localhost:8080"), "/")
	dbPath := env("HERMES_DB", "data/hermes.db")
	secure := strings.HasPrefix(baseURL, "https://")

	secret := os.Getenv("HERMES_SESSION_SECRET")
	if len(secret) < 32 {
		return errors.New("HERMES_SESSION_SECRET must be at least 32 characters (try: openssl rand -base64 33)")
	}

	allow := auth.ParseAllowlist(os.Getenv("HERMES_ALLOWED_EMAILS"))
	if len(allow) == 0 {
		log.Warn("HERMES_ALLOWED_EMAILS is empty: nobody can sign in")
	}

	var google *auth.Google
	if id, sec := os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"); id != "" && sec != "" {
		google = auth.NewGoogle(id, sec, baseURL+"/auth/google/callback", secure)
		if !secure {
			log.Warn("HERMES_BASE_URL is not https: set it to the public address, or Google sign-in fails for everyone but a browser on this machine", "base_url", baseURL)
		}
	} else {
		log.Warn("GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET not set: Google sign-in is off")
	}

	devLogin := os.Getenv("HERMES_DEV_LOGIN") == "1"
	if devLogin && secure {
		return errors.New("HERMES_DEV_LOGIN is for local testing only and cannot be used with an https HERMES_BASE_URL")
	}
	if devLogin {
		log.Warn("test sign-in is ON: anyone who can reach this server can sign in as any allowlisted email")
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return err
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer st.Close()

	srv := &web.Server{
		Store:     st,
		Sessions:  &auth.Sessions{Secret: []byte(secret), Secure: secure},
		Google:    google,
		Allowlist: allow,
		DevLogin:  devLogin,
		Log:       log,
	}
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpSrv.Shutdown(shutdown)
	}()

	log.Info("hermes listening", "addr", addr, "base_url", baseURL, "db", dbPath)
	if err := httpSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
