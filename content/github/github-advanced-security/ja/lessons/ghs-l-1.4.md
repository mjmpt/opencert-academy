---
id: ghs-l-1.4
exam: github-advanced-security
lang: ja
title: "アラートアクセス、ロール、委任バイパス、およびサプライチェーン概要の管理"
summary: "アラートの閲覧と却下に対して最小権限のロールときめ細かい権限を割り当て、push protection の委任バイパスアーキテクチャを理解し、GitHub のサプライチェーンセキュリティの柱を結び付けます。"
---

:::brief 過剰な特権を与えられたセキュリティアクセスに関する監査指摘
外部 SOC 2 監査の際、監査人から GitHub Enterprise Organization における 2 つのアクセスガバナンス上のギャップが指摘されました。第 1 に、8 名のアプリケーションセキュリティアナリストが Security Overview の閲覧とリポジトリ横断での Dependabot・シークレットアラート管理だけを目的に **Organization Owner** へ追加されており、リポジトリ削除や SSO 設定変更といった意図しない権限を持っていました。第 2 に、書き込み権限を持つすべての開発者が、レビューなしで一方的に push protection をバイパスできる状態でした。
:::

## ロールベースアクセス制御ときめ細かいアラート権限

GitHub はリポジトリや課金に対する **管理制御** と **セキュリティの可視性・トリアージ** を分離しています。セキュリティダッシュボードを見るためだけに Organization Owner や Repository Admin 権限を付与することは最小権限の原則に反します。代わりに、GitHub は専用の Organization ロールと、きめ細かいカスタムリポジトリロールを提供しています。

- **Security manager ロール (Organization レベル)**: GitHub Team および GitHub Enterprise Cloud 上で、チームまたは個別の Organization メンバーへ割り当て可能です。Security manager はセキュリティ管理のために Organization 内のすべてのリポジトリへの読み取りアクセス権、**Security Overview** への完全な可視性、セキュリティ機能の構成権限、code scanning・Dependabot・secret scanning アラートの閲覧と管理権限、委任バイパスリクエストのレビュー権限を取得しますが、課金、メンバー削除、リポジトリ削除に関する Organization Owner 権限は付与**されません**。
- **Repository Administrator と Write/Maintain コラボレーター**: デフォルトでは、リポジトリ管理者は 3 種類すべてのアラート (secret scanning、Dependabot、code scanning) を閲覧できます。`Write` または `Maintain` ロールを持つコラボレーターは **code scanning** アラートと **Dependabot** アラートを閲覧できますが、**secret scanning** アラートは権限のないコントリビューターが UI から露出資格情報を収集できないよう、デフォルトでリポジトリ管理者、Organization Owner、security manager のみに制限されています。
- **きめ細かい権限を持つカスタムリポジトリロール**: GitHub Enterprise Cloud では、Organization は `Read`、`Triage`、`Write`、または `Maintain` を継承したカスタムロールを構築し、次のようなきめ細かいセキュリティ権限を選択的に追加できます。
  - `View Dependabot alerts` / `Dismiss Dependabot alerts`
  - `View code scanning alerts` / `Dismiss code scanning alerts`
  - `View secret scanning alerts` / `Dismiss secret scanning alerts`
  - `Review and manage secret scanning bypass requests`

| ロールまたは権限階層 | Secret scanning アラート | Dependabot および code scanning アラート | Org セキュリティ設定の構成 | Org リポジトリ削除や SSO 変更 |
|---|---|---|---|---|
| **Organization Owner** | 閲覧と却下 (全 Org リポジトリ) | 閲覧と却下 (全 Org リポジトリ) | 可能 | 可能 |
| **Security Manager (Org ロール)** | 閲覧と却下 (全 Org リポジトリ) | 閲覧と却下 (全 Org リポジトリ) | 可能 | 不可 |
| **Repository Admin** | 閲覧と却下 (割り当てリポジトリ) | 閲覧と却下 (割り当てリポジトリ) | リポジトリレベルのみ | 不可 |
| **Write / Maintain** | デフォルトでは非表示 | 閲覧 (制限されない限り却下も可能) | 不可 | 不可 |
| **カスタムロール (`View secret scanning alerts` のみ)** | 閲覧のみ (却下不可) | ベースロールおよび追加権限に依存 | 不可 | 不可 |

