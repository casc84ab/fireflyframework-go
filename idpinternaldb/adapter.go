package idpinternaldb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/fireflyframework/fireflyframework-go/idp"

	"golang.org/x/crypto/bcrypt"
)

// Config tunes [Adapter].
type Config struct {
	JWTSecret []byte
	TokenTTL  time.Duration
	Issuer    string
}

// DefaultConfig returns a 1-hour token TTL config — callers must supply JWTSecret.
func DefaultConfig() Config { return Config{TokenTTL: time.Hour, Issuer: "firefly-internal-db"} }

// Adapter is the in-memory IDP implementation.
type Adapter struct {
	cfg   Config
	mu    sync.RWMutex
	users map[string]*record // by ID
	byUN  map[string]string  // username → ID
}

type record struct {
	user idp.User
	hash []byte
}

// New returns a fresh Adapter.
func New(cfg Config) *Adapter {
	if cfg.TokenTTL <= 0 {
		cfg.TokenTTL = time.Hour
	}
	return &Adapter{cfg: cfg, users: make(map[string]*record), byUN: make(map[string]string)}
}

// Name implements [idp.Adapter].
func (a *Adapter) Name() string { return "internal-db" }

// CreateUser adds a user with a bcrypt-hashed password.
func (a *Adapter) CreateUser(_ context.Context, u idp.User, password string) (idp.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return idp.User{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if u.ID == "" {
		u.ID = u.Username
	}
	if _, dup := a.users[u.ID]; dup {
		return idp.User{}, fmt.Errorf("idp/internal-db: id %q already exists", u.ID)
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	a.users[u.ID] = &record{user: u, hash: hash}
	a.byUN[u.Username] = u.ID
	return u, nil
}

// GetUser implements [idp.Adapter].
func (a *Adapter) GetUser(_ context.Context, id string) (idp.User, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	r, ok := a.users[id]
	if !ok {
		return idp.User{}, idp.ErrUserNotFound
	}
	return r.user, nil
}

// UpdateUser implements [idp.Adapter].
func (a *Adapter) UpdateUser(_ context.Context, u idp.User) (idp.User, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.users[u.ID]
	if !ok {
		return idp.User{}, idp.ErrUserNotFound
	}
	r.user = u
	return u, nil
}

// DeleteUser implements [idp.Adapter].
func (a *Adapter) DeleteUser(_ context.Context, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.users[id]
	if !ok {
		return idp.ErrUserNotFound
	}
	delete(a.byUN, r.user.Username)
	delete(a.users, id)
	return nil
}

// Login implements [idp.Adapter].
func (a *Adapter) Login(_ context.Context, username, password string) (idp.Token, error) {
	a.mu.RLock()
	id, ok := a.byUN[username]
	if !ok {
		a.mu.RUnlock()
		return idp.Token{}, idp.ErrInvalidCredentials
	}
	r := a.users[id]
	a.mu.RUnlock()
	if err := bcrypt.CompareHashAndPassword(r.hash, []byte(password)); err != nil {
		return idp.Token{}, idp.ErrInvalidCredentials
	}
	return a.mintToken(r.user)
}

// Refresh implements [idp.Adapter].
func (a *Adapter) Refresh(_ context.Context, refreshToken string) (idp.Token, error) {
	claims, err := a.verify(refreshToken)
	if err != nil {
		return idp.Token{}, err
	}
	id, _ := claims["sub"].(string)
	a.mu.RLock()
	r, ok := a.users[id]
	a.mu.RUnlock()
	if !ok {
		return idp.Token{}, idp.ErrUserNotFound
	}
	return a.mintToken(r.user)
}

// Validate implements [idp.Adapter].
func (a *Adapter) Validate(_ context.Context, accessToken string) (idp.User, error) {
	claims, err := a.verify(accessToken)
	if err != nil {
		return idp.User{}, err
	}
	id, _ := claims["sub"].(string)
	a.mu.RLock()
	defer a.mu.RUnlock()
	r, ok := a.users[id]
	if !ok {
		return idp.User{}, idp.ErrUserNotFound
	}
	return r.user, nil
}

// mintToken builds an HS256 JWT.
func (a *Adapter) mintToken(u idp.User) (idp.Token, error) {
	now := time.Now().UTC()
	claims := map[string]any{
		"iss": a.cfg.Issuer,
		"sub": u.ID,
		"un":  u.Username,
		"iat": now.Unix(),
		"exp": now.Add(a.cfg.TokenTTL).Unix(),
	}
	if len(u.Roles) > 0 {
		claims["roles"] = u.Roles
	}
	jwt, err := a.sign(claims)
	if err != nil {
		return idp.Token{}, err
	}
	return idp.Token{
		AccessToken:  jwt,
		TokenType:    "Bearer",
		ExpiresIn:    int64(a.cfg.TokenTTL.Seconds()),
		RefreshToken: jwt, // symmetric — production adapters issue distinct tokens.
		IssuedAt:     now,
	}, nil
}

// sign builds a JWT (HS256) without external deps.
func (a *Adapter) sign(claims map[string]any) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	hb, _ := json.Marshal(header)
	cb, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	hp := base64.RawURLEncoding.EncodeToString(hb)
	cp := base64.RawURLEncoding.EncodeToString(cb)
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte(hp + "." + cp))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return hp + "." + cp + "." + sig, nil
}

// verify checks a JWT (HS256) and returns the claims map.
func (a *Adapter) verify(token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("idp/internal-db: malformed jwt")
	}
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(parts[2])) {
		return nil, errors.New("idp/internal-db: bad signature")
	}
	cb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var claims map[string]any
	if err := json.Unmarshal(cb, &claims); err != nil {
		return nil, err
	}
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return nil, errors.New("idp/internal-db: token expired")
		}
	}
	return claims, nil
}
