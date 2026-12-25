<p align="center">
  <a href="README.md"><img alt="English" src="https://img.shields.io/badge/English-1f6feb?style=for-the-badge"></a>
  <a href="README.zh-CN.md"><img alt="简体中文" src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-d73a4a?style=for-the-badge"></a>
  <a href="README.ja.md"><img alt="日本語" src="https://img.shields.io/badge/%E6%97%A5%E6%9C%AC%E8%AA%9E-bc4c00?style=for-the-badge"></a>
  <a href="README.ko.md"><img alt="한국어" src="https://img.shields.io/badge/%ED%95%9C%EA%B5%AD%EC%96%B4-0e8a16?style=for-the-badge"></a>
  <a href="README.es.md"><img alt="Español" src="https://img.shields.io/badge/Espa%C3%B1ol-6f42c1?style=for-the-badge"></a>
</p>

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 시대를 위한 i18n — 중앙 관리 · 추적 가능 · 검증 가능</strong></p>

<p align="center">
  <a href="https://github.com/FachengG/ai18n/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/FachengG/ai18n/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/FachengG/ai18n/actions/workflows/release.yml"><img alt="Release" src="https://github.com/FachengG/ai18n/actions/workflows/release.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/ai18n"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/FachengG/ai18n.svg"></a>
  <a href="https://github.com/FachengG/ai18n/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/FachengG/ai18n"></a>
  <a href="https://www.npmjs.com/package/ai18n"><img alt="npm" src="https://img.shields.io/npm/v/ai18n?label=npm&color=cb3837"></a>
  <a href="https://github.com/FachengG/ai18n/blob/main/go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/FachengG/ai18n"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.27+" src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://golangci-lint.run/"><img alt="linted with golangci-lint" src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb.svg"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **설계상 사람이 검토할 수 있습니다.**
> AI 에이전트는 메시지를 빠르게 생성하고 갱신할 수 있지만, 사람은 출시되는
> 내용을 이해하고 검토하고 승인해야 합니다. `ai18n`은 정식 원문, 번역,
> 안정적인 식별자, 코드 참조, 생성된 인터페이스를 하나의 감사 가능한
> 매니페스트로 연결해 유지합니다. 검토자는 흩어진 파일을 뒤지지 않고도
> 여러 locale과 코드에 걸쳐 메시지를 추적할 수 있습니다. 변경 사항은 식별
> 가능하게 유지되고, 참조는 안정적으로 유지되며, 자동 검증이 프로덕션에
> 도달하기 전에 불일치를 잡아냅니다.
>
> **AI가 생성합니다. 사람이 검토합니다. ai18n이 모든 것을 연결합니다.**

`ai18n`은 모든 사용자 대상 메시지를 하나의 감사 가능한 카탈로그에 보관하고,
이를 번역, 코드, 검증과 연결하는 독립 실행형 Go CLI 및 라이브러리입니다.
AI 코딩 에이전트가 코드를 작성하고 사람이 출시되는 텍스트를 직접 읽고
검토하고 번역하는 프로젝트를 위해 만들어졌습니다. 언어 중립적이어서
`ai18n init --source-locale <locale>`로 **기본 locale**을 선택하며(모든
BCP-47 스타일 태그 가능: `en-US`, `zh-CN`, `ja-JP`, `fr-FR`, `ko-KR`, `ar`, ...),
추가 언어는 모두 동일한 방식으로 취급됩니다.

```text
config -> manifest.json -> locales/<locale>.json -> generated Go/React/Vue/... + CSV/TSV tables -> ai18n check
                              |
                              +-> SQLite variable-location index (ai18n locations)
```

## 해결하려는 문제점

AI 코딩 에이전트가 코드를 빠르게 작성하면 하드코딩된 UI 문구와 오류 문자열이
코드베이스 곳곳에 흩어집니다:

- **아무도 감사할 수 없는 흩어진 문구.** 문자열은 Go 핸들러, React 컴포넌트, Vue 관리자 페이지, 스크립트에 흩어져 있습니다. 하드코딩된 리터럴은 일반 코드처럼 보이기 때문에 리뷰를 그냥 통과합니다.
- **여기는 고쳤는데 저기는 놓침.** 한 곳을 갱신하다가 다른 파일, 다른 프런트엔드, 다른 locale에 있는 중복을 놓치면 제품에는 한 문장의 두 가지 버전이 표시됩니다.
- **locale이 어긋남.** 각 프런트엔드와 백엔드가 각자의 문구를 유지하고, 번역은 기본 원문보다 뒤처지며, 사용자는 깨지거나 오래된 문장을 보게 됩니다.
- **생성 파일과 번역이 조용히 낡아감.** 한쪽에는 플레이스홀더가 추가되고 다른 locale에는 태그가 빠지며, 생성된 인터페이스가 더 이상 카탈로그와 맞지 않아도 실패 시 차단하는 검사가 없다면 결함이 그대로 출시됩니다.
- **불투명한 키와 원시 리터럴은 AI 수정을 검토 불가능하게 만듦.** `error.msg.42`는 검토자에게 아무것도 알려주지 않으며, 원시 문자열 수정은 놓치기 쉽고 여러 언어에 걸쳐 검증하기 어렵습니다.
- **하드코딩된 문자열은 i18n을 완전히 우회함.** 스캐너가 없으면 AI 에이전트는 여전히 `<button>Submit</button>` 또는 `errors.New("Payment failed")`를 코드에 직접 작성할 수 있습니다.
- **AI가 일부 언어만 수정하면 컴플라이언스 문제와 실제 손실이 발생합니다.** AI 에이전트가 영어 문구만 바꾸고 다른 locale에는 이전 문구가 남아 있으면 고객은 일관되지 않거나 혼란스럽고 잘못된 지침을 보게 됩니다. 이는 컴플라이언스 문제이자 실제 손실이며, 책임은 AI가 아니라 프로그래머에게 돌아갑니다.