:::exam-lens Security Manager とカスタムロールの使い分け
GH-500 では、チームのスコープに適切な仕組みを対応付けてください。AppSec チームが課金や SSO に触れずに **すべてのリポジトリ** にわたる Organization 全体のアラート可視性、Security Overview アクセス、セキュリティ構成の展開能力を必要とする場合は、**security manager** Organization ロールを割り当てます。**1 つの特定チーム** に所属するシニア開発者が、Repository Admin の全権限 (ブランチ削除や Webhook 変更など) を得ることなく自チームのリポジトリで secret scanning アラートをトリアージしたりバイパスリクエストを承認したりする必要がある場合は、対応するきめ細かい権限を持つ **カスタムリポジトリロール** を作成します。
:::

## push protection の委任バイパスアーキテクチャ

push protection がコミットをブロックすると、デフォルト設定ではプッシュ (書き込み) 権限を持つ誰でもバイパスリンクをクリックし、理由 (`false_positive`、`used_in_tests`、または `will_fix_later`) を選択してコミットを強制通過させることができます。規制環境では、トークンをハードコードした本人がブロックを解除できてしまうため、自己バイパスが予防的セキュリティを損ないます。

**push protection の委任バイパス (Delegated bypass for push protection)** は、バイパス権限を制御されたレビューワークフローへ移行します。

1. **バイパスリスト (直接バイパス権限)**: Organization Owner、security manager、およびバイパスリストに追加された任意のチーム、デフォルトロール、カスタムロール (ならびに `"review and manage secret scanning bypass requests"` のきめ細かい権限を持つユーザー) は、必要時に引き続き push protection を直接バイパスできます。
2. **バイパスリクエストとレビューサイクル**: ブロックされた他のすべてのコントリビューターは、そのシークレットが安全または一時的である理由を説明する **バイパスリクエスト (bypass request)** を送信できます。指定されたレビュアーは通知を受け取り、承認または拒否する前にブロックされたシークレットのコンテキストを検査します。保留中のバイパスリクエストは、対応されない場合 **7 日後に期限切れ** となります。
3. **自動化向けの免除 (Exemptions)**: 大量のコミットをプッシュするリポジトリ移行 Bot、リリース自動化アカウント、ミラーリングサービスアカウントなどの人間以外のアクターは **免除リスト (exemption list)** に登録できます。免除されたアクターは手動レビューリクエストをキューに積むのではなく push protection の評価自体を完全にスキップするため、自動パイプラインが停止しません。

:::warning 委任バイパスと Web UI 編集
委任バイパスは HTTPS や SSH 経由のローカル `git push` 操作だけでなく、**GitHub Web インターフェース** で直接作成、編集、またはアップロードされるファイルにも適用されます。ただし、免除 (exemption) を付与するとそのアクターに対する push protection が完全にスキップされるため、免除は厳密に管理されたサービスアカウントのみに限定し、そのアクティビティを定期的に監査してください。
:::

## GitHub におけるサプライチェーンセキュリティの柱

アクセスガバナンスとシークレット統制に加え、ドメイン 1 はドメイン 3 で詳述する GitHub のサプライチェーン機能を 1 つのエンドツーエンドアーキテクチャへ結び付けます。

- **Dependency graph**: パッケージマニフェスト、ロックファイル、および CI ビルド送信 (Dependency Submission API 経由) を解析し、直接依存および推移的依存のインベントリを構築して **SPDX Software Bill of Materials (SBOM)** をエクスポートします。
- **Dependabot alerts**: dependency graph を **GitHub Advisory Database** と継続的に照合し、CVSS 深刻度、**EPSS** 悪用予測スコア、および脆弱な呼び出しの到達可能性を用いて修復の優先順位を付けます。
- **Dependabot security updates および version updates**: 脆弱な依存関係へパッチを適用するプルリクエスト (`security updates`) や、スケジュールに沿ってパッケージを最新に保つプルリクエスト (`.github/dependabot.yml` による `version updates`) を自動的に作成します。
- **Dependency Review**: マージ前に **プルリクエスト** 内の依存関係変更を評価し、新たな脆弱性、ライセンス競合、リリース経過日数、コミュニティ採用メトリクスを提示するとともに、`actions/dependency-review-action` による自動ブロックを強制します。

