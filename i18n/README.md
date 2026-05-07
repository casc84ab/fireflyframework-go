# `i18n`

> **Tier:** Foundational · **Status:** Full · **Java original:** Spring `MessageSource` · **.NET project:** `IStringLocalizer<T>`

## Overview

`i18n` provides **locale-aware message lookup** with `{name}`-style
placeholder substitution. The default `Bundle` stores
`map[locale]map[key]template`; a fallback locale is consulted when the
requested locale (or its language root, for region tags like `es-MX`)
has no entry.

`LocaleMiddleware` resolves the locale per request from the
`Accept-Language` header (q-value-aware) and stores it on the request
context.

## Quick start

```go
b := i18n.NewBundle("en")
b.Load("en", map[string]string{"hello": "Hello, {name}!"})
b.Load("es", map[string]string{"hello": "¡Hola, {name}!"})

mw := i18n.LocaleMiddleware(b)
mux.Handle("/greet", mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    loc := i18n.LocaleFrom(r.Context())
    fmt.Fprintln(w, b.T(loc, "hello", map[string]string{"name": "alice"}))
})))
```

`GET /greet` with `Accept-Language: es,en;q=0.5` → `¡Hola, alice!`
`GET /greet` with `Accept-Language: fr` → `Hello, alice!` (fallback)

## Region → language fallback

`b.T("es-MX", "hello", ...)` consults `es-mx` first, then `es`, then the
fallback locale. Region tags fall back to language tags automatically.

## Public surface

| Symbol                                     | Purpose                                                         |
|--------------------------------------------|-----------------------------------------------------------------|
| `NewBundle(fallback) *Bundle`              | Empty bundle with the given fallback locale                     |
| `Bundle.Add(locale, key, template)`        | Add one localised message                                       |
| `Bundle.Load(locale, src map)`             | Bulk-add                                                        |
| `Bundle.T(locale, key, args) string`       | Translate; falls back to `key` literal when no match            |
| `LocaleMiddleware(b)`                      | `func(http.Handler) http.Handler` — sets ctx locale per request |
| `WithLocale(ctx, locale)` / `LocaleFrom`   | Manual ctx propagation                                          |
| `PickLocale(header, fallback) string`      | Standalone Accept-Language picker                                |

## Testing

```bash
cd i18n
go test ./...
```

Covers placeholder substitution, region→language fallback, missing-key
literal pass-through, q-value-ranked Accept-Language picking, and the
middleware end-to-end.
