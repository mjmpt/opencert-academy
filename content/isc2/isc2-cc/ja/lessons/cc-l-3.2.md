---
id: cc-l-3.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-3.2]
lang: ja
title: "論理アクセス制御：最小権限、職務分掌、DAC、MAC、RBAC"
summary: "認証済みユーザーが実行できる操作を制限する原則（知る必要性、最小権限、職務分掌）と、主なアクセス制御モデル（任意、強制、ロールベース、属性ベース）、およびそれぞれの適した用途を解説します。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/glossary/term/separation_of_duty
    title: "Separation of duty (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["separation of duty"]
  - url: https://csrc.nist.gov/glossary/term/role_based_access_control
    title: "Role-based access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["role-based access control"]
  - url: https://csrc.nist.gov/glossary/term/mandatory_access_control
    title: "Mandatory access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["mandatory access control"]
  - url: https://csrc.nist.gov/glossary/term/discretionary_access_control
    title: "Discretionary access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["discretionary access control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ヘルプデスク担当者が広範な給与エクスポート権限を申請する
ある製造業の企業では、1 人の買掛金担当者が新規取引先の登録、請求書の入力、支払いの承認をすべて実行できる状態になっていました。18 か月にわたり、その担当者は自ら作成した架空の取引先に対して 23 万ユーロを支払っていました。同時に、エンジニアリング部門のファイルサーバーでは、すべてのユーザーが任意のフォルダーを誰とでも共有できる設定になっており、機密性の高い製品設計書が「Everyone」と共有されたフォルダーに置かれていました。新しく就任したセキュリティ責任者は、1 人の人間だけで不正を実行できないようにし、機密ファイルを必要とする人だけに限定するため、論理アクセス制御を再設計するよう求められました。
:::

## 最小権限、職務分離、DAC、MAC、RBACを適用する

### 論理アクセスと物理アクセス

**物理アクセス制御（Physical access controls）**は建物や部屋への立ち入りを管理します。**論理アクセス制御（Logical access controls）**は、アカウント、権限、アクセス制御リスト、グループメンバーシップ、ポリシーなどのソフトウェアを通じて、システム、アプリケーション、データへのアクセスを管理します。ユーザーが認証されると、論理アクセス制御によってそのユーザーが何を**認可（authorized）**されるかが決まります。

### 基本原則

- **知る必要性（Need to know）**：高いクリアランスや上位の役職を持っていても、業務上必要な場合にのみ特定の情報へのアクセス権を付与します。
- **最小権限（Least privilege）**：ユーザー、プログラム、プロセスに対して、タスクの遂行に必要な最小限のアクセス権だけを、必要な最小限の期間だけ付与します。NIST では、アクセス権限を必要最小限に制限することと定義しています。たとえば、ヘルプデスク担当者はパスワードのリセットはできても、ファイアウォールルールの変更はできません。
- **職務分掌（Separation of duties：SoD）**：重要なタスクを分割し、**1 人の人物**が最初から最後まで単独で制御できないようにします。取引先の作成、請求書の承認、支払いの実行を別々の担当者が行います。職務分掌により、不正を行うには 2 人以上による**共謀（collusion）**が必要となり、発生の可能性が大幅に低下します。
- **二人制御（Two-person rule / Dual control）**：金庫の開錠や鍵変更の承認など、機密性の高い操作では、認可された 2 人の担当者が共同で作業する必要があります。
- **ジョブローテーション（Job rotation）**と**強制休暇（Mandatory vacations）**：担当業務を定期的に交代させ、休暇の取得を義務付けることで、他の人が一定期間業務を引き継ぐことになり、隠蔽された不正を発見しやすくなります。

### 特権アクセス

管理権限を持つアカウントには最も厳格な制限が必要です。専用の管理者アカウントの分離、MFA、ジャストインタイム（JIT）の権限昇格、セッション記録、定期的な棚卸しを実施します。侵害された管理者アカウントは他のすべての制御を無効化できるため、最小権限はここで特に重要になります。

