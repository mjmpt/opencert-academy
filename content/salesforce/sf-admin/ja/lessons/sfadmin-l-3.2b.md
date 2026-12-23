---
id: sfadmin-l-3.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: ja
title: "Lead 変換、Campaign Hierarchy、およびアトリビューション"
summary: "Lead 変換時のカスタム項目マッピング、Campaign Hierarchy 集計、および Campaign Influence を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief パイプラインチケット: Lead 変換時にカスタム項目のマッピングが欠落する
営業担当者が適格なウェビナー Lead を Account、Contact、Opportunity へ変換していますが、マネージャーから重要なディスカバリー項目 3 つ(`Budget_Tier__c`、`Primary_Interest__c`、`Renewal_Window__c`)が変換後に完全に消えていると指摘されました。さらにマーケティングからも、変換されたウェビナー Lead 由来の成約案件が親の Q3 Campaign 合計に反映されないと問い合わせが来ています。**Lead Conversion** を確認し、**カスタム項目マッピング**を修正し、**Campaign Hierarchy** を構成して **Campaign Influence** による帰属分析を説明する必要があります。
:::

## Lead Conversion が 3 オブジェクトへデータを写像する仕組み

営業担当者が Lead を適格と判定して **Convert** をクリックすると、Salesforce はアトミックなトランザクションとして **Account**、**Contact**、および任意の **Opportunity** を新規作成(または既存レコードへ統合)し、Lead の `IsConverted` フラグを `true` に変えて通常の Lead ビューから非表示にします。

標準の Lead 項目は自動マッピングされます(`Company` から `Account.Name`、`FirstName`/`LastName` から `Contact`、`Email` から `Contact.Email`)。しかし **カスタム Lead 項目は自動ではマッピングされません**。管理者が Setup > Object Manager > Lead > Fields & Relationships の **Map Lead Fields** で明示的に設定しない限り、カスタム Lead 項目の値は非表示の変換済み Lead レコード内に閉じ込められたままになります。

```oca-walkthrough
{
  "id": "sfadmin-l-3-2b-lead-conversion",
  "mode": "flow",
  "platform": "Salesforce Sales & Marketing",
  "title": "Lead 変換時のオブジェクト作成と Campaign 引き継ぎ",
  "caption": "カスタム項目と Campaign 帰属を保ちながら Lead から Account、Contact、Opportunity を生成する流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "lead", "label": "Qualified Lead", "sub": "Custom fields + Campaign"},
    {"id": "map", "label": "Field Mapping", "sub": "Data type match required"},
    {"id": "acct", "label": "Account & Contact", "sub": "Create new or merge existing"},
    {"id": "opp", "label": "Opportunity", "sub": "Optional + Primary Campaign"}
  ],
  "steps": [
    {"label": "1. Lead 見極め", "note": "Q3 ウェビナー Campaign に紐付く Lead で担当者が Convert をクリックします。", "activeNodes": ["lead"]},
    {"label": "2. カスタム項目マップ", "note": "互換データ型でマップされたカスタム Lead 項目を Account、Contact、Opportunity へコピーします。", "activeNodes": ["map"]},
    {"label": "3. Account/Contact 作成・統合", "note": "Account と Contact を作成(または既存と統合)し、Campaign 所属を Contact へ移します。", "activeNodes": ["acct"]},
    {"label": "4. Opportunity 紐付け", "note": "作成された Opportunity に直近 Campaign を Primary Campaign Source として関連付けます。", "activeNodes": ["opp"]}
  ]
}
```

Lead 項目マッピングを保存する前に、次の基本ルールを確認してください。

1. **互換性のあるデータ型が必須**: `Currency` の Lead 項目は Account/Contact/Opportunity の `Currency` 項目へしかマッピングできず、`Picklist` は `Picklist`(または Text)へマッピングします。
2. **1 つの Lead 項目はオブジェクトごとに 1 つのターゲット項目へ対応**: `Budget_Tier__c` を **Account**、**Contact**、**Opportunity** へ同時にマッピングすることは可能ですが、各オブジェクトにつきターゲットは 1 項目のみです。
3. **変換時の Validation Rule 適用**: 変換時にカスタム Lead の検証ルールを強制したい場合は、Lead Settings で **Require Validation for Converted Leads** にチェックを入れます。
4. **変換済み Lead は読み取り専用**: 一般ユーザーには見えなくなり、**View and Edit Converted Leads** 権限を持つユーザーだけが後から確認・レポート化できます(または標準レポートタイプ `Leads with converted lead information` を使用します)。

## Campaign Hierarchy でマルチチャネル施策を整理する

マーケティングが 3 本のウェビナー、2 つの展示会、1 つのリスティング広告をまたぐ `FY26 Q3 Demand Gen` 施策を実施する場合、各子 Campaign の **Parent Campaign** ルックアップを使って 1 つの親レコードへ紐づけます(最大 **5 階層**まで対応)。

Salesforce は親 Campaign 上に **Hierarchy Statistics** を自動集計します。子 Campaign 全体の Lead 総数、変換済み Lead 数、Contact 数、Opportunity 数、成約 Opportunity 数、成約金額合計が合算されます。ネイティブの Campaign Hierarchy 集計が正確な統合 ROI を提供する以上、スプレッドシートで予算を二重計上する必要はありません。

