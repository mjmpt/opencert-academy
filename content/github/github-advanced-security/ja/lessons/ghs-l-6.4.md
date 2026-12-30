---
id: ghs-l-6.4
exam: github-advanced-security
lang: ja
title: "REST および GraphQL API による CodeQL ワークフローとセキュリティガバナンスの自動化"
summary: "一括 Default setup と再利用可能 Actions ワークフローを用いて数百のリポジトリに CodeQL を展開し、GitHub REST および GraphQL API でセキュリティ態勢と SARIF パイプラインを自動化します。"
---

:::brief 600 個のリポジトリにまたがる CodeQL とコンプライアンスレポートの管理
あるクラウドソフトウェア企業は、3 つの GitHub 組織に分散した 600 個のリポジトリを保有しています。600 個の個別 `.github/workflows/codeql.yml` ファイルを手動で管理すると、CodeQL アクションバージョンのアップグレードのたびに保守が混乱し、さらに経営陣はすべてのオープンな Critical/High CodeQL および Dependabot アラートを社内リスクウェアハウスへ毎晩自動エクスポートすることを求めています。一元管理された**再利用可能ワークフロー**、一括 **Default setup** API、およびページネーション対応の **REST および GraphQL** クエリを組み合わせることで、スキャンとガバナンスの両方をクリーンにスケールできます。
:::

## CodeQL のスケーリング: 一括 Default setup vs. 再利用可能ワークフロー

数百のリポジトリを運用する組織では、同一の `.github/workflows/codeql.yml` ファイルを手動でコピー＆ペーストし続けるのを避けるべきです。代わりに、一元化された 2 つのパターンを組み合わせます。

1. **大規模な Default setup (標準リポジトリ向け)**: 組織の **Security Configuration** (または Code Scanning Default Setup REST API) を使用して、YAML ファイルを一切置かずに適格なリポジトリ全体で CodeQL を有効化・管理します。GitHub が CodeQL エンジンの更新、言語検出、およびスケジュール実行を自動的に処理します。
2. **一元管理された再利用可能ワークフロー (`workflow_call`) + 共有 `codeql-config.yml` (高度なリポジトリ向け)**: カスタムビルドフラグ、セルフホストランナー、またはカスタムクエリパックを必要とするリポジトリには、中央のガバナンスリポジトリ (`acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2` など) にバージョン管理された 1 つの再利用可能ワークフローと、中央の CodeQL 設定 (`.github/codeql/org-config.yml`) を配置します。個別のリポジトリには最小限の 12 行の呼び出し元ワークフローだけをコミットし、`@v2` が進むとすべての更新を継承できるようにします。

```yaml
# アプリケーションリポジトリ内の呼び出し元ワークフロー (.github/workflows/codeql.yml)
name: "Org Standard CodeQL"
on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "20 4 * * 1"

jobs:
  codeql:
    permissions:
      actions: read
      contents: read
      security-events: write
    uses: acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2
    with:
      language: java-kotlin
      build-mode: manual
      build-command: "mvn -B package -DskipTests"
```

呼び出し元ジョブの `permissions` ブロックに注目してください。再利用可能ワークフローは呼び出し元が明示的に付与した権限以上に権限を引き上げることはできないため、SARIF アップロードを成功させるには呼び出し元 (またはワークフローのデフォルト) で `security-events: write` を宣言する必要があります。

中央ガバナンスリポジトリ (`acme-org/security-workflows/.github/workflows/reusable-codeql.yml`) 内では、再利用可能な呼び出し先が `on.workflow_call` 入力 (`language`、`build-mode`、`build-command`) を定義し、`actions/checkout`、`github/codeql-action/init`、および `github/codeql-action/analyze` に対して精査済みの正確なコミット SHA またはバージョンタグを固定します。中央ワークフロー内でサードパーティや CodeQL アクションを完全なコミット SHA で固定しておくことで、上流のサプライチェーン改ざんからすべての呼び出し元リポジトリを守りながら、AppSec エンジニアがランナーやクエリスートをアップグレードする際にも単一のファイルを修正するだけで済むようになります。

## REST API によるセキュリティ構成と CodeQL の自動化

