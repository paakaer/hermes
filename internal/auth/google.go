package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	stateCookie    = "hermes_oauth_state"
	verifierCookie = "hermes_oauth_verifier"
	// GoogleUserInfoURL is Google's OpenID Connect userinfo endpoint.
	GoogleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

var (
	ErrStateMismatch = errors.New("oauth state mismatch")
	ErrUnverified    = errors.New("google email not verified")
)

// Google runs the "Sign in with Google" authorization-code flow with PKCE.
type Google struct {
	Config      *oauth2.Config
	UserInfoURL string // defaults to GoogleUserInfoURL; overridden in tests
	Secure      bool
}

// NewGoogle builds the OAuth client. redirectURL is
// https://<your-domain>/auth/google/callback.
func NewGoogle(clientID, clientSecret, redirectURL string, secure bool) *Google {
	return &Google{
		Config: &oauth2.Config{
			ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
			Endpoint: google.Endpoint,
			Scopes:   []string{"openid", "email", "profile"},
		},
		UserInfoURL: GoogleUserInfoURL,
		Secure:      secure,
	}
}

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (g *Google) tempCookie(name, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: name, Value: value, Path: "/auth/google", MaxAge: maxAge,
		HttpOnly: true, Secure: g.Secure, SameSite: http.SameSiteLaxMode,
	}
}

// Start redirects the browser to Google's consent screen.
func (g *Google) Start(w http.ResponseWriter, r *http.Request) {
	state, verifier := randomToken(), oauth2.GenerateVerifier()
	ttl := int((10 * time.Minute).Seconds())
	http.SetCookie(w, g.tempCookie(stateCookie, state, ttl))
	http.SetCookie(w, g.tempCookie(verifierCookie, verifier, ttl))
	url := g.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account"))
	http.Redirect(w, r, url, http.StatusFound)
}

// Finish handles Google's redirect back and returns the verified user.
// It does not check the allowlist; the caller does.
func (g *Google) Finish(w http.ResponseWriter, r *http.Request) (User, error) {
	state, err1 := r.Cookie(stateCookie)
	verifier, err2 := r.Cookie(verifierCookie)
	http.SetCookie(w, g.tempCookie(stateCookie, "", -1))
	http.SetCookie(w, g.tempCookie(verifierCookie, "", -1))
	if err1 != nil || err2 != nil || state.Value == "" || r.URL.Query().Get("state") != state.Value {
		return User{}, ErrStateMismatch
	}
	if e := r.URL.Query().Get("error"); e != "" {
		return User{}, fmt.Errorf("google: %s", e)
	}
	tok, err := g.Config.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(verifier.Value))
	if err != nil {
		return User{}, fmt.Errorf("exchange: %w", err)
	}
	return g.userInfo(r.Context(), tok)
}

func (g *Google) userInfo(ctx context.Context, tok *oauth2.Token) (User, error) {
	url := g.UserInfoURL
	if url == "" {
		url = GoogleUserInfoURL
	}
	res, err := g.Config.Client(ctx, tok).Get(url)
	if err != nil {
		return User{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return User{}, fmt.Errorf("userinfo: %s", res.Status)
	}
	var info struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		GivenName     string `json:"given_name"`
	}
	if err := json.NewDecoder(res.Body).Decode(&info); err != nil {
		return User{}, err
	}
	if info.Email == "" || !info.EmailVerified {
		return User{}, ErrUnverified
	}
	name := info.GivenName
	if name == "" {
		name = info.Name
	}
	return User{Email: normalize(info.Email), Name: name}, nil
}
