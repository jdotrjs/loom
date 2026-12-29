package loom

import (
	"errors"
	"net/http"

	"github.com/gorilla/securecookie"
)

type CookieVault struct {
	codex *securecookie.SecureCookie
}

func NewCookieVault(hashKey, blockKey []byte) *CookieVault {
	return &CookieVault{codex: securecookie.New(hashKey, blockKey)}
}

var ErrNoCookieFound = errors.New("No cookie found by name")

// finds the first cookie named name and decodes it into dest; if more
// than one cookie is found we use the first; if none are found returns
// ErrNoCookieFound.
//
// All attributes of dest must be supported by encoding/gob
func (cv *CookieVault) ReadCookieObj(r *http.Request, name string, dest any) error {
	cookies := r.CookiesNamed(name)
	if len(cookies) == 0 {
		return ErrNoCookieFound
	}
	return cv.codex.Decode(name, cookies[0].Value, dest)
}

// Returuns a new Cookie with the given name and the value. All other values
// for the cookie, e.g. Path, Secure, SameSite, are default
func (cv *CookieVault) EncodeCookie(name string, value any) (*http.Cookie, error) {
	cookie := &http.Cookie{Name: name}
	if encoded, err := cv.codex.Encode(name, value); err != nil {
		return nil, err
	} else {
		cookie.Value = encoded
	}
	return cookie, nil
}
