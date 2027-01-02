**English** | [简体中文](design.zh-CN.md) | [日本語](design.ja.md) | [한국어](design.ko.md) | [Español](design.es.md)

# ai18n 設計ドキュメント

`ai18n` は AI 時代のためのメッセージカタログツールです。AI コーディングエージェントはユーザー向けの文言やエラーメッセージを含むコードを素早く書き換えますが、出荷される内容を人間がレビューし、翻訳し、承認する必要は依然としてあります。この文書では `ai18n` の設計判断を説明します。正確な API シグネチャ、ファイル形式、CLI 出力は [`technical.md`](technical.md)、[`configuration.md`](configuration.md)、[`cli.md`](cli.md) を参照してください。

## 目標と非目標

**目標**

- **集中管理：** ユーザー向けメッセージとエラー文字列を 1 つの manifest に集約し、正典となるプライマリ言語原文とロケール別 JSON ファイルを保持します。
- **追跡可能：** 各メッセージに安定したタグ、可読な生成変数名、フロントエンド／バックエンド向けの生成インターフェース、正確なソース参照（`file:line` とバイトオフセット）を持たせます。
- **検証可能：** `ain check` はフェイルクローズドで、翻訳欠落、古い生成物、プレースホルダー／書式動詞の不一致、seed／タグのずれ、生の `i18n.M("literal")` 呼び出しを拒否します。`ain scan` はカタログを迂回するハードコード文言を検出します。
- **人間がレビューできる設計：** レビュアーは 1 つのリポジトリを開くだけで、正典原文、翻訳、生成インターフェース、すべての使用行を確認できます。「AI が生成し、人間がレビューする。ai18n がすべてをつなぐ。」

**非目標：** `ai18n` はランタイム翻訳サービス、複数形／日付フォーマットエンジン、シークレットストアではありません。タグと seed は決定的な識別子であり、認証トークンではありません。ランタイムの i18n 挙動（言語切替、複数形、日付／数値フォーマット、SSR／ハイドレーション、フォールバック）は [`faq.md`](faq.md) を参照してください。

## この設計が必要な理由

- **散らばった文言は監査できない。** Go ハンドラー、React/Vue/Angular コンポーネント、スクリプトにハードコードされた文字列は普通のコードに見え、レビューをすり抜けます。
- **片方直して別の場所を忘れる。** 英語原文だけを更新して他言語の翻訳を更新しないと、ロケール間のずれが静かに広がります。
- **AI による部分的な編集はコンプライアンスと実害のリスクになる。** エージェントが英語だけを更新すると、顧客には他言語で古い説明や矛盾した説明が表示されます。損失は AI ではなくプログラマーに降りかかります。集中管理とフェイルクローズド検証により、そうした穴をリリース前に可視化します。
- **不明瞭なキーはレビューできない。** `error.msg.42` はレビュアーに何も伝えませんが、`EN_DrFj_hello_world` はコードや diff の中で自己説明的です。

## アーキテクチャ

```text
config (.ai18n.json / YAML) → backend/i18n/manifest.json + locales/ (JSON または .i18n ソース)
                                   │
        ┌──────────────────────────┼───────────────────────────┐
        ▼                          ▼                           ▼
 generated interfaces      SQLite location index        validation & scan
 (Go/Python/JS/TS/React/   (line + start_byte/end_byte)  (ain check / scan)
  Vue/Angular/Rust/PHP/
  Java/C#/Ruby/Kotlin/Swift)
```

