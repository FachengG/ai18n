// Tests for the npm CLI launcher (bin/ain.cjs). Uses AI18N_BINARY against a
// locally built binary so no network download is needed.
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(here, "../..");
const launcher = resolve(here, "../bin/ain.cjs");
const { assetInfo } = createRequire(import.meta.url)("../bin/ain.cjs");

test("npm launcher forwards args, stdio and exit code via AI18N_BINARY", () => {
  const dir = mkdtempSync(join(tmpdir(), "ai18n-npm-cli-"));
  try {
    const bin = join(dir, "ain");
    execFileSync("go", ["build", "-trimpath", "-ldflags", "-X main.Version=v1.0.0-test", "-o", bin, "./cmd/ain"], {
      cwd: repoRoot,
      stdio: "pipe",
    });
    const env = { ...process.env, AI18N_BINARY: bin };

    const version = spawnSync(process.execPath, [launcher, "version"], { env, encoding: "utf8" });
    assert.equal(version.status, 0);
    assert.equal(version.stdout.trim(), "ai18n v1.0.0-test");

    const help = spawnSync(process.execPath, [launcher, "help", "status"], { env, encoding: "utf8" });
    assert.equal(help.status, 0);
    assert.match(help.stdout, /Usage: ai18n status/);

    const bad = spawnSync(process.execPath, [launcher, "no-such-command"], { env, encoding: "utf8" });
    assert.equal(bad.status, 2);
    assert.match(bad.stderr, /unknown command/);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});

test("npm launcher maps every supported Go target to its release asset name", () => {
  const cases = [
    ["darwin", "x64", "ain-darwin-amd64"],
    ["darwin", "arm64", "ain-darwin-arm64"],
    ["freebsd", "x64", "ain-freebsd-amd64"],
    ["freebsd", "arm64", "ain-freebsd-arm64"],
    ["sunos", "x64", "ain-illumos-amd64"],
    ["linux", "x64", "ain-linux-amd64"],
    ["linux", "arm64", "ain-linux-arm64"],
    ["linux", "loong64", "ain-linux-loong64"],
    ["linux", "ppc64", "ain-linux-ppc64le"],
    ["linux", "riscv64", "ain-linux-riscv64"],
    ["linux", "s390x", "ain-linux-s390x"],
    ["netbsd", "x64", "ain-netbsd-amd64"],
    ["openbsd", "x64", "ain-openbsd-amd64"],
    ["openbsd", "arm64", "ain-openbsd-arm64"],
    ["win32", "x64", "ain-windows-amd64.exe"],
    ["win32", "arm64", "ain-windows-arm64.exe"],
  ];
  assert.equal(cases.length, 16);
  for (const [platform, arch, filename] of cases) {
    const info = assetInfo(platform, arch);
    assert.equal(info.filename, filename, `${platform}/${arch}`);
    assert.equal(info.cacheKey, filename.replace(/\.exe$/, ""), `${platform}/${arch} cacheKey`);
  }
});

test("npm launcher rejects unsupported targets and lists supported platforms", () => {
  for (const [platform, arch] of [
    ["aix", "ppc64"],
    ["linux", "mips"],
    ["win32", "arm"],
    ["sunos", "arm64"],
    ["freebsd", "ia32"],
    ["freebsd", "arm"],
    ["linux", "ia32"],
    ["linux", "arm"],
    ["win32", "ia32"],
  ]) {
    assert.throws(
      () => assetInfo(platform, arch),
      (err) => {
        assert.match(err.message, /Supported platforms: /);
        const supported = err.message.split("Supported platforms: ")[1].split(".")[0];
        assert.match(supported, /linux\/amd64/);
        assert.match(supported, /linux\/arm64/);
        assert.match(supported, /illumos\/amd64/);
        assert.match(supported, /openbsd\/arm64/);
        assert.doesNotMatch(supported, /aix|mips|386|armv7/);
        assert.doesNotMatch(supported, /(?:^|, )\w+\/arm(?:,|$)/);
        assert.doesNotMatch(supported, /windows\/arm(?:,|$)/);
        return true;
      },
      `${platform}/${arch}`,
    );
  }
});
