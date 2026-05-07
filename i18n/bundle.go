package i18n

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Bundle is the canonical message store: locale → key → template.
type Bundle struct {
	mu       sync.RWMutex
	messages map[string]map[string]string
	fallback string
}

// NewBundle returns an empty Bundle with the given fallback locale.
func NewBundle(fallback string) *Bundle {
	return &Bundle{messages: map[string]map[string]string{}, fallback: fallback}
}

// Add adds (or overwrites) a single localised message.
func (b *Bundle) Add(locale, key, template string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	loc := strings.ToLower(locale)
	if _, ok := b.messages[loc]; !ok {
		b.messages[loc] = map[string]string{}
	}
	b.messages[loc][key] = template
}

// Load merges every entry from src into the bundle.
func (b *Bundle) Load(locale string, src map[string]string) {
	for k, v := range src {
		b.Add(locale, k, v)
	}
}

// T (translate) returns the message for key in locale, falling back to
// the bundle's fallback locale, or returning key if neither matches.
// args is a map of `{name}` substitutions.
func (b *Bundle) T(locale, key string, args map[string]string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	candidates := append(localeChain(locale), b.fallback)
	for _, l := range candidates {
		if msgs, ok := b.messages[l]; ok {
			if tmpl, ok := msgs[key]; ok {
				return interpolate(tmpl, args)
			}
		}
	}
	return key
}

func interpolate(tmpl string, args map[string]string) string {
	if !strings.Contains(tmpl, "{") {
		return tmpl
	}
	out := tmpl
	for k, v := range args {
		out = strings.ReplaceAll(out, "{"+k+"}", v)
	}
	return out
}

func localeChain(loc string) []string {
	loc = strings.ToLower(loc)
	out := []string{loc}
	if i := strings.IndexByte(loc, '-'); i > 0 {
		out = append(out, loc[:i])
	}
	return out
}

type ctxKey struct{}

var localeKey ctxKey

// WithLocale returns a child context carrying locale.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey, locale)
}

// LocaleFrom retrieves the locale from ctx. Returns "" when absent.
func LocaleFrom(ctx context.Context) string {
	v, _ := ctx.Value(localeKey).(string)
	return v
}

// LocaleMiddleware extracts the highest-quality locale from the
// `Accept-Language` header and stores it on the request context. If no
// header is present, the bundle's fallback locale is used.
func LocaleMiddleware(b *Bundle) func(http.Handler) http.Handler {
	fallback := b.fallback
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			loc := PickLocale(r.Header.Get("Accept-Language"), fallback)
			next.ServeHTTP(w, r.WithContext(WithLocale(r.Context(), loc)))
		})
	}
}

type langTag struct {
	tag string
	q   float64
}

// PickLocale parses an Accept-Language header and returns the
// highest-quality language tag, falling back if absent.
func PickLocale(header, fallback string) string {
	if header == "" {
		return fallback
	}
	var tags []langTag
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tag, q := part, 1.0
		if i := strings.Index(part, ";q="); i >= 0 {
			tag = part[:i]
			if v, err := strconv.ParseFloat(part[i+3:], 64); err == nil {
				q = v
			}
		}
		tags = append(tags, langTag{tag: strings.ToLower(strings.TrimSpace(tag)), q: q})
	}
	sort.SliceStable(tags, func(i, j int) bool { return tags[i].q > tags[j].q })
	if len(tags) == 0 {
		return fallback
	}
	return tags[0].tag
}
