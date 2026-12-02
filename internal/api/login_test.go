package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/t0ggl/andvari/internal/auth"
)

func TestPasswordLogin(t *testing.T) {
	api, ws, _, sessions, tmpDir := setupTestAPI(t)
	defer os.RemoveAll(tmpDir)
	defer ws.Close()

	handler := api.PasswordLogin("alice", "local secret")
	for _, tc := range []struct {
		name, method, username, password, origin string
		status                                   int
	}{
		{name: "form", method: http.MethodGet, status: http.StatusOK},
		{"wrong username", http.MethodPost, "bob", "local secret", "", http.StatusUnauthorized},
		{"wrong password", http.MethodPost, "alice", "wrong", "", http.StatusUnauthorized},
		{"cross-origin form", http.MethodPost, "alice", "local secret", "https://other.example", http.StatusForbidden},
		{"valid", http.MethodPost, "alice", "local secret", "https://andvari.example", http.StatusSeeOther},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := url.Values{"username": {tc.username}, "password": {tc.password}}
			req := httptest.NewRequest(tc.method, "https://andvari.example/auth/login", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			res := w.Result()
			defer res.Body.Close()
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.status)
			}
			cookies := res.Cookies()
			if tc.status != http.StatusSeeOther {
				if len(cookies) != 0 {
					t.Fatal("unexpected cookie before successful sign-in")
				}
				return
			}

			if len(cookies) != 1 || cookies[0].Name != auth.SessionCookieName || !cookies[0].Secure || !cookies[0].HttpOnly || res.Header.Get("Location") != "/" {
				t.Fatal("successful sign-in did not set a secure session cookie and redirect to the dashboard")
			}
			session, err := sessions.DecodeCookieValue(cookies[0].Value)
			if err != nil {
				t.Fatal(err)
			}
			if session.Username != "alice" || len(session.Groups) != 0 || session.FlashToken == "" {
				t.Fatal("expected a non-admin session and first-login WebDAV token for alice")
			}
		})
	}
}
