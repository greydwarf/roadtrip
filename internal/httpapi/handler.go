package httpapi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"roadtrip/internal/db"
)

type Handler struct {
	db                                               *sql.DB
	queries                                          *db.Queries
	healthCheck                                      func(context.Context) error
	googleClientID, googleClientSecret, publicOrigin string
	client                                           *http.Client
}

func NewHandler(check func(context.Context) error) http.Handler {
	h := &Handler{healthCheck: check, client: &http.Client{Timeout: 10 * time.Second}}
	return h.routes()
}

func NewAppHandler(database *sql.DB, clientID, clientSecret, publicOrigin string) http.Handler {
	h := &Handler{db: database, queries: db.New(database), googleClientID: clientID, googleClientSecret: clientSecret, publicOrigin: strings.TrimRight(publicOrigin, "/"), client: &http.Client{Timeout: 10 * time.Second}}
	return h.routes()
}

func (h *Handler) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/auth/google", h.googleStart)
	mux.HandleFunc("GET /api/auth/google/callback", h.googleCallback)
	mux.HandleFunc("GET /api/me", h.me)
	mux.HandleFunc("POST /api/auth/logout", h.logout)
	mux.HandleFunc("GET /api/trips", h.trips)
	mux.HandleFunc("POST /api/trips", h.createTrip)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	var err error
	if h.healthCheck != nil {
		err = h.healthCheck(r.Context())
	} else {
		_, err = h.queries.HealthCheck(r.Context())
	}
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"status":"unavailable"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
func (h *Handler) googleStart(w http.ResponseWriter, r *http.Request) {
	if h.googleClientID == "" || h.googleClientSecret == "" {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}
	state := randomToken()
	http.SetCookie(w, &http.Cookie{Name: "oauth_state", Value: state, Path: "/api/auth/google/callback", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	q := url.Values{"client_id": {h.googleClientID}, "redirect_uri": {h.publicOrigin + "/api/auth/google/callback"}, "response_type": {"code"}, "scope": {"openid email profile"}, "state": {state}, "prompt": {"select_account"}}
	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusFound)
}
func (h *Handler) googleCallback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value == "" || cookie.Value != r.URL.Query().Get("state") {
		http.Error(w, "invalid sign-in state", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "oauth_state", Value: "", Path: "/api/auth/google/callback", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	if r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, "/?signin=failed", http.StatusSeeOther)
		return
	}
	form := url.Values{"code": {r.URL.Query().Get("code")}, "client_id": {h.googleClientID}, "client_secret": {h.googleClientSecret}, "redirect_uri": {h.publicOrigin + "/api/auth/google/callback"}, "grant_type": {"authorization_code"}}
	resp, err := h.client.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		http.Error(w, "sign-in failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var tokens struct {
		IDToken string `json:"id_token"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tokens) != nil || tokens.IDToken == "" {
		http.Error(w, "sign-in failed", http.StatusBadGateway)
		return
	}
	identity, err := h.verifyIdentity(r.Context(), tokens.IDToken)
	if err != nil {
		http.Error(w, "sign-in failed", http.StatusUnauthorized)
		return
	}
	err = h.queries.UpsertUser(r.Context(), db.UpsertUserParams{GoogleSub: identity.Sub, Email: identity.Email, DisplayName: identity.Name})
	if err != nil {
		http.Error(w, "could not save account", http.StatusInternalServerError)
		return
	}
	sid := randomToken()
	expiresAt := time.Now().Add(30 * 24 * time.Hour).Unix()
	err = h.queries.CreateSession(r.Context(), db.CreateSessionParams{ID: sid, UserGoogleSub: identity.Sub, ExpiresAt: expiresAt})
	if err != nil {
		http.Error(w, "could not start session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "roadtrip_session", Value: sid, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, Expires: time.Now().Add(30 * 24 * time.Hour)})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type googleIdentity struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Aud           string `json:"aud"`
	Iss           string `json:"iss"`
	Exp           int64  `json:"exp,string"`
	EmailVerified bool   `json:"email_verified"`
}

func (h *Handler) verifyIdentity(ctx context.Context, token string) (googleIdentity, error) {
	var id googleIdentity
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(token), nil)
	resp, err := h.client.Do(req)
	if err != nil {
		return id, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return id, errors.New("invalid identity token")
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&id)
	if err != nil || id.Sub == "" || id.Aud != h.googleClientID || (id.Iss != "https://accounts.google.com" && id.Iss != "accounts.google.com") || id.Exp < time.Now().Unix() || !id.EmailVerified {
		return id, errors.New("invalid identity claims")
	}
	return id, nil
}

type user struct{ Sub, Email, Name string }

func (h *Handler) currentUser(r *http.Request) (user, error) {
	c, e := r.Cookie("roadtrip_session")
	if e != nil {
		return user{}, e
	}
	result, e := h.queries.GetCurrentUser(r.Context(), db.GetCurrentUserParams{SessionID: c.Value, NowUnix: time.Now().Unix()})
	return user{Sub: result.GoogleSub, Email: result.Email, Name: result.DisplayName}, e
}
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	u, e := h.currentUser(r)
	if e != nil {
		writeJSON(w, 401, map[string]string{"error": "sign in required"})
		return
	}
	writeJSON(w, 200, map[string]any{"user": map[string]string{"email": u.Email, "name": u.Name}})
}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, e := r.Cookie("roadtrip_session"); e == nil {
		_ = h.queries.DeleteSession(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "roadtrip_session", Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) trips(w http.ResponseWriter, r *http.Request) {
	u, e := h.currentUser(r)
	if e != nil {
		writeJSON(w, 401, map[string]string{"error": "sign in required"})
		return
	}
	rows, e := h.queries.ListTrips(r.Context(), u.Sub)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load trips"})
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, trip := range rows {
		items = append(items, map[string]any{"id": trip.ID, "name": trip.Name, "createdAt": trip.CreatedAt})
	}
	writeJSON(w, 200, map[string]any{"trips": items})
}
func (h *Handler) createTrip(w http.ResponseWriter, r *http.Request) {
	u, e := h.currentUser(r)
	if e != nil {
		writeJSON(w, 401, map[string]string{"error": "sign in required"})
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len([]rune(input.Name)) > 100 {
		writeJSON(w, 400, map[string]string{"error": "trip name must be 1 to 100 characters"})
		return
	}
	id := randomToken()
	tx, e := h.db.BeginTx(r.Context(), nil)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create trip"})
		return
	}
	defer tx.Rollback()
	tripQueries := h.queries.WithTx(tx)
	if e = tripQueries.CreateTrip(r.Context(), db.CreateTripParams{ID: id, Name: input.Name, CreatorGoogleSub: u.Sub}); e == nil {
		e = tripQueries.CreateParticipant(r.Context(), db.CreateParticipantParams{TripID: id, UserGoogleSub: u.Sub})
	}
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create trip"})
		return
	}
	if e = tx.Commit(); e != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create trip"})
		return
	}
	writeJSON(w, 201, map[string]any{"trip": map[string]string{"id": id, "name": input.Name}})
}
func randomToken() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
