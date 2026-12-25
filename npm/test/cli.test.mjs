// Tests for the npm CLI launcher (bin/ai18n.cjs). Uses AI18N_BINARY against a
// locally built binary so no network download is needed.
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(here, "../..");
const launcher = resolve(here, "../bin/ai18n.cjs");

test("npm launcher forwards args, stdio and exit code via AI18N_BINARY", () => {
  const dir = mkdtempSync(join(tmpdir(), "ai18n-npm-cli-"));
  try {
    const bin = join(dir, "ai18n");
    execFileSync("go", ["build", "-trimpath", "-ldflags", "-X main.Version=v1.0.0-test", "-o", bin, "./cmd/ai18n"], {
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