## 요구 사항

- **하나의 중앙 관리 카탈로그** — Go 백엔드, React/Vue(및 JS/TS) 프런트엔드, 기타 일반 스택 전반의 모든 메시지와 오류 문자열을 관리합니다.
- **읽기 쉬운 식별자** — 불투명한 숫자 키가 아닌 `M_EN_repay_shareholder_loan__DrFj`와 같은 식별자를 사용합니다.
- **모든 언어를 동등하게 대우.** 초기화 시 기본 언어를 선택하고 추가 언어는 대칭적으로 취급합니다. 하드코딩된 기본값은 없으며 기본 대상 언어도 없습니다.
- **기계가 검증할 수 있는 일관성.** 누락된 번역, 알 수 없는 태그, 오래된 파일, 형식 동사 및 `{placeholder}` 불일치, 원시 리터럴 호출은 경고가 아니라 검증 실패로 처리합니다.
- **추적 가능한 리뷰.** 모든 메시지를 해당 변수, 원문, 번역, 정확한 `file:line` 참조에 매핑하여 사람과 에이전트가 코드와 문구 사이를 오갈 수 있습니다.
- **내보낼 수 있는 번역 표** — 사람이나 다른 AI 에이전트가 편집하고 다시 가져올 수 있으며, 되돌아오는 과정에서 원자적 검증을 수행합니다.
- **배포 가능한 단일 바이너리** — GitHub Releases, `go install`, npm(CLI + JS/TS/WASM API), Homebrew를 통해 제공되며, 설정 우선 워크플로와 런타임 서비스 없음을 특징으로 합니다.

## ai18n을 선택하는 이유

### 중앙 관리 · 추적 가능 · 검증 가능

- **중앙 관리 — 모든 문구를 한곳에서 관리.** 매니페스트가 유일한 진실 공급원입니다. 각 메시지는 안정적인 태그, 정식 기본 언어 원문, 참조 위치와 함께 한 번만 기록됩니다. locale 파일, 생성된 인터페이스, 검증은 모두 여기에서 파생되며 프런트엔드와 백엔드 어느 쪽도 별도의 사본을 두지 않습니다.
- **추적 가능 — 문구, 번역, 코드가 서로 연결됩니다.** 안정적인 태그가 코드와 텍스트를 분리하고, 읽기 쉬운 변수가 호출 지점을 스스로 문서화하며(`i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)`), SQLite 위치 인덱스(`ai18n locations`)와 매니페스트 참조가 모든 메시지를 locale 파일과 정확한 코드 줄로 연결합니다. 사람 검토자는 흩어진 파일을 grep하지 않고 Go 백엔드 오류부터 React/Vue UI까지 오가며 문자열을 따라갈 수 있습니다.
- **검증 가능 — 자동화된 검사로 일관성을 보장합니다.** `ai18n check`는 실패 시 차단 방식입니다. 누락/알 수 없는 태그, 빈 번역, `%` 동사 및 `{name}` 플레이스홀더의 개수/순서 불일치, 오래된 생성 파일, seed 표류, 해결되지 않은 참조, 원시 `i18n.M("literal")` 호출이 빌드를 실패시킵니다. `ai18n scan`은 카탈로그를 우회하기 전에 하드코딩된 프런트엔드/백엔드 문구를 찾아내는 최선 노력(best-effort) 탐지기를 추가합니다.

### 추가 설계 선택

