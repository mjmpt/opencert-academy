---
id: ghs-l-2.1
exam: github-advanced-security
lang: ja
title: "リポジトリおよび Organization 全体での GitHub Secret Protection の有効化と構成"
summary: "GitHub Secret Protection をリポジトリ、Organization、Enterprise レベルで展開し、Git 履歴とコード以外の領域に対するスキャン範囲を理解して、パートナーパターン、汎用パターン、AI 検出パターンを区別します。"
---

:::brief 隠れた資格情報拡散に関するインシデント事後検証
あるエンタープライズプラットフォームチームが、社内 Git サーバーから 90 個のレガシーリポジトリを GitHub Enterprise Cloud へ移行しました。開発者はすでにデフォルトブランチの `main` から `.env` ファイルを削除していたため、経営陣はシークレットが残っていないと判断していました。ところが 2 週間後、無料の **Secret risk assessment** を実行したところ、古いリリースブランチ、クローズ済みのプルリクエスト説明欄、放置されたリポジトリ Wiki の中から 34 個のハードコードされたクラウドトークンが見つかりました。`main` のみや新規コミットのみを対象にシークレット保護を有効にしていたら、これら過去の漏洩はすべて未検出のままになっていたところです。
:::

## GitHub Secret Protection がスキャンする対象

**GitHub Secret Protection** (以前は GitHub Advanced Security 内に secret scanning として同梱) は、攻撃者に収集される前にリポジトリ内のハードコードされた資格情報を検出します。デフォルトブランチ上にあるソースファイルの最新スナップショットのみを検査する静的コード解析ツールとは異なり、secret scanning はリポジトリの **すべてのブランチにわたる Git 履歴全体** に加え、エンジニアがインシデント調査中に設定スニペットを貼り付けがちなコード以外のコラボレーション領域も評価します。

- **すべてのブランチとタグにわたる Git コミット履歴**: アクティブなフィーチャーブランチだけでなく、孤立したコミットやマージ済みコミットも評価します。
- **Issue**: オープンおよびクローズ済みの過去のすべての Issue におけるタイトル、本文、コメント。
- **プルリクエスト**: タイトル、本文、レビューコメント。
- **GitHub Discussions と Wiki**: セットアップ手順にサンプル トークンが含まれがちな Markdown ページやディスカッションスレッド。
- **シークレット Gist**: 該当する場合、パブリックおよびパートナー secret scanning 保護の評価対象になります。

GitHub が新しいパートナーまたは汎用シークレットパターンを検出カタログに追加すると、有効化済みのリポジトリを定期的に自動再スキャンするため、手動で再トリガーしなくても古いコミットが新しくサポートされた資格情報形式に対してチェックされます。なお、GitHub.com 上のパブリックリポジトリは自動的に **パートナー secret scanning** の対象となり、GitHub がコミット、Gist、パブリックアーティファクトをスキャンして発行元のクラウドまたは SaaS パートナーへ直接通知するため、露出したパブリックトークンを迅速に失効できます。プライベートおよびインターナルリポジトリでは、Secret Protection はプライベートリポジトリのコードを外部へ送信することなく、検出結果をリポジトリ管理者や security manager へ直接通知します。

## パターン種別: パートナー、汎用、および AI 検出

Secret Protection は 1 つの正規表現テーブルではなく、相互補完的な複数の検出レイヤーに依存しています。各パターンファミリは精度、誤検知率、プロバイダー対応のバランスを取っています。

| パターンカテゴリ | パターンの定義方法 | 検出される主な資格情報 | 提供状況と有効化の注意点 |
|---|---|---|---|
| **パートナーパターン (Partner patterns)** | GitHub secret scanning パートナープログラムでクラウドおよび SaaS プロバイダーと共同作成 | AWS キー、Azure トークン、GitHub PAT、Stripe キー、Slack トークン、npm トークン | Secret Protection で自動的に有効化。パブリックリポジトリでのパートナー通知と、参加パートナー向けの有効性チェックに対応 |
| **汎用パターン (Generic / non-provider patterns)** | 単一ベンダーに紐づかない高エントロピー形式や構造化形式 | 秘密鍵 (RSA、EC、SSH)、データベース接続文字列、ベアラートークン | リポジトリまたは Organization のセキュリティ構成で non-provider / generic パターンスキャンの有効化が必要 |
| **AI 検出シークレット (AI-detected secrets)** | 非構造化パスワードや任意のシークレットを検出する Copilot ベースの分類器 | 固定プレフィックスを持たない汎用パスワード、社内ベアラー文字列 | Secret Protection を利用する Organization 向けの Secret Protection 設定内のオプトイントグル |
| **カスタムパターン (Custom patterns)** | チームが定義する Organization、リポジトリ、または Enterprise の正規表現ルール | 社内サービストークン、独自 API キー、カスタム JWT プレフィックス | 手動で構成するか Copilot の正規表現支援で下書きし、アラート生成前にドライランでテスト |

:::exam-lens パートナーアラートとプライベートシークレット保護の切り分け
GH-500 では、**パブリックリポジトリのパートナースキャン** と **プライベート/インターナルリポジトリ向けの GitHub Secret Protection** の違いを覚えておいてください。GitHub は有料ライセンスがなくてもパブリックリポジトリとパブリック Gist を自動スキャンして **パートナー** へ通知します (クラウドプロバイダーが顧客への警告や失効を行えるようにするため)。パブリックリポジトリ上のユーザー向けアラートも無料ですが、プライベートおよびインターナルリポジトリに対してユーザーアラート、汎用パターン、AI 検出、カスタムパターン、委任バイパスを含めてスキャンするには **GitHub Secret Protection** が必要です。
:::

