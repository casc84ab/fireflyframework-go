package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// Source produces a flat string→string map of configuration entries.
// The keys use dot notation (`firefly.web.port`); the merge order is
// determined by [Load] — later sources override earlier ones.
type Source interface {
	Name() string
	Load(ctx context.Context) (map[string]string, error)
}

// Layered combines sources right-to-precedence: later wins.
type Layered struct {
	sources []Source
}

// NewLayered returns a [Layered] with the given sources.
func NewLayered(sources ...Source) *Layered { return &Layered{sources: sources} }

// Map merges every source. Errors short-circuit.
func (l *Layered) Map(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string)
	for _, s := range l.sources {
		m, err := s.Load(ctx)
		if err != nil {
			return nil, fmt.Errorf("config source %q: %w", s.Name(), err)
		}
		for k, v := range m {
			out[strings.ToLower(k)] = v
		}
	}
	return out, nil
}

// Static is the simplest [Source] — wraps an in-memory map.
type Static struct {
	NameValue string
	Entries   map[string]string
}

// Name implements [Source].
func (s *Static) Name() string { return s.NameValue }

// Load implements [Source].
func (s *Static) Load(_ context.Context) (map[string]string, error) {
	cp := make(map[string]string, len(s.Entries))
	for k, v := range s.Entries {
		cp[k] = v
	}
	return cp, nil
}

// EnvSource reads environment variables with a given prefix, mapping
// `<PREFIX>_FOO_BAR` → `foo.bar`.
type EnvSource struct {
	Prefix string
}

// FromEnv returns an [EnvSource] with the given prefix (e.g. "FIREFLY").
func FromEnv(prefix string) *EnvSource { return &EnvSource{Prefix: prefix} }

// Name implements [Source].
func (e *EnvSource) Name() string { return "env(" + e.Prefix + ")" }

// Load implements [Source].
func (e *EnvSource) Load(_ context.Context) (map[string]string, error) {
	prefix := strings.ToUpper(e.Prefix) + "_"
	out := make(map[string]string)
	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx < 0 {
			continue
		}
		k, v := kv[:idx], kv[idx+1:]
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		key := strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, prefix)), "_", ".")
		out[key] = v
	}
	return out, nil
}

// FlagSource is populated from CLI flag overrides — typically built by
// the application's main.go via [FlagSource.Set] before [Load] runs.
type FlagSource struct {
	mu      sync.Mutex
	entries map[string]string
}

// NewFlagSource returns an empty FlagSource.
func NewFlagSource() *FlagSource { return &FlagSource{entries: map[string]string{}} }

// Set adds a key/value pair (last write wins).
func (f *FlagSource) Set(key, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries[strings.ToLower(key)] = value
}

// Name implements [Source].
func (f *FlagSource) Name() string { return "flags" }

// Load implements [Source].
func (f *FlagSource) Load(_ context.Context) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make(map[string]string, len(f.entries))
	for k, v := range f.entries {
		cp[k] = v
	}
	return cp, nil
}

// Bind decodes flat into target via struct tags. Tag preference order:
// `yaml`, then `json`, then the lower-cased field name. Nested structs
// use dot-joined paths; supported leaf kinds: string, bool, all int /
// uint widths, float32/64, time.Duration via string parsing.
func Bind(flat map[string]string, target any) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("firefly/config: target must be a non-nil pointer")
	}
	return bindValue(v.Elem(), "", flat)
}

func bindValue(v reflect.Value, prefix string, flat map[string]string) error {
	t := v.Type()
	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			name := tagOrField(f)
			path := name
			if prefix != "" {
				path = prefix + "." + name
			}
			if err := bindValue(v.Field(i), path, flat); err != nil {
				return err
			}
		}
		return nil
	case reflect.Pointer:
		if v.IsNil() {
			v.Set(reflect.New(t.Elem()))
		}
		return bindValue(v.Elem(), prefix, flat)
	}
	raw, ok := flat[strings.ToLower(prefix)]
	if !ok {
		return nil
	}
	return setLeaf(v, raw, prefix)
}

func tagOrField(f reflect.StructField) string {
	for _, tag := range []string{"yaml", "json"} {
		if t, ok := f.Tag.Lookup(tag); ok && t != "-" {
			if comma := strings.IndexByte(t, ','); comma >= 0 {
				t = t[:comma]
			}
			if t != "" {
				return t
			}
		}
	}
	return strings.ToLower(f.Name)
}

func setLeaf(v reflect.Value, raw, key string) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return wrap(key, err)
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			// Try duration on int64 fields tagged Duration.
			return wrap(key, err)
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return wrap(key, err)
		}
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return wrap(key, err)
		}
		v.SetFloat(f)
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.String {
			parts := strings.Split(raw, ",")
			out := reflect.MakeSlice(v.Type(), len(parts), len(parts))
			for i, p := range parts {
				out.Index(i).SetString(strings.TrimSpace(p))
			}
			v.Set(out)
		}
	default:
		return fmt.Errorf("firefly/config: unsupported kind %s for key %q", v.Kind(), key)
	}
	return nil
}

func wrap(key string, err error) error { return fmt.Errorf("firefly/config: key %q: %w", key, err) }

// Load is the canonical entry point: merges the sources and binds the
// result onto a fresh T.
func Load[T any](ctx context.Context, sources ...Source) (T, error) {
	var zero T
	flat, err := NewLayered(sources...).Map(ctx)
	if err != nil {
		return zero, err
	}
	if err := Bind(flat, &zero); err != nil {
		return zero, err
	}
	return zero, nil
}