- **사람이 검토할 수 있는 리뷰 표면.** 프런트엔드 문구와 백엔드 오류가 같은 카탈로그와 locale 디렉터리에 있으며 태그와 생성된 참조로 연결됩니다. 검토자는 하나의 풀 리퀘스트를 열어 원문, 번역, 생성된 인터페이스, 모든 사용 위치를 함께 확인할 수 있습니다. `README.md`, `docs/`, 에이전트 템플릿이 워크플로를 명확히 유지합니다.
- **결정적이고 seed 기반인 태그에는 데이터베이스가 필요 없습니다.** 태그는 짧고 손으로 쓰기 편하며, 구조적으로 충돌이 없고, 슬롯으로 되돌릴 수 있습니다. 런타임 난수나 재시도 루프가 없습니다. seed는 매니페스트에 저장되며, 이를 변경하거나 잃어버리면 모든 태그가 재설정되므로 초기화 시 한 번만 선택합니다.
- **생성 소스 + 표가 사람과 AI 에이전트 워크플로에 적합합니다.** `generate`는 네이티브 소스를 생성하고, `export`는 CSV/TSV 표를 생성하며, `import`는 편집을 원자적으로 적용하고, `check`는 모든 것을 검증합니다. 에이전트는 에이전트가 잘하는 편집을 하고, 도구는 생성과 검증을 담당합니다.
- **설정 우선 + 단일 바이너리.** 한 번의 `ai18n init`이 경로와 기본 locale을 JSON 또는 YAML에 기록하고(기존 대상을 보존), 이후 명령은 이를 자동으로 찾습니다. CLI는 정적 바이너리이므로 어떤 저장소나 CI 파이프라인에 도입해도 런타임이 필요 없습니다.

기술적 하이라이트: `github.com/FachengG/handyid v1.0.3`를 통한 결정적 태그(20자 알파벳 셔플, 4라운드 Feistel 순열, 폭 4–12, 4,311,578,947,360,000개 슬롯), 자동 Unidecode 로마자화 폴백을 갖춘 유니코드 보존 식별자, 엄격한 YAML/JSON 설정 파싱, SQLite 위치 인덱스, Go AST 스캔. 자세한 내용: [`docs/technical.md`](docs/technical.md) · [런타임 FAQ](docs/faq.md).

## 기능

