#!/usr/bin/env python3
"""Verify release matrix consistency across Makefile, workflow and npm launcher.

Checks:
- Makefile PLATFORMS == release.yml build matrix include entries when a matrix
  is used, or release.yml delegates the build to `make dist`.
- npm/bin/ain.cjs SUPPORTED map == PLATFORMS.
- Every target maps to the expected release asset name via the npm launcher:
  ain-<goos>-<goarch>[.exe], except linux/arm -> ain-linux-armv7 (GOARM=7).
- Packaging uses GOARM=7 for arm targets, `.exe`/`.zip` for Windows, and
  covers raw binaries plus archives in checksums; archives bundle the GitHub
  Releases channel README and npm bundles npm/README.md.
- Version lockstep: npm/package.json version == latest docs/CHANGELOG.md
  version heading; when RELEASE_VERSION is set (release tag, optional leading
  "v"), it must match as well.
"""
from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
errors: list[str] = []


def fail(message: str) -> None:
    errors.append(message)


def parse_makefile_platforms() -> set[str]:
    text = (ROOT / "Makefile").read_text()
    match = re.search(r"^PLATFORMS \?= (.+)$", text, re.M)
    if not match:
        fail("Makefile: PLATFORMS ?= line not found")
        return set()
    platforms = match.group(1).split()
    if len(platforms) != len(set(platforms)):
        fail("Makefile: duplicate PLATFORMS entry")
    bad = [p for p in platforms if not re.fullmatch(r"[a-z0-9]+/[a-z0-9]+", p)]
    if bad:
        fail(f"Makefile: invalid PLATFORMS entries: {bad}")
    if 'if [ "$$os/$$arch" = "linux/arm" ]; then base="$(BINARY)-linux-armv7"' not in text:
        fail("Makefile: linux/arm -> ain-linux-armv7 naming rule missing")
    if 'if [ "$$arch" = "arm" ]; then' not in text or "GOARM=7" not in text:
        fail("Makefile: arm targets must set GOARM=7")
    if 'if [ "$$os" = "windows" ]; then out="$${out}.exe"' not in text:
        fail("Makefile: windows .exe naming rule missing")
    if 'sha256sum $(BINARY)-*' not in text or 'shasum -a 256 $(BINARY)-*' not in text:
        fail("Makefile: checksums must cover $(BINARY)-* artifacts")
    return set(platforms)


def parse_workflow_platforms() -> tuple[set[str], bool]:
    text = (ROOT / ".github/workflows/release.yml").read_text()
    entries = re.findall(r'- goos: ([a-z0-9]+)\n\s+goarch: "?([a-z0-9]+)"?', text)
    if not entries:
        if "run: make dist" not in text:
            fail("release.yml: must either include a build matrix or delegate to `make dist`")
        return set(), True
    platforms = [f"{goos}/{goarch}" for goos, goarch in entries]
    if len(platforms) != len(set(platforms)):
        fail("release.yml: duplicate matrix entries")
    for block in re.split(r"(?=\n\s+- goos: )", text):
        m = re.search(r'- goos: ([a-z0-9]+)\n\s+goarch: "?([a-z0-9]+)"?', block)
        if not m:
            continue
        goos, goarch = m.groups()
        if goarch == "arm" and 'goarm: "7"' not in block:
            fail(f"release.yml: {goos}/{goarch} must pin goarm: \"7\"")
    if 'out="ain-linux-armv7"' not in text:
        fail("release.yml: linux/arm -> ain-linux-armv7 naming rule missing")
    if 'out="${out}.exe"' not in text:
        fail("release.yml: windows .exe naming rule missing")
    if 'export GOARM="${GOARM:-7}"' not in text:
        fail("release.yml: arm builds must default GOARM=7")
    if "sha256sum ain-* > checksums.txt" not in text:
        fail("release.yml: checksums must cover released ain-* artifacts")
    return set(platforms), False


