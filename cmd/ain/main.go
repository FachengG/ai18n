// Command ain manages the ai18n catalog, locale files, translation tables
// and generated multi-language interfaces. Its help, usage, version, error,
// and JSON metadata output self-identifies as ai18n.
package main

import "github.com/FachengG/ai18n/internal/cli"

// Version is injected by -ldflags "-X main.Version=<version>".
var Version = "dev"

func main() {
	cli.Main(Version)
}
