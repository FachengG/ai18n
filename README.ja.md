<p align="center">
  <a href="README.md"><img alt="English" src="https://img.shields.io/badge/English-1f6feb?style=for-the-badge"></a>
  <a href="README.zh-CN.md"><img alt="简体中文" src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-d73a4a?style=for-the-badge"></a>
  <a href="README.ja.md"><img alt="日本語" src="https://img.shields.io/badge/%E6%97%A5%E6%9C%AC%E8%AA%9E-bc4c00?style=for-the-badge"></a>
  <a href="README.ko.md"><img alt="한국어" src="https://img.shields.io/badge/%ED%95%9C%EA%B5%AD%EC%96%B4-0e8a16?style=for-the-badge"></a>
  <a href="README.es.md"><img alt="Español" src="https://img.shields.io/badge/Espa%C3%B1ol-6f42c1?style=for-the-badge"></a>
</p>

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 時代のための i18n — 集中管理 · 追跡可能 · 検証可能</strong></p>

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

> **設計からして人間がレビューできる。**
> AI エージェントはメッセージをすばやく生成・更新できますが、出荷されるものを人間が理解し、レビューし、承認する必要は依然としてあります。`ai18n` は、正典となる原文、翻訳、安定した識別子、コード参照、生成されたインターフェースを、1 つの監査可能な manifest を通じてつなぎます。レビュアーは散らばったファイルを探し回ることなく、あるメッセージをロケール間・コード間で追跡できます。変更は識別可能なまま、参照は安定したまま保たれ、自動検証が出荷前に不整合を検出します。
>
> **AI が生成し、人間がレビューする。ai18n がすべてをつなぐ。**

`ai18n` は、ユーザー向けのあらゆるメッセージを 1 つの監査可能なカタログにまとめ、翻訳・コード・検証と結び付ける単体の Go CLI およびライブラリです。AI コーディングエージェントがコードを書き、人間が出荷されるテキストを読み、レビューし、翻訳するプロジェクトのために作られています。

言語に中立であり、`ai18n init --source-locale <locale>` で**プライマリロケール**を選ぶと（`en-US`、`zh-CN`、`ja-JP`、`fr-FR`、`ko-KR`、`ar` など、任意の BCP-47 風タグが使えます）、追加の言語はすべて同じように扱われます。

```text
config -> manifest.json -> locales/<locale>.json -> generated Go/React/Vue/... + CSV/TSV tables -> ai18n check
                              |
                              +-> SQLite variable-location index (ai18n locations)
```

## 課題

AI コーディングエージェントが高速にコードを書くと、ハードコードされた UI テキストやエラーメッセージがコードベースのあちこちに散らばります。

- **誰も監査できない散在したコピー。** 文字列は Go ハンドラ、React コンポーネント、Vue の管理画面、スクリプトに散らばります。ハードコードされたリテラルは普通のコードに見えるため、レビューの網をすり抜けます。
- **ここを直して、あちらを忘れる。** 1 か所を更新しても別のファイル、フロントエンド、ロケールに重複が残り、プロダクト上に同じ文章の 2 つのバージョンが表示されます。
- **ロケールがずれていく。** フロントエンドとバックエンドがそれぞれ独自の言い回しを保ち、翻訳が原文に追いつかず、ユーザーに壊れた文や古い文が見えることになります。
- **生成ファイルと翻訳が静かに古くなる。** 片方だけにプレースホルダーが追加されたり、あるロケールでタグが抜けたり、生成されたインターフェースがカタログと一致しなくなったりしても、フェイルクローズドなチェックがなければ欠陥はそのまま出荷されます。
- **不透明なキーと生のリテラルは AI の編集をレビュー不能にする。** `error.msg.42` はレビュアーに何も伝えず、生の文字列編集は見落としやすく、言語をまたいだ検証も困難です。
- **ハードコードされた文字列は i18n を完全に迂回する。** スキャナがなければ、AI エージェントは `<button>Submit</button>` や `errors.New("Payment failed")` をコードに直接書けてしまいます。
- **AI による部分的な更新はコンプライアンス問題と実害を生みます。** AI エージェントが英語の文言だけを更新し、他の locale に古い表現が残ると、顧客には不整合で紛らわしい、あるいは誤った指示が表示されます。これはコンプライアンス上の問題と現実の損失であり、責任は AI ではなくプログラマーに及びます。

