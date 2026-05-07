package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Slugify converts s into a URL-safe lower-case slug: NFD-decomposed,
// non-ASCII letters dropped, runs of separators collapsed to a single
// dash, leading/trailing dashes trimmed.
//
// Mirrors the Java firefly-common-utils SlugUtil and the .NET
// FireflyFramework.Utils Slug.Make helpers.
func Slugify(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	normalised, _, _ := transform.String(t, s)

	var b strings.Builder
	b.Grow(len(normalised))
	prevDash := true // suppress leading dashes
	for _, r := range normalised {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + 32)
			prevDash = false
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	out := b.String()
	return strings.Trim(out, "-")
}
