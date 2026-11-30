// fakeidp is a minimal GitLab-compatible OAuth2 provider for the ecosystem
// smoke test: authorization code with PKCE (S256), token exchange and
// /api/v4/user. POST /next-user {"id":..,"email":..,"confirmed":bool} picks
// who logs in next.
//
// Usage: go run ./scripts/testdata/fakeidp 127.0.0.1:PORT
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
)

type user struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Confirmed bool   `json:"confirmed"`
}

type grant struct {
	challenge, redirect string
	u                   user
}

var (
	mu     sync.Mutex
	next   = user{ID: 1, Name: "Nadie", Email: "nadie@example.org", Confirmed: true}
	codes  = map[string]grant{}
	tokens = map[string]user{}
	seq    int
)

func main() {
	http.HandleFunc("/next-user", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewDecoder(r.Body).Decode(&next)
		w.WriteHeader(204)
	})
	http.HandleFunc("/oauth/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
			http.Error(w, "PKCE required", 400)
			return
		}
		mu.Lock()
		seq++
		code := "code-" + string(rune('a'+seq%26)) + base64.RawURLEncoding.EncodeToString([]byte{byte(seq)})
		codes[code] = grant{challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri"), u: next}
		mu.Unlock()
		back, _ := url.Parse(q.Get("redirect_uri"))
		v := back.Query()
		v.Set("code", code)
		v.Set("state", q.Get("state"))
		back.RawQuery = v.Encode()
		http.Redirect(w, r, back.String(), http.StatusFound)
	})
	http.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		g, ok := codes[r.Form.Get("code")]
		delete(codes, r.Form.Get("code"))
		mu.Unlock()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge || r.Form.Get("redirect_uri") != g.redirect {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		mu.Lock()
		seq++
		tok := "tok-" + base64.RawURLEncoding.EncodeToString([]byte{byte(seq), byte(seq >> 8)})
		tokens[tok] = g.u
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": tok, "token_type": "bearer"})
	})
	http.HandleFunc("/api/v4/user", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		u, ok := tokens[r.Header.Get("Authorization")[len("Bearer "):]]
		mu.Unlock()
		if !ok {
			w.WriteHeader(401)
			return
		}
		var confirmed any
		if u.Confirmed {
			confirmed = "2026-01-01T00:00:00Z"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "confirmed_at": confirmed})
	})
	addr := "127.0.0.1:58080"
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}
	log.Printf("fake gitlab on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