## 要件

- **すべてのメッセージとエラー文字列を 1 つの集中管理カタログに。** Go バックエンド、React/Vue（および JS/TS）フロントエンド、そのほかの一般的なスタックを対象にします。
- **読みやすい識別子。** 不透明な数値キーではなく、`M_EN_repay_shareholder_loan__DrFj` のような識別子を使います。
- **すべての言語を対等に扱う。** プライマリ言語は init で選び、追加の言語は対称です。ハードコードされた既定値はなく、デフォルトのターゲット言語もありません。
- **機械的に検証できる一貫性。** 翻訳の欠落、未知のタグ、古くなったファイル、フォーマット動詞や `{placeholder}` のずれ、生のリテラル呼び出しは警告ではなく検証失敗になります。
- **追跡可能なレビュー。** 各メッセージは変数、原文、翻訳、正確な `file:line` 参照に対応付けられ、人間とエージェントがコードとコピーの間を行き来できます。
- **エクスポート可能な翻訳テーブル。** 人間や別の AI エージェントが編集して再インポートでき、取り込み時にはアトミックに検証されます。
- **単体で配布可能なバイナリ。** GitHub Releases、`go install`、npm（CLI + JS/TS/WASM API）、Homebrew から入手でき、設定優先のワークフローとランタイムサービス不要を実現します。

## ai18n を選ぶ理由

### 集中管理 · 追跡可能 · 検証可能

- **集中管理 — すべてのコピーを 1 か所で管理します。** manifest が唯一の真実の情報源です。各メッセージは安定したタグ、正典となるプライマリ言語の原文、参照位置とともに一度だけ記録され、ロケールファイル、生成インターフェース、検証はそこから派生します。フロントエンドもバックエンドも独自のコピーを持ちません。
- **追跡可能 — コピー・翻訳・コードが相互に結び付きます。** 安定したタグがコードをテキストから切り離し、可読な変数が呼び出し箇所を自己文書化します（`i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)`）。さらに SQLite 位置インデックス（`ai18n locations`）と manifest の参照により、各メッセージからロケールファイルや正確なコード行へ辿れます。人間のレビュアーは、散らばったファイルを grep することなく、Go バックエンドのエラーから React/Vue の UI へ、またその逆へと文字列を追跡できます。
- **検証可能 — 自動チェックで一貫性を保証します。** `ai18n check` はフェイルクローズドです。欠落・未知のタグ、空の翻訳、`%` 動詞や `{name}` プレースホルダーの数・順序の不一致、古い生成ファイル、seed のずれ、未解決の参照、生の `i18n.M("literal")` 呼び出しはビルドを失敗させます。`ai18n scan` は、フロントエンド／バックエンドのハードコードされたコピーがカタログを迂回する前に検出するベストエフォート型の検出器です。

### そのほかの設計上の選択

- **人間がレビューできるレビュー面。** フロントエンドのコピーとバックエンドのエラーが同じカタログとロケールディレクトリにあり、タグと生成参照で結び付いています。レビュアーは 1 つのプルリクエストを開くだけで、原文、翻訳、生成インターフェース、すべての使用行を同時に確認できます。`README.md`、`docs/`、エージェント向けテンプレートがワークフローを明示しています。
- **決定論的な seed 付きタグでデータベース不要。** タグは短く、手書きしやすく、構造上衝突せず、スロットへ可逆にデコードでき、実行時の乱数やリトライループもありません。seed は manifest に保存され、変更または紛失すると全タグがリセットされるため、init 時に一度だけ選びます。
- **生成ソース + テーブルが人間と AI エージェントのワークフローに合う。** `generate` はネイティブソースを出力し、`export` は CSV/TSV テーブルを出力し、`import` は編集をアトミックに適用し、`check` がすべてを検証します。エージェントは得意な編集を行い、ツールが生成と検証を担います。
- **設定優先の単一バイナリ。** `ai18n init` が 1 回でパスとソースロケールを記録し（既存のターゲットは保持）、JSON または YAML として保存します。以降のコマンドは自動的に設定を発見します。CLI は静的バイナリなので、どんなリポジトリや CI パイプラインでもランタイムは不要です。

