---
id: ghs-l-3.4
exam: github-advanced-security
lang: ja
title: "サプライチェーンポリシー、Dependabot 権限、Webhook、および SIEM 連携"
summary: "カスタムセキュリティ構成を用いて Organization 全体でサプライチェーンセキュリティを統制し、Dependabot シークレットとプライベートレジストリアクセスを分離して、Dependabot の Webhook や API を外部 SIEM およびチケットシステムと連携します。"
---

:::brief マルチ Organization のセキュリティガバナンスと SIEM 連携プロジェクト
ある金融サービスグループが、3 つの GitHub Enterprise Cloud Organization にわたって 240 個のリポジトリを運用しています。プライベートな npm および Maven パッケージはパブリックインターネットランナーから到達できない社内の Artifactory レジストリに存在し、一方で中央 SOC はリアルタイムの Dependabot アラートイベントを Jira と Splunk へ転送することを求めています。その間にも、いくつかのチームがレガシーリポジトリで Dependabot alerts を無効化し続けたり、Dependabot が読み取れない通常の Actions シークレットにレジストリトークンを保存したりしています。
:::

## Security configurations によるサプライチェーンポリシーの標準化

240 個のリポジトリで依存関係設定を個別に管理するとドリフトを招きます。Organization Owner と **security manager** は、Organization の **Settings** > **Advanced Security** > **Configurations** 配下でサプライチェーン機能を中央統制します。

- **GitHub-recommended 構成**: 選択したリポジトリに対して GitHub のベースラインデフォルトを適用します (リポジトリの可視性とライセンスに応じて、Dependency graph、Dependabot alerts、Dependabot security updates、主要な Advanced Security 機能を有効化)。
- **Custom security configurations**: 管理者がサプライチェーン統制全体にわたって正確な状態 (`Enabled`、`Disabled`、`Not set`) と **強制ロック (enforcement locks)** を設定できます。
  - **Dependency graph** および **Automatic dependency submission** (サポート対象エコシステム向け)
  - **Dependabot alerts**
  - **Dependabot security updates** および **Grouped security updates**
  - 同じ統合ポリシーオブジェクト内の **Secret Protection** および **Code Security** 設定
- **新規リポジトリのデフォルトポリシー**: カスタム構成を新規作成のプライベート/インターナルまたはパブリックリポジトリのデフォルトとして割り当て、譲れないルールを **Enforced** にマークすることでリポジトリ管理者がローカルで上書きできないようにします。

| ガバナンスメカニズム | スコープ | 主な機能 | 強制力 |
|---|---|---|---|
| **Custom security configuration** | Organization リポジトリ (既存および新規作成) | Dependency graph、Dependabot alerts、security updates、grouped security updates の統一的な有効化 | ローカルのリポジトリ管理者による変更に対するロック (`Enforced`) をサポート |
| **Enterprise security policies** | GitHub Enterprise 配下の複数 Organization | 機能の提供可否、セルフホステッド/Actions ランナーポリシー、Org 横断デフォルトを制御 | Org を跨いでベースライン機能を制限または義務化 |
| **Dependabot 自動トリアージルール** | Organization 全体のアラートストリーム | CVE、CWE、深刻度、EPSS、またはスコープ条件に一致するアラートを自動却下またはフラグ付け | リポジトリごとの編集なしで一貫したトリアージルールを自動化 |
| **Repository rulesets** | 選択したリポジトリまたは Org 内のブランチ | PR マージ前に `Dependency Review` ステータスチェックを必須化 | `actions/dependency-review-action` が成功するまでマージをブロック |

## Dependabot の権限、シークレット、プライベートレジストリの管理

よくある運用上の失敗として、チームが Artifactory やプライベート npm の資格情報を **Actions secrets** に保存し、Dependabot がそれで認証できると期待してしまうケースがあります。自動依存関係更新が任意の CI デプロイシークレットを共有しないよう、**Dependabot は独自の分離されたシークレットストアを保持** しています。

