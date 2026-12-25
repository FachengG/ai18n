# Install from GitHub Releases

GitHub Releases is the **precompiled binary channel**: you download a standalone
executable for your OS/CPU and run it directly. No Go toolchain, package
manager, or runtime is required on the target machine.

Releases are published at
<https://github.com/FachengG/ai18n/releases/latest>. The current release line
includes `v1.0.1`.

## Install (Linux / macOS / FreeBSD)

```bash
# Linux x86-64
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
chmod +x ai18n
sudo mv ai18n /usr/local/bin/
ai18n version

# macOS Apple Silicon (use ai18n-darwin-amd64 on Intel)
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-darwin-arm64
chmod +x ai18n
sudo mv ai18n /usr/local/bin/
ai18n version
```

Replace the asset name for your platform:

| Platform | Raw binary asset | Archive |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |

The archives contain `ai18n`/`ai18n.exe`, `LICENSE`, and `README.md`.

## Verify checksums

```bash
curl -fsSL -O https://github.com/FachengG/ai18n/releases/download/v1.0.1/checksums.txt
curl -fsSL -O https://github.com/FachengG/ai18n/releases/download/v1.0.1/ai18n-linux-amd64
sha256sum -c checksums.txt --ignore-missing
```

On macOS use `shasum -a 256 -c checksums.txt --ignore-missing`. Raw binaries and
archives are both covered by `checksums.txt`.

## Windows (published, not yet tested)

Download `ai18n-windows-amd64.exe` or `ai18n-windows-arm64.exe`, rename it to
`ai18n.exe`, and add its directory to `PATH`. Windows binaries are built and
published, but Windows runtime behavior (including `watch`) is **not yet
tested** by the maintainers. For WSL2, prefer running the Linux binary and keep
project files on native ext4 rather than `/mnt/c`; see
[`../configuration.md#watch-platform-behavior`](../configuration.md#watch-platform-behavior).

## Upgrade and uninstall

- **Upgrade:** download the newer raw asset (or archive) and replace the binary
  on `PATH`.
- **Uninstall:** delete the `ai18n`/`ai18n.exe` executable.
- **Pin a exact version** (recommended for CI): replace `/latest/download/`
  with `/download/v1.0.1/` in the URLs above.

If your CPU/OS is not listed, use the [source build guide](source.md). For the
JavaScript/TypeScript package instead of a raw binary, see
[`npm.md`](npm.md). For Homebrew, see [`homebrew.md`](homebrew.md).

[Back to installation channels](README.md) · [Main README](../../README.md)