技術的なハイライト：`github.com/FachengG/handyid v1.0.3` による決定論的タグ（シャッフルされた 20 文字アルファベット、4 ラウンドの Feistel 置換、幅 4〜12、4,311,578,947,360,000 スロット）、Unidecode ローマ字化フォールバックを備えた Unicode を保持する識別子、厳格な YAML/JSON 設定パース、SQLite 位置インデックス、Go AST スキャン。

詳細は [`docs/technical.md`](docs/technical.md) · [ランタイム FAQ](docs/faq.md)。

## 機能

- **設定優先の YAML または JSON** — `ai18n init --source-locale <locale>` は既定で `.ai18n.json` を書き、`--config ai18n.yaml` を渡すと YAML を書きます。以降のコマンドは `.ai18n.yaml`、`.ai18n.yml`、`ai18n.yaml`、`ai18n.yml`、`.ai18n.json`、`ai18n.json` を自動発見し（最初に一致したものが優先）、または `--config` を使います。どちらの形式も未知のフィールドを拒否します。
- **言語に中立** — 任意の BCP-47 風ロケールが使えます（`zh-CN`、`ja-JP`、`ko-KR`、`fr-FR`、`it-IT`、`de-DE`、`es-ES`、`pt-BR`、`ar` など）。デフォルトのターゲット言語はありません。P.S. の表に一般的な正式ロケールを載せており、`manifest.json` の `locale_codes` で独自の識別子トークンを追加・上書きできます。
- **安定した可変長タグ** — スロットごとに割り当てられる `m_` + 4〜12 文字のコード。組み込みの既定 seed は `"ai18n"` で、カスタム seed は init 時に `--seed <seed>` または `--random-seed`（`ai18n-<16 hex>`、例：`ai18n-3f9a1c2b7d4e5f60`）でのみ指定でき、意図的に別の名前空間を作れます。seed を変更・紛失すると全タグがリセットされます。4 文字セグメントは 160,000 個のタグを収容し、その後コードは 5〜12 文字に伸びます。
- **読みやすくロケール対応の変数** — `<M|m>_<PRIMARY>_<meaningful_words>__<tag suffix>`。例：`M_EN_repay_shareholder_loan__DrFj`（Go）、`m_EN_repay_shareholder_loan__DrFj`（React/Vue/Python/JS/TS）、大文字定数ターゲットでは `M_EN_REPAY_SHAREHOLDER_LOAN__DrFj`、中国語原文では `M_CN_美好的一天__eH3P`。ターゲットのコンパイラが元の文字を受け付けない場合、識別子は自動的に Unidecode のピンイン／ローマ字 ASCII 語に劣化します。
- **多ロケール JSON ファイル** — 1 ロケールにつき 1 つの `<locale>.json` がタグからテキストへのマップを持ち、プライマリロケールファイルはタグから正典原文へのマップを持ちます。
- **フロントエンドとバックエンド** — React（`I18nProvider`/`useI18n`）、Vue（`createI18n`/`provideI18n`/`useI18n`）、Angular（`@Injectable` `I18nService`、`configure`/`t`）、Go（`MessageKey` または定数）、Python、JavaScript/TypeScript、Rust、PHP、Java、C#、Ruby、Kotlin。
- **人間がレビューできる成果物** — `generate` はソースファイルを出力し、`export` は CSV/TSV テーブルを出力し、`import` は編集をアトミックに適用し、`check` がすべてを検証します。`docs/faq.md` は言語切り替え、補間、複数形、日付／数値、SSR／ハイドレーション、翻訳欠落、Go↔React のバックエンドエラーを扱います。
- **ハードコードされたコピーのスキャナ** — `ai18n scan` は生の `i18n.M("literal")` 呼び出しを**エラー**として、疑わしいハードコード UI／エラーテキスト（JSX テキスト／属性、ダイアログ、トースト、Go の errors/http/gin メッセージ、Python メッセージ）を**警告**として報告します。`ai18n-ignore`、`ai18n-ignore-file`、`scan_ignore` ルールと CI 向けの `--strict` を備えています。エージェントループ向けに設計：scan → `ai18n add` で追加 → `ai18n check` で検証。
- **無視ルール（gitignore 風）** — 設定 `ignore`（プロジェクト相対のパス、プレフィックス、glob）と、任意のディレクトリに置ける `.ai18nignore` または `ai18nIgnore` ファイル（1 行に 1 パターン、`#` コメント）で、生成物や vendor などのディレクトリを除外します。Go ソースのスキャン、manifest の位置、SQLite 位置インデックス、`watch`、`scan` に適用されます。パターンはそのディレクトリからの相対で、ネストしたファイルはルート→深い階層の順に重なり、後の一致が優先されます。`!` で再包含できますが、gitignore の制限により、無視された親ディレクトリ配下のファイルは再包含できません。`*`、`**`、`?`、`[...]`、先頭 `/` によるアンカー、末尾 `/` のディレクトリ、末尾 `/**` のサブツリーに対応し、`/` を含まないパターンは任意のパス要素に一致します。ignore ファイル自体は決してスキャンされません。`scan_ignore` は引き続きスキャナ専用で、組み込みのスキップディレクトリは変わりません。
- **SQLite 変数位置インデックス + watch** — `ai18n update` は `backend/i18n/locations.sqlite`（`locations_db` で変更可能）を維持し、各メッセージ参照のファイル、1 始まりで人間に読みやすい `line`、および正確な `i18n.VarName` セレクタ式の 0 始まり `start_byte`..`end_byte` バイトオフセットを保存します。これにより AI やエディタが直接編集しやすくなります。更新は増分方式です。`indexed_files` には各 Go ファイルの SHA-256、サイズ、`mtime_ns` が記録され、サイズと mtime が不変なら内容を読まずに保存済みの行を再利用し、メタデータだけが変わっても SHA-256 が同じなら行を保持してメタデータのみ更新し、内容の変更や新規ファイルは再解析して行を置き換え、削除されたファイルは削除されます（`ai18n check` は引き続き完全で独立したスキャンです）。`ai18n locations [--tag|--variable|--source|--file] [--json]` は `file:line<TAB>start-end<TAB>tag<TAB>variable<TAB>source` を出力し（JSON には `start_byte`/`end_byte` を含みます）、`ai18n watch [--interval <duration>] [--once]` は初回更新を実行した後、ignore ルールを通してファイルのメタデータ（パス、サイズ、ナノ秒 mtime）のみをポーリングし（各間隔ですべてのファイル内容を読むことはありません）、メタデータが変化したときに Update を実行します（`--once` は 1 回の更新のみで終了）。ポーリング間隔は設定 `watch_interval`（Go duration 文字列、既定 `30s`、許容範囲 `100ms..24h`）から取得し、`--interval` で上書きできます。`init --watch-interval <duration>` は設定を保存します。無効または範囲外の値は拒否されます。ライブラリ：`Manager.Watch`、`ValidateWatchInterval`、`DefaultWatchInterval`、`MinWatchInterval`、`MaxWatchInterval`。全プラットフォームでメタデータポーリングを使用し（fsnotify/inotify に依存しない）、air の `poll = true` と同じトレードオフで Windows・Docker Desktop・WSL2 でも同じ経路が動くよう設計しています。macOS と Linux は検証済みですが、Windows バイナリはビルド・配布されるものの Windows での実行時挙動（`watch` を含む）は未テストです。
- **フェイルクローズド検証** — manifest／seed／タグの整合性、ロケールの完全性、`en*` の CJK ルール、フォーマット動詞、`{placeholder}` の数と順序、参照位置、生成ファイル、生の `i18n.M("...")` 呼び出しを検証します。CI とエージェント向けに `--json` 出力があります。
- **JS/TS + WebAssembly npm パッケージ** — `npm install -g @good4everyone/ai18n` で `ai18n` CLI ランチャーが入り、`import { loadAi18n } from "@good4everyone/ai18n"` で Go コンパイル済み WASM コア上の決定論的タグ／変数名／ロケールコードヘルパーが使えます。TypeScript 型定義と Node／ブラウザ対応があります。
- **最小限の依存と単一静的バイナリ** — `github.com/FachengG/handyid v1.0.3`、`github.com/mozillazg/go-unidecode v0.2.0`、`gopkg.in/yaml.v3 v3.0.1`、`modernc.org/sqlite`（純粋な Go）。CLI は 1 つの静的実行ファイルとしてインストールされます。