- **설정 우선 YAML 또는 JSON** — `ai18n init --source-locale <locale>`은 기본적으로 `.ai18n.json`을 쓰고, `--config ai18n.yaml`로 YAML을 씁니다. 이후 명령은 `.ai18n.yaml`, `.ai18n.yml`, `ai18n.yaml`, `ai18n.yml`, `.ai18n.json`, `ai18n.json`을 자동으로 찾거나(먼저 일치하는 것 사용) `--config`를 사용합니다. 두 형식 모두 알 수 없는 필드를 거부합니다.
- **언어 중립** — 어떤 BCP-47 스타일 locale이든 작동합니다(`zh-CN`, `ja-JP`, `ko-KR`, `fr-FR`, `it-IT`, `de-DE`, `es-ES`, `pt-BR`, `ar`, ...). 기본 대상 언어는 없습니다. P.S. 표에는 일반적인 공식 locale이 나와 있으며, `manifest.json`의 `locale_codes`로 사용자 지정 식별자 토큰을 추가하거나 덮어쓸 수 있습니다.
- **안정적인 가변 길이 태그** — 슬롯별로 할당되는 4–12자 코드 앞에 `m_`을 붙입니다. 기본 내장 seed는 `"ai18n"`이며, 사용자 지정 seed는 초기화 시 `--seed <seed>` 또는 `--random-seed`(`ai18n-<16 hex>`, 예: `ai18n-3f9a1c2b7d4e5f60`)로만 의도적으로 분리된 네임스페이스를 만들 수 있습니다. seed를 변경하거나 잃으면 모든 태그가 재설정됩니다. 4자 세그먼트는 160,000개 태그를 수용하고, 이후 코드는 5자에서 12자까지 늘어납니다.
- **읽기 쉽고 locale을 인식하는 변수** — `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`, 예를 들어 `M_EN_repay_shareholder_loan__DrFj`(Go), `m_EN_repay_shareholder_loan__DrFj`(React/Vue/Python/JS/TS), 대문자 상수 대상의 경우 `M_EN_REPAY_SHAREHOLDER_LOAN__DrFj`, 중국어 원문의 경우 `M_CN_美好的一天__eH3P`. 대상 컴파일러가 원래 문자를 받을 수 없으면 식별자는 자동으로 Unidecode 병음/로마자 ASCII 단어로 저하됩니다.
- **다중 locale JSON 파일** — locale당 하나의 `<locale>.json` 파일이 태그를 텍스트에 매핑합니다. 기본 locale 파일은 태그를 정식 원문 문자열에 매핑합니다.
- **프런트엔드 및 백엔드** — React(`I18nProvider`/`useI18n`), Vue(`createI18n`/`provideI18n`/`useI18n`), Angular(`@Injectable` `I18nService`, `configure`/`t`), Go(`MessageKey` 또는 상수), Python, JavaScript/TypeScript, Rust, PHP, Java, C#, Ruby, Kotlin.
- **사람이 검토할 수 있는 산출물** — `generate`는 소스 파일을 생성하고, `export`는 CSV/TSV 표를 생성하며, `import`는 편집을 원자적으로 적용하고, `check`는 모든 것을 검증합니다. `docs/faq.md`는 언어 전환, 보간, 복수형, 날짜/숫자, SSR/하이드레이션, 누락된 번역, Go↔React 백엔드 오류를 다룹니다.
- **하드코딩 문구 스캐너** — `ai18n scan`은 원시 `i18n.M("literal")` 호출에 대해 **오류**를 보고하고, 의심스러운 하드코딩 UI/오류 텍스트(JSX 텍스트/속성, 대화상자, 토스트, Go 오류/http/gin 메시지, Python 메시지)에 대해 **경고**를 보고합니다. `ai18n-ignore`, `ai18n-ignore-file`, `scan_ignore` 규칙을 지원하며 CI용 `--strict`가 있습니다. 에이전트 루프(scan → `ai18n add`로 추가 → `ai18n check`로 검증)를 위해 설계되었습니다.
- **무시 규칙(gitignore 스타일)** — 설정 `ignore`(프로젝트 상대 경로, 접두사, glob)와 임의 디렉터리의 `.ai18nignore` 또는 `ai18nIgnore` 파일(한 줄에 패턴 하나, `#` 주석)로 생성물, vendor 등의 디렉터리를 제외합니다. Go 소스 스캔, 매니페스트 위치, SQLite 위치 인덱스, `watch`, `scan`에 적용됩니다. 패턴은 해당 디렉터리 기준 상대 경로이며, 중첩된 파일은 루트→깊은 디렉터리 순으로 겹치고 뒤의 일치가 우선합니다. `!`로 다시 포함할 수 있지만 gitignore 제한에 따라 무시된 부모 디렉터리 아래의 파일은 다시 포함할 수 없습니다. `*`, `**`, `?`, `[...]`, 앞의 `/` 앵커, 끝의 `/` 디렉터리, 끝의 `/**` 하위 트리를 지원하며 `/`가 없는 패턴은 어느 경로 세그먼트와도 일치합니다. ignore 파일 자체는 절대 스캔되지 않습니다. `scan_ignore`는 계속 스캐너 전용이며 내장 건너뛰기 디렉터리는 그대로입니다.
- **SQLite 변수 위치 인덱스 + watch** — `ai18n update`는 `backend/i18n/locations.sqlite`(`locations_db`로 설정 가능)를 유지하며, 각 메시지 참조의 파일, 1부터 시작하는 사람 친화적 `line`, 정확한 `i18n.VarName` 선택자 식의 0부터 시작하는 `start_byte`..`end_byte` 바이트 오프셋을 저장해 AI/에디터가 직접 수정하기 쉽게 합니다. 갱신은 증분 방식입니다. `indexed_files`에는 각 Go 파일의 SHA-256, 크기, `mtime_ns`가 기록되며, 크기와 mtime이 그대로면 내용을 읽지 않고 저장된 행을 재사용하고, 메타데이터만 변경되고 SHA-256이 같으면 행을 유지하면서 메타데이터만 갱신하며, 내용이 변경되거나 새로 추가된 파일은 다시 파싱해 해당 행을 교체하고, 삭제된 파일은 제거됩니다(`ai18n check`는 계속 전체 독립 스캔을 수행). `ai18n locations [--tag|--variable|--source|--file] [--json]`은 `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source`를 출력하고(JSON에는 `start_byte`/`end_byte` 포함), `ai18n watch [--interval <duration>] [--once]`는 초기 갱신 후 ignore 규칙을 적용해 파일 메타데이터(경로, 크기, 나노초 mtime)만 폴링하며(각 간격마다 모든 파일 내용을 읽지 않음) 메타데이터가 변경되면 Update를 실행합니다(`--once`는 갱신 한 번 후 종료). 폴링 간격은 설정 `watch_interval`(Go duration 문자열, 기본 `30s`, 허용 범위 `100ms..24h`)에서 가져오며 `--interval`로 덮어쓸 수 있습니다. `init --watch-interval <duration>`은 설정을 저장합니다. 유효하지 않거나 범위를 벗어난 값은 거부됩니다. 라이브러리: `Manager.Watch`, `ValidateWatchInterval`, `DefaultWatchInterval`, `MinWatchInterval`, `MaxWatchInterval`. 모든 플랫폼에서 메타데이터 폴링을 사용합니다(fsnotify/inotify 미사용). air의 `poll = true`와 같은 절충으로 Windows, Docker Desktop, WSL2에서도 같은 경로가 동작하도록 설계했습니다. macOS와 Linux는 검증되었고, Windows 바이너리는 빌드·배포되지만 Windows에서의 런타임 동작(포함 `watch`)은 아직 테스트되지 않았습니다.
- **실패 시 차단 검증** — 매니페스트/seed/태그 무결성, locale 완전성, `en*` CJK 규칙, 형식 동사, `{placeholder}` 개수/순서, 참조 위치, 생성 파일, 원시 `i18n.M("...")` 호출. CI와 에이전트를 위해 `--json` 출력을 제공합니다.
- **JS/TS + WebAssembly npm 패키지** — `npm install -g @good4everyone/ai18n`은 `ai18n` CLI 런처를 제공하고, `import { loadAi18n } from "@good4everyone/ai18n"`는 Go로 컴파일된 WASM 코어 위에서 결정적 태그/변수명/locale 코드 헬퍼를 제공합니다(TypeScript 타입, Node/브라우저 지원).
- **최소한의 의존성, 단일 정적 바이너리** — `github.com/FachengG/handyid v1.0.3`, `github.com/mozillazg/go-unidecode v0.2.0`, `gopkg.in/yaml.v3 v3.0.1`, `modernc.org/sqlite`(순수 Go). CLI는 하나의 정적 실행 파일로 설치됩니다.