GitHub は、プロビジョニング、構成アタッチ、SARIF 取り込み、およびアラート追跡を自動化するために、エンタープライズ、組織、およびリポジトリスコープにわたる専用の REST API エンドポイントを提供しています。

| 自動化タスク | REST API エンドポイント | 必要なスコープ / 権限 |
|---|---|---|
| **組織のセキュリティ構成一覧取得** | `GET /orgs/{org}/code-security/configurations` | `read:org` / Organization Security Manager |
| **リポジトリへの構成アタッチ** | `POST /orgs/{org}/code-security/configurations/{configuration_id}/attach` | `write:org` / Organization Owner |
| **CodeQL Default setup の構成** | `PATCH /repos/{owner}/{repo}/code-scanning/default-setup` | `security_events` 書き込み / リポジトリ管理者 |
| **エンタープライズのコードスキャンアラート一覧取得** | `GET /enterprises/{enterprise}/code-scanning/alerts` | `security_events` 読み取り / Enterprise Owner |
| **組織のコードスキャンアラート一覧取得** | `GET /orgs/{org}/code-scanning/alerts` | `security_events` 読み取り / Security Manager |
| **SARIF アップロードステータスの確認** | `GET /repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}` | `security_events` 読み取り |
| **アラートの更新または却下** | `PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}` | `security_events` 書き込み |

数百のリポジトリにわたって自動化する場合は、常に次の 2 つの API エンジニアリングプラクティスに従ってください。

- **ページネーションを使用する (`--paginate` または `Link` ヘッダー)**: ほとんどの一覧エンドポイントはデフォルトで 1 ページあたり 30 件 (最大 `per_page=100`) を返します。`gh api` で `--paginate` を渡すとすべてのページを自動的に走査します。
- **非同期ジョブのステータスを確認する**: セキュリティ構成のアタッチや CodeQL Default setup の有効化は、GitHub がワークフローを非同期でプロビジョニングするため `202 Accepted` を返します。検証完了を宣言する前に、`GET /repos/{owner}/{repo}/code-scanning/default-setup` をポーリングする (または `sarifs/{sarif_id}` で `processing_status: "complete"` を確認する) 必要があります。

```bash
# 1. REST API 経由でリポジトリの CodeQL Default setup (security-extended) を有効化する
gh api -X PATCH /repos/acme-org/billing-api/code-scanning/default-setup \
  -f state=configured \
  -f query_suite=security-extended \
  -f 'languages[]=java-kotlin'

# 2. 組織全体のオープンな Critical および High コードスキャンアラートをすべてエクスポートする
gh api --paginate "/orgs/acme-org/code-scanning/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.full_name, number: .number, rule: .rule.id, severity: .rule.security_severity_level, created: .created_at}'

# 3. 選択したリポジトリにカスタムセキュリティ構成 ID 42 をアタッチする
gh api -X POST /orgs/acme-org/code-security/configurations/42/attach \
  -f scope=selected \
  -F 'selected_repository_ids[]=1048576' \
  -F 'selected_repository_ids[]=2097152'
```

:::exam-lens GH-500 における適切な API サーフェスの選択
**REST**、**GraphQL**、**Actions** の使い分けを把握しておきましょう。
- 設定の変更、セキュリティ構成の一括アタッチ、外部 SARIF のアップロード、およびコード/シークレットスキャンアラートのエクスポートには **REST** (`/code-security/configurations`、`/code-scanning/default-setup`、`/code-scanning/alerts`、`/code-scanning/sarifs`、`/secret-scanning/alerts`、`/dependabot/alerts`) を使用します。
- 単一のネストされたクエリでリポジトリメタデータ (トピック、可視性、主要言語、所有者) と Dependabot の `securityVulnerability` アドバイザリ詳細を結合する必要がある場合は **GraphQL** (`Repository` 上の `vulnerabilityAlerts`、および `repository.codeScanning` メタデータや組織リポジトリインベントリ) を使用します。
- Advanced setup リポジトリ全体でカスタム CodeQL ビルドステップを標準化する場合は **再利用可能 Actions ワークフロー** (`workflow_call`) を使用します。
:::

## GraphQL によるネストされた脆弱性コンテキストの照会

