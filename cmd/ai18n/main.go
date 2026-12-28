// Command ai18n is a deprecated compatibility alias for the ain CLI.
// New installations should use cmd/ain; this wrapper shares the same CLI and
// exits with the same status codes, and its help/version/error output
// self-identifies as ai18n (for example `ai18n version` prints "ai18n ..."
// and errors start with "ai18n:"). Only the executable name is legacy.
package main

import "github.com/FachengG/ai18n/internal/cli"

// Version is injected by -ldflags "-X main.Version=<version>".
var Version = "dev"

func main() {
	cli.Main(Version)
}
