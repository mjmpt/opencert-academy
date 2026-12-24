---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: ja
title: "AWS billing と cost management: Budgets、Cost Explorer、Pricing Calculator"
summary: "estimate、budget alert、spend analysis、allocation tag と consolidated billing を使い分けます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 研究助成金の費用超過を防ぐ
研究チームは新しい Aurora environment の費用を見積もり、actual/forecast spend が助成金の閾値を超えた時に財務へ知らせ、先月の増加要因を account と service 別に説明する必要があります。見積もり、alert、実績分析の目的ごとに AWS tool を使い分けます。
:::

ある大学の IT 部門は、30 の研究グループのプロジェクトを AWS 上で運用しています。各グループは独自のアカウントと研究費を持っています。先月、あるグループが連休中に GPU クラスターを起動したまま放置し、四半期分の予算すべてを 4 日間で使い切ってしまいました。請求書が届くまで誰も気づきませんでした。IT マネージャーは財務部門から次のチケットを受け取りました。「プロジェクト開始前に各グループへ見積もりを出し、予算が尽きる前にアラートを出し、誰がいくら使ったかの月次レポートを作成し、公平に配分できる 1 本の請求書にまとめてください。」

## 利用と請求の段階ごとにツールを選ぶ

### 構築前、利用中、利用後

コスト管理ツールはシンプルな時系列に当てはまります。どのツールをどの段階で使うかを覚えましょう。

| タイミング | 確認したいこと | ツール |
|---|---|---|
| **構築前** | いくらかかるか | **AWS Pricing Calculator** |
| **月の途中** | 予算を超過しそうか | **AWS Budgets** |
| **利用後** | どこにお金が使われ、傾向はどうか | **AWS Cost Explorer** |
| **詳細分析** | 独自レポート用の全明細データ | **AWS Cost and Usage Report** およびデータエクスポート |
| **構造化** | アカウントをどうまとめ、請求をどう分けるか | **AWS Organizations**、コスト配分タグ、コストカテゴリ |

### AWS Pricing Calculator

**AWS Pricing Calculator** は、計画中のアーキテクチャに対する**見積もり**を作成します。サービスを追加してリージョンを選び、利用量を入力すると、月額および年額のコストが表示されます。項目をグループ化し、見積もりを保存してリンクを共有できます。公開料金を使用するため、リソースを作成する前でも利用可能です。各研究提案書にはこの見積もりを添付します。

### AWS Budgets

**AWS Budgets** ではコストや使用量の予算額を設定し、実績または**予測**支出がしきい値（たとえば月間予算の 80 パーセント）を超えた際に、メールや Amazon SNS で**アラート**を受け取れます。予算タイプにはコスト、使用量、Savings Plans、リザーブドインスタンスの予算があります。**予算アクション（Budget actions）**を使うと、制限的な IAM ポリシーの適用や特定の EC2 インスタンス停止などを自動で実行できます。予測アラートがあれば、GPU クラスターの異常を初日のうちに検知できたはずです。

### AWS Cost Explorer

**Cost Explorer** は過去のコストと使用量をグラフや表で表示し、サービス、アカウント、リージョン、タグなどでフィルタリングやグループ化ができます。将来の支出予測や、ライトサイジングおよび Savings Plans の推奨事項も提示します。「なぜ請求額が増えたのか」「どのアカウントやタグが最も使っているか」を調べるために使用します。

### 詳細な請求データ

**AWS Cost and Usage Report (CUR)** は、最も詳細なコストと使用量の明細データを 1 行ずつ S3 バケットへ配信します。チームは Amazon Athena でクエリを実行したり、Amazon Quick などの BI ツールに取り込んだりして独自レポートを作成します。

### AWS Organizations と一括請求

**AWS Organizations** は、1 つの**管理アカウント**の下に複数アカウントをまとめます。

- **一括請求（Consolidated billing）**: すべてのメンバーアカウントに対して 1 つの請求書と 1 つの支払い方法を提供します。使用量が合算されるためボリュームディスカウント階層に達しやすくなり、リザーブドインスタンスや Savings Plans の割引も共有できます。
- **組織単位（Organizational units, OUs）**: 「Research」「Teaching」のようにアカウントをグループ化します。
- **サービスコントロールポリシー（SCPs）**: OU 内のアカウントに対する最大権限を設定します。たとえば「Teaching OU では GPU インスタンスタイプを禁止する」といった制御が可能です。

