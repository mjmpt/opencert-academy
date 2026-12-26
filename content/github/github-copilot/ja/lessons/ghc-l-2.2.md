---
id: ghc-l-2.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: ja
title: GitHub Copilot CLI のセットアップ、機能、およびコマンド
summary: 主要なサブコマンドとカスタム ワークフローを使用して、Linux、macOS、および Windows 全体で GitHub Copilot CLI をインストール、認証、および操作する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli
  title: GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - interactive interface
  - programmatic interface
  - shift + tab
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli
  title: Installing GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '@github/copilot'
  - winget install github.copilot
  - brew install --cask copilot-cli
- url: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
  title: GitHub Copilot CLI command reference (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot init
  - copilot mcp
  - copilot config
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある DevOps チームは、グラフィカル IDE の中ではなく、主に SSH やターミナル マルチプレクサ経由で Kubernetes マニフェスト、CI パイプライン、および bash デプロイ スクリプトを管理しています。チームは、開発者のラップトップ (macOS、Windows PowerShell、Ubuntu Linux) 全体で GitHub Copilot CLI を展開し、きれいに認証し、カスタム指示と MCP サーバーを接続し、手動のターミナル検索を置き換える CLI サブコマンドを把握するための標準化されたセットアップ ガイドを求めています。
:::

## 押さえておくべきこと

### GitHub Copilot CLI の概要と開発者へのメリット

GitHub Copilot CLI は、すべての GitHub Copilot プラン (Copilot Free、Student、Pro、Pro+、Max、Business、および Enterprise を含み、組織/エンタープライズ ポリシーに従います) に含まれるスタンドアロンのターミナル ネイティブ AI コーディング エージェント (`copilot`) です。ターミナル中心のエンジニアにブラウザや IDE への切り替えを強いるのではなく、Copilot CLI はシェル内で直接実行され、コードベースの質問への回答、実装の計画、ファイルの編集、ビルドおよびテスト コマンドの実行、GitHub Issue やプルリクエストとの連携を行います。

主なメリットは次のとおりです。

- **エディタ切り替えが不要**: Linux シェル、macOS ターミナル、Windows PowerShell、WSL、および SSH 経由や IDE の統合ターミナルで動作します。
- **2 つの実行モデル**: 対話的な**インタラクティブ セッション** (`copilot`) と、スクリプトおよび CI パイプライン向けの単発の**プログラム実行 (programmatic automation)** (`copilot -p "..."`) の両方をサポートします。
- **組み込みの GitHub 統合と拡張性**: カスタム指示 (`copilot init`)、MCP サーバー (`copilot mcp`)、プラグイン (`copilot plugin`)、エージェント スキル (`copilot skill`)、および動的ワークフロー (`copilot workflow run`) と接続します。

### プラットフォームの前提条件とインストール手順

Copilot CLI は、Linux、macOS (macOS 14 以降、Ventura 13.5+ はベスト エフォート)、および Windows (PowerShell 5.1 または新しい PowerShell、および WSL) をサポートしています。Linux では、OpenSSL ランタイム ライブラリ (OpenSSL 3 用の `libssl` と `libcrypto`、または一致する OpenSSL 1.1.1) が必要です。組織またはエンタープライズを通じて Copilot を利用している場合は、管理者が **Copilot CLI** ポリシーを有効に維持している必要があります (これは GitHub Copilot アプリ ポリシーとは別個である点に注意してください)。

GitHub は 4 つの公式インストール方法を提供しています。

1. **npm (全プラットフォーム、Node.js 22 以降が必要)**: `npm install -g @github/copilot` (`~/.npmrc` で `ignore-scripts=true` が設定されている場合は、`npm_config_ignore_scripts=false npm install -g @github/copilot` で上書きします)。
2. **WinGet (Windows)**: `winget install GitHub.Copilot`。
3. **Homebrew (macOS および Linux)**: `brew install --cask copilot-cli`。
4. **インストール スクリプト (macOS および Linux)**: `curl -fsSL https://gh.io/copilot-install | bash` (または `wget -qO- https://gh.io/copilot-install | bash`)。オプションで `PREFIX` または `VERSION` 環境変数を指定できます。

認証するには、シェルから `copilot login` (GHE.com 環境の場合はオプションの `--host HOST` を指定) を実行するか、インタラクティブ セッション内で `/login` を入力して OAuth を完了します。Windows および macOS では、対象となる Microsoft Entra サインインやカスタム モデル プロバイダー (BYOK) もサポートされています。

### 主な CLI サブコマンドとインタラクティブ機能

インタラクティブ セッションの外では、`copilot` バイナリは構成、カスタマイズ、および更新のための専用サブコマンドを公開しています。

- `copilot`: インタラクティブ ターミナル UI を起動し、`Shift + Tab` で 3 つのモードを切り替えます。デフォルトの **ask/execute モード**、**plan モード** (要件を分析し、編集前に計画を構築)、および **Autopilot モード** (複数ステップのタスクを自律的に実行) です。
- `copilot config [KEY] [VALUE]`: CLI 設定を非対話的に読み取りまたは更新します。
- `copilot init`: 現在のリポジトリに合わせて調整された Copilot カスタム指示を生成します。
- `copilot mcp`: コマンド ラインから Model Context Protocol サーバー構成を管理します。
- `copilot plugin` および `copilot skill`: プラグインおよびエージェント スキルの一覧表示、インストール、有効化、無効化、または削除を行います。
- `copilot completion SHELL`: `bash`、`zsh`、または `fish` 用のタブ補完スクリプトを出力します。
- `copilot update` / `copilot version`: バイナリを更新するか、バージョン状態を確認します。
- `copilot app`: 現在のディレクトリを GitHub Copilot デスクトップ アプリの新しいセッションへディープリンクします。
- `copilot help [TOPIC]`: `billing`、`config`、`commands`、`environment`、`logging`、`monitoring`、`permissions`、`providers`、および `sandbox` に関する焦点の絞られたヘルプを表示します。

| インストール / コマンド | 対象プラットフォームまたはスコープ | 主な目的 |
| --- | --- | --- |
| `npm install -g @github/copilot` | Linux、macOS、Windows (Node.js 22+) | クロスプラットフォームの npm インストール |
| `winget install GitHub.Copilot` | Windows | ネイティブの Windows パッケージ インストール |
| `brew install --cask copilot-cli` | macOS および Linux | Homebrew cask インストール |
| `curl -fsSL https://gh.io/copilot-install \| bash` | macOS および Linux | 公式シェル インストーラー (`PREFIX` と `VERSION` をサポート) |
| `copilot login` / `/login` | すべてのプラットフォーム | OAuth 認証 (GHE.com 用には `--host`) |
| `copilot init` | リポジトリ ルート | リポジトリのカスタム指示のひな形を生成 |
| `copilot mcp` | CLI 環境 | 外部 MCP ツールとデータ ソースを構成 |

## 実際の仕組み

ターミナルから Linux/macOS 開発者の完全なセットアップと初期リポジトリ オンボーディングの手順を進めます。

```sh
# 1. Install GitHub Copilot CLI via the official script or npm
curl -fsSL https://gh.io/copilot-install | bash

# 2. Verify installation and enable bash tab completion
copilot version
copilot completion bash >> ~/.bashrc

# 3. Authenticate with GitHub via OAuth
copilot login

# 4. Initialize repository custom instructions and inspect CLI settings
cd ~/repos/platform-infra
copilot init
copilot config
```

認証が完了したら、チーム自動化を開始する前にヘルプ トピックを確認します。

```sh
# Review permission rules and sandbox controls
copilot help permissions
copilot help sandbox

# Check configured custom instructions and MCP servers in the repo
copilot instruction
copilot mcp
```

`copilot instruction` を実行すると、現在の作業ディレクトリに対して検出されたすべてのカスタム指示ソース (ユーザー レベル、`.github/copilot-instructions.md`、パス固有ルール) が一覧表示され、ターミナル セッションが IDE とまったく同じ標準に従っていることを確認できます。

### インストール、認証、権限を別々に確認する

インストール成功は最初の確認にすぎません。OSに承認された方法でインストールした後、実行ファイルが想定したコマンド パスにあり、`copilot version` でバージョンを取得できることを確認します。コマンドが起動しない場合、npmに必要なNode.jsやLinuxのOpenSSLランタイム依存など、そのプラットフォームに記載された前提条件を確認します。最初の試行を妨げている前提条件またはポリシーを特定せず、異なるインストーラーを何度も実行しないでください。

認証はインストールとは別の手順です。開発者のアカウントを管理しているGitHubホストに対応したログイン方法を使います。組織管理環境では、該当するCopilot CLIポリシーが有効か確認します。別のCopilotアプリ ポリシーがCLIを有効にすると考えてはいけません。OAuthトークンをトラブルシューティング チケットやシェル履歴に貼り付けないでください。認証に失敗した場合、ホスト、クライアント バージョン、機密性のないエラー文を記録し、管理者に利用資格とポリシーの確認を依頼します。

チーム リポジトリでCLIを使う前に、ディレクトリの信頼確認を読み、その場所のファイルやコマンドが自分の権限内か判断します。質問や人間レビューが必要なタスクには対話型インターフェースを使います。パイプラインに必要なコンテキストをすべて渡し、結果を限定して記録できる場合にのみ、プログラム モードのプロンプトを使います。どちらの方法でも誤った出力が生成される可能性があり、自動化したからといって自然言語の依頼が決定論的なビルド手順になるわけではありません。

不慣れなサブコマンドを推測するより、ヘルプ トピックとコマンド リファレンスを確認します。`copilot help` から権限、構成、サンドボックスのドキュメントを参照できます。カスタム指示やMCP構成を調べるのは、チームが関連ソースや統合を承認した後にします。構成済みサーバーは追加データや操作を提供する場合があるため、担当者はアクセス範囲を理解する必要があります。オンボーディングの記録には、インストール済みバージョン、認証ホスト、ポリシー状態、リポジトリ指示の出所、テストに使用した最小権限モードを残します。

:::predict 根拠: UbuntuノートPCにはCLI実行ファイルがインストールされていますが `copilot login` は失敗します。チームには組織管理のシートがあり、管理者がCopilot CLIポリシーを管理しています。再インストールの前に何を確認すべきですか？
回答: 機密性のないクライアント バージョンとエラーを記録し、プラットフォーム前提条件と正しいGitHubホストを確認してから、管理者に利用資格と独立したCLIポリシーを確認してもらいます。
:::

:::warning よくある落とし穴
- **22 未満の Node.js またはブロックされた npm スクリプトでインストールすること**: 古い Node ランタイムや `~/.npmrc` に `ignore-scripts=true` がある状態で `npm install -g @github/copilot` を使用すると、修正しない限りインストールが失敗します。
- **Copilot CLI ポリシーを GitHub Copilot アプリ ポリシーと混同すること**: 組織は `Copilot CLI` と `The GitHub Copilot app` を別々のポリシーで制御しているため、一方を有効にしても他方が自動的に有効になるわけではありません。
- **Linux の OpenSSL ランタイム依存関係をスキップすること**: 最小構成の Linux コンテナで `libssl`/`libcrypto` パッケージが欠落していると、CLI バイナリが起動できません。
- **Linux で Microsoft Entra サインインを使用すること**: Copilot CLI 向けの Microsoft Entra 認証は Windows と macOS でのみサポートされており、Linux 環境では GitHub OAuth またはサポートされているトークン/プロバイダー パスを使用します。
- **スクリプトを実行する前に `copilot help permissions` を確認し忘れること**: ツール承認ルールを構成または理解していないと、スクリプト内で予期しない対話型プロンプトが発生したり自動化がブロックされたりします。
:::

:::exam-lens 試験のポイント
- GitHub Copilot CLI を定義し、そのインタラクティブ モード (ask/execute、plan、Autopilot モードを備えた `copilot`) とプログラム モード (`copilot -p`) を区別します。
- 公式のインストール方法 (Node.js 22+ が必要な `npm install -g @github/copilot`、`winget install GitHub.Copilot`、`brew install --cask copilot-cli`、および `gh.io/copilot-install` スクリプト) と Linux の OpenSSL 前提条件を把握します。
- CLI サブコマンド (`copilot login`、`copilot init`、`copilot config`、`copilot mcp`、`copilot plugin`、`copilot skill`、`copilot update`) をそれぞれのタスクに対応付けます。
- 組織またはエンタープライズの管理者がポリシー経由で Copilot CLI を独立して無効化できることを認識します。
:::

## まとめ

- GitHub Copilot CLI は、エージェント型コーディング、コードベース探索、および GitHub タスク実行を Linux、macOS、Windows のターミナルへ直接もたらします。
- インストールは npm (Node.js 22+)、WinGet、Homebrew、または公式インストール スクリプトで行い、その後に `copilot login` を実行します。
- 主要なサブコマンドにより、構成 (`config`)、カスタム指示 (`init`、`instruction`)、MCP サーバー (`mcp`)、プラグイン (`plugin`)、スキル (`skill`)、および更新 (`update`) を管理します。
- インタラクティブ モードは `Shift + Tab` で切り替える ask/execute、plan、Autopilot の各モードをサポートし、プログラム モードは非対話型スクリプトをサポートします。
