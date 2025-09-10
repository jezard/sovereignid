package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// GET /oauth2/authorize
func Authorize(w http.ResponseWriter, r *http.Request) {
	// Normally: validate client_id, redirect_uri, etc.
	// For MVP: simulate a login success
	code := "abc123" // TODO: generate real auth code
	state := r.URL.Query().Get("state")
	redirect := r.URL.Query().Get("redirect_uri")
	http.Redirect(w, r, fmt.Sprintf("%s?code=%s&state=%s", redirect, code, state), http.StatusFound)
}

// POST /oauth2/token
func Token(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{
		"access_token":  "example-access-token",
		"id_token":      "example-id-token",
		"refresh_token": "example-refresh-token",
		"token_type":    "Bearer",
		"expires_in":    3600,
	}
	json.NewEncoder(w).Encode(resp)
}

// GET /oauth2/userinfo
func UserInfo(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{
		"sub":   "42",
		"email": "jeremy@example.com",
		"name":  "Jeremy Summers",
		"role":  "admin",
	}
	json.NewEncoder(w).Encode(resp)
}

// Minimal login flow (placeholder)
func LoginPage(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    fmt.Fprint(w, `
        <!DOCTYPE html>
        <html>
        <head><title>Login</title></head>
        <body>
            <form action='/login/submit' method='POST'>
                <input name='username' placeholder='Username'>
                <input name='password' type='password' placeholder='Password'>
                <button type='submit'>Login</button>
            </form>
        </body>
        </html>
    `)
}

func LoginSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := r.Form.Get("username")
	// TODO: validate password with bcrypt
	w.Write([]byte(fmt.Sprintf("Welcome, %s!", username)))
}