| 帰属分析機能 | 計測対象 | 主な管理者設定 |
|---|---|---|
| **Campaign Hierarchy** | 親子 Campaign 全体の集計合計(最大 5 階層) | 子 Campaign の `Parent Campaign` ルックアップを設定 |
| **Primary Campaign Source** | Opportunity に帰属させる単一の主 Campaign | Lead 変換時に自動設定(直近レスポンス) |
| **Campaign Influence** | Opportunity の Contact Role に触れた複数 Campaign | **Campaign Influence** 有効化 + 対象期間/モデル設定 |
| **Converted Lead Report** | 生の Lead から成約 Opportunity までのファネル指標 | 標準の **Leads with converted lead information** を使用 |

## Campaign Influence で欠落した帰属分析を補う

**Primary Campaign Source** だけでは全体像が欠ける理由を押さえておきましょう。見込み客が Q1 ウェビナーに参加し、**その後** Q3 に価格問い合わせフォームを送信して成約した場合、Primary Campaign Source がクレジットを与えるのは変換時の直近タッチポイントだけです。**Campaign Influence** を有効にすると、Primary Campaign Source を上書きせずに、設定した影響期間(例: 90 日)内で Opportunity の **Contact Role** がメンバーだった**すべての**該当 Campaign を紐づけられ、購買サイクル全体のマルチタッチ可視化が実現します。

:::warning Lead 変換マッピングは過去に変換済みの Lead を遡って埋め戻さない
今日 `Budget_Tier__c` をマッピングしても、修正されるのは**今後の** Lead 変換だけです。先月変換された Lead 上の値は読み取り専用の変換済み Lead レコードに残ったままになるため、必要なら管理者がエクスポートして Data Loader で Account、Contact、Opportunity へ反映します。
:::

:::predict マーケティングマネージャーが、既存 Account 上で直接作成された(Lead 変換経由ではない)Opportunity において、その会社の 3 名の Contact が先月のウェビナーに参加していたにもかかわらず **Campaign Influence** が 0 件なのはなぜか尋ねてきました。何が不足していますか。
それらの Contact が Opportunity の **Opportunity Contact Role** として追加されていないか、**Campaign Influence** の影響期間・関連付け条件がそのウェビナーを除外しています。Campaign Influence は **Contact Role** を通じてのみ Campaign と Opportunity を接続します。
:::

## Lead 変換を一気通貫で監査する

Sandbox で、親 Q3 Campaign 配下の子 Campaign に紐づくテスト Lead を作成し、すべてのカスタムディスカバリー項目を入力して新しい Account、Contact、Opportunity へ変換します。カスタム項目が意図したターゲットオブジェクトへコピーされたこと、Campaign Member が新 Contact へ移ったこと、Opportunity の Primary Campaign Source に子 Campaign が入っていること、そして親 Campaign の階層合計が増えていることの 4 点を確認してください。

## 既存 Account と Contact への統合を営業へ徹底する

Lead 変換時における最大のデータ品質トラブルは、忙しい営業担当が既存レコードの存在を確認せずに **Create New Account** や **Create New Contact** を押してしまうことです。これにより購買履歴が分断され、**Account Hierarchy** が壊れ、カスタマーサクセス部門が混乱します。

**Convert Lead** モーダルに表示される **Choose Existing** 候補を確認するよう営業へ教育し、別地域チームが既存 Account を所有していても警告が出るよう **Bypass sharing rules** を有効にした Account/Contact の **Duplicate Rule** を設定してください。

なお Opportunity を作らずに Lead を変換する場合(既存顧客からの情報問い合わせなど)でも、Campaign Membership は問題なく Contact へ引き継がれます。後日その Contact が新しい Opportunity の **Opportunity Contact Role** に加われば、影響期間内である限り **Campaign Influence** が自動的に元 Campaign へ実績を計上できます。

四半期に一度 Setup の **Lead Settings** を点検し、**Require Validation for Converted Leads** が現行ガバナンスに合っているか、また **Default Lead Owner** や変換選択リストが最新かを確認してください。

## 公開後のファネル精度を一気通貫で計測する

大型ウェビナーや展示会の 2 週間後、Marketing Ops と Sales Ops が協力して 3 つのレポートを横並びで確認します。**Campaigns with Campaign Members**(登録・出席数)、**Leads with converted lead information**(地域別変換率とカスタム項目コピー状況)、および **Opportunities with Campaign Influence**(マルチタッチパイプライン貢献)です。直接作成された Opportunity に Campaign 実績がゼロのものが残っていれば、**Opportunity Contact Role** が入力されているか、有効な影響期間がイベント日を網羅しているか点検してください。早期にギャップを埋めることで、四半期ごとの経営向けマーケティング ROI 報告を正確に保てます。

チケットをクローズする前に、変換済み Lead を 1 件、クラシック営業サマリーレポートと親 **Campaign** 階層パネルの両方で確認し、営業とマーケティングのリーダーが同じパイプライン数値を共有していることを確かめます。将来の追加に備え、どのカスタム Lead 項目が Account、Contact、Opportunity のどこへコピーされるかをまとめた短いマッピング表を管理 Wiki に残しておきましょう。

:::exam-lens カスタム項目マッピング、読み取り専用変換済み Lead、Contact Role を押さえる
試験では、カスタム Lead 項目が変換前に**明示的なマッピング**(互換データ型のみ)を必要とすること、**Campaign Hierarchy** が最大 5 階層で集計すること、一般ユーザーは `View and Edit Converted Leads` なしで変換済み Lead を見られないこと、そして **Campaign Influence** が **Opportunity Contact Role** に依存することが頻出します。
:::