1. **Dependabot secrets (`Settings` > `Secrets and variables` > `Dependabot`)**: **リポジトリ** または **Organization** レベル (選択したプライベートリポジトリまたは全リポジトリにスコープ) で資格情報を追加します。`.github/dependabot.yml` の `registries` セクション内で `${{secrets.ARTIFACTORY_TOKEN}}` を使用して参照します。
2. **信頼されない PR トークン制限 (`GITHUB_TOKEN`)**: Dependabot がプルリクエストを開くと、`pull_request` でトリガーされたワークフローは **読み取り専用の `GITHUB_TOKEN`** を受け取り、通常の GitHub Actions リポジトリシークレットにはアクセス**できません** (侵害されたアップストリーム依存関係のインストールスクリプトが PR CI 中にデプロイキーを外部流出させるのを防ぐため)。Dependabot PR 上でシークレットを明示的に必要とするワークフローは、非特権のテストトークンを **Dependabot secrets** に保存するか (特定のセキュア構成下でのみ Dependabot トリガーワークフローからアクセス可能)、厳格なチェックアウト保護を伴う `pull_request_target` へ特権ステップを移動する必要があります。
3. **セルフホステッドランナー経由のプライベートネットワークアクセス**: 社内の Artifactory や Nexus サーバーがパブリックエンドポイントを持たないプライベート VPC 内に存在する場合、リポジトリまたは Organization の Dependabot 設定で **セルフホステッドランナー** (または Azure/AWS プライベートネットワーキング経由で接続された GitHub Actions 大きめランナー) を使用する **Dependabot on Actions** を構成し、Dependabot 更新ジョブが自社のプライベートネットワーク境界内で実行されるようにします。

以下に、Organization の **Dependabot secret** を使用して社内の Artifactory npm レジストリへ認証する `.github/dependabot.yml` の抜粋例を示します。

```yaml
version: 2
registries:
  internal-npm:
    type: npm-registry
    url: https://artifactory.internal.example/artifactory/api/npm/npm-virtual/
    token: ${{secrets.ARTIFACTORY_NPM_TOKEN}}

updates:
  - package-ecosystem: "npm"
    directory: "/"
    registries:
      - internal-npm
    schedule:
      interval: "weekly"
```

:::warning Actions secrets と Dependabot secrets の取り違え
リポジトリの **Actions** シークレットにすでに `ARTIFACTORY_NPM_TOKEN` が保存されていても、**Dependabot** シークレット配下に `ARTIFACTORY_NPM_TOKEN` を明示的に追加する (またはそのリポジトリへ Organization レベルの Dependabot シークレットを共有する) までは、`.github/dependabot.yml` は `401 Unauthorized` またはシークレット未検出エラーで認証に失敗します。
:::

## Webhook、REST、GraphQL によるサプライチェーンイベント連携

5 分おきにすべてのリポジトリをポーリングすることなく Splunk、Jira、または ServiceNow へ自動連携するには、リアルタイムイベント用の **GitHub Webhook** と、突合用の **REST** または **GraphQL API** を組み合わせます。

- **Webhooks**: Organization または GitHub App の Webhook を **`dependabot_alert`** (`created`、`dismissed`、`fixed`、`reopened`、`auto_dismissed`、`auto_reopened` で発火)、**`repository_vulnerability_alert`**、および **`security_advisory`** イベントにサブスクライブします。Jira チケットや Splunk イベントを作成する前に、取り込みサービス側で `X-Hub-Signature-256` HMAC ヘッダーを検証してください。
- **REST API 突合**: 広範なパーソナルアクセストークンではなく、**`Dependabot alerts: read`** 権限を付与した **GitHub App** インストールトークンを使用して、`GET /orgs/{org}/dependabot/alerts` (または Enterprise 規模では `GET /enterprises/{enterprise}/dependabot/alerts`) を照会する定期的な突合ジョブをスケジュールします。
- **GraphQL API**: ネストされた依存関係マニフェストパス、セキュリティアドバイザリ詳細、リポジトリメタデータを 1 回のラウンドトリップで取得する必要がある場合は、`repository.vulnerabilityAlerts` を照会します。

