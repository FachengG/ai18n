// Command ai18n is a deprecated compatibility alias for the ain CLI.
// New installations should use cmd/ain; this wrapper shares the same CLI and
// exits with the same status codes, but its help/version/error output is
// intentionally ain-branded (for example `ai18n version` prints "ain ..."
// and errors start with "ain:"). Only the executable name is legacy.
package main

import "github.com/FachengG/ai18n/internal/cli"

// Version is injected by -ldflags "-X main.Version=<version>".
var Version = "dev"

func main() {
	cli.Main(Version)
}
