# Install with Homebrew

The Homebrew channel installs `ai18n` from the project's self-hosted tap. The
formula (`Formula/ai18n.rb`) builds the CLI from the tagged source with Go
1.27+ (Homebrew installs Go as a build dependency) and tests `ai18n version`
and `ai18n help`. Unlike the npm channel (a Node.js/WebAssembly package) and
the GitHub Releases channel (precompiled binaries), Homebrew performs a local
Go build from the `v1.0.1` tag.

The channel README is [`Formula/README.md`](../../Formula/README.md).

## Requirements

- Homebrew on macOS or Linux.
- Homebrew 7+ requires trusting third-party taps before loading their formulae
  (`brew trust --tap FachengG/ai18n`). Older Homebrew versions without
  `brew trust` skip that step.

## Install

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
ai18n version
# ai18n v1.0.1
```

Run the formula test at any time:

```bash
brew test ai18n
```

The tap clones this repository directly because the formula lives in
`Formula/ai18n.rb` rather than in a separate `homebrew-ai18n` repository.
`brew tap FachengG/ai18n https://github.com/FachengG/ai18n` maps the tap name
`fachengg/ai18n` to this repository; after tapping, `brew install ai18n`
resolves to that tap's formula.

## What the formula does

- Fetches the repository at tag `v1.0.1` (`Formula/ai18n.rb`).
- Runs `go build -trimpath` with `-ldflags "-s -w -X main.Version=v#{version}"`
  and installs the `ai18n` executable via Homebrew's `std_go_args`.
- Declares `depends_on "go" => :build` and runs `ai18n version` / `ai18n help`
  as its test.

## Upgrade and uninstall

```bash
brew update && brew upgrade ai18n                    # upgrade
brew uninstall ai18n                                 # uninstall the binary
brew untap fachengg/ai18n                            # optional: remove the tap
```

## Local checkout / build from source

From a clone of this repository:

```bash
brew install --build-from-source ./Formula/ai18n.rb
# or install the built binary without Homebrew's source fetch:
go build -trimpath -ldflags "-s -w -X main.Version=v1.0.1" -o ai18n ./cmd/ai18n
```

`brew style Formula/ai18n.rb` passes. `brew audit --strict --online` on the
in-repo Git-tag formula reports one advisory: a full Git `revision:` is
recommended on Git URL formulae. The formula intentionally uses the immutable
release tag and supports the self-hosted tap workflow above.

## Official Homebrew Core

Official `homebrew/core` is a separate repository and accepts new formulae via
a pull request against `Homebrew/homebrew-core` (see Homebrew's
"How to Open a Homebrew Pull Request" and "Adding Software to Homebrew"
documentation). The documented flow is to fork `Homebrew/homebrew-core`, create
the formula from a stable release URL (`brew create <archive-url> --tap
homebrew/core`, using a SHA-256-pinned archive rather than a mutable tag),
validate with:

```bash
HOMEBREW_NO_INSTALL_FROM_API=1 brew install --build-from-source <formula>
brew test <formula>
brew audit --strict --new --online <formula>
brew style --fix --formula <formula>
brew lgtm --online
```

and open the pull request from a branch. A `homebrew/core` PR has not been
submitted as part of this release; use the verified tap above in the meantime.

## Platform notes

Homebrew runs on macOS and Linux. Windows/WSL2 is not a Homebrew platform; on
WSL2 use the Linux binary/Homebrew inside the Linux filesystem, or the npm
channel. Windows binaries are published but Windows runtime behavior is **not
yet tested**; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

[Back to installation channels](README.md) · [Main README](../../README.md)