- **`internal/catalog/catalog.go`**：manifest／ロケール管理、決定的タグコーデック、変数命名、検証、Go AST 使用箇所スキャン。
- **`internal/catalog/tools.go`**：CSV/TSV テーブル往復、および 23 コード生成ターゲット（14 言語ターゲット + Apple strings とランタイム/テンプレート対象）。
- **`internal/catalog/scan.go`**：ハードコード文言スキャナーのオーケストレーション（エラー／警告の階層化）。
- **`internal/scan/`**：パーサー駆動の JS/TS/JSX/TSX/Vue エンジン（ベンダー同梱の esbuild パーサー、`internal/thirdparty/esbuild/`、`jsparse` アダプター経由、Vue SFC 分割、ルールレジストリ `rules.go`、フィクスチャコーパス、決定的なルールメタデータ）。
- **`internal/codegen/`**：コード生成ターゲットレジストリと埋め込みランタイムテンプレート（`templates/*.tmpl`）。ターゲットメタデータとテンプレートはここにあり、レンダリングは `internal/catalog` に残ります。
- **`internal/naming/`**：タグコーデック、ロケール識別子、生成変数命名の軽量ヘルパー（WASM ブリッジ共用）。
- **`internal/config/`**：厳格なプロジェクト設定モデル、検証、JSON/YAML 読み書き。
- **`internal/index/`**：位置インデックス型、SQLite クエリ補助、watch 間隔検証。
- **`internal/doctor/`**：doctor レポート型とシード／バージョン／ターゲット診断ヘルパー。
- **`internal/catalog/frontend.go`**：`frontend_source_dirs` のフロントエンド使用箇所／未知参照スキャナー。
- **`internal/catalog/backfill.go`**：決定的な意味キー自動バックフィル。
- **`internal/catalog/comments.go`**：全言語 `Translations:` 生成コメント整形。
- **`internal/catalog/order.go`**：決定的 SHA-256 シャッフル出力順。
- **`internal/catalog/retag_hint.go`**：古い生成変数の再タグ候補ヒント。
- **`internal/catalog/doctor.go`**：読み取り専用の `ain doctor` 診断。
- **`internal/catalog/ignore.go`**：gitignore 風の共有無視マッチャー。
- **`internal/catalog/locations.go` / `internal/catalog/locations_db.go`**：増分 SQLite 位置インデックス。
- **`internal/catalog/watch.go`**：メタデータポーリング watcher。
- **`cmd/ain`**：CLI；**`cmd/ai18n-wasm/` + `npm/`**：WebAssembly ブリッジと npm チャネル.
- **`internal/localeid`**：言語サブタグ → 識別子コードの内蔵テーブル。

## カタログと識別子

- **設定優先：** `ain init --source-locale <locale>` が設定、`manifest.json`、プライマリロケールファイルを作成します。設定は厳格な JSON/YAML（未知フィールドは拒否）です。任意の BCP-47 風ロケールが使え、既定のターゲット言語はありません。既定レイアウトは `backend/i18n/`、`go_source_dirs` の既定は `backend` と `cmd` で、すべて設定可能です。
- **安定したタグ：** 4〜12 文字（handyid Basic モード、プレフィックスなし）。`github.com/FachengG/handyid v1.0.9` が生成する手書き向け 20 文字アルファベット（シャッフル済みアルファベット＋4 ラウンド Feistel 置換、約 4.3×10¹⁵ スロット）を使用します。seed は `manifest.json` に保存されます。組み込みの既定 seed は `ai18n` で、カスタムの平文文字列 seed（`--seed` またはランダムな平文 `--random-seed`）は init 時にのみ選択し、すべてのタグの名前空間を分けます。handyid の構造化 seed 値、Enhanced/チェックサムプロファイル、暗号モード、署名は使用しません。seed を変更・紛失すると全タグがリセットされます。CLI は警告し、`check` はずれを検出して失敗します。
- **可読な変数名：** `<PRIMARY>_<UNID>_<slug>`（例：`EN_DrFj_hello_world`、`JP_5yjP_こんにちは`、`CN_eH3P_美好的一天`）。ターゲットコンパイラが受け付ける場合は元の Unicode を保持し、そうでなければ Unidecode によるローマ字化／拼音にフォールバックします。内蔵 `localeid` テーブルは 88 言語のサブタグをカバーし（後述の P.S. 参考表参照）、未知のサブタグはそのまま大文字化、manifest の `locale_codes` で上書き／追加できます。
- **検証：** `ain check` は manifest／seed／タグの整合性、ロケールの完全性、英語ロケールの CJK ルール、Go の `%` 書式動詞、`{name}` プレースホルダーの数と順序、参照位置、生成ファイルの鮮度、Go の `i18n.EN_*` 使用（生の `i18n.M("literal")` は失敗）を検証します。

