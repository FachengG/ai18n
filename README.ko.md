[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | **한국어** | [Español](README.es.md)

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
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **설계상 사람이 검토할 수 있습니다.** AI가 생성합니다. 사람이 검토합니다. ai18n이 모든 것을 연결합니다.

`ai18n`은 모든 사용자 대상 메시지와 오류 문자열을 하나의 감사 가능한 카탈로그로 모으고 번역, 코드, 검증과 연결합니다. 언어 중립적이어서 init 시 어떤 기본 locale이든 선택할 수 있고 나머지 locale도 모두 동등하게 다룹니다.

## 문제점

- **흩어진 문구는 감사할 수 없습니다.** Go 핸들러, React/Vue/Angular 컴포넌트, 스크립트에 하드코딩된 문자열은 평범한 코드처럼 보여 리뷰를 통과합니다.
- **한곳을 고치고 다른 곳을 잊습니다.** 한 곳만 고치고 중복이나 다른 언어를 놓치면 사용자는 오래되거나 모순된 문구를 보게 됩니다.
- **AI의 부분 수정은 컴플라이언스 문제와 실제 손실을 만듭니다.** 에이전트가 영어만 갱신하고 다른 언어에는 오래되거나 잘못된 안내가 남습니다 — 손실은 AI가 아니라 프로그래머에게 돌아갑니다.
- **불투명한 키는 리뷰할 수 없습니다.** `error.msg.42`는 검토자에게 아무 의미가 없습니다.
- **게이트가 없으면 어긋남이 그대로 출시됩니다.** 누락된 태그, 깨진 플레이스홀더, 오래된 생성 파일이 프로덕션에서 발견됩니다.

## 핵심 기능

- **중앙 관리** — 하나의 manifest + locale별 JSON 파일; 프런트엔드와 백엔드 어느 쪽도 별도 사본을 두지 않습니다.
- **추적 가능** — 안정적인 결정적 태그(`m_DrFj`), 읽기 쉬운 변수(`M_EN_repay_shareholder_loan__DrFj`), 정확한 `file:line` 및 바이트 오프셋 위치.
- **검증 가능** — 실패 시 차단하는 `ai18n check`; 남은 하드코딩을 찾는 `ai18n scan`.
- **사람이 검토하도록 설계** — 원문, 번역, 생성 인터페이스, 사용 위치를 한곳에서 확인.
- **모든 언어를 동등하게** — 모든 BCP-47 locale, 기본 대상 언어 없음; 가독성 있는 Unicode/병음 식별자와 `locale_codes` 재정의.
- **13개 코드 생성 대상** — Go, Python, JS/TS, React, Vue, Angular, Rust, PHP, Java, C#, Ruby, Kotlin; CSV/TSV 테이블과 에이전트 템플릿 포함.
- **실제 워크플로에 적합** — YAML/JSON 설정, 증분 SQLite 위치 인덱스, 이식성 있는 메타데이터 폴링 `watch`, gitignore 스타일 무시 규칙, 단일 정적 CLI.

설계와 기술 세부 사항: [`docs/design.ko.md`](docs/design.ko.md)([English](docs/design.md) · [简体中文](docs/design.zh-CN.md) · [日本語](docs/design.ja.md) · [Español](docs/design.es.md)) · [`docs/technical.md`](docs/technical.md).

## 설치

각 채널은 [`docs/install/`](docs/install/README.md) 아래 전체 페이지와 해당 위치의 채널 README를 제공합니다:

- **GitHub Releases** — [가이드](docs/install/github-releases.md): 사전 빌드 정적 바이너리와 아카이브.
- **go install** — [가이드](docs/install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1` (Go 1.27+).
- **npm(JavaScript/TypeScript 패키지)** — [가이드](docs/install/npm.md) · [`npm/README.md`](npm/README.md): `npm install -g @good4everyone/ai18n` (Node.js CLI 런처 + WebAssembly API; 설치되는 명령은 `ai18n`).
- **Homebrew** — [가이드](docs/install/homebrew.md) · [`Formula/README.md`](Formula/README.md): `brew tap FachengG/ai18n https://github.com/FachengG/ai18n`, `brew trust --tap FachengG/ai18n`(Homebrew 7+), `brew install ai18n`.
- **소스 빌드** — [가이드](docs/install/source.md): Go 1.27+, `make build`.

Linux와 macOS는 검증되었습니다. Windows 바이너리는 게시되지만 Windows 런타임 동작(`watch` 포함)은 아직 테스트되지 않았습니다.

## 빠른 시작

```bash
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" --translation zh-CN="偿还股东借款"
ai18n check
ai18n update      # 참조 위치, SQLite 인덱스, 생성 파일 갱신
ai18n locations   # 정확한 file:line + 바이트 오프셋
ai18n generate    # 설정된 인터페이스 재생성
ai18n scan        # 선택: 이전할 하드코딩 문구 찾기
ai18n export translations.csv   # 선택: 테이블 왕복
```

[`TUTORIAL.md`](TUTORIAL.md), [`docs/cli.md`](docs/cli.md), [`docs/configuration.md`](docs/configuration.md), [`docs/codegen.md`](docs/codegen.md)를 참고하세요.

## 프런트엔드, 백엔드, 예제

코드 생성은 `react`/`vue`/`angular`와 순수 `javascript`/`typescript` 프런트엔드, `go`/`python`/`javascript`/`typescript`/`rust`/`php`/`java`/`csharp`/`ruby`/`kotlin` 백엔드를 지원합니다. 짝 예제: [Vue + Go](examples/vue/README.md) · [React + Python](examples/react/README.md) · [Angular + JavaScript/Node.js](examples/angular/README.md). 프레임워크 연결: [`docs/frameworks.md`](docs/frameworks.md).

## 문서

[`docs/README.md`](docs/README.md)에서 시작하세요(설계 문서를 제외한 세부 문서는 영어입니다).

- **채널별 설치** — [`docs/install/README.md`](docs/install/README.md): [GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [Homebrew](docs/install/homebrew.md) · [소스](docs/install/source.md)
- **설계·기술** — [`docs/design.ko.md`](docs/design.ko.md)(다국어) · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **통합** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`TUTORIAL.md`](TUTORIAL.md)
- **워크플로** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`agents/README.md`](agents/README.md) · [`examples/README.md`](examples/README.md)
- **채널 README** — [`npm/README.md`](npm/README.md) · [`Formula/README.md`](Formula/README.md)
- **프로젝트** — [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md) · [`CHANGELOG.md`](CHANGELOG.md)

## 개발

```bash
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # 예제 검증 + Go/Python/Node 테스트
make npm-test         # WASM 빌드 및 npm 패키지 테스트(Node 18+)
```

## 연락처

**Facheng Guo**가 만들고 유지 관리합니다.

- 이슈 및 기능 요청: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 기타 연락처는 영문 [README.md](README.md)를 참고하세요.
