package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// ActiveProfile reads the currently active configuration profile from
// the FIREFLY_PROFILE environment variable, falling back to fallback.
//
// Profile names are case-insensitive; the canonical set across the
// platform is: dev, test, staging, prod.
func ActiveProfile(fallback string) string {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("FIREFLY_PROFILE"))); v != "" {
		return v
	}
	return fallback
}

// ProfileSources returns the canonical set of YAML sources for an
// application named appName under dir, picking up the base file and
// the profile-specific override.
//
//	dir/application.yaml         (always loaded if present)
//	dir/application-{profile}.yaml (loaded after base, overrides)
//
// Both files are tolerated absent — services that hard-code their
// configuration in Go can omit YAML entirely.
func ProfileSources(dir, appName, profile string) []Source {
	if appName == "" {
		appName = "application"
	}
	base := filepath.Join(dir, appName+".yaml")
	prof := filepath.Join(dir, appName+"-"+profile+".yaml")
	return []Source{
		FromOptionalYAML(base),
		FromOptionalYAML(prof),
	}
}

// LoadFromProfile is a convenience composition of [ActiveProfile] and
// [ProfileSources] — the most common application bootstrap shape.
func LoadFromProfile[T any](ctx context.Context, dir, appName string, fallbackProfile string) (T, error) {
	profile := ActiveProfile(fallbackProfile)
	sources := append(ProfileSources(dir, appName, profile), FromEnv("FIREFLY"))
	return Load[T](ctx, sources...)
}
