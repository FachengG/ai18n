[{{readme.language_en}}](README.md) | [{{readme.language_zh}}](docs/readme/README.zh-CN.md) | [{{readme.language_ja}}](docs/readme/README.ja.md) | [{{readme.language_ko}}](docs/readme/README.ko.md) | [{{readme.language_es}}](docs/readme/README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>{{readme.tagline}}</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **{{readme.reviewable_title}}** {{readme.reviewable_body}}

`ai18n` {{readme.intro}}

## {{term.why_ai18n}}

- **{{readme.why_scattered_title}}** {{readme.why_scattered_body}}
- **{{readme.why_fixed_title}}** {{readme.why_fixed_body}}
- **{{readme.why_ai_title}}** {{readme.why_ai_body}}
- **{{readme.why_opaque_title}}** {{readme.why_opaque_body}}
- **{{readme.why_gate_title}}** {{readme.why_gate_body}}

## {{term.key_features}}

- **{{readme.feature_centralized_title}}** — {{readme.feature_centralized_body}}
- **{{readme.feature_traceable_title}}** — {{readme.feature_traceable_body}}
- **{{readme.feature_verifiable_title}}** — {{readme.feature_verifiable_body}}
- **{{readme.feature_reviewable_title}}** — {{readme.feature_reviewable_body}}
- **{{readme.feature_languages_title}}** — {{readme.feature_languages_body}}
- **{{readme.feature_codegen_title}}** — {{readme.feature_codegen_body}}
- **{{readme.feature_workflows_title}}** — {{readme.feature_workflows_body}}

{{readme.design_details_prefix}} [`docs/design.md`](docs/design.md) ([English](docs/design.md) · [简体中文](docs/design.zh-CN.md) · [日本語](docs/design.ja.md) · [한국어](docs/design.ko.md) · [Español](docs/design.es.md)) · [`docs/technical.md`](docs/technical.md){{readme.design_details_end}}

## {{term.installation}}

{{readme.install_intro_before}}[`docs/install/`](docs/install/README.md){{readme.install_intro_after}}

- **{{readme.install_releases_title}}** — [{{readme.guide}}](docs/install/github-releases.md): {{readme.install_releases_body}}
- **go install** — [{{readme.guide}}](docs/install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **{{readme.install_npm_title}}** — [{{readme.guide}}](docs/install/npm.md) · [`npm/README.md`](npm/README.md): `npm install -g @good4everyone/ai18n@latest` {{readme.install_npm_note}}
- **{{readme.install_source_title}}** — [{{readme.guide}}](docs/install/source.md): Go 1.27+, `make build`.

{{readme.verified_platforms}}

## {{term.quick_start}}

```bash
# {{readme.ain_note}}
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # {{readme.cmd_update}}
ain locations   # {{readme.cmd_locations}}
ain generate    # {{readme.cmd_generate}}
ain scan        # {{readme.cmd_scan}}
ain export translations.csv   # {{readme.cmd_export}}
```

{{readme.see_guides}} [`docs/TUTORIAL.md`](docs/TUTORIAL.md) · [`docs/cli.md`](docs/cli.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/codegen.md`](docs/codegen.md)

- **{{readme.extra_scale_title}}** — {{readme.extra_scale_body}}

- **{{readme.extra_runtimes_title}}** — {{readme.extra_runtimes_body}}

## {{readme.stacks_title}}

{{readme.stacks_intro}}

| {{readme.table_stack}} | {{readme.table_codegen}} | {{readme.table_examples}} | {{readme.table_validation}} |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](examples/vue/README.md) (CI) | {{readme.vue_validation}} |
| **React + Python** ({{readme.react_adapters}}) | `react`, `python` | [`examples/react/`](examples/react/README.md) (CI) | {{readme.react_validation}} |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](examples/angular/README.md) (CI) | {{readme.angular_validation}} |
| **{{readme.other_stack_title}}** ({{readme.other_stack_desc}}) | {{readme.other_codegen}} | {{readme.other_examples}} | {{readme.other_validation}} |

{{readme.stacks_agent_migration}}

{{readme.stacks_maintainer}}

{{readme.stacks_report}} [{{readme.integration_issue}}](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

{{readme.stacks_warning}} [{{readme.issue_template}}](.github/ISSUE_TEMPLATE/integration-report.md) {{readme.and}} [`docs/frameworks.md`](docs/frameworks.md).

## {{term.documentation}}

{{readme.docs_intro_before}}[`docs/README.md`](docs/README.md){{readme.docs_intro_after}}

- **{{readme.docs_install_title}}** — [`docs/install/README.md`](docs/install/README.md): [GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [{{readme.docs_source_label}}](docs/install/source.md)
- **{{readme.docs_design_title}}** — [`docs/design.md`](docs/design.md) ({{readme.docs_design_note}}) · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **{{readme.docs_integration_title}}** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`docs/TUTORIAL.md`](docs/TUTORIAL.md)
- **{{readme.docs_workflows_title}}** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`docs/agents/README.md`](docs/agents/README.md) · [`examples/README.md`](examples/README.md)
- **{{readme.docs_channel_title}}** — [`npm/README.md`](npm/README.md)
- **{{readme.docs_project_title}}** — [`docs/CONTRIBUTING.md`](docs/CONTRIBUTING.md) · [`docs/SECURITY.md`](docs/SECURITY.md) · [`docs/CHANGELOG.md`](docs/CHANGELOG.md)

## {{term.development}}

```bash
# {{readme.ain_note}}
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # {{readme.dev_cmd_check}}
make example-matrix   # {{readme.dev_cmd_matrix}}
make example-matrix-full  # {{readme.dev_cmd_matrix_full}}
make npm-test         # {{readme.dev_cmd_npm_test}}
```

## {{term.contact}}

{{readme.contact_created}}

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- {{readme.issues_label}}: [GitHub Issues](https://github.com/FachengG/ai18n/issues)

## {{term.license}}

{{readme.license_body}}
