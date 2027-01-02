[영어](../../README.md) | [중국어](README.zh-CN.md) | [일본어](README.ja.md) | [한국어](README.ko.md) | [스페인어](README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 시대를 위한 i18n — 중앙 관리 · 추적 가능 · 검증 가능</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/@good4everyone/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/@good4everyone/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with%20golangci--lint-2ba6cb.svg"></a>
  <a href="../../LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **설계상 사람이 검토할 수 있습니다.** AI가 생성합니다. 사람이 검토합니다. ai18n이 모든 것을 연결합니다.

`ai18n` 은 모든 사용자 대상 메시지와 오류 문자열을 하나의 감사 가능한 카탈로그로 모으고 번역, 코드, 검증과 연결합니다. 언어 중립적이어서 init 시 어떤 기본 locale이든 선택할 수 있고 나머지 locale도 모두 동등하게 다룹니다.

## 왜 ai18n을 선택할까요?

- **흩어진 문구는 감사할 수 없습니다.** Go 핸들러, React/Vue/Angular 컴포넌트, 스크립트에 하드코딩된 문자열은 평범한 코드처럼 보여 리뷰를 통과합니다.
- **한곳을 고치고 다른 곳을 잊습니다.** 한 곳만 고치고 중복이나 다른 언어를 놓치면 사용자는 오래되거나 모순된 문구를 보게 됩니다.
- **AI의 부분 수정은 컴플라이언스 문제와 실제 손실을 만듭니다.** 에이전트가 영어만 갱신하고 다른 언어에는 오래되거나 잘못된 안내가 남습니다 — 손실은 AI가 아니라 프로그래머에게 돌아갑니다.
- **불투명한 키는 리뷰할 수 없습니다.** error.msg.42는 검토자에게 아무 의미가 없습니다.
- **게이트가 없으면 어긋남이 그대로 출시됩니다.** 누락된 태그, 깨진 플레이스홀더, 오래된 생성 파일이 프로덕션에서 발견됩니다.

## 핵심 기능

- **중앙 관리** — 하나의 manifest + locale별 JSON 파일; 프런트엔드와 백엔드 어느 쪽도 별도 사본을 두지 않습니다.
- **추적 가능** — 안정적인 결정적 태그(DrFj), 읽기 쉬운 변수(EN_DrFj_hello_world), 정확한 file:line 및 바이트 오프셋 위치.
- **검증 가능** — 실패 시 차단하는 ain check; 남은 하드코딩을 찾는 ain scan.
- **사람이 검토하도록 설계** — 원문, 번역, 생성 인터페이스, 사용 위치를 한곳에서 확인.
- **모든 언어를 동등하게** — 모든 BCP-47 locale, 기본 대상 언어 없음; 가독성 있는 Unicode/병음 식별자와 locale_codes 재정의.
- **14개 언어 대상 + 9개 런타임/리소스 대상** — Go, Python, JavaScript, TypeScript, React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin, Swift — 그리고 `apple_strings`, `go_runtime`, `vue_runtime`, `namespace_manifest`, `key_map`, `locale_json`/`locale_json_keyed`, `markdown`/`template` 출력, CSV/TSV 테이블, 에이전트 템플릿.
- **실제 워크플로에 적합** — YAML/JSON 설정, 증분 SQLite 위치 인덱스, 이식성 있는 메타데이터 폴링 watch, gitignore 스타일 무시 규칙, 단일 정적 CLI.

설계와 기술 세부 사항: [`docs/design.md`](../design.md) ([English](../design.md) · [简体中文](../design.zh-CN.md) · [日本語](../design.ja.md) · [한국어](../design.ko.md) · [Español](../design.es.md)) · [`docs/technical.md`](../technical.md).

## 설치

각 채널은 [`docs/install/`](../install/README.md) 아래 전체 페이지와 해당 위치의 채널 README를 제공합니다:

- **GitHub Releases (macOS/Linux 권장)** — [가이드](../install/github-releases.md): 사전 빌드 정적 바이너리와 아카이브. macOS에서는 ain-darwin-arm64(Apple Silicon) 또는 ain-darwin-amd64(Intel)을 curl로 직접 받을 수 있습니다.
- **go install** — [가이드](../install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **npm(JavaScript/TypeScript 패키지)** — [가이드](../install/npm.md) · [`npm/README.md`](../../npm/README.md): `npm install -g @good4everyone/ai18n@latest` (Node.js CLI 런처 + WebAssembly API; 설치되는 명령은 ain — ai18n보다 짧고 입력하기 쉬워서(숫자 없음) 선택했으며 다른 의미 변경은 없습니다).
- **소스 빌드** — [가이드](../install/source.md): Go 1.27+, `make build`.

Linux와 macOS는 검증되었습니다. Windows 바이너리는 게시되지만 Windows 런타임 동작(watch 포함)은 아직 테스트되지 않았습니다.

## 빠른 시작

```bash
# ain은 ai18n의 약어로, 빠르고 편하게 입력하기 위한 명칭입니다.
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # 참조 위치, SQLite 인덱스, 생성 파일 갱신
ain locations   # 정확한 file:line + 바이트 오프셋
ain generate    # 설정된 인터페이스 재생성
ain scan        # 선택: 이전할 하드코딩 문구 찾기
ain export translations.csv   # 선택: 테이블 왕복
```

관련 문서: [`docs/TUTORIAL.md`](../TUTORIAL.md) · [`docs/cli.md`](../cli.md) · [`docs/configuration.md`](../configuration.md) · [`docs/codegen.md`](../codegen.md)

- **대규모 및 레거시 마이그레이션 지원** — 계층형 점 표기 시맨틱 key(`ain add`는 새 명시적 key와 tag 대상 이름 변경을 엄격히 검증하며 `--allow-legacy-key`/`strict_keys: false`는 레거시 마이그레이션 전용; `--key` 생략 시 `default.<source_slug>` 자동 생성, 기존 레거시 key는 읽을 수 있고 `ain doctor`/`check --json`이 `nonconforming_key_count`/`nonconforming_keys` 보고), 선택적 context/namespace/scope 메타데이터, 원자적 배치 추가(파일·인라인 JSON·`-` 표준 입력), 레거시 JSON migrate, doctor 진단, 공백을 그대로 보존하는 원문.

- **프로덕션용 생성 런타임** — 카탈로그 embed와 scope 필터 뷰를 제공하는 go_runtime, macOS/AppKit 앱용 자체 포함 Swift runtime(Swift 코드 리터럴 및 내장 `apple_strings` 대상의 `Localizable.strings`/`InfoPlist.strings` 지원), 반응형 Vue runtime + I18nT, namespace_manifest, 프런트엔드 사용 스캔, 설정 가능한 플레이스홀더 순서, 생성물 출처 헤더.

## 지원 스택과 실제 프로젝트 검증

실제로 ai18n을 실행해 결과를 기록한 스택만 "실제 프로젝트 검증됨"으로 표시합니다. 임시 사본 검증은 원본 프로젝트를 변경하지 않습니다. 아래 도입 항목은 실제 카탈로그와 생성물에서 ai18n을 운영 중인 프로젝트를 의미합니다.

| 아키텍처 / 스택 | 지원 코드 생성 | 예제 / CI | 실제 프로젝트 검증 |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](../../examples/vue/README.md) (CI) | **Vue 3 + Go 프로젝트 2곳에서 실제 운영 중**: 전체 카탈로그 마이그레이션을 효율적으로 완료했으며, Vue + Go 런타임/코드 생성과 `ain check`/`scan`/`update` 게이트를 실제 카탈로그에서 운영합니다. |
| **React + Python** (Flask / FastAPI / Django 어댑터) | `react`, `python` | [`examples/react/`](../../examples/react/README.md) (CI) | 외부 프로젝트 검증 전. |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](../../examples/angular/README.md) (CI) | 외부 프로젝트 검증 전. |
| **기타 지원 조합** (Go 백엔드 + React/Vue/Angular; Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin/Swift 코드 생성 + 지원 프런트엔드) | 23개 대상 전체 | 단위/코드 생성 테스트 | 실제 프로젝트 검증 전(실제 프로젝트의 Swift 6 macOS/AppKit 앱 스크래치 복사본 검증만 수행: 생성된 `I18n.swift` 컴파일 성공, 언어 전환·보간·`ain scan`·`frontend_source_dirs` 동작) — 제보 환영. |