## インストール

### GitHub Releases（ビルド済みバイナリとアーカイブ）

ビルド済みの静的バイナリ（`CGO_ENABLED=0`）は
[GitHub Releases](https://github.com/FachengG/ai18n/releases/latest) で公開されています。

各 raw アセットはそのプラットフォーム向けの単体実行ファイルです。ダウンロードし、実行権限を付けて `PATH` に配置してください。

| プラットフォーム | raw バイナリアセット | アーカイブ |
| --- | --- | --- |
| Linux x86-64 | `ai18n-linux-amd64` | `ai18n-linux-amd64.tar.gz` |
| Linux ARM64 | `ai18n-linux-arm64` | `ai18n-linux-arm64.tar.gz` |
| Linux ARMv7 | `ai18n-linux-armv7` | `ai18n-linux-armv7.tar.gz` |
| Linux x86 (32-bit) | `ai18n-linux-386` | `ai18n-linux-386.tar.gz` |
| macOS Intel | `ai18n-darwin-amd64` | `ai18n-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `ai18n-darwin-arm64` | `ai18n-darwin-arm64.tar.gz` |
| Windows x86-64 | `ai18n-windows-amd64.exe` | `ai18n-windows-amd64.zip` |
| Windows ARM64 | `ai18n-windows-arm64.exe` | `ai18n-windows-arm64.zip` |
| FreeBSD x86-64 | `ai18n-freebsd-amd64` | `ai18n-freebsd-amd64.tar.gz` |
| チェックサム（全アセット） | `checksums.txt` | |

各アーカイブには `ai18n`/`ai18n.exe`、`LICENSE`、`README.md` が含まれます。`checksums.txt` は raw バイナリとアーカイブの両方を対象にします。

> **Windows は未テストです。** Windows バイナリはビルド・配布していますが、
> クロスプラットフォームなメタデータポーリングの watch 経路が Windows ネイティブや
> Docker Desktop/WSL2 で動くよう設計しているだけで、メンテナーはまだ Windows 上で
> 実測していません。Linux と macOS は検証済みです。Windows の問題はぜひ報告してください。
> WSL2 では `/mnt/c` よりネイティブ ext4（`~/project` など）に置くことを推奨します。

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

Linux ARM64/ARMv7/386、macOS Intel、Windows ARM64、FreeBSD の場合は、表のアセット名に置き換えてください。ダウンロードを検証するには、アセットをアセット名のまま保存し、同じリリースの `checksums.txt` を使って `sha256sum -c checksums.txt --ignore-missing` を実行します。

### Go install

```bash
go install github.com/FachengG/ai18n/cmd/ai18n@latest
```

Go 1.27+ が必要です（`go.mod` のバージョン）。

`ai18n` は Go ライブラリとしても使えます：`import ai18n "github.com/FachengG/ai18n"`。

### npm（CLI ランチャー + JavaScript/TypeScript WebAssembly API）

```bash
npm install -g @good4everyone/ai18n        # CLI launcher
npx @good4everyone/ai18n@latest --help     # or without installing
```

npm ランチャーは初回実行時に対応するリリースバイナリをダウンロードし、`checksums.txt` を検証してキャッシュし、実行します。同じパッケージは、Go コンパイル済み WebAssembly コア上の JS/TS API と TypeScript 型定義も公開しています。

```js
import { loadAi18n } from "@good4everyone/ai18n";
const ai18n = await loadAi18n();
ai18n.tagForSlot("ai18n", 1);                         // "m_DrFj"
ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"); // "M_CN_美好的一天__eH3P"
ai18n.localeCode("ja-JP");                            // "JP"
```

完全な API、ブラウザでの注意点、`AI18N_BINARY` / `AI18N_CACHE_DIR` オプションは [`npm/README.md`](npm/README.md) を参照してください。Node.js 18+ が必要です。

npm パッケージ名は `@good4everyone/ai18n` です。npm がスコープなしの `ai18n` を既存の `a-i18n` に類似しすぎているとして拒否するためです。インストールされるコマンドは引き続き `ai18n` です。

### Homebrew

```bash
brew tap FachengG/ai18n https://github.com/FachengG/ai18n
brew trust --tap FachengG/ai18n   # Homebrew 7+: trust the third-party tap
brew install ai18n
```

tap はタグ付きソースから Go 1.27+ で CLI をビルドし、テストとして `ai18n version` / `ai18n help` を実行します。Homebrew 7+ ではサードパーティ tap を信頼する必要があります（`brew trust --tap FachengG/ai18n`）。チェックアウトからは `brew install --build-from-source ./Formula/ai18n.rb` でもインストールできます。

### ソースからビルド（任意の CPU/OS）

**ソースコードは提供されています。** お使いの CPU/OS がビルド済みリリースアセットの対象外なら、Go 1.27+ で自分でコンパイルできます。

```bash
git clone https://github.com/FachengG/ai18n.git && cd ai18n && make build
# cross-compile for any Go-supported OS/arch:
CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o ai18n ./cmd/ai18n
# build the full nine-platform release matrix, archives, WASM and checksums locally:
make dist
make wasm
```

## クイックスタート

プロジェクトのルートから実行します。`ai18n init` には `--source-locale` が必須で、組み込みのデフォルトプライマリ言語はありません。

以下に現れるタグは組み込みの安定した既定 seed `ai18n` に由来するため、既定 seed を使うプロジェクトではすべて再現可能です（カスタム `--seed` または `--random-seed` を使うと変わります）。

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

`ai18n add` はタグ、変数名、Go の使用例を出力します。

```text
$ ai18n add "Repay Shareholder Loan" --translation ja-JP="株主ローンを返済する"
ai18n: added message m_DrFj "Repay Shareholder Loan" variable=M_EN_repay_shareholder_loan__DrFj
  Go usage: i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj)
