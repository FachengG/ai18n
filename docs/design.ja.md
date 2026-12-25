**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# ai18n 設計ドキュメント

`ai18n` は AI 時代のためのメッセージカタログツールです。AI コーディングエージェントはユーザー向けの文言やエラーメッセージを含むコードを素早く書き換えますが、出荷される内容を人間がレビューし、翻訳し、承認する必要は依然としてあります。この文書では `ai18n` の設計判断を説明します。正確な API シグネチャ、ファイル形式、CLI 出力は [`technical.md`](technical.md)、[`configuration.md`](configuration.md)、[`cli.md`](cli.md) を参照してください。

## 目標と非目標

**目標**

- **集中管理：** ユーザー向けメッセージとエラー文字列を 1 つの manifest に集約し、正典となるプライマリ言語原文とロケール別 JSON ファイルを保持します。
- **追跡可能：** 各メッセージに安定したタグ、可読な生成変数名、フロントエンド／バックエンド向けの生成インターフェース、正確なソース参照（`file:line` とバイトオフセット）を持たせます。
- **検証可能：** `ai18n check` はフェイルクローズドで、翻訳欠落、古い生成物、プレースホルダー／書式動詞の不一致、seed／タグのずれ、生の `i18n.M("literal")` 呼び出しを拒否します。`ai18n scan` はカタログを迂回するハードコード文言を検出します。
- **人間がレビューできる設計：** レビュアーは 1 つのリポジトリを開くだけで、正典原文、翻訳、生成インターフェース、すべての使用行を確認できます。「AI が生成し、人間がレビューする。ai18n がすべてをつなぐ。」

**非目標：** `ai18n` はランタイム翻訳サービス、複数形／日付フォーマットエンジン、シークレットストアではありません。タグと seed は決定的な識別子であり、認証トークンではありません。ランタイムの i18n 挙動（言語切替、複数形、日付／数値フォーマット、SSR／ハイドレーション、フォールバック）は [`faq.md`](faq.md) を参照してください。

## この設計が必要な理由

- **散らばった文言は監査できない。** Go ハンドラー、React/Vue/Angular コンポーネント、スクリプトにハードコードされた文字列は普通のコードに見え、レビューをすり抜けます。
- **片方直して別の場所を忘れる。** 英語原文だけを更新して他言語の翻訳を更新しないと、ロケール間のずれが静かに広がります。
- **AI による部分的な編集はコンプライアンスと実害のリスクになる。** エージェントが英語だけを更新すると、顧客には他言語で古い説明や矛盾した説明が表示されます。損失は AI ではなくプログラマーに降りかかります。集中管理とフェイルクローズド検証により、そうした穴をリリース前に可視化します。
- **不明瞭なキーはレビューできない。** `error.msg.42` はレビュアーに何も伝えませんが、`M_EN_repay_shareholder_loan__DrFj` はコードや diff の中で自己説明的です。

