# Install from GitHub Releases

GitHub Releases is the **precompiled binary channel**: you download a standalone
executable for your OS/CPU and run it directly. No Go toolchain, package
manager, or runtime is required on the target machine.

Releases are published at
<https://github.com/FachengG/ai18n/releases/latest>; the download URLs use
`/releases/latest/download/` so they always resolve to the latest release.
On macOS, direct `curl` download is the recommended installation path (no
package manager required): use `ain-darwin-arm64` for Apple Silicon / ARM64
and `ain-darwin-amd64` for Intel. The release assets cover all 21 targets that
`cmd/ain` compiles with `CGO_ENABLED=0` (listed below).

## Install (Linux / macOS / BSD)

```bash
# Linux x86-64
curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-linux-amd64
chmod +x ain
sudo mv ain /usr/local/bin/
ain version

# macOS Apple Silicon (ARM64)
curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-darwin-arm64
chmod +x ain
sudo mv ain /usr/local/bin/
ain version

# macOS Intel (x86-64)
curl -fsSL -o ain https://github.com/FachengG/ai18n/releases/latest/download/ain-darwin-amd64
chmod +x ain
sudo mv ain /usr/local/bin/
ain version
```

Replace the asset name for your platform:

| OS / CPU | Raw binary asset | Archive |
| --- | --- | --- |
| Linux x86-64 | `ain-linux-amd64` | `ain-linux-amd64.tar.gz` |
| Linux ARM64 | `ain-linux-arm64` | `ain-linux-arm64.tar.gz` |
| Linux ARMv7 | `ain-linux-armv7` | `ain-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ain-linux-386` | `ain-linux-386.tar.gz` |
| Linux LoongArch64 | `ain-linux-loong64` | `ain-linux-loong64.tar.gz` |
| Linux ppc64le | `ain-linux-ppc64le` | `ain-linux-ppc64le.tar.gz` |
| Linux RISC-V 64 | `ain-linux-riscv64` | `ain-linux-riscv64.tar.gz` |
| Linux s390x | `ain-linux-s390x` | `ain-linux-s390x.tar.gz` |
| macOS Intel | `ain-darwin-amd64` | `ain-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ain-darwin-arm64` | `ain-darwin-arm64.tar.gz` |
| Windows x86-64 | `ain-windows-amd64.exe` | `ain-windows-amd64.zip` |
| Windows ARM64 | `ain-windows-arm64.exe` | `ain-windows-arm64.zip` |
| Windows x86 (32-bit) | `ain-windows-386.exe` | `ain-windows-386.zip` |
| FreeBSD x86-64 | `ain-freebsd-amd64` | `ain-freebsd-amd64.tar.gz` |
| FreeBSD x86 (32-bit) | `ain-freebsd-386` | `ain-freebsd-386.tar.gz` |
| FreeBSD ARM64 | `ain-freebsd-arm64` | `ain-freebsd-arm64.tar.gz` |
| FreeBSD ARMv7 | `ain-freebsd-arm` | `ain-freebsd-arm.tar.gz` |
| illumos x86-64 | `ain-illumos-amd64` | `ain-illumos-amd64.tar.gz` |
| NetBSD x86-64 | `ain-netbsd-amd64` | `ain-netbsd-amd64.tar.gz` |
| OpenBSD x86-64 | `ain-openbsd-amd64` | `ain-openbsd-amd64.tar.gz` |
| OpenBSD ARM64 | `ain-openbsd-arm64` | `ain-openbsd-arm64.tar.gz` |

Asset naming is `ain-<goos>-<goarch>` (raw Windows binaries add `.exe`; archives
are `.tar.gz`, or `.zip` on Windows), with one historical exception:
`linux/arm` is named `ain-linux-armv7` (`ain-linux-armv7.tar.gz`).
`linux/arm` and `freebsd/arm` are both built with `GOARM=7`; `freebsd/arm`
keeps the name `ain-freebsd-arm` without a `v7` suffix.

The archives contain `ain`/`ain.exe`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, and
`README.md` (this GitHub Releases channel guide, with absolute documentation
links so it reads standalone).

## Quick CLI usage

```bash
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain update
ain check
ain export translations.csv
```

Every subcommand except `completion` supports `--json` (JSON on stdout,
diagnostics on stderr, never prompts); run `ain help --json` for command
metadata and `ain help <command>` for flags and examples.

## Verify checksums

```bash
curl -fsSL -O https://github.com/FachengG/ai18n/releases/latest/download/checksums.txt
curl -fsSL -O https://github.com/FachengG/ai18n/releases/latest/download/ain-linux-amd64
sha256sum -c checksums.txt --ignore-missing
```

On macOS use `shasum -a 256 -c checksums.txt --ignore-missing`. `checksums.txt`
covers every raw binary and archive for all 21 targets.

## Windows (published, not yet tested)

Download the matching raw asset (`ain-windows-amd64.exe`,
`ain-windows-arm64.exe`, or `ain-windows-386.exe`), rename it to `ain.exe`,
and add its directory to `PATH`. Windows binaries are built and
published, but Windows runtime behavior (including `watch`) is **not yet
tested** by the maintainers. For WSL2, prefer running the Linux binary and keep
project files on native ext4 rather than `/mnt/c`; see
[`docs/configuration.md#watch-platform-behavior`](https://github.com/FachengG/ai18n/blob/main/docs/configuration.md#watch-platform-behavior).

## Upgrade and uninstall

- **Upgrade:** download the newer raw asset (or archive) and replace the binary
  on `PATH`, then run `ain update` in each project to refresh generated outputs
  and the location index.
- **Uninstall:** delete the `ain`/`ain.exe` executable.
- **Latest by default:** the URLs above use `/releases/latest/download/` and
  always fetch the latest release; no version needs to be pinned in docs or
  scripts.

If your CPU/OS is not listed, use the [source build guide](https://github.com/FachengG/ai18n/blob/main/docs/install/source.md). For the
JavaScript/TypeScript package instead of a raw binary, see
[`npm/README.md`](https://github.com/FachengG/ai18n/blob/main/npm/README.md).

[Back to installation channels](https://github.com/FachengG/ai18n/blob/main/docs/install/README.md) · [Main README](https://github.com/FachengG/ai18n/blob/main/README.md)