ai18n: set ja-JP translation for m_DrFj
```

`ai18n init` は設定ファイル、manifest、プライマリロケールファイルを作成します。Go の `MessageKey` ファイルと SQLite 位置インデックスは `update`/`add`/`generate` が書き込みます（Go 出力は `go_output: "none"` で無効化可能）。

```text
.ai18n.json                   # project config (or YAML via --config ai18n.yaml)
backend/i18n/
  manifest.json               # seed, primary locale, tags/messages, optional locale_codes
  locales/en-US.json          # primary locale: tag -> canonical source text
  locales/zh-CN.json          # tag -> translation (additional locales)
  messages_gen.go             # Go MessageKey variables (on add/update/generate)
  locations.sqlite            # SQLite variable-location index (updated by ai18n update)
```

`--translation <locale>=<text>` に渡したロケールは自動的に作成されます。`new-locale` が必要なのは、あらかじめロケールを用意したいときやテーブルの列を追加したいときだけです。

`ai18n missing` は未翻訳のエントリを一覧表示し、`ai18n set <locale> --source "<Source>" --text "<translation>"` はタグや生成コードに触れずに 1 件を埋めます。詳細は [`docs/cli.md`](docs/cli.md)、[`docs/configuration.md`](docs/configuration.md)、[`docs/translation-tables.md`](docs/translation-tables.md) を参照してください。

## 対応するフロントエンドとバックエンド

- **フロントエンド：** `react`（定数 + `I18nProvider`/`useI18n`）、`vue`（定数 + `createI18n`/`provideI18n`/`useI18n`）、`angular`（定数 + `@Injectable` `I18nService`、`configure`/`t`）、素の `javascript`（`js`）、`typescript`（`ts`）。
- **バックエンド：** `go`（`MessageKey` モードと汎用定数）、`python`、`javascript`（`js`）、`typescript`（`ts`）、`rust`、`php`、`java`、`csharp`（`cs`、`c#`）、`ruby`（`rb`）、`kotlin`（`kt`）。

