[English](README.md) | [简体中文](README.zh-CN.md) | **日本語** | [한국어](README.ko.md) | [Español](README.es.md)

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
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
</p>

> **設計からして人間がレビューできる。** AI が生成し、人間がレビューする。ai18n がすべてをつなぐ。

`ai18n` は、ユーザー向けのあらゆるメッセージとエラー文字列を 1 つの監査可能なカタログに集約し、翻訳・コード・検証と結び付けます。言語に中立で、init 時に任意のプライマリロケールを選べば、そのほかのロケールもすべて同じように扱います。

## 課題

- **散らばったコピーは監査できない。** Go ハンドラー、React/Vue/Angular コンポーネント、スクリプトにハードコードされた文字列は普通のコードに見え、レビューをすり抜けます。
- **片方を直して別を忘れる。** 1 か所を直しても重複や別言語の翻訳を忘れ、ユーザーに古い文や矛盾した文が表示されます。
- **AI による部分的な編集はコンプライアンス問題と実害を生む。** エージェントが英語だけを更新し、他の言語に古い説明や誤った指示が残る——損害は AI ではなくプログラマーに降りかかります。
- **不明瞭なキーはレビューできない。** `error.msg.42` はレビュアーに何も伝えません。
- **ゲートがなければずれがそのまま出荷される。** 欠けたタグ、壊れたプレースホルダー、古い生成ファイルが本番で見つかります。

## 主な機能

- **集中管理** — 1 つの manifest + ロケール別 JSON。フロントエンドもバックエンドも独自コピーを持ちません。
- **追跡可能** — 安定した決定的タグ（`m_DrFj`）、可読な変数（`M_EN_repay_shareholder_loan__DrFj`）、正確な `file:line` とバイトオフセット位置。
- **検証可能** — フェイルクローズドな `ai18n check`、残ったハードコードを探す `ai18n scan`。
- **人間がレビューできる設計** — 原文、翻訳、生成インターフェース、使用行を 1 か所で確認できます。
- **すべての言語を平等に** — 任意の BCP-47 ロケール、既定のターゲット言語なし。Unicode／ピンインの可読識別子と `locale_codes` による上書き。
- **13 のコード生成ターゲット** — Go、Python、JS/TS、React、Vue、Angular、Rust、PHP、Java、C#、Ruby、Kotlin。CSV/TSV テーブルとエージェントテンプレートも。
- **実ワークフローに適合** — YAML/JSON 設定、増分 SQLite 位置インデックス、可搬なメタデータポーリング `watch`、gitignore 風無視ルール、単体静的 CLI。

設計と技術の詳細：[`docs/design.ja.md`](docs/design.ja.md)（[English](docs/design.md) · [简体中文](docs/design.zh-CN.md) · [한국어](docs/design.ko.md) · [Español](docs/design.es.md)）· [`docs/technical.md`](docs/technical.md)。

## インストール

各チャネルには [`docs/install/`](docs/install/README.md) に完全なページがあり、該当場所にチャネル README があります。

- **GitHub Releases** — [ガイド](docs/install/github-releases.md)：ビルド済み静的バイナリとアーカイブ。
- **go install** — [ガイド](docs/install/go-install.md)：`go install github.com/FachengG/ai18n/cmd/ai18n@v1.0.1`（Go 1.27+）。
- **npm（JavaScript/TypeScript パッケージ）** — [ガイド](docs/install/npm.md) · [`npm/README.md`](npm/README.md)：`npm install -g @good4everyone/ai18n`（Node.js CLI ランチャー + WebAssembly API。インストールされるコマンドは `ai18n`）。
- **Homebrew** — [ガイド](docs/install/homebrew.md) · [`Formula/README.md`](Formula/README.md)：`brew tap FachengG/ai18n https://github.com/FachengG/ai18n`、`brew trust --tap FachengG/ai18n`（Homebrew 7+）、`brew install ai18n`。
- **ソースビルド** — [ガイド](docs/install/source.md)：Go 1.27+、`make build`。

Linux と macOS は検証済みです。Windows バイナリは公開されていますが、Windows での実行時挙動（`watch` を含む）はまだテストされていません。

## クイックスタート

```bash
ai18n init --source-locale en-US
ai18n add "Repay Shareholder Loan" --translation zh-CN="偿还股东借款"
ai18n check
ai18n update      # 参照位置、SQLite インデックス、生成ファイルを更新
ai18n locations   # 正確な file:line とバイトオフセット
ai18n generate    # 設定済みインターフェースを再生成
ai18n scan        # 任意：移行対象のハードコードを検出
ai18n export translations.csv   # 任意：テーブル往復
```

[`TUTORIAL.md`](TUTORIAL.md)、[`docs/cli.md`](docs/cli.md)、[`docs/configuration.md`](docs/configuration.md)、[`docs/codegen.md`](docs/codegen.md) を参照してください。

## フロントエンド・バックエンド・サンプル

コード生成は `react`/`vue`/`angular` と素の `javascript`/`typescript` フロントエンド、`go`/`python`/`javascript`/`typescript`/`rust`/`php`/`java`/`csharp`/`ruby`/`kotlin` バックエンドに対応します。ペアのサンプル：[Vue + Go](examples/vue/README.md) · [React + Python](examples/react/README.md) · [Angular + JavaScript/Node.js](examples/angular/README.md)。フレームワーク統合：[`docs/frameworks.md`](docs/frameworks.md)。

## ドキュメント

[`docs/README.md`](docs/README.md) から始めてください（設計ドキュメント以外の詳細ページは英語です）。

- **チャネル別インストール** — [`docs/install/README.md`](docs/install/README.md)：[GitHub Releases](docs/install/github-releases.md) · [go install](docs/install/go-install.md) · [npm](docs/install/npm.md) · [Homebrew](docs/install/homebrew.md) · [ソース](docs/install/source.md)
- **設計・技術** — [`docs/design.ja.md`](docs/design.ja.md)（多言語） · [`docs/technical.md`](docs/technical.md) · [`docs/configuration.md`](docs/configuration.md) · [`docs/cli.md`](docs/cli.md) · [`docs/codegen.md`](docs/codegen.md)
- **統合** — [`docs/integration.md`](docs/integration.md) · [`docs/frameworks.md`](docs/frameworks.md) · [`docs/faq.md`](docs/faq.md) · [`TUTORIAL.md`](TUTORIAL.md)
- **ワークフロー** — [`docs/translation-tables.md`](docs/translation-tables.md) · [`agents/README.md`](agents/README.md) · [`examples/README.md`](examples/README.md)
- **チャネル README** — [`npm/README.md`](npm/README.md) · [`Formula/README.md`](Formula/README.md)
- **プロジェクト** — [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md) · [`CHANGELOG.md`](CHANGELOG.md)

## 開発

```bash
gofmt -l . && go vet ./... && go test -race ./...
make example-check    # サンプル検証 + Go/Python/Node テスト
make npm-test         # WASM をビルドし npm パッケージをテスト（Node 18+）
```

## 連絡先

作成・メンテナンス：**Facheng Guo**。

- 問題報告・機能リクエスト：[GitHub Issues](https://github.com/FachengG/ai18n/issues)
- そのほかの連絡方法は英語版 [`README.md`](README.md) を参照してください。