:::exam-lens 最小権限の連携トークン選択
GH-500 で 200 個以上のリポジトリにわたり外部のチケット管理や SIEM プラットフォームを Dependabot アラートへ接続する方法が問われた場合は、ユーザーの **Personal Access Token (PAT)** よりも **GitHub App** (`Dependabot alerts: read` や `Secret scanning alerts: read` のようなきめ細かい読み取り専用権限と Webhook サブスクリプションを持つもの) を優先してください。GitHub App は従業員アカウントのライフサイクルに縛られず、より高いレート制限を提供し、狭いリポジトリ/Organization 権限を強制できます。
:::

## GitHub CLI によるポリシーとアラート連携の監査

管理者は SOC 自動化チームへエンドポイントを引き渡す前に、セキュリティ構成の適用状況を確認し、Dependabot シークレットを検査して、Organization アラートクエリをテストします。

```bash
# Organization に定義されたカスタムセキュリティ構成を一覧表示する
gh api orgs/octo-finance/code-security/configurations \
  --jq '.[] | {id: .id, name: .name, enforcement: .enforcement, dependabot_alerts: .dependabot_alerts, dependabot_security_updates: .dependabot_security_updates}'

# Organization レベルで構成された Dependabot シークレット名を一覧表示する (値は決して返されない)
gh api orgs/octo-finance/dependabot/secrets \
  --jq '.secrets[] | {name: .name, visibility: .visibility, updated_at: .updated_at}'

# SIEM 突合用に Enterprise 全体で新しく開かれた Dependabot アラートを照会する
gh api "enterprises/octo-group/dependabot/alerts?state=open&per_page=50" \
  --jq '.[] | {org: .repository.owner.login, repo: .repository.name, number: .number, severity: .security_vulnerability.severity, created_at: .created_at}'
```

`orgs/{org}/dependabot/secrets` はシークレット値を露出せずにメタデータ (`name`、`visibility`、`updated_at`) を返すため、監査人が資格情報ローテーションの運用状況を安全に検証できる点に注目してください。

:::predict 確認前に予測してみましょう: ある Organization が `Dependabot alerts: Enabled` かつ **Enforced** にマークした **Custom security configuration** を作成し、全 240 個のリポジトリへ適用しました。その後、リポジトリ管理者がリポジトリ設定を開き、1 つのレガシーマイクロサービスで Dependabot alerts を無効化しようとしました。何が起こりますか。
リポジトリ設定のトグルは **ロック** されています (REST API 経由でもブロックされます)。Organization セキュリティ構成が `Dependabot alerts: Enabled` を強制しているため、リポジトリ管理者はローカルで無効化できません。その状態を変更できるのは、Organization Owner または security manager が Organization 構成を修正するか割り当てを解除した場合のみです。
:::

## 金融グループのガバナンス設計の実現

4 つの要素すべてを組み合わせることで、セキュリティ運用とエンジニアリングの両方の要件を満たせます。

- **強制された Security Configurations でドリフトを防ぐ**: Dependency graph、Dependabot alerts、Dependabot security updates、grouped security updates を有効化かつ **Enforced** にした Organization **Custom security configuration** を作成し、3 つの Organization すべてで新規リポジトリのデフォルトに設定します。
- **Artifactory トークンを分離し到達可能にする**: `ARTIFACTORY_NPM_TOKEN` と Maven 資格情報を Organization の **Dependabot secrets** に保存して `dependabot.yml` の `registries` で参照し、企業ネットワーク内の **セルフホステッド Actions ランナー** 上で Dependabot を実行します。
- **Jira と Splunk へ安全にアラートをストリーミングする**: `dependabot_alert` Webhook (`X-Hub-Signature-256` で検証) を購読する専用の **GitHub App** をインストールし、最小権限の読み取り権限を用いて `/enterprises/{enterprise}/dependabot/alerts` に対する定期突合で補完します。