### アクセス制御モデル

**任意アクセス制御（DAC：Discretionary access control）**

- リソースの**所有者（owner）**が、誰にアクセスを許可するかを決定します。
- ファイルシステムで一般的であり、フォルダーの作成者が共有設定や権限を設定できます。
- 柔軟で扱いやすい反面、機密データにはリスクが伴います。所有者が設定ミスをする可能性があり、ユーザー権限で動作するマルウェアがそのユーザーの権限をそのまま引き継ぐためです。
- エンジニアリングサーバーの「Everyone」共有は、DAC に起因する問題です。

**強制アクセス制御（MAC：Mandatory access control）**

- **システム**が**ラベル（labels）**に基づいてアクセスを強制します。各主体（サブジェクト）には**クリアランス（clearance）**が、各対象（オブジェクト）には**機密区分（classification）**（Confidential、Secret、Top Secret など）が設定され、多くの場合カテゴリーやコンパートメントも併用されます。
- ユーザーは、自分が作成したファイルであっても権限を変更できません。
- 軍事システムや政府機関、一部の堅牢化された OS で使用されます。
- 強固で一貫性がありますが、柔軟性に欠け、管理コストが高くなります。

**ロールベースアクセス制御（RBAC：Role-based access control）**

- 権限を（「買掛金担当者」や「支払い承認者」などの）**ロール（役割）**に割り当て、ユーザーをロールに割り当てます。
- 担当者が異動した際は、多数の個別権限を変更するのではなく、ロールを変更するだけで済みます。
- 最小権限と職務分掌を支援します。1 人の人物が相反する 2 つのロールを同時に保持できないように定義できます。
- 企業環境で最も一般的なモデルです。

**属性ベースアクセス制御（ABAC：Attribute-based access control）**

- ユーザーの**属性**（部門、クリアランス）、リソースの属性（機密区分、所有者）、操作内容、環境（時間帯、場所、デバイスの健全性）を用いて判断します。
- たとえば「R&D 部門のエンジニアは、管理対象デバイスから、業務時間内に、Internal ラベルの設計ファイルを読み取れる」といったルールを設定できます。
- 非常に柔軟でクラウドやゼロトラスト設計に適していますが、正確な属性データと慎重なポリシー設計が必要です。

**ルールベースアクセス制御（Rule-based access control）**は、ファイアウォールルールや「23:00 から 05:00 の間はログイン不可」のように、ユーザーが誰であるかに関わらずシステム全体へ適用されるルールを用います。

### アクセス制御リストとグループ

**アクセス制御リスト（ACL：Access control list）**は、どのユーザーまたはグループがオブジェクトに対してどの権限（読み取り、書き込み、実行、削除）を持つかを一覧にしたものです。個別ユーザーではなく**グループ**単位で権限を管理することで、ACL を簡潔かつ監査しやすい状態に保てます。

### デフォルト拒否

アクセス制御は**暗黙の拒否（implicit deny）**を基本とすべきです。許可するルールが存在しない場合、アクセスは拒否されます。これにより、設定ミスがあっても安全側に倒れます。

```oca-lab
{
  "id": "cc-l-3-2-rbac-policy",
  "type": "policy",
  "title": "RBAC最小権限と職務分離チェック",
  "prompt": "payroll_clerk が給与バッチを作成でき、finance_approver が支払を承認でき、いずれも利益相反やSSN生データ出力を行えないよう最小ルールを構成してください。",
  "trademark": "ISC2 Certified in Cybersecurity (CC) 試験概要に基づくブラウザシミュレーションです。ISC2 および Certified in Cybersecurity は ISC2, Inc. の商標です。OpenCert Academy は ISC2 と提携していません。",
  "rules": [
    {
      "id": "allow-clerk-prepare",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-clerk-approve-legacy",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-approver-approve",
      "effect": "ALLOW",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": false
    },
    {
      "id": "deny-clerk-ssn-export",
      "effect": "DENY",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "payroll_clerk が給与バッチを作成する",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "作成を許可することで担当業務を遂行できます。"
    },
    {
      "label": "payroll_clerk が支払承認を試みる",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "DENY",
      "explain": "職務分離を徹底するため allow-clerk-approve-legacy を無効化してください。"
    },
    {
      "label": "finance_approver が給与バッチを承認する",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "独立ロールが承認できるよう allow-approver-approve を有効化してください。"
    },
    {
      "label": "payroll_clerk がSSN生データの出力を試みる",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "expect": "DENY",
      "explain": "PII出力を拒否するため deny-clerk-ssn-export を有効化してください。"
    }
  ]
}
```