## リポジトリ規模および Organization 規模での Secret Protection の有効化

Secret Protection は個別のリポジトリで有効にすることも、Organization レベルの **Security configurations (セキュリティ構成)** を通じて数百のリポジトリへ一貫して統制することもできます。

1. **リポジトリレベル**: リポジトリの **Settings** タブへ移動し、**Security and quality** (または UI ビューによっては **Code security**) から **Advanced Security** を開き、**Secret Protection** (および必要に応じて **Push protection**、**Generic/non-provider patterns**、**AI-detected secret scanning**) を有効化します。
2. **Organization セキュリティ構成**: Organization の **Settings** > **Advanced Security** > **Configurations** で、管理者は **GitHub-recommended** セキュリティ構成を適用するか、**Custom security configuration** を作成できます。カスタム構成では、Secret Protection、Push Protection、Validity checks、Generic patterns、AI detection に対して正確な状態 (`Enabled`、`Disabled`、または `Not set`) を指定し、**新規作成されるすべてのリポジトリ** のデフォルトとして自動適用するか、選択したパブリック・プライベート・インターナルリポジトリのみへ適用するかを指定できます。
3. **Secret risk assessment (導入前またはロールアウト監査)**: Organization 全体でアラートを有効化する前に、GitHub Team または Enterprise の Organization Owner あるいは security manager は、Organization の **Security and quality** タブ > **Assessments** > **Scan your organization** を開いて無料レポートを生成し、リポジトリ全体で露出しているシークレット数を定量化できます。

:::warning 新規リポジトリへのポリシー強制漏れによる死角
リポジトリを 1 つずつ手作業で有効化していくと、開発者が金曜の午後に新しいマイクロサービスリポジトリを作成するたびに保護の抜け漏れが発生します。Organization 設定で新規作成のプライベートおよびインターナルリポジトリ向けにデフォルトの **Security configuration** を必ず紐づけ、リポジトリ管理者がローカルで無効化できないようにすべき重要設定は **Enforced** に設定してください。
:::

## GitHub CLI と REST API による Secret Protection の構成

プラットフォームエンジニアリングチームは `gh api` を使用してリポジトリのオンボーディングを自動化し、リポジトリ間の設定ドリフトを検証します。なお、REST API を通じたオプションの無効化や再有効化も Organization の強制ルールに従うため、Organization セキュリティ構成が Secret Protection を強制 (Enforced) している場合、リポジトリ管理者はローカルでオフにできません。

```bash
# 1 つのリポジトリで Secret Protection、push protection、non-provider パターン、AI 検出を有効化する
gh api --method PATCH repos/octo-platform/billing-service \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_non_provider_patterns][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_ai_detection][status]=enabled'

# Organization 内で現在 secret scanning が無効になっているリポジトリをすべて監査する
gh api --paginate orgs/octo-platform/repos \
  --jq '.[] | select(.archived == false and .security_and_analysis.secret_scanning.status != "enabled") | {name: .name, visibility: .visibility, secret_scanning: .security_and_analysis.secret_scanning.status}'
```

`orgs/{org}/repos` を照会する際、`.archived == false` でフィルタリングすると是正対象リストをアクティブな開発リポジトリに絞れますが、アーカイブ済みリポジトリに有効な本番資格情報が残っている可能性がある場合は移行時に一度スキャンしておくべきです。

:::predict 確認前に予測してみましょう: あなたの Organization が Secret Protection を有効にするカスタムセキュリティ構成を作成して新規プライベートリポジトリのデフォルトに設定しましたが、**Non-provider patterns** は `Not set` のままにしました。開発者がプレフィックスのない RSA 秘密鍵 (`-----BEGIN RSA PRIVATE KEY-----`) を新規作成されたプライベートリポジトリへコミットするとどうなりますか。
**Non-provider (汎用) patterns** が `Not set` (明示的に有効化しない限りデフォルト無効) であるため、Secret Protection はパートナープレフィックス付きトークン (`ghp_` や `AKIA...` など) は検出しますが、秘密鍵や接続文字列のような汎用の構造化シークレットはセキュリティ構成またはリポジトリ設定で non-provider パターンスキャンを有効化するまでフラグ**しません**。
:::

## レガシー移行ギャップの解消

Secret Protection を体系的に適用することで、事後検証で見つかった隠れた拡散を防げます。

- **オンボーディング時に履歴全体を一度スキャンする**: Secret Protection を有効化すると、移行した 90 個のリポジトリ内の過去の全ブランチ、コミット、Issue、PR 説明欄、Wiki が自動的に検査され、34 個の隠れたトークンが即座に表面化します。
- **高リスクアプリ向けに汎用パターンと AI パターンを有効化する**: バックエンドおよびインフラストラクチャリポジトリを対象としたカスタムセキュリティ構成内に、non-provider パターン (秘密鍵やデータベース URL 向け) と AI 検出を含めます。
- **新規リポジトリ向けのデフォルトを強制する**: カスタムセキュリティ構成を新規プライベートおよびインターナルリポジトリ向けの Organization デフォルトとして割り当て、今後作成されるサービスが未監視のまま稼働開始しないようにします。