레거시 카탈로그 마이그레이션은 AI 에이전트 지원 워크플로와 잘 맞습니다. ai18n의 결정적 카탈로그, 검증, fail-closed 검사 덕분에 에이전트 주도 마이그레이션을 빠르고 안정적으로 진행할 수 있습니다. Vue 3 + Go는 효율적으로 엔드투엔드 마이그레이션을 완료했습니다(실제 프로젝트 2곳). 다른 스택 조합은 검증 완료로 표시하기 전에 더 많은 실제 프로젝트 데이터 포인트가 필요합니다.

유지관리자는 다양한 아키텍처에서 ai18n을 사용하며 실제 검증 결과에 따라 이 표를 갱신합니다.

스택을 테스트하셨나요? AI 에이전트에게 구조화된 통합 보고서(아키텍처, 규모, 명령, 결과, 격차, 민감 정보를 제거한 산출물)를 작성하게 한 뒤 [통합 보고서 제출](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

독점 문구, 고객 데이터, 비밀 정보는 포함하지 마세요. 결과가 재현된 스택만 검증됨 열에 추가합니다. 참고: [이슈 템플릿](../../.github/ISSUE_TEMPLATE/integration-report.md) 및 [`docs/frameworks.md`](../frameworks.md).

## 문서

자세한 내용은 [`docs/README.md`](../README.md)에서 시작하세요(설계 문서를 제외한 세부 문서는 영어입니다).

- **채널별 설치** — [`docs/install/README.md`](../install/README.md): [GitHub Releases](../install/github-releases.md) · [go install](../install/go-install.md) · [npm](../install/npm.md) · [소스](../install/source.md)
- **설계·기술** — [`docs/design.md`](../design.md) (다국어) · [`docs/technical.md`](../technical.md) · [`docs/configuration.md`](../configuration.md) · [`docs/cli.md`](../cli.md) · [`docs/codegen.md`](../codegen.md)
- **통합** — [`docs/integration.md`](../integration.md) · [`docs/frameworks.md`](../frameworks.md) · [`docs/faq.md`](../faq.md) · [`docs/TUTORIAL.md`](../TUTORIAL.md)
- **워크플로** — [`docs/translation-tables.md`](../translation-tables.md) · [`docs/agents/README.md`](../agents/README.md) · [`examples/README.md`](../../examples/README.md)
- **채널 README** — [`npm/README.md`](../../npm/README.md)
- **프로젝트** — [`docs/CONTRIBUTING.md`](../CONTRIBUTING.md) · [`docs/SECURITY.md`](../SECURITY.md) · [`docs/CHANGELOG.md`](../CHANGELOG.md)

## 개발

```bash
# ain은 ai18n의 약어로, 빠르고 편하게 입력하기 위한 명칭입니다.
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # 예제 검증 + Go/Python/Node 테스트
make example-matrix   # 전체 예제 매트릭스: scan --strict, README 링크, 백엔드 테스트
make example-matrix-full  # 매트릭스 + npm/pip 의존성 + 프론트엔드 빌드
make npm-test         # WASM 빌드 및 npm 패키지 테스트(Node 18+)
```

## 연락처

Facheng Guo가 만들고 유지 관리합니다.

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 이슈 및 기능 요청: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 기타 연락처는 영문 [README.md](../../README.md)를 참고하세요.

## 라이선스

MIT License 하에 배포됩니다.
