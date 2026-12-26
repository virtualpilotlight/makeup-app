package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	cookieName = "session"
	sessionAge = 30 * 24 * time.Hour
	iterations = 600_000 // slow on purpose, so stolen hashes are hard to guess
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_-]{3,30}$`)

type ctxKey struct{}

// userID is only valid inside handlers wrapped by signedIn.
func userID(r *http.Request) int64 { return r.Context().Value(ctxKey{}).(int64) }

func hashPassword(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iterations, 32)
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var c credentials
	if !decode(w, r, &c) {
		return c, false
	}
	c.Username = strings.ToLower(strings.TrimSpace(c.Username))
	return c, true
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("ALLOW_SIGNUPS") == "false" {
		http.Error(w, "sign ups are turned off", http.StatusForbidden)
		return
	}
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if !usernamePattern.MatchString(c.Username) || len(c.Password) < 8 || len(c.Password) > 128 {
		http.Error(w, "username: 3-30 letters, numbers, - or _. password: at least 8 characters", http.StatusBadRequest)
		return
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := hashPassword(c.Password, salt)
	if err != nil {
		fail(w, err)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback()
	// one sign up at a time, so only one account can be "first"
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(728)`); err != nil {
		fail(w, err)
		return
	}
	var id int64
	err = tx.QueryRow(`INSERT INTO users (username, password_salt, password_hash) VALUES ($1,$2,$3)
		ON CONFLICT (username) DO NOTHING RETURNING id`, c.Username, salt, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "that username is taken", http.StatusConflict)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	// the first account takes over whatever was saved before logins existed
	for _, q := range []string{
		`UPDATE products SET user_id=$1 WHERE user_id IS NULL`,
		`UPDATE looks SET user_id=$1 WHERE user_id IS NULL`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			fail(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, err)
		return
	}
	s.startSession(w, r, id, c.Username)
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	var id int64
	var salt, want []byte
	err := s.db.QueryRowContext(r.Context(),
		`SELECT id, password_salt, password_hash FROM users WHERE username=$1`, c.Username).Scan(&id, &salt, &want)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fail(w, err)
		return
	}
	// hash even for unknown names, so timing does not reveal who has an account
	if salt == nil {
		salt = make([]byte, 16)
	}
	got, err := hashPassword(c.Password, salt)
	if err != nil {
		fail(w, err)
		return
	}
	if subtle.ConstantTimeCompare(got, want) != 1 {
		http.Error(w, "wrong username or password", http.StatusUnauthorized)
		return
	}
	s.startSession(w, r, id, c.Username)
}

func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: os.Getenv("COOKIE_SECURE") == "true", // turn on once served over HTTPS
	}
}

// startSession stores only a hash of the token, never the token itself.
func (s *server) startSession(w http.ResponseWriter, r *http.Request, id int64, username string) {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	_, err := s.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE expires_at < now()`)
	if err == nil {
		_, err = s.db.ExecContext(r.Context(), `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1,$2,$3)`,
			hash[:], id, time.Now().Add(sessionAge))
	}
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, sessionCookie(token, int(sessionAge.Seconds())))
	writeJSON(w, http.StatusOK, map[string]string{"username": username})
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		hash := sha256.Sum256([]byte(c.Value))
		if _, err := s.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash=$1`, hash[:]); err != nil {
			fail(w, err)
			return
		}
	}
	http.SetCookie(w, sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	var name string
	if err := s.db.QueryRowContext(r.Context(), `SELECT username FROM users WHERE id=$1`, userID(r)).Scan(&name); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": name})
}

// signedIn rejects requests without a live session.
func (s *server) signedIn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			http.Error(w, "please log in", http.StatusUnauthorized)
			return
		}
		hash := sha256.Sum256([]byte(c.Value))
		var id int64
		err = s.db.QueryRowContext(r.Context(),
			`SELECT user_id FROM sessions WHERE token_hash=$1 AND expires_at > now()`, hash[:]).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "please log in", http.StatusUnauthorized)
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}