def parse_npm_supported() -> tuple[set[str], dict[str, str], dict[str, str]]:
    text = (ROOT / "npm/bin/ain.cjs").read_text()
    platform_block = re.search(r"const PLATFORM_MAP = \{(.*?)\n\};", text, re.S)
    arch_block = re.search(r"const ARCH_MAP = \{(.*?)\n\};", text, re.S)
    supported_block = re.search(r"const SUPPORTED = \{(.*?)\n\};", text, re.S)
    if not platform_block or not arch_block or not supported_block:
        fail("npm/bin/ain.cjs: PLATFORM_MAP/ARCH_MAP/SUPPORTED not found")
        return set(), {}, {}
    platform_map = dict(re.findall(r"(\w+): '([^']+)'", platform_block.group(1)))
    arch_map = dict(re.findall(r"(\w+): '([^']+)'", arch_block.group(1)))
    targets: set[str] = set()
    for goos, raw_arches in re.findall(r"(\w+): \[([^\]]*)\]", supported_block.group(1)):
        for goarch in re.findall(r"'([^']+)'", raw_arches):
            targets.add(f"{goos}/{goarch}")
    return targets, platform_map, arch_map


def check_npm_asset_names(targets: set[str], platform_map: dict[str, str], arch_map: dict[str, str]) -> None:
    if not targets:
        return
    reverse_goos: dict[str, list[str]] = {}
    for node_platform, goos in platform_map.items():
        reverse_goos.setdefault(goos, []).append(node_platform)
    reverse_goarch: dict[str, list[str]] = {}
    for node_arch, goarch in arch_map.items():
        reverse_goarch.setdefault(goarch, []).append(node_arch)
    cases: list[list[str]] = []
    expected: dict[str, str] = {}
    for target in sorted(targets):
        goos, goarch = target.split("/")
        if goos not in reverse_goos or goarch not in reverse_goarch:
            fail(f"npm/bin/ain.cjs: no Node mapping for {target}")
            continue
        node_platform = sorted(reverse_goos[goos])[0]
        node_arch = sorted(reverse_goarch[goarch])[0]
        cases.append([node_platform, node_arch])
        base = "ain-linux-armv7" if target == "linux/arm" else f"ain-{goos}-{goarch}"
        filename = f"{base}.exe" if goos == "windows" else base
        expected[f"{node_platform}/{node_arch}"] = json.dumps(
            {"filename": filename, "cacheKey": base}
        )
    script = (
        "const { assetInfo } = require(process.argv[1]);"
        "const cases = JSON.parse(process.argv[2]);"
        "for (const [p, a] of cases) console.log(JSON.stringify([p + '/' + a, assetInfo(p, a)]));"
    )
    proc = subprocess.run(
        ["node", "-e", script, str(ROOT / "npm/bin/ain.cjs"), json.dumps(cases)],
        check=False,
        capture_output=True,
        text=True,
    )
    if proc.returncode != 0:
        fail(f"npm/bin/ain.cjs: assetInfo check failed: {proc.stderr.strip()}")
        return
    got: dict[str, str] = {}
    for line in proc.stdout.splitlines():
        key, info = json.loads(line)
        got[key] = json.dumps(info, sort_keys=True)
    for key, want_json in expected.items():
        want = json.loads(want_json)
        actual = json.loads(got.get(key, "null"))
        if actual != want:
            fail(f"npm/bin/ain.cjs: assetInfo({key}) = {actual}, want {want}")


