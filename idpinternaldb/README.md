# `idpinternaldb`

> **Tier:** Adapter · **Status:** Full · **Java original:** `firefly-idp-internal-db` · **.NET project:** `FireflyFramework.Idp.InternalDb`

## Overview

`idpinternaldb` is a self-contained `idp.Adapter` implementation
backed by an in-process user store with **bcrypt-hashed passwords**
and **HMAC-SHA256-signed JWT** access / refresh tokens. Suitable for:

* Development and integration tests.
* Small standalone services that don't need an external IDP.
* The default IDP wiring of the Orders sample.

For production deployments against Keycloak / Azure AD / AWS Cognito,
swap in the corresponding adapter — the calling code (e.g. the
`security.BearerMiddleware` verifier) doesn't change.

## Configuration

```go
type Config struct {
    JWTSecret []byte         // required — used to sign and verify tokens
    TokenTTL  time.Duration  // defaults to 1 h
    Issuer    string         // surfaced in the iss claim
}
func DefaultConfig() Config
```

## Token shape

JWT header: `{"alg":"HS256","typ":"JWT"}`. Claims:

```json
{
  "iss": "firefly-internal-db",
  "sub": "<user-id>",
  "un":  "<username>",
  "iat": 1700000000,
  "exp": 1700003600,
  "roles": ["USER", "ADMIN"]
}
```

The refresh token is currently the same value as the access token —
adequate for in-process testing; production deployments should use
the proper IDP modules with distinct refresh-token semantics.

## Public surface

```go
type Adapter struct{ ... }
func New(cfg Config) *Adapter

// Implements every idp.Adapter method:
func (*Adapter) Name() string
func (*Adapter) Login(ctx, username, password) (idp.Token, error)
func (*Adapter) Refresh(ctx, refreshToken) (idp.Token, error)
func (*Adapter) Validate(ctx, accessToken) (idp.User, error)
func (*Adapter) GetUser(ctx, id) (idp.User, error)
func (*Adapter) CreateUser(ctx, u idp.User, password) (idp.User, error)
func (*Adapter) UpdateUser(ctx, u idp.User) (idp.User, error)
func (*Adapter) DeleteUser(ctx, id) error
```

`Login` returns `idp.ErrInvalidCredentials` on bad password / unknown
user. `Validate` returns `idp.ErrUserNotFound` if the token verifies
but the user has since been deleted.

## Quick start

```go
import (
    "context"
    "time"
    "github.com/fireflyframework/fireflyframework-go/idp"
    "github.com/fireflyframework/fireflyframework-go/idpinternaldb"
)

a := idpinternaldb.New(idpinternaldb.Config{
    JWTSecret: []byte("super-secret-please-rotate"),
    TokenTTL:  time.Hour,
    Issuer:    "orders-service",
})

_, _ = a.CreateUser(ctx, idp.User{Username: "alice", Email: "alice@example.com", Roles: []string{"USER"}, Enabled: true}, "Hunter-2-pass!")
tok, _ := a.Login(ctx, "alice", "Hunter-2-pass!")
user, _ := a.Validate(ctx, tok.AccessToken)
```

## Testing

```bash
cd idpinternaldb
go test ./...
```

Covers create + login + validate + refresh + delete lifecycle, bad
credentials, deleted-user post-validation, and a compile-time port
assertion (`var _ idp.Adapter = New(Config{})`).
