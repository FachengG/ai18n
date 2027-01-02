**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# ai18n 설계 문서

`ai18n`은 AI 시대를 위한 메시지 카탈로그 도구입니다. AI 코딩 에이전트는 사용자 대상 문구와 오류 메시지를 포함한 코드를 빠르게 작성하고 수정하지만, 사람은 여전히 출시되는 내용을 이해하고 검토하고 승인해야 합니다. 이 문서는 `ai18n`의 설계 결정을 설명합니다. 정확한 API 시그니처, 파일 형식, CLI 출력은 [`technical.md`](technical.md), [`configuration.md`](configuration.md), [`cli.md`](cli.md)를 참고하세요.

## 목표와 비목표

**목표**

- **중앙 관리:** 모든 사용자 대상 메시지와 오류 문자열을 하나의 매니페스트에 두고, 정식 기본 언어 원문과 locale별 JSON 파일을 유지합니다.
- **추적 가능:** 각 메시지에 안정적인 태그, 읽기 쉬운 생성 변수명, 프런트엔드/백엔드용 생성 인터페이스, 정확한 소스 참조(`file:line` 및 바이트 오프셋)를 부여합니다.
- **검증 가능:** `ain check`는 누락된 번역, 오래된 생성 파일, seed/태그 표류, 플레이스홀더/포맷 동사 불일치, 원시 `i18n.M("literal")` 호출을 실패 시 차단(fail-closed) 방식으로 막습니다. `ain scan`은 카탈로그를 우회하는 하드코딩 문구를 찾습니다.
- **사람이 검토하도록 설계:** 검토자는 저장소 하나를 열어 정식 원문, 번역, 생성 인터페이스, 모든 사용 위치를 함께 볼 수 있습니다. "AI가 생성하고, 사람이 검토하며, ai18n이 모든 것을 연결합니다."

**비목표:** `ai18n`은 런타임 번역 서비스, 복수형/날짜 포맷 엔진, 비밀 저장소가 아닙니다. 태그와 seed는 결정적 식별자이며 인증 토큰이 아닙니다. 런타임 i18n 동작(언어 전환, 복수형 규칙, 날짜/숫자 포맷, SSR/하이드레이션, 폴백)은 [`faq.md`](faq.md)를 참고하세요.

## 왜 이런 설계가 필요한가

- **흩어진 문구는 감사할 수 없습니다.** Go 핸들러, React/Vue/Angular 컴포넌트, 스크립트에 하드코딩된 문자열은 평범한 코드처럼 보여 리뷰를 통과합니다.
- **한곳을 고치고 다른 곳을 잊습니다.** 영어 원문만 갱신하고 다른 언어 번역을 갱신하지 않으면 locale 간 문구가 조용히 어긋납니다.
- **AI의 부분 수정은 컴플라이언스와 실제 위험을 만듭니다.** 에이전트가 영어만 갱신하면 고객은 다른 언어에서 오래되거나 모순된 안내를 보게 됩니다. 손실은 AI가 아니라 프로그래머에게 돌아갑니다. 중앙 관리와 fail-closed 검사가 이런 누락을 출시 전에 드러냅니다.
- **불투명한 키는 리뷰할 수 없습니다.** `error.msg.42`는 검토자에게 아무 의미가 없지만 `EN_DrFj_hello_world`는 코드와 diff에서 스스로 설명됩니다.

