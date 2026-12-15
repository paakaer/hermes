package web

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/paakaer/hermes/internal/auth"
	"github.com/paakaer/hermes/internal/store"
)

type harness struct {
	t      *testing.T
	srv    *httptest.Server
	app    *Server
	client *http.Client
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	app := &Server{
		Store:     st,
		Sessions:  &auth.Sessions{Secret: []byte("test-secret-test-secret-test-secret!")},
		Allowlist: auth.ParseAllowlist("dad@example.com, me@example.com"),
		DevLogin:  true,
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return &harness{t: t, srv: srv, app: app, client: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// do sends a request as a same-origin browser would.
func (h *harness) do(method, path string, form url.Values, htmx bool) (*http.Response, string) {
	h.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, _ := http.NewRequest(method, h.srv.URL+path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if htmx {
		req.Header.Set("HX-Request", "true")
	}
	res, err := h.client.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, string(b)
}

func (h *harness) signIn(email string) *http.Response {
	res, _ := h.do("POST", "/auth/dev", url.Values{"email": {email}}, false)
	return res
}

func TestSignedOutVisitorsGoToLogin(t *testing.T) {
	h := newHarness(t)
	res, _ := h.do("GET", "/", nil, false)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login" {
		t.Fatalf("got %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	res, _ = h.do("POST", "/items", url.Values{"name": {"Latte"}, "status": {"out"}}, true)
	if res.StatusCode != http.StatusUnauthorized || res.Header.Get("HX-Redirect") != "/login" {
		t.Fatalf("htmx: got %d %q", res.StatusCode, res.Header.Get("HX-Redirect"))
	}
}

func TestStrangerIsTurnedAway(t *testing.T) {
	h := newHarness(t)
	res := h.signIn("stranger@example.com")
	if loc := res.Header.Get("Location"); loc != "/login?error=denied" {
		t.Fatalf("got %q", loc)
	}
	_, body := h.do("GET", "/login?error=denied", nil, false)
	if !strings.Contains(body, "non è nella lista") {
		t.Fatal("missing denial message")
	}
	if res, _ := h.do("GET", "/", nil, false); res.StatusCode != http.StatusSeeOther {
		t.Fatal("stranger reached the list")
	}
}

func TestFamilyFlow(t *testing.T) {
	h := newHarness(t)
	if loc := h.signIn("DAD@example.com").Header.Get("Location"); loc != "/" {
		t.Fatalf("sign-in redirected to %q", loc)
	}

	// htmx add returns just the refreshed lists.
	res, body := h.do("POST", "/items", url.Values{"name": {"Latte"}, "status": {"out"}}, true)
	if res.StatusCode != 200 || !strings.HasPrefix(strings.TrimSpace(body), `<div id="lists"`) || !strings.Contains(body, "Latte") {
		t.Fatalf("htmx add: %d %s", res.StatusCode, body)
	}
	if !strings.Contains(body, "Aggiunto da dad") {
		t.Fatalf("missing added-by: %s", body)
	}

	// Plain form post (no JavaScript) redirects back to the page.
	res, _ = h.do("POST", "/items", url.Values{"name": {"Caffè"}, "status": {"low"}}, false)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("plain add: %d", res.StatusCode)
	}
	_, page := h.do("GET", "/", nil, false)
	for _, want := range []string{"Latte", "Caffè", "Sta finendo", "Finito", `rel="manifest"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %q", want)
		}
	}

	needed, _ := h.app.Store.ListNeeded(context.Background())
	latte := needed[0]
	res, body = h.do("POST", "/items/"+strconv.FormatInt(latte.ID, 10)+"/status", url.Values{"status": {"bought"}}, true)
	if res.StatusCode != 200 || !strings.Contains(body, "Comprati di recente") || !strings.Contains(body, "Comprato da dad") {
		t.Fatalf("buy: %d %s", res.StatusCode, body)
	}
	if p, _ := h.app.Store.ListPurchases(context.Background()); len(p) != 1 || p[0].BoughtByEmail != "dad@example.com" {
		t.Fatalf("purchases: %+v", p)
	}

	if res, _ = h.do("POST", "/items/"+strconv.FormatInt(latte.ID, 10)+"/status", url.Values{"status": {"nonsense"}}, true); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad status: %d", res.StatusCode)
	}
	if res, _ = h.do("POST", "/items", url.Values{"name": {"   "}, "status": {"out"}}, true); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty name: %d", res.StatusCode)
	}

	res, body = h.do("POST", "/items/"+strconv.FormatInt(latte.ID, 10)+"/delete", nil, true)
	if res.StatusCode != 200 || strings.Contains(body, "Latte") {
		t.Fatalf("delete: %d %s", res.StatusCode, body)
	}

	res, _ = h.do("POST", "/logout", nil, false)
	if res.Header.Get("Location") != "/login" {
		t.Fatal("logout did not redirect")
	}
	if res, _ = h.do("GET", "/", nil, false); res.StatusCode != http.StatusSeeOther {
		t.Fatal("still signed in after logout")
	}
}

func TestRemovingFromAllowlistLocksOut(t *testing.T) {
	h := newHarness(t)
	h.signIn("me@example.com")
	if res, _ := h.do("GET", "/", nil, false); res.StatusCode != 200 {
		t.Fatalf("got %d", res.StatusCode)
	}
	h.app.Allowlist = auth.ParseAllowlist("dad@example.com")
	if res, _ := h.do("GET", "/", nil, false); res.StatusCode != http.StatusSeeOther {
		t.Fatalf("removed member still in: %d", res.StatusCode)
	}
}

func TestCrossSitePostIsRejected(t *testing.T) {
	h := newHarness(t)
	h.signIn("dad@example.com")
	req, _ := http.NewRequest("POST", h.srv.URL+"/items", strings.NewReader("name=Latte&status=out"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := h.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("want 403, got %d", res.StatusCode)
	}
}

func TestDevLoginOffByDefault(t *testing.T) {
	h := newHarness(t)
	h.app.DevLogin = false
	if res := h.signIn("dad@example.com"); res.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", res.StatusCode)
	}
	if _, body := h.do("GET", "/login", nil, false); strings.Contains(body, "/auth/dev") {
		t.Fatal("login page shows test sign-in")
	}
}

func TestHealthz(t *testing.T) {
	h := newHarness(t)
	resp, body := h.do("GET", "/healthz", nil, false)
	if resp.StatusCode != http.StatusOK || body != "ok" {
		t.Fatalf("healthy: got %d %q, want 200 ok", resp.StatusCode, body)
	}
	// Needs no sign-in: the client above has none.
	h.app.Store.Close()
	resp, _ = h.do("GET", "/healthz", nil, false)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("database closed: got %d, want 503", resp.StatusCode)
	}
}

func TestPublicAssets(t *testing.T) {
	h := newHarness(t)
	for path, ctype := range map[string]string{
		"/manifest.webmanifest":              "application/manifest+json",
		"/static/htmx.min.js":                "javascript",
		"/static/style.css":                  "text/css",
		"/static/icons/icon-192.png":         "image/png",
		"/static/icons/apple-touch-icon.png": "image/png",
	} {
		res, _ := h.do("GET", path, nil, false)
		if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), ctype) {
			t.Errorf("%s: %d %s", path, res.StatusCode, res.Header.Get("Content-Type"))
		}
	}
}

func TestTimeAgo(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{
		10 * time.Second: "adesso", time.Minute: "un minuto fa", 5 * time.Minute: "5 minuti fa",
		time.Hour: "un'ora fa", 3 * time.Hour: "3 ore fa", 30 * time.Hour: "ieri", 72 * time.Hour: "3 giorni fa",
	} {
		if got := timeAgo(now.Add(-d), now); got != want {
			t.Errorf("%v: got %q want %q", d, got, want)
		}
	}
}