## Evaluate role permissions before approving access changes

The security officer's redesign:

```text
Finance (RBAC + SoD):
  Roles: Supplier Maintainer, AP Clerk, Payment Approver, Treasury Releaser
  SoD rule: no user may hold two of these roles
  Payments > 10,000 EUR: dual approval (two Payment Approvers)
  Mandatory 2-week vacation per year for finance staff; duties covered by others
Engineering files (from DAC to RBAC/ABAC):
  Remove "Everyone" permissions; shares only through groups
  Group per project, owner approves membership
  Files labelled Confidential readable only from managed devices (ABAC rule)
Admins: separate admin accounts, just-in-time elevation, MFA, quarterly review
Quarterly access review: managers confirm role membership
```

### 不正はどのように阻止されるか

新しい設計では、買掛金担当者は請求書を入力できますが、取引先の作成や支払いの承認はできません。架空の取引先に支払うには、取引先管理者と承認者を仲間に引き入れる必要があります。また、強制休暇により別の担当者が 2 週間請求書を処理するため、見覚えのない取引先に気付く可能性が高まります。

### 権限競合の発見

セキュリティ責任者はロール割り当てをエクスポートし、SoD チェックを実行しました。過去の緊急対応の名残で、4 人が相反するロールを保持していることが判明しました。それぞれの競合は解消され、人員数の制約から解消が難しいケースについては、財務ディレクターによる全支払いの月次レビューを補完的コントロールとして設定し、リスク例外として記録しました。

:::predict 同一人物が仕入先マスタ作成とその仕入先への支払承認の両方を行えないようにする原則はどれですか。
職務分離（Separation of Duties）です。重要業務を複数ロールに分割し、不正やミスのリスクを下げます。
:::

:::warning 定型チケットのために常時管理者権限を与えない
- **「一時的」として広い権限を付与したまま**、後から削除しないこと。
- **最小権限と知る必要性を混同すること。** 最小権限は操作や権利を制限し、知る必要性は閲覧できる情報を制限します。
- **SoD ですべての不正を防げると思い込むこと。** 共謀が必要になるためリスクは低減しますが、ゼロにはなりません。
- **所有者が自由に共有できる DAC を高度に機密性の高いデータに使用すること。**
- ロールやグループではなく、**個人に直接権限を割り当てること。**
:::

:::exam-lens 組織要件に合ったアクセス制御モデルを選ぶ
- 最小権限、知る必要性、職務分掌をシナリオに当てはめて適用する。
- 二人制御、ジョブローテーション、強制休暇の役割を理解する。
- DAC、MAC、RBAC、ABAC、ルールベースアクセス制御を区別する。
- 機密データには MAC、企業内の役割管理には RBAC など、シナリオに応じて適切なモデルを選択する。

主なポイント:

- 論理アクセス制御は、認証済みユーザーが実行できる操作を決定します。
- 最小権限と知る必要性は、権限と情報を必要な範囲に制限します。
- 職務分掌は重要な業務を分割し、単独での不正を防いで共謀を必要にさせます。
- DAC は所有者が判断し、MAC はラベルを使用し、RBAC はロールを、ABAC は属性を使用します。
- アクセスはロールやグループで管理し、定期的に棚卸しを行います。
:::
