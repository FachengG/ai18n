// Command ain manages the ai18n catalog, locale files, translation tables
// and generated multi-language interfaces.
package main

import "github.com/FachengG/ai18n/internal/cli"

// Version is injected by -ldflags "-X main.Version=<version>".
var Version = "dev"

func main() {
	cli.Main(Version)
}