## アーキテクチャ

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/*.json
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ai18n check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin)
```

- **`catalog.go`**：manifest／ロケール管理、決定的タグコーデック、変数命名、検証、Go AST 使用箇所スキャン。
- **`tools.go`**：厳格な JSON/YAML 設定（既定レイアウトは `backend/i18n`）、CSV/TSV テーブル往復、13 ターゲットのコード生成。
- **`scan.go`**：ハードコード文言スキャナー（エラー／警告の階層化）。
- **`ignore.go`**：gitignore 風の共有無視マッチャー。
- **`locations.go` / `locations_db.go`**：増分 SQLite 位置インデックス。
- **`watch.go`**：メタデータポーリング watcher。
- **`cmd/ai18n`**：CLI；**`wasm/` + `npm/`**：WebAssembly ブリッジと npm チャネル；**`Formula/`**：Homebrew チャネル。
- **`internal/localeid`**：言語サブタグ → 識別子コードの内蔵テーブル。

## カタログと識別子

- **設定優先：** `ai18n init --source-locale <locale>` が設定、`manifest.json`、プライマリロケールファイルを作成します。設定は厳格な JSON/YAML（未知フィールドは拒否）です。任意の BCP-47 風ロケールが使え、既定のターゲット言語はありません。既定レイアウトは `backend/i18n/`、`go_source_dirs` の既定は `backend` と `cmd` で、すべて設定可能です。
- **安定したタグ：** `m_` + 4〜12 文字。`github.com/FachengG/handyid v1.0.3` が生成する手書き向け 20 文字アルファベット（シャッフル済みアルファベット＋4 ラウンド Feistel 置換、約 4.3×10¹⁵ スロット）を使用します。seed は `manifest.json` に保存されます。組み込みの既定 seed は `ai18n` で、カスタム seed（`--seed` または `--random-seed` → `ai18n-<16 hex>`）は init 時にのみ選択し、すべてのタグの名前空間を分けます。seed を変更・紛失すると全タグがリセットされます。CLI は警告し、`check` はずれを検出して失敗します。
- **可読な変数名：** `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`（例：`M_EN_repay_shareholder_loan__DrFj`、`m_EN_repay_shareholder_loan__DrFj`、`M_CN_美好的一天__eH3P`）。ターゲットコンパイラが受け付ける場合は元の Unicode を保持し、そうでなければ Unidecode によるローマ字化／拼音にフォールバックします。内蔵 `localeid` テーブルは 88 言語のサブタグをカバーし（後述の P.S. 参考表は世界の主要言語 20 以上を掲載）、未知のサブタグはそのまま大文字化、manifest の `locale_codes` で上書き／追加できます。
- **検証：** `ai18n check` は manifest／seed／タグの整合性、ロケールの完全性、英語ロケールの CJK ルール、Go の `%` 書式動詞、`{name}` プレースホルダーの数と順序、参照位置、生成ファイルの鮮度、Go の `i18n.M_*` 使用（生の `i18n.M("literal")` は失敗）を検証します。

## 増分位置インデックスと watch

- **SQLite インデックス：** `backend/i18n/locations.sqlite` に `indexed_files(file, sha256, size, mtime_ns, scanned_at)` と `message_locations(tag, variable, source, file, line, start_byte, end_byte)` を保存します。`line` は人間向けの 1 始まり、`start_byte..end_byte` は `i18n.VarName` セレクタを正確に表す 0 始まりのオフセットで、AI やエディタからの直接編集に使えます。
- **増分更新：** `ai18n update` はまず `size` と `mtime_ns` を比較し、不変ならファイルを読まずに保存行を再利用します。メタデータ変化時は SHA-256 でメタデータのみの変更（行を保持）と内容変更／新規ファイル（再解析）を区別し、削除ファイルの行を削除します。`ai18n check` は常に完全な独立スキャンです。v1.0.x では Go ソース参照のみをインデックスします。
- **無視ルール：** 設定 `ignore` とディレクトリごとの `.ai18nignore`／`ai18nIgnore` が gitignore 風パターン（`*`、`**`、`?`、`[...]`、先頭 `/`、末尾 `/`、末尾 `/**`、`!` による再包含）をサポートし、Go スキャン、位置インデックス、`watch`、`scan` に適用されます。`scan_ignore` はスキャナ専用です。
- **Watch（air 風ポーリング）：** `ai18n watch` は常に可搬なメタデータポーリング（パス、サイズ、ナノ秒 mtime）を使い、fsnotify/inotify の OS イベントに依存しません。air の `poll = true`／`poll_interval` と同じトレードオフです。Docker Desktop、WSL2、`/mnt/c`（9P）境界ではネイティブイベントが信頼できないためです。間隔は既定 30s、100ms〜24h で設定可能（`watch_interval`、`--interval`）。サイズとナノ秒 mtime の両方が変わらない編集はメタデータが変わるまで検出できません。macOS と Linux は検証済み、Windows バイナリはビルド・公開されますが Windows での watch は**未テスト**です（[`configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)）。

## スキャナとコード生成

- **スキャナ：** `ai18n scan` は生の `i18n.M("literal")` をエラー、ヒューリスティックに検出したハードコード UI／エラー文言を警告として報告します。`ai18n-ignore`／`ai18n-ignore-file`、共有無視ルール、`--strict` に対応します。
- **コード生成：** 13 ターゲット（`go`、`python`、`javascript`/`js`、`typescript`/`ts`、`react`、`vue`、`angular`、`rust`、`php`、`java`、`csharp`、`ruby`、`kotlin`）がネイティブ定数とランタイムヘルパー（Go の `MessageKey`、React の `I18nProvider`/`useI18n`、Vue の `createI18n`/`provideI18n`/`useI18n`、Angular の `@Injectable` `I18nService` など）を生成します。設定済みターゲットは `add`/`update`/`generate` で更新され、check で鮮度を検証します。
- **翻訳テーブル：** `export`/`import` による CSV/TSV の往復、原子的検証、タグとプレースホルダーの保持。表計算ソフトや AI エージェントのワークフローに利用できます。

## 配布設計

各チャネルには [`install/`](install/README.md) に専用ページがあり、リポジトリ内の該当場所にチャネル README があります。

- **GitHub Releases**（[ガイド](install/github-releases.md)）：9 プラットフォーム向けの静的 `CGO_ENABLED=0` バイナリ、`.tar.gz`/`.zip` アーカイブ、`checksums.txt`。Windows 資産は公開されますが実行時テストは未実施です。
- **go install**（[ガイド](install/go-install.md)）：Go 1.27+ の Go module proxy 経由。ldflags なしでも Go build info からバージョンを読み取ります。
- **npm**（[ガイド](install/npm.md)、[`npm/README.md`](../npm/README.md)）：JavaScript/TypeScript パッケージ。パッケージ名は `@good4everyone/ai18n`（npm が bare `ai18n` を既存の `a-i18n` に類似しすぎると拒否するため。インストールされるコマンドは `ai18n` のまま）。Node.js CLI ランチャーが対応するリリースバイナリをダウンロードして SHA-256 検証し、同じパッケージが WebAssembly JS/TS API も公開します。
- **Homebrew**（[ガイド](install/homebrew.md)、[`Formula/README.md`](../Formula/README.md)）：タグ付きソースから Go 1.27+ でビルドするセルフホスト tap 数式。Homebrew 7+ では tap 後に `brew trust --tap FachengG/ai18n` が必要です。公式 Homebrew Core は SHA-256 固定の安定アーカイブを使って `Homebrew/homebrew-core` に別途 PR を出すもので、今回のリリースには含まれません。
- **ソースビルド**（[ガイド](install/source.md)）：`make build`、クロスコンパイルフラグ、ローカルの `make dist`/`make wasm`/`make npm-pack`。

## レビュー可能性と不変条件

- manifest が唯一の真実の情報源であり、ロケールファイル、生成コード、インデックス行はすべてそこから派生します。
- 1.0.x 系ではタグと manifest／ロケール形式を凍結します。形式移行なしにタグ／スロットの意味を変更してはいけません。
- プライマリ言語と追加言語は対称です。コードやフィクスチャに既定のターゲット言語をハードコードしてはいけません。
- プロジェクトが init で明示的にカスタム seed を選ばない限り、既定 seed `ai18n` を維持します。seed を変更すると全タグがリセットされます。
- リポジトリに AI の作者帰属を追加してはいけません。コミットとリリースは人間のメンテナーのみに帰属します。

### 正式ロケールの例

一般的な正式 BCP-47 風タグ（言語 + 地域）の参考：

| 正式ロケール例 | サブタグ | Code | 正式ロケール例 | サブタグ | Code |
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

## P.S. 一般的なロケール識別子コード（参考）

`ai18n` は妥当な BCP-47 風ロケールタグをすべて受け付けます。この表は一般的な言語サブタグと、生成される変数名に使われる識別子 `Code` の参考です。利便性のための一覧であり、閉じたリストではありません。

| 言語サブタグ | Code | 言語サブタグ | Code |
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

一般的な正式ロケールタグは言語 + 地域を使います。例えば `en-US`、`zh-CN`、`ja-JP`、`ko-KR`、`fr-FR`、`de-DE`、`es-ES`、`pt-BR`、`hi-IN`、`ar-SA`、`bn-BD`、`ru-RU`、`ur-PK`、`id-ID`、`sw-KE`、`ta-IN`、`te-IN`、`mr-IN`、`pa-IN`、`jv-ID` などです。公式の `ll-CC`/`ll-Script-CC` タグでも、プロジェクト独自の慣習でも構いません。`en`、`zh`、`ja` のような言語のみのタグも使えます。識別子 `Code` 列は**言語サブタグ**だけから導かれるため、同じ言語を共有するバリアントは同じコードになります（`zh-CN`/`zh-TW` → `CN`、`pt-BR`/`pt-PT` → `PT`、`en-US`/`en-GB` → `EN`）。上記にないマイナーな言語も動作します。未登録の言語サブタグはそのまま大文字化され（例えば `is-IS` → `IS`）、空のサブタグは `XX` にフォールバックします。

**独自のコードが必要ですか？** `manifest.json` に `locale_codes` を追加すると、言語サブタグまたは完全なロケールを独自の識別子トークン（1〜16 文字の ASCII 英数字、先頭は英字）へマップできます。例えば：

```json
{ "locale_codes": { "tlh": "KLI", "sr": "SRB" } }
```

`ai18n check` はこれらのエントリを検証し、変数名とコード生成はカスタムトークンを一貫して使用します。
