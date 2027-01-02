# AI automation scripts

Local helper commands for repetitive maintenance during development. They are
private tooling and are not part of the public package.

```bash
# ain is the abbreviated CLI name for ai18n, for convenient and fast input.
scripts/ai/ai help
scripts/ai/ai test                 # go test ./... -count=1
scripts/ai/ai verify               # gofmt check + tests + vet + example-check
scripts/ai/ai build                # build tmp/bin/ain
scripts/ai/ai bump <version>       # bump release metadata version refs + regenerate README outputs
scripts/ai/ai docs-check           # scan tracked files for stale identifiers/forbidden wording
scripts/ai/ai external-test <dir>  # validate sibling project dir(s) with cleanup
scripts/ai/check_release_matrix.py # verify release platform matrix and package/CHANGELOG/tag version lockstep
scripts/ai/example_matrix.sh       # fast example combo matrix (or --with-deps / --upgrade)
scripts/ai/ai clean                # remove tmp/, bin/, dist/, npm wasm/tgz outputs, example generated outputs, and examples' locations.sqlite files
scripts/ai/ai clean-examples       # remove installed example dependencies/build outputs
```

`bump` reads the old version from `npm/package.json`, updates tracked current
version references (except historical CHANGELOG entries), and regenerates the
README example targets. `check_release_matrix.py` also requires the
`npm/package.json` version to equal the latest `docs/CHANGELOG.md` version
heading; set `RELEASE_VERSION=vX.Y.Z` (as the release workflow does) to
additionally require the release tag to match. `external-test` runs against sibling checkouts with a
temporary backup/cleanup cycle; see `scripts/ai/external_test.sh`. Legacy
projects resolve the catalog seed from the manifest `seed` when present, else
the `I18NStructuredSeed` backtick constant in
`internal/handyidcfg/handyidcfg.go`, else `AI18N_LEGACY_SEED`, and pass it to
`ain convert --seed`.
