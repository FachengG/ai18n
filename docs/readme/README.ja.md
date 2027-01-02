[英語](../../README.md) | [中国語](README.zh-CN.md) | [日本語](README.ja.md) | [韓国語](README.ko.md) | [スペイン語](README.es.md)

<h1 align="center">ai18n</h1>

<p align="center"><strong>AI 時代のための i18n — 集中管理 · 追跡可能 · 検証可能</strong></p>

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

> **設計からして人間がレビューできる。** AI が生成し、人間がレビューする。ai18n がすべてをつなぐ。

`ai18n` は、ユーザー向けのあらゆるメッセージとエラー文字列を 1 つの監査可能なカタログに集約し、翻訳・コード・検証と結び付けます。言語に中立で、init 時に任意のプライマリロケールを選べば、そのほかのロケールもすべて同じように扱います。

## なぜ ai18n なのか？

- **散らばったコピーは監査できない。** Go ハンドラー、React/Vue/Angular コンポーネント、スクリプトにハードコードされた文字列は普通のコードに見え、レビューをすり抜けます。
- **片方を直して別を忘れる。** 1 か所を直しても重複や別言語の翻訳を忘れ、ユーザーに古い文や矛盾した文が表示されます。
- **AI による部分的な編集はコンプライアンス問題と実害を生む。** エージェントが英語だけを更新し、他の言語に古い説明や誤った指示が残る——損害は AI ではなくプログラマーに降りかかります。
- **不明瞭なキーはレビューできない。** error.msg.42 はレビュアーに何も伝えません。
- **ゲートがなければずれがそのまま出荷される。** 欠けたタグ、壊れたプレースホルダー、古い生成ファイルが本番で見つかります。

## 主な機能

- **集中管理** — 1 つの manifest + ロケール別 JSON。フロントエンドもバックエンドも独自コピーを持ちません。
- **追跡可能** — 安定した決定的タグ（DrFj）、可読な変数（EN_DrFj_hello_world）、正確な file:line とバイトオフセット位置。
- **検証可能** — フェイルクローズドな ain check、残ったハードコードを探す ain scan。
- **人間がレビューできる設計** — 原文、翻訳、生成インターフェース、使用行を 1 か所で確認できます。
- **すべての言語を平等に** — 任意の BCP-47 ロケール、既定のターゲット言語なし。Unicode／ピンインの可読識別子と locale_codes による上書き。
- **14 の言語ターゲット + 9 のランタイム／リソースターゲット** — Go、Python、JavaScript、TypeScript、React、Vue、Angular、Rust、PHP、Java、C#、Ruby、Kotlin、Swift — さらに `apple_strings`、`go_runtime`、`vue_runtime`、`namespace_manifest`、`key_map`、`locale_json`/`locale_json_keyed`、`markdown`/`template` 出力、CSV/TSV テーブル、エージェントテンプレート。
- **実ワークフローに適合** — YAML/JSON 設定、増分 SQLite 位置インデックス、可搬なメタデータポーリング watch、gitignore 風無視ルール、単体静的 CLI。

設計と技術の詳細： [`docs/design.md`](../design.md) ([English](../design.md) · [简体中文](../design.zh-CN.md) · [日本語](../design.ja.md) · [한국어](../design.ko.md) · [Español](../design.es.md)) · [`docs/technical.md`](../technical.md)。

## インストール

各チャネルには [`docs/install/`](../install/README.md) に完全なページがあり、該当場所にチャネル README があります。

- **GitHub Releases（macOS / Linux 推奨）** — [ガイド](../install/github-releases.md): ビルド済み静的バイナリとアーカイブ。macOS では ain-darwin-arm64（Apple Silicon）または ain-darwin-amd64（Intel）を curl で直接ダウンロードできます。
- **go install** — [ガイド](../install/go-install.md): `go install github.com/FachengG/ai18n/cmd/ain@latest` (Go 1.27+).
- **npm（JavaScript/TypeScript パッケージ）** — [ガイド](../install/npm.md) · [`npm/README.md`](../../npm/README.md): `npm install -g @good4everyone/ai18n@latest` （Node.js CLI ランチャー + WebAssembly API。インストールされるコマンドは ain — ai18n より短く入力しやすいだけで（数字なし）、それ以外のセマンティックな変更はありません）。
- **ソースビルド** — [ガイド](../install/source.md): Go 1.27+, `make build`.

Linux と macOS は検証済みです。Windows バイナリは公開されていますが、Windows での実行時挙動（watch を含む）はまだテストされていません。

## クイックスタート

```bash
# ain は ai18n の略称で、すばやく入力するためのものです。
ain init --source-locale en-US
ain add "Hello World" --key common.hello_world --translation zh-CN="你好世界"
ain check
ain update      # 参照位置、SQLite インデックス、生成ファイルを更新
ain locations   # 正確な file:line とバイトオフセット
ain generate    # 設定済みインターフェースを再生成
ain scan        # 任意：移行対象のハードコードを検出
ain export translations.csv   # 任意：テーブル往復
```

関連ドキュメント： [`docs/TUTORIAL.md`](../TUTORIAL.md) · [`docs/cli.md`](../cli.md) · [`docs/configuration.md`](../configuration.md) · [`docs/codegen.md`](../codegen.md)

- **大規模化と既存カタログ移行に対応** — 階層的なドット区切りセマンティック key（`ain add` は新しい明示 key と tag 指定リネームを厳格に検証し、`--allow-legacy-key`/`strict_keys: false` はレガシー移行専用。`--key` 省略時は `default.<source_slug>` を自動生成し、既存の旧 key は読み取り可能なまま `ain doctor`/`check --json` が `nonconforming_key_count`/`nonconforming_keys` を報告）、任意の context/namespace/scope メタデータ、アトミックな一括追加（ファイル・インライン JSON・`-` 標準入力）、レガシー JSON の migrate、doctor 診断、空白を正確に保つ原文。