## 増分位置インデックスと watch

- **SQLite インデックス：** 既定では manifest と同じディレクトリの `locations.sqlite`（例：`backend/i18n/locations.sqlite`）に `indexed_files(file, sha256, size, mtime_ns, scanned_at)` と `message_locations(tag, variable, source, file, line, start_byte, end_byte)` を保存します。`line` は人間向けの 1 始まり、`start_byte..end_byte` は `i18n.VarName` セレクタまたは意味キーの文字列リテラルを正確に表す 0 始まりのオフセットで、AI やエディタからの直接編集に使えます。
- **増分更新：** `ain update` はまず `size` と `mtime_ns` を比較し、不変ならファイルを読まずに保存行を再利用します。メタデータ変化時は SHA-256 でメタデータのみの変更（行を保持）と内容変更／新規ファイル（再解析）を区別し、削除ファイルの行を削除します。`ain check` は常に完全な独立スキャンです。インデックスするのは Go ソース参照のみで、フロントエンドの使用箇所はソースファイルを直接スキャンします。
- **無視ルール：** 設定 `ignore` とディレクトリごとの `.ai18nignore`／`ai18nIgnore` が gitignore 風パターン（`*`、`**`、`?`、`[...]`、先頭 `/`、末尾 `/`、末尾 `/**`、`!` による再包含）をサポートし、Go スキャン、位置インデックス、`watch`、`scan` に適用されます。`scan_ignore` はスキャナ専用です。
- **Watch（air 風ポーリング）：** `ain watch` は常に可搬なメタデータポーリング（パス、サイズ、ナノ秒 mtime）を使い、fsnotify/inotify の OS イベントに依存しません。air の `poll = true`／`poll_interval` と同じトレードオフです。Docker Desktop、WSL2、`/mnt/c`（9P）境界ではネイティブイベントが信頼できないためです。間隔は既定 30s、100ms〜24h で設定可能（`watch_interval`、`--interval`）。サイズとナノ秒 mtime の両方が変わらない編集はメタデータが変わるまで検出できません。macOS と Linux は検証済み、Windows バイナリはビルド・公開されますが Windows での watch は**未テスト**です（[`configuration.md#watch-platform-behavior`](configuration.md#watch-platform-behavior)）。

## スキャナとコード生成

- **スキャナ：** `ain scan` は生の `i18n.M("literal")` をエラー、ルールベースで検出したハードコード UI／エラー文言を警告として報告します（JS/TS/JSX/TSX/Vue はパーサー駆動の AST ルール、Go/Python/Swift はヒューリスティックな正規表現／字句ルール）。`ai18n-ignore`／`ai18n-ignore-file`、共有無視ルール、`--strict` に対応します。HTML/JSX の `<code>`/`<pre>` 内部テキストはマスクし、`package` 節より前に標準の `// Code generated ... DO NOT EDIT.` ヘッダを持つ Go ファイルはスキップし、JSX/Vue テキストや文字列属性の日時プレースホルダートークンは報告しません。
- **コード生成：** 14 の言語ターゲット（`go`、`python`、`javascript`/`js`、`typescript`/`ts`、`react`、`vue`、`angular`、`rust`、`php`、`java`、`csharp`、`ruby`、`kotlin`、`swift`）とランタイム/リソース対象（`apple_strings`、`go_runtime`、`namespace_manifest`、`key_map`、`locale_json`、`locale_json_keyed`、`vue_runtime`、`markdown`/`template`）がネイティブ定数とランタイムヘルパー（Go の `MessageKey`、React の `I18nProvider`/`useI18n`、Vue の `createI18n`/`provideI18n`/`useI18n`/`createReactiveI18n`、Angular の `@Injectable` `I18nService` など）を生成します。`message_namespace`/`message_scope`/`message_keys`/`message_keys_file` でフィルタでき、設定済みターゲットは `add`/`set`/`update`/`generate` で更新され、check で鮮度を検証します。生成メッセージコメントには全言語の `Translations:` リストが付き、`.i18n` メタデータコメントは既定で `compact`（メタデータを持つ全項目に 1 行、`duplicates` は `compact` の旧エイリアス）、カタログ由来の出力はロケール/ターゲット間で同一の決定的 SHA-256 シャッフル順を使用します。
- **翻訳テーブル：** `export`/`import` による CSV/TSV の往復、原子的検証、タグとプレースホルダーの保持。表計算ソフトや AI エージェントのワークフローに利用できます。

## 意味論的メタデータ、一括移行、診断

- **任意メタデータ：** メッセージは `key`（一意な意味識別子）、`context`（同一原文の区別）、`description`、`namespace`、`scope`（`frontend`/`backend`/`shared`）を持てます。書き込み経路は key のないメッセージへ決定的な意味キーを自動バックフィルし（既存 key は保持）、キーマップとメタデータコメントを常に利用可能にします。その他のメタデータがない場合の内容は変わりません。gettext の `msgctxt` や Fluent の ID と同様、原文を変えずに同一英文へ文脈別の翻訳を割り当てられます。
- **識別子とキーマップ：** key 付きメッセージは key から変数名を作ります（`sync.readiness.title` → `EN_DrFj_sync_readiness_title`）。key 付きカタログは意味キーマップ（Go `MessageKeys`、JS/TS/React/Vue/Angular `messageKeys`、Python `MESSAGE_KEYS`）を出力し、生成フロントエンドの `t()` は tag と意味キーの両方を受け付けます。
- **空白の完全保持：** `Add` / `AddMessage` / `SetTranslation` は原文・翻訳の空白を保持します。CLI のファイル/stdin 入力は `--exact` 指定時を除き末尾の改行を 1 つだけ除きます。
- **一括追加と移行：** `ain add --batch-file`（JSON 配列/NDJSON）と `ain migrate`（ネストしたレガシー JSON）は全項目を原子的に検証し、manifest/locale/生成物を 1 回だけ書き込みます（線形）。`--dry-run`、`--no-generate`、`--json` に対応し、同一 key+source は再利用され再実行は冪等です。
- **診断：** `ain doctor [--json]` は読み取り専用のヘルスチェックと実用的なヒントを提供します。`locations_db: none` で任意の SQLite インデックスを無効化しても、Go ソース走査による manifest 位置更新は継続します。古い `EN_<old-tag>_<slug>` 参照には、同じ locale-code プレフィックスと slug の manifest メッセージがあればソート済みの `(did you mean EN_...? ...)` 候補ヒントを追記します。
- **調査元：** gettext（`msgctxt`/`msgmerge`）、Fluent（ID と値の分離）、vue-i18n/i18next（キー・名前空間・ランタイム）、Lingui（明示 ID とカタログ）、goi18n（マージ）、フロントエンド抽出ツールを参考にしました。以前の計画項目（Go runtime 生成、リアクティブ Vue runtime、namespace 遅延チャンク、フロントエンド使用スキャン、生成器バージョンヘッダ、プレースホルダー順序対応）は実装済みです。下記のランタイムとワークフローの拡張を参照してください。

- **ランタイムとワークフローの拡張：** 生成される `go_runtime` は manifest/locales を埋め込み、scope 絞り込みカタログと翻訳ヘルパーを提供します。`namespace_manifest` はサーバー可読な namespace/key/tag/scope メタデータを出力します。Vue runtime はリアクティブ locale、Intl フォーマット、`te`、`I18nT` スロット補間を追加します。`frontend_source_dirs` はフロントエンドの使用箇所・未知参照チェックを追加し、`placeholder_order: any` は名前付きプレースホルダーの自然な語順変更を許可しつつ個数検証を維持します。生成ヘッダには schema/seed/version の来歴を記載します。`go_output` は自己完結型（必要時の最小 `MessageKey` 型）で、`go_runtime` は `Source`/`Text` をエクスポートします。Vue runtime はグローバルフォールバックと `createI18nPlugin` を追加します。

## 配布設計

各チャネルには [`install/`](install/README.md) に専用ページがあり、リポジトリ内の該当場所にチャネル README があります。

- **GitHub Releases**（[ガイド](install/github-releases.md)）：21 プラットフォーム（純 Go SQLite が対応する全 `GOOS`/`GOARCH` ターゲット）向けの静的 `CGO_ENABLED=0` バイナリ、`.tar.gz`/`.zip` アーカイブ、`checksums.txt`。Windows 資産は公開されますが実行時テストは未実施です。
- **go install**（[ガイド](install/go-install.md)）：Go 1.27+ の Go module proxy 経由。ldflags なしでも Go build info からバージョンを読み取ります。
- **npm**（[ガイド](install/npm.md)、[`npm/README.md`](../npm/README.md)）：JavaScript/TypeScript パッケージ。パッケージ名は `@good4everyone/ai18n`（npm が bare `ai18n` を既存の `a-i18n` に類似しすぎると拒否するため。インストールされるコマンドは `ain`）。Node.js CLI ランチャーが対応するリリースバイナリをダウンロードして SHA-256 検証し、同じパッケージが WebAssembly JS/TS API も公開します。
- **ソースビルド**（[ガイド](install/source.md)）：`make build`、クロスコンパイルフラグ、ローカルの `make dist`/`make wasm`/`make npm-pack`。

## レビュー可能性と不変条件

- manifest が唯一の真実の情報源であり、ロケールファイル、生成コード、インデックス行はすべてそこから派生します。
- 1.1.x 系ではタグと manifest／ロケール形式を凍結します。形式移行なしにタグ／スロットの意味を変更してはいけません。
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

`ain check` はこれらのエントリを検証し、変数名とコード生成はカスタムトークンを一貫して使用します。

## 検証済みサンプル技術スタック（最新安定版）

3 つのアプリ例は 4 言語（`en-US`、`zh-CN`、`es-ES`、`ja-JP`）、README 例は 5 言語（`en-US`、`zh-CN`、`ja-JP`、`ko-KR`、`es-ES`）を検証しました。依存関係はテスト時のみインストールして削除し、ソースのみを追跡します（ロックファイル/生成物は無視。ただし `examples/readme` の生成 README は追跡対象）。

| Example | Runtime / libraries actually tested | Language / version tested |
| --- | --- | --- |
| Vue 3 + Go | Vue 3.5.48, Vite 8.4.6, @vitejs/plugin-vue 6.1.2, TypeScript 6.0.3, vue-tsc 3.4.5; Go 1.27.5, Gin 1.13.0; Node.js 26.15.1 / npm 11.21.3 | Go, Python-independent JS/TS toolchain; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Go tests/API tests |
| React + Python | React 19.3.1, React DOM 19.3.1, Vite 8.4.6, @vitejs/plugin-react 6.4.0, TypeScript 7.1.2; Python 3.14.3, Flask 3.1.3 (Werkzeug 3.1.9, Jinja2 3.1.6) | Python 3.14, JS/TS; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `npm run build` + Flask HTTP tests |
| Angular + Node.js | Angular 22.3.4 (core/common/compiler/platform-browser/forms), @angular/build 22.3.2, @angular/cli 22.3.2, @angular/compiler-cli 22.3.4, TypeScript 6.0.3, RxJS 7.8.2, tslib 2.9.1, Express 5.3.0 | TypeScript/JavaScript, Node.js 26.15.1 / npm 11.21.3; `en-US`, `zh-CN`, `es-ES`, `ja-JP`; `ng build` + Express HTTP tests |