def check_channel_readmes() -> None:
    makefile = (ROOT / "Makefile").read_text()
    workflow = (ROOT / ".github/workflows/release.yml").read_text()
    npm_script = (ROOT / "npm/scripts/package-js.sh").read_text()
    if 'cp docs/install/github-releases.md "$$pkg/README.md"' not in makefile:
        fail("Makefile: GitHub Releases archives must bundle the GitHub Releases channel README")
    workflow_has_matrix = '- goos: ' in workflow
    if workflow_has_matrix and 'cp docs/install/github-releases.md "$pkg/README.md"' not in workflow:
        fail("release.yml: GitHub Releases archives must bundle the GitHub Releases channel README")
    if not workflow_has_matrix and "run: make dist" not in workflow:
        fail("release.yml: single-job release workflow must use `make dist` for channel README packaging")
    if 'cp LICENSE README.md "$pkg/"' in makefile or 'cp LICENSE README.md "$pkg/"' in workflow:
        fail("release packaging still copies the root README into release archives")
    if 'cp LICENSE THIRD_PARTY_NOTICES.md "$$pkg/"' not in makefile:
        fail("Makefile: release archives must bundle LICENSE and THIRD_PARTY_NOTICES.md")
    if 'cp npm/index.mjs npm/index.d.ts npm/README.md "$STAGE/"' not in npm_script:
        fail("npm packaging must bundle npm/README.md")
    if 'cp LICENSE THIRD_PARTY_NOTICES.md "$STAGE/"' not in npm_script:
        fail("npm packaging must bundle LICENSE and THIRD_PARTY_NOTICES.md")
    notices_path = ROOT / "THIRD_PARTY_NOTICES.md"
    if not notices_path.is_file() or notices_path.stat().st_size < 1024:
        fail("THIRD_PARTY_NOTICES.md is missing or empty")
    else:
        notices = notices_path.read_text()
        for marker in ("github.com/FachengG/handyid", "github.com/mozillazg/go-unidecode", "modernc.org/sqlite", "Vendored esbuild parser", "Go standard library"):
            if marker not in notices:
                fail(f"THIRD_PARTY_NOTICES.md is missing required component {marker!r}")
    gh_readme = (ROOT / "docs/install/github-releases.md").read_text()
    for line in gh_readme.splitlines():
        if "](" in line and not line.strip().startswith("```"):
            # Channel README is bundled standalone as README.md; links must be absolute.
            import re
            for target in re.findall(r"\[[^\]]*\]\(([^)]+)\)", line):
                if not target.startswith(("http://", "https://", "#")):
                    fail(f"github-releases.md: channel README link must be absolute: {target}")


def check_release_version() -> str:
    version = ""
    package_path = ROOT / "npm/package.json"
    try:
        package = json.loads(package_path.read_text())
    except (OSError, json.JSONDecodeError) as exc:
        fail(f"npm/package.json: cannot read version: {exc}")
    else:
        version = str(package.get("version", "")).strip()
        if not re.fullmatch(r"\d+\.\d+\.\d+", version):
            fail(f"npm/package.json: missing or invalid version {version!r} (expected x.y.z)")
        published = package.get("files", [])
        for required in ("LICENSE", "THIRD_PARTY_NOTICES.md"):
            if required not in published:
                fail(f"npm/package.json: files must include {required}")

    changelog_path = ROOT / "docs/CHANGELOG.md"
    try:
        changelog = changelog_path.read_text()
    except OSError as exc:
        fail(f"docs/CHANGELOG.md: cannot read latest version heading: {exc}")
    else:
        match = re.search(r"^## \[(\d+\.\d+\.\d+)\]", changelog, re.M)
        if not match:
            fail("docs/CHANGELOG.md: latest version heading (## [x.y.z]) not found")
        elif version and match.group(1) != version:
            fail(
                f"version mismatch: npm/package.json is {version} but docs/CHANGELOG.md latest entry is {match.group(1)}"
            )

    release_version = os.environ.get("RELEASE_VERSION", "").strip()
    if release_version:
        normalized = release_version[1:] if release_version.startswith("v") else release_version
        if normalized != version:
            fail(
                f"RELEASE_VERSION {release_version!r} does not match npm/package.json version {version!r} "
                "(release tag, package.json, and latest CHANGELOG entry must match)"
            )
    return version


def main() -> int:
    version = check_release_version()
    check_channel_readmes()
    make_targets = parse_makefile_platforms()
    workflow_targets, uses_make_dist = parse_workflow_platforms()
    npm_targets, platform_map, arch_map = parse_npm_supported()
    if workflow_targets and make_targets != workflow_targets:
        fail(f"release.yml matrix differs from Makefile PLATFORMS: only-make={sorted(make_targets - workflow_targets)} only-workflow={sorted(workflow_targets - make_targets)}")
    if make_targets != npm_targets:
        fail(f"npm SUPPORTED differs from Makefile PLATFORMS: only-make={sorted(make_targets - npm_targets)} only-npm={sorted(npm_targets - make_targets)}")
    check_npm_asset_names(make_targets, platform_map, arch_map)
    if errors:
        print("release matrix check failed:", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 1
    print(
        f"release matrix check: ok ({len(make_targets)} targets: {', '.join(sorted(make_targets))}; version {version})"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