### コスト配分タグ

**タグ**は `project=genomics-lab` のようなキーと値のラベルです。請求でタグを利用するには、Billing and Cost Management コンソールで**コスト配分タグ**として**有効化（activate）**する必要があります。有効化されたタグは Cost Explorer や Cost and Usage Report に表示されます。タグには 2 種類あります。

- **AWS 生成タグ**: `aws:createdBy` など。
- **ユーザー定義タグ**: 顧客が独自に作成して付与するタグ。

タグは過去のコストにはさかのぼって適用されないため、早い段階で有効化しておくことが重要です。**コストカテゴリ**は、1 つの学部に属するすべてのアカウントとタグをまとめるなど、ルールに基づいてコストをグループ化します。

## 予算を設定して費用のアラートを受け取る

AWS Budgets template walkthrough の画面は AWS console の例です。template を選択し、Monthly cost budget と amount、actual/forecast alert を確認します。demo の alert amount は通知 threshold であり spend cap ではありません。作成を実行する前に account scope と通知先を確認してください。

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "送信せずに月額 cost budget template を確認する",
  "trademark": "Screenshot は AWS Control Your AWS Costs tutorial に由来します。console header と vendor mark を除いた crop を CC BY-SA 4.0 で翻案しています。Copyright Amazon Web Services. AWS と AWS Budgets は Amazon.com, Inc. またはその affiliates の trademark です。OpenCert Academy は AWS と独立しています。",
  "steps": [
    {
      "label": "簡易 template の手順を確認する",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Use a template simplified option を選んだ budget 設定画面",
      "hotspots": [
        {
          "x": 2.31,
          "y": 13.55,
          "w": 47.06,
          "h": 17.29
        }
      ],
      "note": "選択されている Use a template (simplified) を確認します。この walkthrough は画面説明のみで、budget を作成・保存しません。"
    },
    {
      "label": "Find Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "AWS budget template 一覧で Monthly cost budget を選択",
      "hotspots": [
        {
          "x": 50.63,
          "y": 58.64,
          "w": 47.06,
          "h": 17.52
        }
      ],
      "note": "Monthly cost budget template は毎月の cost target に使います。この画像で選択しても account の設定は変わりません。"
    },
    {
      "label": "Read the amount field",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "例示値 100.00 を示す budget amount field",
      "hotspots": [
        {
          "x": 2.31,
          "y": 40.84,
          "w": 62.71,
          "h": 6.3
        }
      ],
      "note": "表示された 100.00 は tutorial の例示額です。支出上限ではなく、支出を承認する値でもありません。"
    },
    {
      "label": "Inspect default alert thresholds",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "actual/forecast alert threshold の summary",
      "hotspots": [
        {
          "x": 2.42,
          "y": 82.63,
          "w": 95.06,
          "h": 13.74
        }
      ],
      "note": "template summary は actual spend 85% と 100%、forecasted spend 100% の通知を示します。通知は支出を強制停止しません。"
    }
  ]
}
```

画像は Amazon Web Services の公式チュートリアル [Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html) の [元画像 name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png) をトリミングしたものです。画面の操作項目を保ち、ヘッダーとベンダーマークを除いています。著作権は Amazon Web Services に帰属します。[AWS Site Terms](https://aws.amazon.com/terms/) に基づき、[Creative Commons Attribution-ShareAlike 4.0 International](https://creativecommons.org/licenses/by-sa/4.0/) で翻案しています。AWS と AWS Budgets は Amazon.com, Inc. またはその関係会社の商標です。OpenCert Academy は AWS から独立しています。

## 実際の仕組み

IT マネージャーはコスト管理の仕組みを構築します。

```text
構成
  管理アカウント: uni-billing（ワークロードなし）
  OU Research: 30 の研究グループアカウント
  OU Teaching: 授業用アカウント
  Teaching 向け SCP: GPU インスタンスファミリーを拒否
タグ（コスト配分タグとして有効化）
  project, grant-id, owner