ターゲットは `ai18n generate --language <lang> --out <path>` または設定の `generate` リストで選びます。オプション：`package`（Go/Java/Kotlin）、`namespace`（PHP/C#）、`class`（PHP/Java/C#/Kotlin）。PHP を除くすべてのターゲットが `Code generated by ai18n ... DO NOT EDIT.` ヘッダコメントを出力します。生成形態、エイリアス、ランタイムヘルパーは [`docs/codegen.md`](docs/codegen.md) を参照してください。

## ドキュメント

[`docs/README.md`](docs/README.md) から始めてください。

| ドキュメント | 内容 |
| --- | --- |
| [`docs/configuration.md`](docs/configuration.md) | 設定の自動発見、`init` フラグ、JSON/YAML スキーマ、`table_output`、`locations_db`、`watch_interval`、`scan_dirs`、`scan_ignore`、`ignore`、パスルール、seed モデル |
| [`docs/cli.md`](docs/cli.md) | 完全な CLI リファレンス（`scan`、`locations`、`watch`、`status`、`completion` を含む）、ignore ルールの動作、例、JSON レポート、終了コード、トラブルシューティング |
| [`docs/codegen.md`](docs/codegen.md) | 全 13 ターゲット、生成される形態とヘッダ、React/Vue/Angular ヘルパー、単発生成とライブラリ生成 |
| [`docs/integration.md`](docs/integration.md) | Go + Vue、Python + React、JavaScript/Node.js + Angular のエンドツーエンド、ランタイムの接着コード、Gin/`net/http`、ラッパースクリプト、CI/Containerfile ゲート |
| [`docs/translation-tables.md`](docs/translation-tables.md) | CSV/TSV のエクスポートとインポート、AI エージェント向けプロンプト、バッチ処理 |
| [`docs/technical.md`](docs/technical.md) | アーキテクチャ、seed/タグアルゴリズム、命名、検証エンジン、SQLite インデックス、ライブラリ API、リリースパッケージング |
| [`docs/faq.md`](docs/faq.md) | ランタイム Q&A：言語切り替え、補間、複数形、日付／数値、SSR／ハイドレーション、翻訳欠落、Go↔React で共有するエラー |
| [`docs/frameworks.md`](docs/frameworks.md) | Gin、net/http、Echo、Fiber、Chi；Flask、FastAPI、Django；Express、Fastify、NestJS；React、Vue、Angular の統合 |
| [`agents/README.md`](agents/README.md) | Claude Code / Cursor / Codex 向けエージェントテンプレート、スキャナのトリアージループ、自動追加・バッチ翻訳ワークフロー |
| [`TUTORIAL.md`](TUTORIAL.md) | 検証済みのウォークスルー（Python、Node.js、Rust、PHP、Java、C#、Ruby、Kotlin の例を含む） |
| [`examples/README.md`](examples/README.md) | コミットされ CI で検証される 3 つのフルスタック例：Vue + Go、React + Python（Flask/FastAPI/Django）、Angular + JavaScript/Node.js（`backend/` + `frontend/`、6 ロケール） |
| [`npm/README.md`](npm/README.md) | npm CLI ランチャーと JS/TS WebAssembly API のドキュメント |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | 開発、テスト、seed/フォーマット凍結、ドキュメントの同期、AI 署名なしポリシー |
| [`SECURITY.md`](SECURITY.md) | セキュリティポリシー、非公開での報告、セキュリティモデルとトレードオフ |
| [`CHANGELOG.md`](CHANGELOG.md) | リリース履歴 |
| [`README.zh-CN.md`](README.zh-CN.md) · [`README.ja.md`](README.ja.md) · [`README.ko.md`](README.ko.md) · [`README.es.md`](README.es.md) | README の翻訳 |

