---
id: pca-l-3.1c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: ja
title: "セキュリティ管理策: VPC Service Controls、コンテキストアウェアアクセス、監査"
summary: "Google Cloudで境界とコンテキストの管理策を追加する方法です。VPC Service Controlsのサービス境界とアクセスレベル、コンテキストアウェアアクセスとChrome Enterprise Premium、組織のポリシーと階層型ファイアウォールのガードレール、Cloud Audit Logsを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc-service-controls/docs/overview
    title: "VPC Service Controls overview"
    checked: 2026-11-24
    expect: ["vpc service controls"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview"
    checked: 2026-11-24
    expect: ["audit logs"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview"
    checked: 2026-11-24
    expect: ["identity-aware proxy"]
  - url: https://cloud.google.com/firewall/docs/firewall-policies-overview
    title: "Firewall policies overview"
    checked: 2026-11-24
    expect: ["firewall polic"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データ持ち出し監査を受けBigQuery周囲にVPC Service Controlsを配置
ある製薬会社は、臨床試験のデータをBigQueryとCloud Storageに保管しています。昨年、正当な読み取り権限を持つ請負業者が、あるデータセットを個人のプロジェクトにコピーしましたが、数週間の間、誰も気づきませんでした。同社はまた、科学者が管理対象のノートPCからは VPN を使わずに社内のWebアプリに接続できるようにしたいと考えていますが、個人のデバイスからの接続は認めたくありません。CISOは、有効な認証情報を持っていても、承認されたプロジェクトの外にデータを持ち出せないようにする管理策、デバイスと状況によってアクセスを制限する管理策、そして管理操作とデータアクセスのすべてを記録する仕組みを求めています。
:::

## VPC Service Controls、コンテキスト認識アクセス、Cloud Audit Logsを展開する

### VPC Service Controls

**VPC Service Controls**は、プロジェクトとGoogleが管理するサービス(BigQuery、Cloud Storageなど多数)の周囲に**サービス境界**を作ります。境界の内側では、外部からの保護されたサービスへのリクエストはブロックされます。また、IAMの権限を持つユーザーであっても、内側から外側のリソースへデータをコピーできません。これは、内部の人によるデータの**持ち出し(exfiltration)**、盗まれた認証情報、設定ミスに対処します。

- **アクセスレベル**(Access Context Managerで定義します)は、条件を満たす場合に境界の外からのリクエストを許可します。条件は、企業のIPアドレス範囲、デバイスのポリシー、IDなどです。
- **イングレスとエグレスのルール**は、境界をまたぐ特定の管理された通信を許可します。例えば、パートナーのプロジェクトが1つのデータセットを読めるようにする場合です。
- **境界のブリッジ**は、データを共有する必要がある境界同士をつなぎます。
- **ドライランモード**は、強制する前に何がブロックされるかを示します。パイプラインを壊さないために不可欠です。

IAMは、誰が何をできるかを決めます。VPC Service Controlsは、どこからどこへデータを移動できるかを決めます。両者は互いに補完し合います。

### コンテキストアウェアアクセス

**コンテキストアウェアアクセス**は、リクエストの状況(デバイスのセキュリティ状態、場所、IPアドレス、IDの属性)に関する条件を、アクセスの判断に加えます。

- **Identity-Aware Proxy(IAP)**の背後にあるWebアプリでは、アクセスレベルで、管理されていて、暗号化されていて、最新の状態のデバイスを必須にできます。
- **Chrome Enterprise Premium**(以前はBeyondCorp Enterpriseと呼ばれていました)は、ゼロトラストのアクセスを、デバイスのシグナル、そしてブラウザ内での脅威とデータの保護とともに、Webアプリ、SaaSに広げます。
- コンテキストアウェアアクセスは、Google CloudのコンソールとAPIにも適用できます。

これがゼロトラストのモデルです。企業のネットワークにいるというだけで暗黙の信頼を与えることはなく、各リクエストをID と状況に基づいて評価します。

### ポリシーによるガードレール

- **組織のポリシー**: ロケーションの制限、パブリックIPの無効化、OS Loginの必須化、バケットへのパブリックアクセスの制限(`storage.publicAccessPrevention`)、ドメイン制限付きの共有。
- **階層型ファイアウォールポリシー**は、ネットワークの基準を強制します。
- **IAMの拒否ポリシー**は、特定の操作をブロックします。

### Cloud Audit Logs

**Cloud Audit Logs**は、次のものを記録します。

| ログの種類 | 記録する内容 | 既定の設定 |
|---|---|---|
| 管理アクティビティ | 構成とメタデータの変更 | 常に有効で、無効にできない |
| システムイベント | Googleが行った構成の変更 | 常に有効 |
| データアクセス | 構成やデータの読み取り、およびユーザーのデータの書き込み | ほとんどのサービスでは既定でオフ(BigQueryでは既定でオン)。有効にする必要がある |
| ポリシー拒否 | VPC Service Controlsなどのセキュリティポリシーによって拒否されたリクエスト | 有効 |

組織またはフォルダのレベルで**集約シンク**を使ってログを送ります。送り先は、保持期間をロックした中央のログバケット、分析用のBigQuery、そしてSIEMです。機密性の高いログを読める人を制限してください。

### Security Command Center

**Security Command Center**は、組織全体の設定ミス、脆弱性、脅威(例えば、パブリックなバケット、開いたファイアウォールのルール、不審なAPIの操作)を一元的に表示し、修正の優先順位付けに役立ちます。

### 境界を安全に展開する

VPC Service Controlsは段階的に導入します。機密データを持つプロジェクトとサービスを一覧にします。内外へのすべての正当な通信(パイプライン、BIツール、パートナーのアクセス、サポートツール)を書き出します。境界をドライランモードで作成します。数週間にわたってドライランの違反ログを読みます。正当な通信のためにアクセスレベルとイングレスまたはエグレスのルールを追加します。その後に強制します。境界の定義はInfrastructure as Codeで管理し、一時的な例外が恒久的な穴にならないよう、ルールを毎四半期レビューしてください。

```oca-lab
{
  "id": "pca-l-3-1c-vpcsc-policy",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "IAMとVPC-SCのdeny-overridesガードレールを適用する",
  "prompt": "analytics_saの承認済みBigQueryクエリを許可しつつ信頼外プロジェクトへのエクスポートを遮断してください。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "rules": [
    {
      "id": "allow-bq-read",
      "effect": "ALLOW",
      "subject": "analytics_sa",
      "action": "bigquery:Query",
      "resource": "prod/warehouse",
      "enabled": true
    },
    {
      "id": "allow-external-export",
      "effect": "ALLOW",
      "subject": "analytics_sa",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "enabled": true
    },
    {
      "id": "deny-vpcsc-egress",
      "effect": "DENY",
      "subject": "*",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "analytics_saがprod/warehouseへクエリ実行",
      "subject": "analytics_sa",
      "action": "bigquery:Query",
      "resource": "prod/warehouse",
      "expect": "ALLOW",
      "explain": "承認済み内部クエリは許可されます。"
    },
    {
      "label": "analytics_saがexternal/bucketへエクスポート試行",
      "subject": "analytics_sa",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "expect": "DENY",
      "explain": "境界外持ち出しを止めるため deny-vpcsc-egress を有効化してください。"
    }
  ]
}
```

## Prevent unauthorized API egress beyond trusted project perimeters

The architect's design:

1. **Perimeter** `trials-prod` containing the clinical data projects, protecting BigQuery, Cloud Storage and related services, first in dry-run mode for four weeks to find legitimate flows.
2. **Access level** `corp-managed`: requests from the corporate IP ranges or from company-managed devices with disk encryption and screen lock, evaluated by Access Context Manager.
3. **Ingress rule** allowing the analytics pipeline service account in the `trials-analytics` project to read one dataset; **egress** to outside projects denied.
4. **IAP** with context-aware access in front of internal web apps: managed laptops pass, personal devices are refused.
5. **Audit**: Data Access logs enabled for BigQuery and Cloud Storage in the perimeter projects; an aggregated sink sends all audit logs to a locked log bucket kept for six years; Policy Denied logs alert the security team.

```bash
gcloud access-context-manager perimeters dry-run create trials-prod \
  --policy=123456789 --title="Clinical trials production" \
  --resources=projects/111111111111,projects/222222222222 \
  --restricted-services=bigquery.googleapis.com,storage.googleapis.com \
  --access-levels=accessPolicies/123456789/accessLevels/corp_managed
```

強制した後、データセットの試験的なコピーを個人のプロジェクトに送ると失敗します。その違反は、1分以内にポリシー拒否のログに現れます。

本番強制前に必ずドライランモードで正当なプロジェクト間API通信を確認してください。

:::predict 通常のIAMだけでは防げずVPC Service Controlsが緩和する主な脅威は何ですか。
侵害または悪用された認証情報による、BigQueryやCloud Storageから外部プロジェクトへのデータ持ち出しを防ぎます。
:::

:::warning 機密データセットでData Access監査ログを無効にしない
- **ドライランなしで境界を強制する。** パイプラインや連携が壊れます。先にドライランを実行し、違反を確認してください。
- **持ち出しの対策をIAMだけに頼る。** 有効なユーザーでも、データをコピーできてしまいます。VPC Service Controlsを追加してください。
- **データアクセスログをオフのままにする。** 誰が何を読んだかが分かりません。機密性の高いサービスでは有効にしてください。
- **管理者が管理できるプロジェクトにあるログ。** 削除されてしまう可能性があります。ロックされたログバケットに集約してください。
- **アクセス制御を VPN だけで行う。** ネットワーク上の場所は信頼ではありません。コンテキストアウェアアクセスを使ってください。
- **イングレスの例外が多すぎる。** 例外ごとに境界が弱くなります。ルールは限定的にし、レビューしてください。

- **サポートツールを除外した境界。** 境界の外にある監視ツールやバックアップツールは、強制後に失敗し始めます。ドライランの段階で一覧にしてください。
- **ポリシー拒否のログにアラートを設定しない。** 持ち出しの試みに誰も気づけません。違反にはアラートを設定してください。
:::

:::exam-lens 境界防御、端末コンテキスト、不変監査証跡を重ねる
- VPC Service Controlsの境界、アクセスレベル、イングレスとエグレスのルール、ドライランを使って、持ち出しを防げること。
- IAPとChrome Enterprise Premiumでコンテキストアウェアアクセスを適用し、ゼロトラストのアクセスを実現できること。
- 組織のポリシー、階層型ファイアウォールポリシー、拒否ポリシーを、ガードレールとして使えること。
- Cloud Audit Logsの種類を知り、それらを集約して保護する方法を理解していること。

主なポイント:

- VPC Service Controlsは、有効な認証情報を持っていても、承認されたプロジェクトの外へのデータの流出を防ぎます。
- コンテキストアウェアアクセスは、すべてのリクエストについてIDとデバイスを評価します。
- ポリシーは、個々の権限とは独立したガードレールを提供します。
- 監査ログ(管理アクティビティ、システムイベント、データアクセス、ポリシー拒否)は、必要な場所で有効にし、集約してください。
- Security Command Centerは、組織全体の設定ミスと脅威を示します。
- 境界はまずドライランで展開し、正当な通信をすべて一覧にしてから強制し、ポリシー拒否のログに記録された違反にアラートを設定してください。
- 境界の定義はコードで管理し、例外は毎四半期レビューしてください。
:::
