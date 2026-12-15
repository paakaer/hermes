// Package web serves the Hermes pages: server-rendered HTML with htmx.
package web

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // so Europe/Rome exists on a server without timezone files

	"github.com/paakaer/hermes/internal/auth"
	"github.com/paakaer/hermes/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// Server holds everything the handlers need.
type Server struct {
	Store     *store.Store
	Sessions  *auth.Sessions
	Google    *auth.Google // nil disables Google sign-in (dev only)
	Allowlist auth.Allowlist
	// DevLogin enables a test-only sign-in by email, with no password.
	// main refuses to turn it on when the app is served over https.
	DevLogin bool
	Now      func() time.Time
	// Location is the timezone for the dates and times shown (the history).
	// The default is Italy.
	Location *time.Location
	Log      *slog.Logger

	tmpl *template.Template
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) location() *time.Location {
	if s.Location != nil {
		return s.Location
	}
	if loc, err := time.LoadLocation("Europe/Rome"); err == nil {
		return loc
	}
	return time.UTC
}

// assetVersion changes whenever a file in static/ does, so a phone that cached
// the old style sheet or script (the static folder is cached for a day) fetches
// the new one together with the new pages.
func assetVersion() string {
	h := sha256.New()
	fs.WalkDir(staticFS, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := staticFS.ReadFile(path)
		h.Write([]byte(path))
		h.Write(b)
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))[:8]
}

func (s *Server) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// Handler returns the app's HTTP handler.
func (s *Server) Handler() http.Handler {
	version := assetVersion()
	s.tmpl = template.Must(template.New("").Funcs(template.FuncMap{
		"firstName":    firstName,
		"ago":          func(t time.Time) string { return timeAgo(t, s.now()) },
		"maxName":      func() int { return store.MaxNameLength },
		"assetVersion": func() string { return version },
		"check":        func(size int, stroke float64) icon { return icon{Size: size, Stroke: stroke} },
	}).ParseFS(templateFS, "templates/*.html"))

	static, _ := fs.Sub(staticFS, "static")
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheFor(24*time.Hour, http.FileServerFS(static))))
	mux.HandleFunc("GET /manifest.webmanifest", serveManifest)
	mux.HandleFunc("GET /healthz", s.healthz)

	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("GET /auth/google", s.googleStart)
	mux.HandleFunc("GET /auth/google/callback", s.googleCallback)
	mux.HandleFunc("POST /auth/dev", s.devLogin)
	mux.HandleFunc("POST /logout", s.logout)

	mux.HandleFunc("GET /{$}", s.requireUser(s.home))
	mux.HandleFunc("POST /items", s.requireUser(s.addItem))
	mux.HandleFunc("POST /items/{id}/status", s.requireUser(s.setStatus))
	mux.HandleFunc("POST /items/{id}/delete", s.requireUser(s.deleteItem))

	mux.HandleFunc("GET /spesa", s.requireUser(s.shopping))
	mux.HandleFunc("POST /spesa/fine", s.requireUser(s.finishShopping))
	mux.HandleFunc("GET /storico", s.requireUser(s.history))

	// Rejects cross-site POSTs (CSRF) using Sec-Fetch-Site / Origin.
	return http.NewCrossOriginProtection().Handler(mux)
}

func cacheFor(d time.Duration, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(int(d.Seconds())))
		h.ServeHTTP(w, r)
	})
}

type userHandler func(http.ResponseWriter, *http.Request, auth.User)

// healthz is the health check for the server (Coolify, Docker, an uptime
// monitor). It needs no sign-in and shows nothing but the answer: 200 when the
// database answers, 503 when it does not.
func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Store.Ping(ctx); err != nil {
		s.log().Error("health check failed", "err", err)
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok"))
}

// requireUser lets through only signed-in family members. The allowlist is
// checked on every request, so removing an email locks that person out
// without waiting for their session to expire.
func (s *Server) requireUser(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.Sessions.FromRequest(r)
		if !ok || !s.Allowlist.Allows(u.Email) {
			if ok {
				s.Sessions.Clear(w)
			}
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/login")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r, u)
	}
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		s.log().Error("render", "template", name, "err", err)
	}
}

func (s *Server) serverError(w http.ResponseWriter, err error) {
	s.log().Error("request failed", "err", err)
	http.Error(w, "Errore del server", http.StatusInternalServerError)
}

// ---- sign-in ----

type loginData struct {
	Error         string
	GoogleEnabled bool
	DevLogin      bool
}

var loginErrors = map[string]string{
	"denied": "Questo account non è nella lista della famiglia.",
	"failed": "Accesso non riuscito. Riprova.",
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.Sessions.FromRequest(r); ok && s.Allowlist.Allows(u.Email) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.render(w, "login.html", loginData{
		Error:         loginErrors[r.URL.Query().Get("error")],
		GoogleEnabled: s.Google != nil,
		DevLogin:      s.DevLogin,
	})
}

func (s *Server) googleStart(w http.ResponseWriter, r *http.Request) {
	if s.Google == nil {
		http.NotFound(w, r)
		return
	}
	s.Google.Start(w, r)
}

func (s *Server) googleCallback(w http.ResponseWriter, r *http.Request) {
	if s.Google == nil {
		http.NotFound(w, r)
		return
	}
	u, err := s.Google.Finish(w, r)
	if err != nil {
		s.log().Warn("google sign-in failed", "err", err)
		http.Redirect(w, r, "/login?error=failed", http.StatusSeeOther)
		return
	}
	s.signIn(w, r, u)
}

