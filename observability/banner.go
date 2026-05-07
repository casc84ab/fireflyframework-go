package observability

import (
	"fmt"
	"io"
	"runtime"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// PrintBanner writes a multi-line ASCII art banner identifying the
// active starter, application, version and Go runtime — the equivalent
// of the Spring Boot banner printed on startup, and the .NET port's
// embedded banner.txt.
func PrintBanner(w io.Writer, starter, app string) {
	fmt.Fprint(w, asciiArt)
	fmt.Fprintf(w, "  Firefly Framework for Go  ::  v%s\n", kernel.Version)
	fmt.Fprintf(w, "  Starter: %-20s  App: %-30s  Runtime: %s\n\n", starter, app, runtime.Version())
}

const asciiArt = `
  _____.__                _____.__
_/ ____\__|______   _____/ ____\  | ___.__.
\   __\|  \_  __ \_/ __ \   __\|  |<   |  |
 |  |  |  ||  | \/\  ___/|  |  |  |_\___  |
 |__|  |__||__|    \___  >__|  |____/ ____|
                       \/           \/
`