## 설치

### GitHub Releases (사전 빌드 바이너리 및 아카이브)

사전 빌드된 정적 바이너리(`CGO_ENABLED=0`)가
[GitHub Releases](https://github.com/FachengG/ai18n/releases/latest)에 게시됩니다.
각 원시 자산은 해당 플랫폼용 독립 실행 파일입니다 — 다운로드하고 실행
권한을 부여한 뒤 `PATH`에 둡니다.

| 플랫폼 | 원시 바이너리 자산 | 아카이브 |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86 (32비트) | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |
| 체크섬 (모든 자산) | `checksums.txt` | |

각 아카이브에는 `ai18n`/`ai18n.exe`, `LICENSE`, `README.md`가 들어 있으며,
`checksums.txt`는 원시 바이너리와 아카이브를 모두 포함합니다.

> **Windows는 아직 테스트되지 않았습니다.** Windows 바이너리는 빌드·배포되며
> 크로스 플랫폼 메타데이터 폴링 watch 경로는 네이티브 Windows와
> Docker Desktop/WSL2에서 동작하도록 설계했지만, 유지관리자가 Windows에서
> 직접 실행해 검증하지는 않았습니다. Linux와 macOS는 검증되었습니다. Windows
> 문제를 발견하면 알려 주세요. WSL2에서는 `/mnt/c`보다 네이티브 ext4
> (`~/project` 등)에 프로젝트를 두는 것을 권장합니다.

```bash
# Linux x86-64
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-linux-amd64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# macOS Apple Silicon
curl -fsSL -o ai18n https://github.com/FachengG/ai18n/releases/latest/download/ai18n-darwin-arm64
chmod +x ai18n && sudo mv ai18n /usr/local/bin/ && ai18n version

# Windows x86-64 (save as ai18n.exe and add its directory to PATH)
curl.exe -fsSL -o ai18n.exe https://github.com/FachengG/ai18n/releases/latest/download/ai18n-windows-amd64.exe
.\ai18n.exe version
```

Linux ARM64/ARMv7/386, macOS Intel, Windows ARM64, FreeBSD의 경우 표에서
해당 자산 이름으로 바꿉니다. 다운로드를 검증하려면 자산을 자산 이름으로
저장하고 같은 릴리스의 `checksums.txt`로
`sha256sum -c checksums.txt --ignore-missing`을 실행합니다.

### Go 설치

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

Go 1.27+(`go.mod` 버전) 이상이 필요합니다. `ai18n`은 Go 라이브러리이기도
합니다: `import ai18n "github.com/FachengG/ai18n"`.

### npm (CLI 런처 + JavaScript/TypeScript WebAssembly API)

```bash
npm install -g @good4everyone/ai18n        # CLI launcher
npx @good4everyone/ai18n@latest --help     # or without installing
```

npm 런처는 첫 실행 시 일치하는 릴리스 바이너리를 다운로드하고
`checksums.txt`를 검증한 뒤 캐시에 저장하고 실행합니다. 같은 패키지가
Go로 컴파일된 WebAssembly 코어 위의 JS/TS API와 TypeScript 타입을
제공합니다:

```js
import { loadAi18n } from "@good4everyone/ai18n";
const ai18n = await loadAi18n();
ai18n.tagForSlot("ai18n", 1);                         // "m_DrFj"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"); // "M_CN_美好的一天__eH3P"
ai18n.localeCode("ja-JP");                            // "JP"
```

전체 API, 브라우저 관련 참고 사항, `AI18N_BINARY` / `AI18N_CACHE_DIR` 옵션은
[`npm/README.md`](npm/README.md)를 참고하세요. Node.js 18+가 필요합니다.

npm 패키지 이름은 `@good4everyone/ai18n`입니다. npm이 스코프 없는 `ai18n`을 기존 `a-i18n`과 너무 유사하다고 거부하기 때문입니다. 설치되는 명령은 여전히 `ai18n`입니다.

### Homebrew

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
```

이 tap은 태그된 소스에서 Go 1.27+로 CLI를 빌드하고 `ai18n version` /
`ai18n help`를 테스트로 실행합니다. Homebrew 7+에서는 서드파티 tap을
신뢰해야 합니다(`brew trust --tap FachengG/ai18n`). 체크아웃에서
`brew install --build-from-source ./Formula/ai18n.rb`로도 실행할 수 있습니다.

### 소스에서 빌드 (모든 CPU/OS)

**소스 코드가 제공됩니다.** 위의 사전 빌드 릴리스 자산이 사용자의 CPU/OS를
지원하지 않으면 Go 1.27+로 직접 컴파일하세요:

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# cross-compile for any Go-supported OS/arch:
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
# build the full nine-platform release matrix, archives, WASM and checksums locally:
make dist
make wasm
```

## 빠른 시작

프로젝트 루트에서 실행합니다. `ai18n init`에는 `--source-locale`이 필요하며,
내장 기본 기본 언어는 없습니다. 아래 태그는 내장 안정 기본 seed인 `ai18n`에서
나오므로 기본값을 쓰는 모든 프로젝트에서 재현 가능합니다(사용자 지정
`--seed` 또는 `--random-seed`는 태그를 바꿉니다).

```bash
ai18n init --source-locale en-US          # 1. configure + choose primary language
ai18n new-locale zh-CN                    # 2. optional: scaffold locales up front
ai18n new-locale ja-JP
ai18n add "Repay Shareholder Loan" \      # 3. add canonical message + translations
  --translation zh-CN="偿还股东借款" \
  --translation ja-JP="株主ローンを返済する"
ai18n add "Welcome, {name}" \
  --translation zh-CN="欢迎，{name}" \
  --translation ja-JP="ようこそ、{name}さん"
ai18n update                              # 4. refresh locations, SQLite index + generated files
ai18n check                               # 5. fail-closed validation
ai18n scan                                # 6. find remaining hardcoded copy
ai18n locations --source "Welcome"        # 7. jump to file:line references
# ai18n watch --interval 5s               # optional: keep the index fresh while editing (Ctrl-C to stop)
ai18n generate                            # regenerate Go output + configured targets
ai18n export translations.csv             # 8. optional table round-trip
# edit CSV/TSV (keep tag/source), then:
ai18n import translations.csv && ai18n check
```

`ai18n add`는 태그, 변수명, Go 사용 예를 출력합니다:

```text
$ ai18n add "Repay Shareholder Loan" --translation ja-JP="株主ローンを返済する"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set ja-JP translation for m_DrFj
```

`ai18n init`은 설정 파일, 매니페스트, 기본 locale 파일을 만들며, Go
`MessageKey` 파일과 SQLite 위치 인덱스는 `update`/`add`/`generate`가
작성합니다(Go 출력을 끄려면 `go_output: "none"`):

```text
.ai18n.json                   # project config (or YAML via --config ai18n.yaml)
backend/i18n/
  manifest.json               # seed, primary locale, tags/messages, optional locale_codes
  locales/en-US.json          # primary locale: tag -> canonical source text
  locales/zh-CN.json          # tag -> translation (additional locales)
  messages_gen.go             # Go MessageKey variables (on add/update/generate)
  locations.sqlite            # SQLite variable-location index (updated by ai18n update)
```

`--translation <locale>=<text>`에 전달된 locale은 자동으로 생성됩니다.
`new-locale`은 locale을 미리 만들거나 표에 열을 추가할 때만 필요합니다.
`ai18n missing`은 번역되지 않은 항목을 나열하고, `ai18n set <locale> --source
"<Source>" --text "<translation>"`은 태그나 생성 코드를 건드리지 않고 한 항목을
채웁니다. [`docs/cli.md`](docs/cli.md), [`docs/configuration.md`](docs/configuration.md),
[`docs/translation-tables.md`](docs/translation-tables.md)를 참고하세요.

## 지원되는 프런트엔드 및 백엔드

- **프런트엔드:** `react`(상수 + `I18nProvider`/`useI18n`), `vue`
  (상수 + `createI18n`/`provideI18n`/`useI18n`), `angular`(상수 +
  `@Injectable` `I18nService`, `configure`/`t`), 순수 `javascript`(`js`),
  `typescript`(`ts`).
- **백엔드:** `go`(`MessageKey` 모드 및 범용 상수), `python`,
  `javascript`(`js`), `typescript`(`ts`), `rust`, `php`, `java`, `csharp`
  (`cs`, `c#`), `ruby`(`rb`), `kotlin`(`kt`).

`ai18n generate --language <lang> --out <path>` 또는 설정의 `generate`
목록으로 대상을 선택합니다. 옵션: `package`(Go/Java/Kotlin), `namespace`
(PHP/C#), `class`(PHP/Java/C#/Kotlin). PHP를 제외한 모든 대상은
`Code generated by ai18n ... DO NOT EDIT.` 헤더 주석을 출력합니다. 형태,
별칭, 런타임 헬퍼는 [`docs/codegen.md`](docs/codegen.md)를 참고하세요.

## 문서

[`docs/README.md`](docs/README.md)에서 시작하세요.

| 문서 | 다루는 내용 |
| --- | --- |
| [`docs/configuration.md`](docs/configuration.md) | 설정 탐색, `init` 플래그, JSON/YAML 스키마, `table_output`, `locations_db`, `watch_interval`, `scan_dirs`, `scan_ignore`, `ignore`, 경로 규칙, seed 모델 |
| [`docs/cli.md`](docs/cli.md) | 전체 CLI 레퍼런스(`scan`, `locations`, `watch`, `status`, `completion` 포함), ignore 규칙 동작, 예제, JSON 보고서, 종료 코드, 문제 해결 |
| [`docs/codegen.md`](docs/codegen.md) | 13개 대상 전체, 생성 형태와 헤더, React/Vue/Angular 헬퍼, 일회성 및 라이브러리 생성 |
| [`docs/integration.md`](docs/integration.md) | Go + Vue, Python + React, JavaScript/Node.js + Angular 엔드투엔드, 런타임 연결, Gin/`net/http`, 래퍼 스크립트, CI/Containerfile 게이트 |
| [`docs/translation-tables.md`](docs/translation-tables.md) | CSV/TSV 내보내기와 가져오기, AI 에이전트 프롬프트, 배치 처리 |
| [`docs/technical.md`](docs/technical.md) | 아키텍처, seed/태그 알고리즘, 명명, 검증 엔진, SQLite 인덱스, 라이브러리 API, 릴리스 패키징 |
| [`docs/faq.md`](docs/faq.md) | 런타임 Q&A: 언어 전환, 보간, 복수형, 날짜/숫자, SSR/하이드레이션, 누락된 번역, 공유 Go↔React 오류 |
| [`docs/frameworks.md`](docs/frameworks.md) | Gin, net/http, Echo, Fiber, Chi; Flask, FastAPI, Django; Express, Fastify, NestJS; React, Vue, Angular 통합 |
| [`agents/README.md`](agents/README.md) | Claude Code / Cursor / Codex용 에이전트 템플릿, 스캐너 트리아지 루프, 자동 추가 및 배치 번역 워크플로 |
| [`TUTORIAL.md`](TUTORIAL.md) | 검증된 단계별 안내(Python, Node.js, Rust, PHP, Java, C#, Ruby, Kotlin 예제 포함) |
| [`examples/README.md`](examples/README.md) | 저장소에 커밋되어 CI로 검증되는 세 가지 풀스택 예제: Vue + Go, React + Python(Flask/FastAPI/Django), Angular + JavaScript/Node.js(`backend/` + `frontend/`, 6개 locale) |
| [`npm/README.md`](npm/README.md) | npm CLI 런처 및 JS/TS WebAssembly API 문서 |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | 개발, 테스트, seed/형식 동결, 문서 동등성, AI 서명 비허용 정책 |
| [`SECURITY.md`](SECURITY.md) | 보안 정책, 비공개 신고, 보안 모델 및 트레이드오프 |
| [`CHANGELOG.md`](CHANGELOG.md) | 릴리스 이력 |
| [`README.zh-CN.md`](README.zh-CN.md) · [`README.ja.md`](README.ja.md) · [`README.ko.md`](README.ko.md) · [`README.es.md`](README.es.md) | README 번역 |

## 기여 및 보안

기여를 환영합니다. 개발 환경, seed/형식 동결 규칙, 테스트, 코드 스타일,
문서 동등성, 서명 정책(AI 서명 비허용)은 [`CONTRIBUTING.md`](CONTRIBUTING.md)를
참고하세요. 보안 문제는 [`SECURITY.md`](SECURITY.md)를 따르고 GitHub의 비공개
취약점 신고를 통해 비공개로 보고하세요. 공개 이슈를 열지 마세요.

## 개발

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
gofmt -l . && go vet ./... && go test ./...
make example-check      # validate all three examples + run Go/Python/Node tests
make npm-test           # build wasm + run JS/TS package tests (Node 18+)
make wasm && make npm-pack
go build -o bin/ai18n ./cmd/ai18n
```

`catalog.go`는 매니페스트/locale 관리자, 태그 코덱, Go `MessageKey` 출력,
검증, 소스 스캔을 담당하며, `scan.go`는 하드코딩 문구 스캐너, `tools.go`는
설정, 표 가져오기/내보내기, 코드 생성, `locations_db.go`는 SQLite 인덱스
유지, `internal/localeid`는 언어 하위 태그를 식별자 토큰으로 매핑하며,
`cmd/ai18n/main.go`는 CLI입니다. `wasm/`은 Go로 컴파일된 WebAssembly
브리지, `npm/`은 npm 패키지입니다. 릴리스는 `make dist`로 교차 빌드됩니다
(정적, `CGO_ENABLED=0`).

## 연락처

**Facheng Guo**가 만들고 유지 관리합니다.

- 이슈 및 기능 요청: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- 기타 연락처는 영문 [README.md](README.md)를 참고하세요.

## P.S. 일반 locale 식별자 코드 (참고)

`ai18n`은 유효한 BCP-47 스타일 locale 태그를 모두 허용합니다. 이 표는 일반적인
언어 하위 태그와 생성 변수명에 사용되는 식별자 `Code`에 대한 참고 자료이며,
편의를 위한 것이지 닫힌 목록이 아닙니다.

| 언어 하위 태그 | 코드 | 언어 하위 태그 | 코드 |
| --- | --- | --- | --- |
| `af` | `AF` | `am` | `AM` |
| `ar` | `AR` | `az` | `AZ` |
| `bg` | `BG` | `bn` | `BD` |
| `bs` | `BA` | `ca` | `CA` |
| `cs` | `CZ` | `cy` | `CY` |
| `da` | `DK` | `de` | `DE` |
| `el` | `GR` | `en` | `EN` |
| `es` | `ES` | `et` | `EE` |
| `eu` | `EU` | `fa` | `IR` |
| `fi` | `FI` | `fr` | `FR` |
| `ga` | `GA` | `gd` | `GD` |
| `gl` | `GL` | `gu` | `GU` |
| `ha` | `HA` | `he` | `HE` |
| `hi` | `HI` | `hr` | `HR` |
| `hu` | `HU` | `hy` | `HY` |
| `id` | `ID` | `ig` | `IG` |
| `is` | `IS` | `it` | `IT` |
| `ja` | `JP` | `jv` | `JV` |
| `ka` | `GE` | `kk` | `KZ` |
| `km` | `KH` | `kn` | `KN` |
| `ko` | `KR` | `ku` | `KU` |
| `ky` | `KG` | `lo` | `LA` |
| `lt` | `LT` | `lv` | `LV` |
| `mk` | `MK` | `ml` | `ML` |
| `mn` | `MN` | `mr` | `MR` |
| `ms` | `MY` | `my` | `MM` |
| `ne` | `NP` | `nl` | `NL` |
| `no` | `NO` | `or` | `OR` |
| `pa` | `PA` | `pl` | `PL` |
| `ps` | `PS` | `pt` | `PT` |
| `ro` | `RO` | `ru` | `RU` |
| `rw` | `RW` | `si` | `LK` |
| `sk` | `SK` | `sl` | `SI` |
| `sn` | `ZW` | `so` | `SO` |
| `sq` | `AL` | `sr` | `RS` |
| `sv` | `SV` | `sw` | `KE` |
| `ta` | `IN` | `te` | `TE` |
| `tg` | `TJ` | `th` | `TH` |
| `tl` | `PH` | `tr` | `TR` |
| `uk` | `UA` | `ur` | `PK` |
| `uz` | `UZ` | `vi` | `VI` |
| `wuu` | `WU` | `xh` | `ZA` |
| `yo` | `YO` | `yue` | `HK` |
| `zh` | `CN` | `zu` | `ZA` |

일반적인 공식 locale 태그는 언어 + 지역을 사용합니다. 예: `en-US`, `zh-CN`,
`ja-JP`, `ko-KR`, `fr-FR`, `de-DE`, `es-ES`, `pt-BR`, `hi-IN`, `ar-SA`, `bn-BD`,
`ru-RU`, `ur-PK`, `id-ID`, `sw-KE`, `ta-IN`, `te-IN`, `mr-IN`, `pa-IN`, `jv-ID`.
공식 `ll-CC`/`ll-Script-CC` 태그나 프로젝트 자체 관례를 사용할 수 있으며,
`en`, `zh`, `ja`처럼 언어만 있는 태그도 작동합니다. 식별자 `Code` 열은
**언어 하위 태그**에서만 파생되므로 같은 언어의 변형은 같은 코드를 공유합니다
(`zh-CN`/`zh-TW` → `CN`, `pt-BR`/`pt-PT` → `PT`, `en-US`/`en-GB` → `EN`).
위에 나열되지 않은 덜 일반적인 언어도 작동합니다 — 목록에 없는 언어 하위
태그는 그대로 대문자로 변환되며(예: `is-IS` → `IS`), 빈 하위 태그는 `XX`로
폴백합니다.

**사용자 지정 코드가 필요하신가요?** `manifest.json`에 `locale_codes`를
추가하여 언어 하위 태그나 전체 locale을 원하는 식별자 토큰으로 매핑할 수
있습니다(1–16개의 ASCII 영문자/숫자, 영문자로 시작):

```json
{ "locale_codes": { "tlh": "KLI", "sr": "SRB" } }
```

`ai18n check`가 이 항목들을 검증하며, 변수명과 코드 생성은 사용자 지정 토큰을
일관되게 사용합니다.
