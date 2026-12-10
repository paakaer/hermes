package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestAllowlist(t *testing.T) {
	a := ParseAllowlist(" Dad@Gmail.com, me@example.com;other@example.com\n")
	if len(a) != 3 {
		t.Fatalf("want 3 emails, got %v", a)
	}
	for email, want := range map[string]bool{
		"DAD@gmail.com": true, " me@example.com ": true, "stranger@gmail.com": false, "": false,
	} {
		if got := a.Allows(email); got != want {
			t.Errorf("Allows(%q) = %v, want %v", email, got, want)
		}
	}
	if ParseAllowlist("").Allows("dad@gmail.com") {
		t.Error("empty allowlist must let nobody in")
	}
}

func TestSessionRoundTripTamperAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s := &Sessions{Secret: []byte("0123456789abcdef0123456789abcdef"), Now: func() time.Time { return now }}
	v, err := s.Encode(User{Email: "dad@example.com", Name: "Mario"})
	if err != nil {
		t.Fatal(err)
	}
	if u, err := s.Decode(v); err != nil || u.Email != "dad@example.com" || u.Name != "Mario" {
		t.Fatalf("round trip: %+v %v", u, err)
	}

	data, sig, _ := strings.Cut(v, ".")
	forged := strings.Replace(data, data[:4], "AAAA", 1) + "." + sig
	if _, err := s.Decode(forged); err == nil {
		t.Error("tampered payload accepted")
	}
	other := &Sessions{Secret: []byte("another-secret-another-secret-xx"), Now: s.Now}
	if _, err := other.Decode(v); err == nil {
		t.Error("cookie signed with another secret accepted")
	}

	now = now.Add(SessionTTL + time.Second)
	if _, err := s.Decode(v); err == nil {
		t.Error("expired session accepted")
	}
}

// fakeGoogle serves a token endpoint and a userinfo endpoint.
func fakeGoogle(t *testing.T, info map[string]any) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("code") != "good-code" || r.Form.Get("code_verifier") == "" {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
	})
	mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(info)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newTestGoogle(srv *httptest.Server) *Google {
	g := NewGoogle("id", "secret", "http://localhost/auth/google/callback", false)
	g.Config.Endpoint = oauth2.Endpoint{AuthURL: srv.URL + "/auth", TokenURL: srv.URL + "/token"}
	g.UserInfoURL = srv.URL + "/userinfo"
	return g
}

// runFlow starts the flow, then calls back with the given state and code.
func runFlow(t *testing.T, g *Google, state func(string) string, code string) (User, error) {
	t.Helper()
	start := httptest.NewRecorder()
	g.Start(start, httptest.NewRequest("GET", "/auth/google", nil))
	loc, _ := url.Parse(start.Header().Get("Location"))
	if loc.Query().Get("code_challenge") == "" {
		t.Fatal("missing PKCE challenge")
	}
	req := httptest.NewRequest("GET", "/auth/google/callback?"+url.Values{
		"state": {state(loc.Query().Get("state"))}, "code": {code},
	}.Encode(), nil)
	for _, c := range start.Result().Cookies() {
		req.AddCookie(c)
	}
	return g.Finish(httptest.NewRecorder(), req)
}

func same(s string) string { return s }

func TestGoogleFlow(t *testing.T) {
	srv := fakeGoogle(t, map[string]any{"email": "Dad@Example.com", "email_verified": true, "name": "Mario Rossi", "given_name": "Mario"})
	u, err := runFlow(t, newTestGoogle(srv), same, "good-code")
	if err != nil || u.Email != "dad@example.com" || u.Name != "Mario" {
		t.Fatalf("got %+v, %v", u, err)
	}
}

func TestGoogleFlowRejectsWrongState(t *testing.T) {
	srv := fakeGoogle(t, map[string]any{"email": "dad@example.com", "email_verified": true})
	_, err := runFlow(t, newTestGoogle(srv), func(string) string { return "forged" }, "good-code")
	if err != ErrStateMismatch {
		t.Fatalf("want ErrStateMismatch, got %v", err)
	}
}

func TestGoogleFlowRejectsUnverifiedEmail(t *testing.T) {
	srv := fakeGoogle(t, map[string]any{"email": "dad@example.com", "email_verified": false})
	if _, err := runFlow(t, newTestGoogle(srv), same, "good-code"); err != ErrUnverified {
		t.Fatalf("want ErrUnverified, got %v", err)
	}
}

func TestGoogleFlowRejectsBadCode(t *testing.T) {
	srv := fakeGoogle(t, map[string]any{"email": "dad@example.com", "email_verified": true})
	if _, err := runFlow(t, newTestGoogle(srv), same, "bad-code"); err == nil {
		t.Fatal("bad code accepted")
	}
}
