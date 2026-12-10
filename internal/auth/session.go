package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// SessionCookie is the name of the cookie that holds the signed session.
const SessionCookie = "hermes_session"

// SessionTTL is how long a sign-in lasts. Long on purpose: the main user
// shouldn't have to sign in again every week.
const SessionTTL = 90 * 24 * time.Hour

// User is the signed-in family member.
type User struct {
	Email string `json:"e"`
	Name  string `json:"n"`
}

type payload struct {
	User
	Expires int64 `json:"x"`
}

var ErrBadSession = errors.New("invalid or expired session")

// Sessions signs and verifies session cookies with HMAC-SHA256.
// The cookie holds only the email, display name and expiry.
type Sessions struct {
	Secret []byte
	Secure bool // set the Secure flag (true when served over https)
	Now    func() time.Time
}

func (s *Sessions) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Sessions) sign(data string) string {
	m := hmac.New(sha256.New, s.Secret)
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Encode returns the cookie value for u.
func (s *Sessions) Encode(u User) (string, error) {
	b, err := json.Marshal(payload{User: u, Expires: s.now().Add(SessionTTL).Unix()})
	if err != nil {
		return "", err
	}
	data := base64.RawURLEncoding.EncodeToString(b)
	return data + "." + s.sign(data), nil
}

// Decode verifies a cookie value and returns its user.
func (s *Sessions) Decode(value string) (User, error) {
	data, sig, ok := strings.Cut(value, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(data))) {
		return User{}, ErrBadSession
	}
	b, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		return User{}, ErrBadSession
	}
	var p payload
	if err := json.Unmarshal(b, &p); err != nil || p.Email == "" || s.now().Unix() >= p.Expires {
		return User{}, ErrBadSession
	}
	return p.User, nil
}

// Set writes the session cookie for u.
func (s *Sessions) Set(w http.ResponseWriter, u User) error {
	v, err := s.Encode(u)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: v, Path: "/", MaxAge: int(SessionTTL.Seconds()),
		HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// Clear removes the session cookie.
func (s *Sessions) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteLaxMode,
	})
}

// FromRequest returns the user in the request's session cookie, if any.
func (s *Sessions) FromRequest(r *http.Request) (User, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return User{}, false
	}
	u, err := s.Decode(c.Value)
	return u, err == nil
}