## コントリビューションとセキュリティ

コントリビューションを歓迎します。開発環境、seed/フォーマット凍結ルール、テスト、コードスタイル、ドキュメントの同期、署名ポリシー（AI による署名は不可）については [`CONTRIBUTING.md`](CONTRIBUTING.md) を参照してください。

セキュリティの問題については [`SECURITY.md`](SECURITY.md) に従い、GitHub の非公開脆弱性報告から報告してください。公開 issue は作成しないでください。

## 開発

```bash
git clone https://github.com/FachengG/ai18n.git
cd ai18n
gofmt -l . && go vet ./... && go test ./...
make example-check      # validate all three examples + run Go/Python/Node tests
make npm-test           # build wasm + run JS/TS package tests (Node 18+)
make wasm && make npm-pack
go build -o bin/ai18n ./cmd/ai18n
```

`catalog.go` は manifest/ロケール管理、タグコーデック、Go `MessageKey` 出力、検証、ソーススキャンを担当します。`scan.go` はハードコードコピーのスキャナ、`tools.go` は設定、テーブルのインポート／エクスポート、コード生成を担当します。

`locations_db.go` は SQLite インデックスを維持し、`internal/localeid` は言語サブタグを識別子トークンへマップします。`cmd/ai18n/main.go` が CLI、`wasm/` が Go コンパイル済み WebAssembly ブリッジ、`npm/` が npm パッケージです。リリースは `make dist` でクロスビルドされます（静的、`CGO_ENABLED=0`）。

## 連絡先

作成・メンテナンス：**Facheng Guo**。

- 問題報告・機能リクエスト：[GitHub Issues](https://github.com/FachengG/ai18n/issues)
- そのほかの連絡方法は英語版 [`README.md`](README.md) を参照してください。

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