:::predict 確認前に予測してみましょう: ある Organization が `Triage` をベースにカスタムリポジトリロールを作成し、`View secret scanning alerts` を追加する一方で `Dismiss secret scanning alerts` は未チェックのままにしました。このロールを持つユーザーはシークレットアラートを閲覧し、誤検知をクローズできますか。
このカスタムロールを保持するリポジトリにおいて、secret scanning アラートを **閲覧** することはできますが、却下 (クローズ) することは **できません**。閲覧と却下は別個のきめ細かい権限であるため、セキュリティチームはアラートクローズ権限を付与せずに読み取り専用の監査検査だけを許可できます。
:::

## ポリシーラボ: 最小権限のアラートとバイパス評価

開発者や AppSec アナリストをブロックすることなく SOC 2 監査指摘を修正するため、GitHub が組み込みロール、きめ細かい権限、委任バイパス免除をどのように評価するかテストしてください。

```oca-lab
{
  "id": "ghs-l-1-4-alert-rbac",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "最小権限のセキュリティアクセスと委任バイパスの監査",
  "prompt": "AppSec アナリストが (Org Owner 権限なしで) Security Manager 経由でアラートを閲覧・管理でき、開発者が push protection を自己バイパスできず、かつ移行 Bot が免除されるよう、以下のルールを有効化または無効化してください。",
  "trademark": "GitHub のドキュメントに基づく RBAC 評価の例です。GitHub は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、GitHub による承認も受けていません。",
  "rules": [
    {
      "id": "appsec-org-owner",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "enabled": true
    },
    {
      "id": "appsec-security-manager",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "enabled": false
    },
    {
      "id": "dev-self-bypass-deny",
      "effect": "DENY",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "enabled": false
    },
    {
      "id": "dev-request-bypass",
      "effect": "ALLOW",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "enabled": true
    },
    {
      "id": "migration-bot-exempt",
      "effect": "ALLOW",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "AppSec アナリストが Security Overview を閲覧し、シークレットアラートを却下する",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Security Manager Organization ロールを割り当てると、完全なアラートトリアージと Security Overview アクセスが付与されます。"
    },
    {
      "label": "AppSec アナリストが Organization リポジトリの削除を試みる",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "expect": "DENY",
      "explain": "Organization Owner 権限を外すことで、セキュリティ管理権限を維持したまま破壊的な Org 管理機能を排除できます。"
    },
    {
      "label": "機能開発者がレビューなしで直接 push protection のバイパスを試みる",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "expect": "DENY",
      "explain": "委任バイパスは通常の書き込みコントリビューターによる直接の自己バイパスをブロックします。"
    },
    {
      "label": "機能開発者がレビュー用の 7 日間期限付き委任バイパスリクエストを送信する",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "expect": "ALLOW",
      "explain": "バイパスリスト外のコントリビューターは、Security Manager またはレビュアーの承認を得るためにバイパスリクエストを送信します。"
    },
    {
      "label": "移行サービスアカウントがブロックされずに自動履歴インポートをプッシュする",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "信頼できる移行 Bot を委任バイパスの免除リストへ追加することで、パイプラインの停止を防ぎます。"
    }
  ]
}
```

## SOC 2 監査指摘の是正

両方の監査指摘を適切にクローズするための手順は次のとおりです。

- **Organization Owner 割り当てを Security Manager に置き換える**: `appsec-analysts` チームを作成して **Security Manager** Organization ロールを付与し、8 名のアナリストを Organization Owner から通常の Organization メンバーへ降格します。これにより、リポジトリ削除や SSO 管理権限を持たせることなく、Security Overview、アラートトリアージ、セキュリティ構成へのフルアクセスを維持できます。
- **push protection で委任バイパスを有効化する**: バイパスリストを Security Manager と指定されたチームリードに限定し、他のすべての書き込みユーザーにはバイパスリクエスト (7 日間で期限切れ) の送信を必須とし、検証済みの人間以外の移行・自動化アカウントのみを免除リストに追加します。
