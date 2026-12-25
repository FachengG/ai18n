# ai18n (Homebrew channel)

This directory contains the Homebrew formula for **ai18n**
(`Formula/ai18n.rb`). This is the Homebrew installation channel: unlike
[GitHub Releases](../docs/install/github-releases.md) (precompiled binaries)
and [npm](../docs/install/npm.md) (a JavaScript/TypeScript package), Homebrew
compiles the CLI from the tagged source with Go 1.27+ and tests it with
`ai18n version` and `ai18n help`.

## Install

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
ai18n version
# ai18n v1.0.1
```

Homebrew 7+ requires trusting third-party taps before loading formulae from
them; skip `brew trust` only on older Homebrew versions that do not provide it.

## Verify, upgrade, uninstall

```bash
brew test ai18n
brew update && brew upgrade ai18n
brew uninstall ai18n
brew untap fachengg/ai18n
```

## Formula details

- `url`: `https://github.com/FachengG/ai18n.git`, `tag: "v1.0.1"`
- `depends_on "go" => :build`
- Builds with `go build -trimpath` and
  `-ldflags "-s -w -X main.Version=v#{version}"` via `std_go_args`
- Test asserts `ai18n v#{version}` from `ai18n version` and runs `ai18n help`

From a repository checkout you can also build with
`brew install --build-from-source ./Formula/ai18n.rb`.

## Documentation

- Full Homebrew installation guide:
  [`../docs/install/homebrew.md`](../docs/install/homebrew.md)
- All installation channels: [`../docs/install/README.md`](../docs/install/README.md)
- Main README: [`../README.md`](../README.md)

Official Homebrew Core is a separate repository and accepts formulae through
PRs to `Homebrew/homebrew-core` (see
[`../docs/install/homebrew.md`](../docs/install/homebrew.md#official-homebrew-core));
the verified distribution path for this project is the self-hosted tap above.
