---
id: pca-l-3.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.2]
lang: ja
title: "コンプライアンスを考慮した設計: 規制、データの主権、機密データ"
summary: "Google Cloudで法令と商取引のコンプライアンスに対応する設計方法です。プライバシーと医療の規制、Assured Workloadsによるデータのリージョンと主権、決済カードと個人データの扱い、責任共有モデルの適用方法を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/compliance
    title: "Google Cloud compliance resource center"
    checked: 2026-11-24
    expect: ["compliance"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview"
    checked: 2026-11-24
    expect: ["assured workloads"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy Service overview"
    checked: 2026-11-24
    expect: ["organization policy"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview"
    checked: 2026-11-24
    expect: ["sensitive data protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 欧州展開で厳格なデータレジデンシーとコンプライアンスを強制
ある教育テクノロジー企業は、欧州連合と米国の学校に学習アプリを販売しています。同社は、子どもの学習の進捗データ、教師のアカウント、保護者による有料機能の支払いを扱っています。ある学区の調達アンケートでは、データがどこに保存されるか、誰がアクセスできるか、提供者が認証を受けているか、子どものデータをどのように保護しているか、カード決済をどのように扱っているかを尋ねています。CTOは、約束ではなく証拠によってこれらの質問に答える設計を、アーキテクトに求めています。
:::

## 規制要件、データレジデンシー、IAMガードレールを対応付ける

### 規制と、それが求めるもの

コンプライアンスの要件は、法律、契約、業界のルールから生まれます。試験ガイドがカテゴリとして挙げている例は次のとおりです。

- **医療記録のプライバシー**(例: 米国のHIPAA)は、保護対象の医療情報に対する安全対策と、サービス提供者との契約を求めます。
- **子どものプライバシー**(例: 米国のCOPPAと、GDPRにおける子どもへの特別な保護)は、子どものデータの収集と利用を制限し、場合によっては保護者の同意を求めます。
- **データプライバシー**に関する法律(GDPR、ブラジルのLGPDなど)は、法的根拠、データの最小化、目的による制限、アクセスと削除の権利、侵害時の通知、国際的な移転の管理を求めます。
- **所有権と主権**の要件は、誰がデータと鍵を管理するか、そしてデータとサポート要員がどこに所在できるかを決めます。

アーキテクトが単独で法律を解釈することはありません。どの規制が適用されるかは、法務とコンプライアンスのチームが決めます。アーキテクトは、その要件を技術的な管理策と証拠に変換します。

### 責任共有モデル

Googleは、クラウドのインフラストラクチャのセキュリティと、そのサービスのコンプライアンス認証に責任を負います。顧客は、サービスの構成と利用の仕方に責任を負います。ID、アクセス、データの分類、暗号化の選択、ネットワークの公開範囲、アプリケーションのセキュリティ、そして自社のプロセスです。Googleのコンプライアンスリソースセンターには、認証とレポートが掲載されています(例: ISO/IEC 27001、SOC 2とSOC 3、PCI DSS)。顧客は、これらを自社の監査の一部として使いますが、それだけで顧客のアプリケーションがコンプライアンスに適合するわけではありません。

### データのリージョンと主権

- **リソースのロケーション制限**: `gcp.resourceLocations` の組織のポリシーは、リソースを作成できる場所を制限します。
- **Assured Workloads**は、特定の規制(例: EUデータ境界、ソブリン管理、米国の規制対象ワークロード)に対応したコンプライアンス管理策を備えたフォルダを作成します。ロケーションとサービスを制限し、CMEKを必須にすることができ、サポート担当者のアクセスを基準を満たす人に限定します。
- **鍵の管理**: 顧客や規制当局が、Googleの外にある鍵の管理を求める場合は、CMEKとCloud External Key Managerを使います。
- **アクセスの透明性と承認**: 利用可能な場合は、Googleの要員によるアクセスのログと承認を使います。

### 商取引のデータと機密データ

- **決済カードのデータ**: 対象範囲を最小化します。決済プロバイダのホスト型フィールドやトークン化を使い、カード番号が自社のシステムに一切触れないようにします。どうしても処理する必要がある場合は、カード会員データの環境を隔離し、PCI DSSに従います。
- **個人を特定できる情報(PII)**: 分類し、アクセスを制限し、暗号化します。分析のためには、Sensitive Data Protectionでマスクするかトークン化します。保持期間を設定し、削除の要求に対応します。

### 証拠

監査人は証拠を求めます。アーキテクチャ図、ポリシーの定義(組織のポリシー、IAM)、構成のエクスポート、監査ログ、Security Command Centerの検出結果と是正の記録、テストの結果、提供者の認証などです。Infrastructure as Code と Policy as Code により、これらの証拠の多くを繰り返し生成できます。

### まず、データを分類する

すべてのデータセットに分類が付いていれば、コンプライアンスの管理策は適用しやすくなります。多くの企業にとって、4段階(公開、社内、機密、制限付き)の単純な分類で十分です。分類はプロジェクト、バケット、データセットのラベルまたはタグとして記録します。Sensitive Data Protectionの検出によって、その分類を確認させます。そして、各レベルに管理策を結び付けます。制限付きのデータにはCMEK、VPC Service Controlsの境界、データアクセスログ、そして指名された所有者が必要です。社内のデータには、標準のIAMとデフォルトの暗号化だけが必要です。新しいシステムは、コンプライアンスのチームと個別に交渉するのではなく、分類から適切な管理策を引き継ぎます。

```oca-lab
{
  "id": "pca-l-3-2-compliance-policy",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "コンプライアンス最小権限チェック (deny-overrides)",
  "prompt": "監査人のログ読み取りのみ許可し、監査ログ削除と生PII閲覧を明示拒否してください。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "rules": [
    {
      "id": "allow-audit-read",
      "effect": "ALLOW",
      "subject": "ext_auditor",
      "action": "logging:Read",
      "resource": "org/audit-sink",
      "enabled": true
    },
    {
      "id": "deny-log-delete",
      "effect": "DENY",
      "subject": "*",
      "action": "logging:Delete",
      "resource": "org/audit-sink",
      "enabled": false
    },
    {
      "id": "deny-pii-read",
      "effect": "DENY",
      "subject": "ext_auditor",
      "action": "data:ReadPII",
      "resource": "prod/customers",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "ext_auditorがorg/audit-sinkのログを読み取り",
      "subject": "ext_auditor",
      "action": "logging:Read",
      "resource": "org/audit-sink",
      "expect": "ALLOW",
      "explain": "読み取り専用証跡アクセスは許可されます。"
    },
    {
      "label": "org/audit-sinkのログ削除試行",
      "subject": "ext_auditor",
      "action": "logging:Delete",
      "resource": "org/audit-sink",
      "expect": "DENY",
      "explain": "改ざん防止のため deny-log-delete を有効化してください。"
    },
    {
      "label": "ext_auditorがprod/customersの生PII閲覧試行",
      "subject": "ext_auditor",
      "action": "data:ReadPII",
      "resource": "prod/customers",
      "expect": "DENY",
      "explain": "最小権限のため deny-pii-read を有効化してください。"
    }
  ]
}
```

## Enforce organizational constraints automatically across all projects

The architect's compliance design:

1. **Separate EU and US environments**: two folders, one using **Assured Workloads** with EU data boundary controls, one for US schools; organization policies restrict locations to `eu` and `us` respectively.
2. **Children's data**: data minimization in the app (no free-text profile fields, no location tracking), parental consent records stored with each child account, retention of progress data until the school ends the contract plus 90 days, then deletion jobs.
3. **Payments**: the app uses the payment provider's hosted payment page; the company stores only a payment token and the last four digits, which keeps its systems out of most PCI DSS scope.
4. **Access**: teachers see only their classes (row-level controls in the app and in BigQuery); support staff access through a ticket-based process with time-limited roles.
5. **Keys**: CMEK for the progress database and analytics datasets in each region.
6. **Evidence pack**: diagram, list of organization policies and Assured Workloads settings, IAM group design, audit log retention settings, Google's ISO 27001 and SOC 2 reports from the compliance resource center, and the deletion job test record.

An organization policy for the EU folder:

```bash
gcloud resource-manager org-policies allow gcp.resourceLocations in:eu-locations \
  --folder=567890123456
```

調達アンケートには、この証拠パックを参照して回答します。

### データ主体からの要求

プライバシーに関する法律は、人々に自分のデータへのアクセス、訂正、削除の権利を与えています。それに備えて設計してください。各人のデータがどこにあるか(データベース、分析テーブル、ログ、バックアップ)の一覧を管理します。法定の期限内に、そのデータを見つけてエクスポートまたは削除するワークフローを構築します。そして、要求ごとに記録します。バックアップは通常、編集ではなく保持期間の満了によって処理されます。プライバシーの通知では、それを説明するべきです。

各規制条項と組織ポリシー、CMEKリージョン、監査ログシンク、保持ロックの対応表を最新維持してください。

:::predict リソース作成を承認済みリージョンへ自動制限できるGoogle Cloud機能はどれですか。
Organization Policy制約（`constraints/gcp.resourceLocations`）が個別IAM編集にかかわらず承認リージョンを強制します。
:::

:::warning レジデンシー境界の維持を人手レビューだけに頼らない
- **Googleの認証を自社のコンプライアンスとみなす。** 認証は提供者を対象としています。自社の構成とプロセスには、それ自体の管理策が必要です。
- **慣習だけによるデータのリージョン管理。** エンジニアが誤ったリージョンにリソースを作ってしまいます。組織のポリシーかAssured Workloadsで強制してください。
- **自社のシステムでカード番号を扱う。** PCI DSSの対象範囲が広がります。トークン化とホスト型の決済フィールドを使ってください。
- **必要以上の個人データを収集する。** リスクと義務が増えます。最小化してください。
- **削除のプロセスがない。** プライバシーの権利に応じられません。削除を構築し、テストしてください。
- **証拠の記録がない。** 監査人は管理策を検証できません。ポリシーはコードで管理し、ログは保持してください。
:::

:::exam-lens 法務・コンプライアンス要件を予防的クラウド制御へ変換する
- 医療、子どものプライバシー、データプライバシー、主権の要件を、技術的な管理策に変換できること。
- リージョンと主権のために、組織のポリシー、Assured Workloads、CMEK、EKMを使えること。
- 決済カードのデータの対象範囲を最小化し、Sensitive Data ProtectionでPIIを保護できること。
- 責任共有を説明し、監査で提供者の認証をどう使うかを理解していること。

主なポイント:

- どの規制が適用されるかは法務チームが決めます。アーキテクトは、管理策と証拠を実装します。
- 責任共有: Googleはプラットフォームを保護し、利用者は自分の利用方法を保護します。
- リージョンと主権は、ロケーションのポリシー、Assured Workloads、鍵の管理によって強制します。
- 機密データを最小化し、決済をトークン化し、PIIを保護してください。
- ポリシーとインフラストラクチャのコードにより、証拠を繰り返し生成できるようにしてください。
:::
