package api

import (
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed login.html
var passwordLoginHTML string

var passwordLoginTemplate = template.Must(template.New("login").Parse(passwordLoginHTML))

func (a *API) PasswordLogin(username, password string) http.Handler {
	expectedUser := sha256.Sum256([]byte(username))
	expectedPassword := sha256.Sum256([]byte(password))

	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.Method {
		case http.MethodGet, http.MethodHead:
			renderPasswordLogin(w, http.StatusOK, false)
		case http.MethodPost:
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid sign-in request", http.StatusBadRequest)
				return
			}

			submittedUser := sha256.Sum256([]byte(r.PostForm.Get("username")))
			submittedPassword := sha256.Sum256([]byte(r.PostForm.Get("password")))
			userMatch := subtle.ConstantTimeCompare(submittedUser[:], expectedUser[:])
			passwordMatch := subtle.ConstantTimeCompare(submittedPassword[:], expectedPassword[:])
			if userMatch&passwordMatch != 1 {
				renderPasswordLogin(w, http.StatusUnauthorized, true)
				return
			}
			a.startSession(w, r, username, nil)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
}

func renderPasswordLogin(w http.ResponseWriter, status int, failed bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.WriteHeader(status)
	if err := passwordLoginTemplate.Execute(w, failed); err != nil {
		log.Printf("Failed to render sign-in page: %v", err)
	}
}