## 아키텍처

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/ (JSON 또는 .i18n 소스)
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ain check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin/Swift)
```

- **`internal/catalog/catalog.go`**: 매니페스트/로케일 관리, 결정적 태그 코덱, 변수 명명, 검증, Go AST 사용 위치 스캔.
- **`internal/catalog/tools.go`**: CSV/TSV 테이블 왕복 및 23개 코드 생성 대상(14개 언어 대상 + Apple strings 및 런타임/템플릿 대상).
- **`internal/catalog/scan.go`**: 하드코딩 문구 스캐너 오케스트레이션(오류/경고 계층).
- **`internal/scan/`**: 파서 기반 JS/TS/JSX/TSX/Vue 엔진(번들된 esbuild 파서, `internal/thirdparty/esbuild/`, `jsparse` 어댑터 경유, Vue SFC 분할, 규칙 레지스트리 `rules.go`, 픽스처 코퍼스, 결정적 규칙 메타데이터).
- **`internal/codegen/`**: 코드 생성 대상 레지스트리와 내장 런타임 템플릿(`templates/*.tmpl`); 대상 메타데이터와 템플릿은 여기에 있고 렌더링은 `internal/catalog`에 남습니다.
- **`internal/naming/`**: 태그 코덱, 로케일 식별자, 생성 변수 명명 경량 헬퍼(WASM 브리지 공용).
- **`internal/config/`**: 엄격한 프로젝트 설정 모델, 검증, JSON/YAML 읽기/쓰기.
- **`internal/index/`**: 위치 인덱스 타입, SQLite 쿼리 헬퍼, watch 간격 검증.
- **`internal/doctor/`**: doctor 보고서 타입과 시드/버전/대상 진단 헬퍼.
- **`internal/catalog/frontend.go`**: `frontend_source_dirs` 프런트엔드 사용/미지 참조 스캐너.
- **`internal/catalog/backfill.go`**: 결정적 의미 키 자동 백필.
- **`internal/catalog/comments.go`**: 전 언어 `Translations:` 생성 주석 포맷.
- **`internal/catalog/order.go`**: 결정적 SHA-256 셔플 출력 순서.
- **`internal/catalog/retag_hint.go`**: 오래된 생성 변수 재태그 후보 힌트.
- **`internal/catalog/doctor.go`**: 읽기 전용 `ain doctor` 진단.
- **`internal/catalog/ignore.go`**: gitignore 스타일의 공유 무시 매처.
- **`internal/catalog/locations.go` / `internal/catalog/locations_db.go`**: 증분 SQLite 위치 인덱스.
- **`internal/catalog/watch.go`**: 메타데이터 폴링 워처.
- **`cmd/ain`**: CLI; **`cmd/ai18n-wasm/` + `npm/`**: WebAssembly 브리지와 npm 채널.
- **`internal/localeid`**: 내장 언어 하위 태그 → 식별자 코드 표.

## 카탈로그와 식별자

- **설정 우선:** `ain init --source-locale <locale>`이 설정, `manifest.json`, 기본 locale 파일을 생성합니다. 설정은 엄격한 JSON/YAML(알 수 없는 필드 거부)입니다. 모든 BCP-47 스타일 locale을 사용할 수 있으며 기본 대상 언어는 없습니다. 기본 레이아웃은 `backend/i18n/`, `go_source_dirs` 기본값은 `backend`와 `cmd`이며 모두 설정 가능합니다.
- **안정적인 태그:** 4–12자(handyid Basic 모드, 접두사 없음). `github.com/FachengG/handyid v1.0.9`이 생성하는 필기 친화적 20자 알파벳(셔플 알파벳 + 4라운드 Feistel 치환, 약 4.3×10¹⁵ 슬롯)을 사용합니다. seed는 `manifest.json`에 저장됩니다. 내장 기본 seed는 `ai18n`이며, 사용자 지정 평문 문자열 seed(`--seed` 또는 랜덤 평문 `--random-seed`)는 init 시에만 선택해 모든 태그의 네임스페이스를 분리합니다. handyid 구조화 seed 값, Enhanced/체크섬 프로필, 암호 모드, 서명은 사용하지 않습니다. seed를 변경하거나 잃으면 모든 태그가 재설정됩니다. CLI가 경고하고 `check`가 표류 시 차단합니다.
- **읽기 쉬운 변수명:** `<PRIMARY>_<UNID>_<slug>`(예: `EN_DrFj_hello_world`, `JP_5yjP_こんにちは`, `CN_eH3P_美好的一天`). 대상 컴파일러가 허용하면 원래 Unicode를 유지하고, 그렇지 않으면 Unidecode 로마자화/병음으로 폴백합니다. 내장 `localeid` 표는 88개 언어 하위 태그를 다루며(아래 P.S. 참고 표 참조), 알 수 없는 하위 태그는 대문자화하고 manifest `locale_codes`로 재정의/확장할 수 있습니다.
- **검증:** `ain check`는 매니페스트/seed/태그 무결성, locale 완전성, 영어 locale의 CJK 규칙, Go `%` 포맷 동사, `{name}` 플레이스홀더 개수/순서, 참조 위치, 생성 파일 최신성, Go `i18n.EN_*` 사용(원시 `i18n.M("literal")`은 실패)을 검증합니다.

## 증분 위치 인덱스와 watch

- **SQLite 인덱스:** 기본으로 manifest 옆의 `locations.sqlite`(예: `backend/i18n/locations.sqlite`)에 `indexed_files(file, sha256, size, mtime_ns, scanned_at)`와 `message_locations(tag, variable, source, file, line, start_byte, end_byte)`를 저장합니다. `line`은 사람을 위해 1부터 시작하고, `start_byte..end_byte`는 정확한 `i18n.VarName` 선택자 또는 의미 키 문자열 리터럴을 가리키는 0부터 시작하는 오프셋으로 AI/에디터가 직접 수정하기 좋습니다.
- **증분 갱신:** `ain update`는 먼저 `size`와 `mtime_ns`를 비교해 변하지 않으면 파일을 읽지 않고 저장된 행을 재사용합니다. 메타데이터가 바뀌면 SHA-256으로 메타데이터만 바뀐 경우(행 유지)와 내용 변경/새 파일(재파싱)을 구분하고 삭제된 파일의 행을 제거합니다. `ain check`는 항상 완전한 독립 스캔입니다. 인덱싱 대상은 Go 소스 참조뿐이며, 프런트엔드 사용은 소스 파일을 직접 스캔합니다.
- **무시 규칙:** 설정 `ignore`와 디렉터리별 `.ai18nignore`/`ai18nIgnore` 파일이 gitignore 스타일 패턴(`*`, `**`, `?`, `[...]`, 선행 `/`, 후행 `/`, 후행 `/**`, `!` 재포함)을 지원하며 Go 스캔, 위치 인덱스, `watch`, `scan`에 적용됩니다. `scan_ignore`는 스캐너 전용입니다.
- **Watch(air 스타일 폴링):** `ain watch`는 항상 이식 가능한 메타데이터 폴링(경로, 크기, 나노초 mtime)을 사용하며 fsnotify/inotify OS 이벤트에 의존하지 않습니다. air의 `poll = true` / `poll_interval` 절충과 같습니다. 네이티브 이벤트는 Docker Desktop, WSL2, `/mnt/c`(9P) 경계에서 신뢰할 수 없습니다. 간격은 기본 30s이며 100ms–24h로 설정 가능합니다(`watch_interval`, `--interval`). 트레이드오프: 크기와 나노초 mtime이 모두 같은 편집은 메타데이터가 바뀔 때까지 감지되지 않습니다. macOS와 Linux는 검증되었고, Windows 바이너리는 빌드·게시되지만 Windows watch는 **아직 테스트되지 않았습니다**(`configuration.md#watch-platform-behavior` 참고).

## 스캐너와 코드 생성

- **스캐너:** `ain scan`은 원시 `i18n.M("literal")`을 오류로, 규칙 기반으로 감지한 하드코딩 UI/오류 문구를 경고로 보고합니다(JS/TS/JSX/TSX/Vue는 파서 기반 AST 규칙, Go/Python/Swift는 휴리스틱 정규식/어휘 규칙). `ai18n-ignore`/`ai18n-ignore-file`, 공유 무시 규칙, `--strict`를 지원합니다. HTML/JSX `<code>`/`<pre>` 내부 텍스트는 마스킹하고, `package` 절 앞에 표준 `// Code generated ... DO NOT EDIT.` 헤더가 있는 Go 파일은 건너뛰며, JSX/Vue 텍스트나 문자열 속성의 날짜/시간 자리표시자 토큰은 보고하지 않습니다.
- **코드 생성:** 14개 언어 대상(`go`, `python`, `javascript`/`js`, `typescript`/`ts`, `react`, `vue`, `angular`, `rust`, `php`, `java`, `csharp`, `ruby`, `kotlin`, `swift`) 및 런타임/리소스 대상(`apple_strings`, `go_runtime`, `namespace_manifest`, `key_map`, `locale_json`, `locale_json_keyed`, `vue_runtime`, `markdown`/`template`)이 네이티브 상수와 런타임 헬퍼(Go의 `MessageKey`, React의 `I18nProvider`/`useI18n`, Vue의 `createI18n`/`provideI18n`/`useI18n`/`createReactiveI18n`, Angular의 `@Injectable` `I18nService` 등)를 생성합니다. `message_namespace`/`message_scope`/`message_keys`/`message_keys_file` 필터를 지원하며, 설정된 대상은 `add`/`set`/`update`/`generate`에서 갱신되고 check에서 최신성을 검사합니다. 생성 메시지 주석에는 전 언어 `Translations:` 목록이 포함되고, `.i18n` 메타데이터 주석은 기본 `compact`(메타데이터가 있는 모든 항목에 한 줄; `duplicates`는 `compact`의 이전 별칭)이며, 카탈로그 파생 출력은 로케일/대상 전체에서 동일한 결정적 SHA-256 셔플 순서를 사용합니다.
- **번역 테이블:** `export`/`import` CSV/TSV, 원자적 검증, 태그와 플레이스홀더 보존. 스프레드시트 또는 AI 에이전트 워크플로에 적합합니다.

## 의미 메타데이터, 배치 마이그레이션, 진단

- **선택적 메타데이터:** 메시지에 `key`(고유 의미 식별자), `context`(동일 원문 구분), `description`, `namespace`, `scope`(`frontend`/`backend`/`shared`)를 지정할 수 있습니다. 쓰기 경로는 key가 없는 메시지에 결정적 의미 키를 자동 백필하며(기존 key는 보존) 키 맵과 메타데이터 주석을 항상 사용할 수 있게 합니다. 다른 메타데이터가 없는 경우의 내용은 그대로 유지됩니다. gettext `msgctxt`와 Fluent ID처럼 원문을 바꾸지 않고 같은 영어 문구에 문맥별 번역을 유지할 수 있습니다.
- **식별자와 키 맵:** key가 있는 메시지는 key로 변수명을 만듭니다(`sync.readiness.title` → `EN_DrFj_sync_readiness_title`). key가 있는 카탈로그는 의미 키 맵(Go `MessageKeys`, JS/TS/React/Vue/Angular `messageKeys`, Python `MESSAGE_KEYS`)을 출력하며, 생성된 프런트엔드 `t()`는 태그와 의미 키를 모두 해석합니다.
- **공백 보존:** `Add` / `AddMessage` / `SetTranslation`은 원문과 번역의 공백을 보존합니다. CLI 파일/stdin 입력은 `--exact`가 아닌 한 마지막 줄바꿈 하나만 제거합니다.
- **배치 추가와 마이그레이션:** `ain add --batch-file`(JSON 배열/NDJSON)과 `ain migrate`(중첩 레거시 JSON)는 모든 항목을 원자적으로 검증하고 manifest/locale/생성 파일을 한 번만 씁니다(선형). `--dry-run`, `--no-generate`, `--json`을 지원하며 동일 key+source는 재사용되어 재실행이 멱등합니다.
- **진단:** `ain doctor [--json]`은 읽기 전용 상태 점검과 실행 가능한 힌트를 제공합니다. `locations_db: none`으로 선택적 SQLite 인덱스를 끄더라도 Go 소스 스캔의 manifest 위치 갱신은 계속됩니다. 오래된 `EN_<old-tag>_<slug>` 참조에는 같은 locale-code 접두사와 slug의 manifest 메시지가 있으면 정렬된 `(did you mean EN_...? ...)` 후보 힌트가 덧붙습니다.
- **조사 기반:** gettext(`msgctxt`/`msgmerge`), Fluent(ID와 값 분리), vue-i18n/i18next(키·네임스페이스·런타임), Lingui(명시 ID와 카탈로그), goi18n(병합), 프런트엔드 추출기를 참고했습니다. 이전 계획 항목(Go runtime 생성, 반응형 Vue runtime, namespace 지연 청크, 프런트엔드 사용 스캔, 생성기 버전 헤더, 플레이스홀더 순서 처리)은 구현되었습니다. 아래 런타임 및 워크플로 확장을 참고하세요.

- **런타임 및 워크플로 확장:** 생성된 `go_runtime`은 manifest/locales를 embed하고 scope 필터 카탈로그와 번역 헬퍼를 제공합니다. `namespace_manifest`는 서버가 읽을 수 있는 namespace/key/tag/scope 메타데이터를 출력합니다. Vue runtime은 반응형 locale, Intl 포맷, `te`, `I18nT` 슬롯 보간을 추가합니다. `frontend_source_dirs`는 프런트엔드 사용/미지 참조 검사를, `placeholder_order: any`는 이름 있는 플레이스홀더의 자연스러운 재정렬을 허용하면서 개수 검증을 유지합니다. 생성 헤더에는 schema/seed/version 출처가 포함됩니다. `go_output`은 자체 완결형(필요 시 최소 `MessageKey` 타입)이고, `go_runtime`은 `Source`/`Text`를 내보냅니다. Vue runtime은 전역 폴백과 `createI18nPlugin`을 추가합니다.

## 배포 설계

각 채널은 [`install/`](install/README.md) 아래에 전용 페이지가 있고, 저장소 내 해당 위치에 채널 README가 있습니다.

- **GitHub Releases**([가이드](install/github-releases.md)): 21개 플랫폼(순수 Go SQLite가 지원하는 모든 `GOOS`/`GOARCH` 대상)용 정적 `CGO_ENABLED=0` 바이너리, `.tar.gz`/`.zip` 아카이브, `checksums.txt`. Windows 자산은 게시되지만 런타임 테스트는 하지 않았습니다.
- **go install**([가이드](install/go-install.md)): Go 1.27+의 Go module proxy를 사용합니다. ldflags 없이도 Go build info에서 버전을 읽습니다.
- **npm**([가이드](install/npm.md), [`npm/README.md`](../npm/README.md)): JavaScript/TypeScript 패키지입니다. 패키지 이름은 `@good4everyone/ai18n`이며(npm이 bare `ai18n`을 기존 `a-i18n`과 너무 비슷하다고 거부하기 때문이고, 설치되는 명령은 `ain`입니다), Node.js CLI 런처가 일치하는 릴리스 바이너리를 내려받아 SHA-256 검증하며 같은 패키지가 WebAssembly JS/TS API도 제공합니다.
- **소스 빌드**([가이드](install/source.md)): `make build`, 크로스 컴파일 플래그, 로컬 `make dist`/`make wasm`/`make npm-pack`.

## 검토 가능성과 불변 조건

- 매니페스트가 유일한 진실 공급원이며 locale 파일, 생성 코드, 인덱스 행은 모두 여기서 파생됩니다.
- 1.1.x 계열에서는 태그와 매니페스트/locale 형식을 동결합니다. 형식 마이그레이션 없이 태그/슬롯 의미를 바꿀 수 없습니다.
- 기본 언어와 추가 언어는 대칭입니다. 코드나 픽스처에 기본 대상 언어를 하드코딩하지 않습니다.
- 프로젝트가 init에서 명시적으로 사용자 seed를 선택하지 않는 한 기본 seed `ai18n`을 유지합니다. seed를 바꾸면 모든 태그가 재설정됩니다.
- 저장소에 AI 저자 표기를 추가하지 않습니다. 커밋과 릴리스는 사람 메인테이너에게만 귀속됩니다.

### 공식 locale 예

일반적인 공식 BCP-47 스타일 태그(언어 + 지역) 참고:

| 공식 locale 예 | 하위 태그 | 코드 | 공식 locale 예 | 하위 태그 | 코드 |
| --- | --- | --- | --- | --- | --- |
| `ar-SA` | `ar` | `AR` | `bg-BG` | `bg` | `BG` |
| `bn-BD` | `bn` | `BD` | `cs-CZ` | `cs` | `CZ` |
| `da-DK` | `da` | `DK` | `de-DE` | `de` | `DE` |
| `el-GR` | `el` | `GR` | `en-US` | `en` | `EN` |
| `es-ES` | `es` | `ES` | `et-EE` | `et` | `EE` |
| `fa-IR` | `fa` | `IR` | `fi-FI` | `fi` | `FI` |
| `fr-FR` | `fr` | `FR` | `he-IL` | `he` | `HE` |
| `hi-IN` | `hi` | `HI` | `hr-HR` | `hr` | `HR` |
| `hu-HU` | `hu` | `HU` | `id-ID` | `id` | `ID` |
| `it-IT` | `it` | `IT` | `ja-JP` | `ja` | `JP` |
| `ko-KR` | `ko` | `KR` | `lt-LT` | `lt` | `LT` |
| `lv-LV` | `lv` | `LV` | `ms-MY` | `ms` | `MY` |
| `nl-NL` | `nl` | `NL` | `no-NO` | `no` | `NO` |
| `pl-PL` | `pl` | `PL` | `pt-BR` | `pt` | `PT` |
| `ro-RO` | `ro` | `RO` | `ru-RU` | `ru` | `RU` |
| `sk-SK` | `sk` | `SK` | `sl-SI` | `sl` | `SI` |
| `sr-RS` | `sr` | `RS` | `sv-SE` | `sv` | `SV` |
| `sw-KE` | `sw` | `KE` | `ta-IN` | `ta` | `IN` |
| `th-TH` | `th` | `TH` | `tl-PH` | `tl` | `PH` |
| `tr-TR` | `tr` | `TR` | `uk-UA` | `uk` | `UA` |
| `ur-PK` | `ur` | `PK` | `vi-VN` | `vi` | `VI` |
| `zh-CN` | `zh` | `CN` |  |  |  |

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

`ain check`가 이 항목들을 검증하며, 변수명과 코드 생성은 사용자 지정 토큰을
일관되게 사용합니다.

## 검증된 예제 스택(최신 안정 버전)

세 앱 예제는 4개 로케일(`en-US`, `zh-CN`, `es-ES`, `ja-JP`), README 예제는 5개(`en-US`, `zh-CN`, `ja-JP`, `ko-KR`, `es-ES`)를 검증했습니다. 의존성은 테스트 중에만 설치 후 제거했고 소스만 남습니다(락파일/생성물은 무시, 단 `examples/readme` 생성 README는 추적 대상).

| Example | Runtime / libraries actually tested | Language / version tested |
| --- | --- | --- |
| Vue 3 + Go | Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3, vue-tsc 3.4.5; Go 1.27.5, Gin 1.13.0; Node.js 26.15.1 / npm 11.21.3 | Go, Python-independent JS/TS toolchain; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Go tests/API tests |
| React + Python | React 19.3.1, React DOM 19.3.1, Vite 8.4.6, @vitejs/plugin-react 6.4.0, TypeScript 7.1.2; Python 3.14.3, Flask 3.1.3 (Werkzeug 3.1.9, Jinja2 3.1.6) | Python 3.14, JS/TS; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Flask HTTP tests |
| Angular + Node.js | Angular 22.3.4 (core/common/compiler/platform-browser/forms), @angular/build 22.3.2, @angular/cli 22.3.2, @angular/compiler-cli 22.3.4, TypeScript 6.0.3, RxJS 7.8.2, tslib 2.9.1, Express 5.3.0 | TypeScript/JavaScript, Node.js 26.15.1 / npm 11.21.3; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `ng build` + Express HTTP tests |
