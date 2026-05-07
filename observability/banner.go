package observability

import (
	_ "embed"
	"io"
	"runtime"
	"strings"
	"text/template"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// bannerTemplate is the canonical Firefly banner — same template format
// as the Java firefly-common module's `banner.txt` and the .NET port's
// per-starter embedded `banner.txt`. Embedding the file at compile-time
// keeps the runtime banner and the on-disk template in lock-step, so
// editing the template here re-flows through every service that calls
// [PrintBanner].
//
//go:embed banner.txt
var bannerTemplate string

// BannerData is the typed model rendered into the banner template. The
// template knows about `{{.Version}}`, `{{.Starter}}`, `{{.App}}`, and
// `{{.GoVersion}}`; service authors typically only override `App` and
// `Starter` via the [PrintBanner] convenience wrapper.
type BannerData struct {
	Version   string // framework version, defaults to [kernel.Version]
	Starter   string // active starter ("starter-core", "starter-application", etc.)
	App       string // application name from [startercore.Config]
	GoVersion string // runtime Go version, defaults to runtime.Version() with the leading "go" stripped
}

// PrintBanner renders the embedded banner template against the given
// starter and application name and writes it to w. Used by every Firefly
// Go service at startup — equivalent to Spring Boot's `banner-on-start`
// behaviour and to the .NET port's `WriteBanner()`.
//
// Customise the framework banner globally by editing
// `observability/banner.txt`; per-service bullets can be added by
// composing your own writer + template after [PrintBanner] returns.
func PrintBanner(w io.Writer, starter, app string) {
	RenderBanner(w, BannerData{Starter: starter, App: app})
}

// RenderBanner is the typed variant of [PrintBanner] — pass a fully
// populated [BannerData] to override every field. Empty `Version` /
// `GoVersion` fields fall back to the canonical defaults.
func RenderBanner(w io.Writer, d BannerData) {
	if d.Version == "" {
		d.Version = kernel.Version
	}
	if d.GoVersion == "" {
		// Strip the leading "go" prefix that runtime.Version() returns
		// (e.g. "go1.26.2" → "1.26.2") so the rendered banner matches
		// the Spring Boot / .NET output formatting.
		d.GoVersion = strings.TrimPrefix(runtime.Version(), "go")
	}
	tmpl := template.Must(template.New("banner").Parse(bannerTemplate))
	_ = tmpl.Execute(w, d)
}