- **本番利用向けの生成ランタイム** — カタログ埋め込みと scope 絞り込みを備えた go_runtime、macOS/AppKit アプリ向けの自己完結 Swift runtime（Swift コードの文字列リテラルと、組み込み `apple_strings` ターゲットによる `Localizable.strings`/`InfoPlist.strings` に対応）、リアクティブ Vue runtime + I18nT、namespace_manifest、フロントエンド使用スキャン、設定可能なプレースホルダー順序、生成物の来歴ヘッダ。

## 対応スタックと実プロジェクトでの検証

実際に ai18n を実行して結果を記録したスタックだけを「実プロジェクト検証済み」と表示します。スクラッチコピーでの検証は元プロジェクトを変更しません。下表の採用実績は、実際のカタログと生成物で ai18n を運用しているプロジェクトを示します。

| アーキテクチャ / スタック | 対応コード生成 | サンプル / CI | 実プロジェクト検証 |
| --- | --- | --- | --- |
| **Vue 3 + Go** | `vue`, `go` | [`examples/vue/`](../../examples/vue/README.md) (CI) | **2 件の Vue 3 + Go プロジェクトで本番利用中**：カタログ全体の移行を効率的に完了し、Vue + Go ランタイム/コード生成と `ain check`/`scan`/`update` ゲートを実運用しています。 |
| **React + Python** (Flask / FastAPI / Django アダプター) | `react`, `python` | [`examples/react/`](../../examples/react/README.md) (CI) | 外部プロジェクトでの検証は未実施。 |
| **Angular + JavaScript/Node.js** | `angular`, `javascript`, `typescript` | [`examples/angular/`](../../examples/angular/README.md) (CI) | 外部プロジェクトでの検証は未実施。 |
| **その他の対応組み合わせ** (Go バックエンド + React/Vue/Angular、Python/JS/TS/Rust/PHP/Java/C#/Ruby/Kotlin/Swift コード生成 + 任意の対応フロントエンド) | 全 23 ターゲット | ユニット / コード生成テスト | 実プロジェクトでの検証は未実施（実プロジェクトの Swift 6 macOS/AppKit アプリの一時コピーでの検証のみ：生成した `I18n.swift` がコンパイル成功し、言語切替・補間・`ain scan`・`frontend_source_dirs` が動作）— 報告歓迎。 |

レガシーカタログの移行は AI エージェント支援と相性が良く、ai18n の決定的なカタログ・検証・fail-closed チェックにより、エージェント主導の移行を迅速かつ確実に進められます。Vue 3 + Go は効率よくエンドツーエンドで移行済みです（実プロジェクト 2 件）。その他のスタック組み合わせは、検証済みとしてマークする前に、より多くの実プロジェクトのデータポイントが必要です。

メンテナーは異なるアーキテクチャで ai18n を使い続け、実際の検証結果に合わせてこの表を更新します。

スタックを試しましたか？AI エージェントに構造化された統合レポート（アーキテクチャ、規模、コマンド、結果、ギャップ、機密を除いた成果物）を作成させ、 [統合レポートを送信](https://github.com/FachengG/ai18n/issues/new?template=integration-report.md).

専有の文面、顧客データ、秘密情報は含めないでください。再現が確認できたスタックだけを検証済み列に追加します。参照: [課題テンプレート](../../.github/ISSUE_TEMPLATE/integration-report.md) と [`docs/frameworks.md`](../frameworks.md).

## ドキュメント

詳しくは [`docs/README.md`](../README.md) から始めてください（設計ドキュメント以外の詳細ページは英語です）。

- **チャネル別インストール** — [`docs/install/README.md`](../install/README.md): [GitHub Releases](../install/github-releases.md) · [go install](../install/go-install.md) · [npm](../install/npm.md) · [ソース](../install/source.md)
- **設計・技術** — [`docs/design.md`](../design.md) (多言語) · [`docs/technical.md`](../technical.md) · [`docs/configuration.md`](../configuration.md) · [`docs/cli.md`](../cli.md) · [`docs/codegen.md`](../codegen.md)
- **統合** — [`docs/integration.md`](../integration.md) · [`docs/frameworks.md`](../frameworks.md) · [`docs/faq.md`](../faq.md) · [`docs/TUTORIAL.md`](../TUTORIAL.md)
- **ワークフロー** — [`docs/translation-tables.md`](../translation-tables.md) · [`docs/agents/README.md`](../agents/README.md) · [`examples/README.md`](../../examples/README.md)
- **チャネル README** — [`npm/README.md`](../../npm/README.md)
- **プロジェクト** — [`docs/CONTRIBUTING.md`](../CONTRIBUTING.md) · [`docs/SECURITY.md`](../SECURITY.md) · [`docs/CHANGELOG.md`](../CHANGELOG.md)

## 開発

```bash
# ain は ai18n の略称で、すばやく入力するためのものです。
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # サンプル検証 + Go/Python/Node テスト
make example-matrix   # 完全なサンプルマトリクス：scan --strict、README リンク、バックエンドテスト
make example-matrix-full  # マトリクス + npm/pip 依存 + フロントエンドビルド
make npm-test         # WASM をビルドし npm パッケージをテスト（Node 18+）
```

## 連絡先

作成・メンテナンス：Facheng Guo。

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- 問題報告・機能リクエスト: [GitHub Issues](https://github.com/FachengG/ai18n/issues)
- そのほかの連絡方法は英語版 [README.md](../../README.md) を参照してください。

## ライセンス

MIT License の下で公開されています。