より少ない HTTP ラウンドトリップでリポジトリ属性 (可視性、アーカイブ状態、主要言語) と Dependabot アドバイザリの重大度やパッチ済みバージョンを結合するリスクレポートパイプラインでは、GitHub **GraphQL API** (`https://api.github.com/graphql`) により何十回ものリポジトリごとの REST 照会が不要になります。エンタープライズツールを設計する際は、以下の 3 つの主要自動化サーフェスを比較してください。

| 自動化手法 | 主な強み | 代表的な GHAS ワークロード |
|---|---|---|
| **再利用可能 Actions ワークフロー (`workflow_call`)** | カスタムビルド、固定されたアクション SHA、共有 `codeql-config.yml` を一元化 | コンパイル言語リポジトリ全体での高度な CodeQL の標準化 |
| **GitHub REST API** | 組織構成、Default setup、アラート状態、SARIF アップロードを変更 | 一括オンボーディング、アラートトリアージスクリプト、外部 CI からの SARIF 取り込み |
| **GitHub GraphQL API** | リポジトリメタデータ、可視性、Dependabot アラートを結合するネストクエリ | 夜間リスクウェアハウス出力および経営層向けコンプライアンスダッシュボード |

```bash
# GraphQL 経由でリポジトリメタデータとともにオープンな Dependabot 脆弱性アラートを取得する
gh api graphql -f query='
  query($org: String!, $cursor: String) {
    organization(login: $org) {
      repositories(first: 50, after: $cursor, isArchived: false) {
        pageInfo { hasNextPage endCursor }
        nodes {
          name
          visibility
          vulnerabilityAlerts(first: 25, states: OPEN) {
            totalCount
            nodes {
              securityVulnerability {
                severity
                package { ecosystem name }
                advisory { ghsaId summary }
                firstPatchedVersion { identifier }
              }
            }
          }
        }
      }
    }
  }
' -f org="acme-org"
```

GraphQL クエリ内で直接 `isArchived: false` をフィルタリングすることで、廃止されたリポジトリに対するレート制限ポイントとダッシュボードストレージの浪費を防げます。大規模組織では、常に `pageInfo { hasNextPage endCursor }` を確認し、`X-RateLimit-Remaining` および `Retry-After` ヘッダーに従って GitHub のプライマリおよびセカンダリレート制限を尊重し、自動化ジョブの認証には個人のパーソナルアクセストークンではなく (**`Organization administration`** または **`Code scanning alerts` / `Vulnerability alerts`** に厳密にスコープされた) **GitHub App インストールトークン** を使用してください。

:::warning 組織の自動化に個人従業員に紐付いたパーソナルアクセストークンを使わない
エンジニアのクラシック Personal Access Token (PAT) を使って夜間のコンプライアンス出力や構成アタッチスクリプトを実行すると、そのエンジニアがチームを異動したり退職したりした瞬間に停止してしまい、さらに過剰に広い `repo` アクセス権を与えてしまうことがよくあります。エンタープライズおよび組織のセキュリティ自動化は、組織にインストールされた最小権限の **GitHub App** で認証してください。
:::

:::predict 確認前に予測してみましょう: 自動化スクリプトが `--paginate` も `per_page` も指定せずに `GET /orgs/acme-org/code-scanning/alerts?state=open` を呼び出しました。組織には実際に 185 件のオープンアラートがあります。この 1 回の API 呼び出しでは何件のアラートが返されますか。また、185 件すべてを確実に取得するにはどうすればよいですか。
ページネーションしない 1 回のリクエストでは、デフォルトの最初の 1 ページのみ (**30 件のアラート**、または `per_page=100` を指定した場合は最大 100 件) が返されます。185 件すべてを確実に収集するには、`gh api` に **`--paginate`** を渡します (または `per_page=100` とともに HTTP `Link: rel="next"` ヘッダーをたどります)。
:::

600 リポジトリのクラウドソフトウェア企業に立ち返ると、プラットフォームチームは組織セキュリティ構成を通じて 520 個の標準リポジトリで **Default setup** を有効化し、残りの 80 個のコンパイル言語サービスを一元保守された 1 つの**再利用可能 CodeQL ワークフロー**へ移行し、ページネーション対応の REST および GraphQL クエリを使用する GitHub App 自動化パイプラインをスケジュール設定して、手動のスプレッドシート出力なしに夜間のリスクダッシュボードへデータを取り込めるようにしました。