func (s *Server) devLogin(w http.ResponseWriter, r *http.Request) {
	if !s.DevLogin {
		http.NotFound(w, r)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	name, _, _ := strings.Cut(email, "@")
	s.signIn(w, r, auth.User{Email: email, Name: name})
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request, u auth.User) {
	if !s.Allowlist.Allows(u.Email) {
		s.log().Warn("sign-in refused: not on allowlist", "email", u.Email)
		http.Redirect(w, r, "/login?error=denied", http.StatusSeeOther)
		return
	}
	if u.Name == "" {
		u.Name, _, _ = strings.Cut(u.Email, "@")
	}
	if err := s.Sessions.Set(w, u); err != nil {
		s.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.Sessions.Clear(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ---- the list ----

// icon is what the check-mark template needs to draw itself at some size.
type icon struct {
	Size   int
	Stroke float64
}

type homeData struct {
	User     auth.User
	Needed   []store.Item // out first, then running low
	Out      []store.Item
	Low      []store.Item
	Bought   []store.Item
	Headline string
	Summary  string
}

func (s *Server) homeData(r *http.Request, u auth.User) (homeData, error) {
	needed, err := s.Store.ListNeeded(r.Context())
	if err != nil {
		return homeData{}, err
	}
	bought, err := s.Store.ListRecentlyBought(r.Context(), s.now())
	d := homeData{User: u, Needed: needed, Bought: bought}
	for _, it := range needed {
		if it.Status == store.StatusOut {
			d.Out = append(d.Out, it)
		} else {
			d.Low = append(d.Low, it)
		}
	}
	d.Headline, d.Summary = summary(len(d.Out), len(d.Low))
	return d, err
}

func (s *Server) home(w http.ResponseWriter, r *http.Request, u auth.User) {
	data, err := s.homeData(r, u)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "home.html", data)
}

// afterChange answers a change: htmx gets the refreshed lists, a plain form
// post (no JavaScript) gets redirected back to the page.
func (s *Server) afterChange(w http.ResponseWriter, r *http.Request, u auth.User) {
	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	data, err := s.homeData(r, u)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "lists", data)
}

func actor(u auth.User) store.Actor { return store.Actor{Email: u.Email, Name: u.Name} }

func (s *Server) addItem(w http.ResponseWriter, r *http.Request, u auth.User) {
	status := store.Status(r.FormValue("status"))
	_, err := s.Store.AddItem(r.Context(), r.FormValue("name"), status, actor(u), s.now())
	switch {
	case errors.Is(err, store.ErrEmptyName), errors.Is(err, store.ErrBadStatus):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		s.serverError(w, err)
		return
	}
	s.afterChange(w, r, u)
}

func itemID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) setStatus(w http.ResponseWriter, r *http.Request, u auth.User) {
	id, ok := itemID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	_, err := s.Store.SetStatus(r.Context(), id, store.Status(r.FormValue("status")), actor(u), s.now())
	switch {
	case errors.Is(err, store.ErrBadStatus):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, store.ErrNotFound):
		// Someone else deleted it meanwhile: just show the current list.
	case err != nil:
		s.serverError(w, err)
		return
	}
	s.afterChange(w, r, u)
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request, u auth.User) {
	id, ok := itemID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.Store.DeleteItem(r.Context(), id); err != nil {
		s.serverError(w, err)
		return
	}
	s.afterChange(w, r, u)
}

// ---- shopping view ----

type shoppingData struct {
	Items []store.Item
}

func (s *Server) shopping(w http.ResponseWriter, r *http.Request, u auth.User) {
	needed, err := s.Store.ListNeeded(r.Context())
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "spesa.html", shoppingData{Items: needed})
}

// maxShoppingIDs bounds one "Fine spesa" so a bad request cannot loop forever.
const maxShoppingIDs = 500

// finishShopping marks what was put in the cart as bought. The cart lives on
// the phone, so the page sends the ids when "Fine spesa" is pressed.
func (s *Server) finishShopping(w http.ResponseWriter, r *http.Request, u auth.User) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Richiesta non valida", http.StatusBadRequest)
		return
	}
	ids := r.PostForm["id"]
	if len(ids) > maxShoppingIDs {
		ids = ids[:maxShoppingIDs]
	}
	for _, raw := range ids {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		_, err = s.Store.SetStatus(r.Context(), id, store.StatusBought, actor(u), s.now())
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			s.serverError(w, err)
			return
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ---- history ----

type historyEntry struct {
	Name, By, Clock, ISO string
}

type historyDay struct {
	Label     string
	Purchases []historyEntry
}

type historyData struct {
	Days []historyDay
}

// maxHistory is how many purchases the history page shows.
const maxHistory = 500

func (s *Server) history(w http.ResponseWriter, r *http.Request, u auth.User) {
	purchases, err := s.Store.RecentPurchases(r.Context(), maxHistory)
	if err != nil {
		s.serverError(w, err)
		return
	}
	loc := s.location()
	now := s.now().In(loc)
	var data historyData
	for _, p := range purchases {
		at := p.BoughtAt.In(loc)
		label := dayLabel(at, now)
		if n := len(data.Days); n == 0 || data.Days[n-1].Label != label {
			data.Days = append(data.Days, historyDay{Label: label})
		}
		day := &data.Days[len(data.Days)-1]
		day.Purchases = append(day.Purchases, historyEntry{
			Name:  p.ItemName,
			By:    firstName(p.BoughtByName),
			Clock: at.Format("15:04"),
			ISO:   at.Format(time.RFC3339),
		})
	}
	s.render(w, "storico.html", data)
}