グループごとの運用
  提案書に Pricing Calculator の見積もりを添付
  月間コスト予算 = 研究費 / 12
    アラート 1: 実績 > 50 パーセント -> グループリーダーへ通知
    アラート 2: 予測 > 100 パーセント -> グループリーダーと IT へ通知
    アクション: 実績 100 パーセント到達時に新規インスタンス作成拒否ポリシーを適用
月次処理
  アカウントと grant-id でグループ化した Cost Explorer レポート
  S3 への CUR 出力、財務配分用の Athena クエリ
```

### 保存済み予算を CLI で確認する

利用権限のある研修アカウントで、名前を指定して予算の金額と集計期間を読み取ります。次のアカウント ID と出力は演習用です。金額は設定されたしきい値です。通知先とコストフィルターは別途点検し、予算名と確認日を研究費のチケットに記録します。

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

### GPU の長時間稼働に備える

金曜の夕方に GPU クラスターが長時間稼働し始めたら、予測アラートを受け取った担当者が稼働状況と支出を確認します。通知の到着時刻は請求データの更新に左右されます。予算アクションを設定する場合は、承認の要否、対象権限、対象リソースを確認します。新規インスタンスの作成を拒否しても、すでに稼働しているインスタンスの費用は続くため、担当者が停止の可否と運用手順を確認します。

### 請求書の配分

財務部門には 1 本の一括請求書が届きます。`grant-id` でグループ化した Cost Explorer レポートで各研究費の負担分が分かり、監査人が求める明細は CUR クエリで提供します。タグが付いていないリソースは「タグなし（No tag）」として表示されるため、IT マネージャーが毎月フォローアップします。

## よくある落とし穴

- **予算超過を防ぐために Cost Explorer を使うこと。** Cost Explorer は過去の支出分析ツールです。予算が尽きる前に通知・対処するには Budgets を使用します。
- **Pricing Calculator で実績コストを確認しようとする。** Pricing Calculator は計画時の見積もり用です。実績コストは Cost Explorer や請求書で確認します。
- **リソースにタグを付けたのに有効化しないこと。** コスト配分タグとして有効化しなければ請求ツールに表示されません。
- **管理アカウント上でワークロードを実行すること。** 管理アカウントは請求とガバナンス専用にしてください。
- **一括請求によってアカウントが統合されると思い込むこと。** アカウント自体は独立したままで、請求と割引のみが合算されます。

## 試験のポイント

- 要件に応じて Pricing Calculator、Budgets、Cost Explorer、Cost and Usage Report を使い分ける。
- AWS Organizations における一括請求、ボリュームディスカウント、割引共有を説明する。
- コスト配分タグは請求ツールに表示させるために有効化が必要であることを把握する。
- 実績および予測支出に対する予算アラートと予算アクションを識別する。
- 組織内のアカウントが実行できる操作を制限する手段として SCP を識別する。

## まとめ

- 構築前の見積もりには Pricing Calculator、月の途中のアラートには Budgets、利用後の分析には Cost Explorer を使います。
- Cost and Usage Report は最も詳細な明細データを提供します。
- AWS Organizations は 1 本の請求書、合算によるボリュームディスカウント、アカウント間の割引共有を実現します。
- コスト配分タグを有効化すると、プロジェクト、チーム、研究費ごとにコストを配分できます。
- SCP と予算アクションにより、請求書が届く前に過剰支出を防ぐガードレールを設けられます。

:::predict 確認前に予測する: Aurora deployment の見積もり、actual/forecast spend の閾値 alert、先月の増加要因の説明には、それぞれどの AWS tool を使いますか。
**AWS Pricing Calculator** は provisioning 前の見積もり、**AWS Budgets** は threshold alert、**AWS Cost Explorer** は過去 spend の分析と account/service 別の確認に使います。Budget alert は支出を停止しません。
:::
:::warning budget alert は hard spending cap ではない
AWS Budgets は通知・追跡 tool であり、threshold を超えても resource を停止するとは限りません。権限のある account scope、通知先、actual と forecast の条件を確認します。
:::
:::exam-lens CLF-C02 objective clf-4.2: billing と cost tool を区別する
- Pricing Calculator は将来 estimate、Budgets は threshold alert、Cost Explorer は過去 spend の分析です。
- budget threshold は支出上限ではありません。
:::
