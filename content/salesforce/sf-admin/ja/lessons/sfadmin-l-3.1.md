---
id: sfadmin-l-3.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.1]
lang: ja
title: "Account、Contact、Opportunity 向け Sales 機能"
summary: "Sales Process、Record Type、Opportunity Contact Roles、Path、および Forecast Category を使った営業モデル構築を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 設定チケット: 2 つの営業モーションに合わせて Account、Contact、Opportunity を整える
成長中のソフトウェア企業が、直販のエンタープライズ向けサブスクリプションと短期サイクルのパートナー紹介案件の両方を販売しています。現在の営業チームは単一の Opportunity Stage 一覧に両方のモーションを混在させており、エンタープライズ案件で必要なディスカバリー項目が任意のままだったり、小口の紹介案件が停滞したりしています。営業 VP から、別々の **Sales Process** と **Record Type** を構成し、**Opportunity Contact Role** を有効化し、Lightning **Path** の **Guidance for Success** でフェーズごとの進め方を示すよう依頼されました。
:::

## Sales Cloud の中核データモデル: Account、Contact、Opportunity

Sales Cloud は、密接に結びついた 3 つの標準オブジェクトを中心に構成されています。

- **Account**: 販売先や提携先の企業、世帯、組織を表します。**Account Hierarchy**(`Parent Account`)により、グローバル親会社の下に子会社をぶら下げて集計できます。
- **Contact**: Account に所属する個人を表します。コンサルタントや役員など複数企業と関わる人物には **Contacts to Multiple Accounts** を有効にします。
- **Opportunity**: **Amount**、**Close Date**、**Stage**、**Probability**、**Forecast Category** を持つ適格な収益商談を表します。

カスタムオブジェクトと異なり、`Account`、`Contact`、`Opportunity` は Salesforce ネイティブの特別な挙動を共有します。たとえば Opportunity には組み込みの **Stage History** 追跡、**Forecast Category** 集計、および**暗黙の共有(implicit sharing)**(Opportunity へのアクセス権を得たユーザーに親 Account の Read アクセスを自動付与)があります。商談管理をカスタムオブジェクトで作り直すのではなく、必ずこれら標準リレーションを活用してください。

## Sales Process、Record Type、Opportunity Stage

企業が 2 つの異なる営業モーション(直販エンタープライズとパートナー紹介)を運営するときは、**Sales Process** と **Record Type** を組み合わせて設定します。

1. Setup > Feature Settings > Sales > Sales Processes で、モーションごとに **Sales Process** を作成します。Sales Process はどの `Stage` 選択リスト値をそのモーションへ含めるかを選択します(各ステージには `Open`、`Closed/Won`、`Closed/Lost` の **Type**、既定の **Probability %**、および `Pipeline`、`Best Case`、`Commit`、`Closed`、`Omitted` の **Forecast Category** を紐づけます)。
2. 各 Sales Process に紐づく **Opportunity Record Type** を作成し、適切な Page Layout または Dynamic Forms 表示ルールを割り当て、Profile や Permission Set で Record Type 利用権限を付与します。

| 設定項目 | 制御する対象 | 本シナリオでの例 |
|---|---|---|
| **Sales Process** | Opportunity `Stage` 選択リスト値の部分集合 | 直販は `Security Review` を含み、紹介は `Proposal` へ直行 |
| **Record Type** | Sales Process + Page Layout + 選択リスト値の組み合わせ | `Enterprise_Direct` と `Partner_Referral` |
| **Lightning Path** | **Key Fields** と **Guidance for Success** を備えた横向き進捗バー | `Qualification` フェーズでディスカバリー確認項目を表示 |
| **Opportunity Contact Roles** | 複数の Contact を役割・Primary フラグ付きで紐づけ | Economic Buyer、Champion、Technical Evaluator を追跡 |

新しいステージを追加するときに **Forecast Category** の設定を見落としてはいけません。たとえば `Pending Legal` というカスタムステージを作って誤って `Omitted` のままにしてしまうと、法務確認に入った商談がクローズするまで経営陣のフォーキャスト会議からすべて消えてしまいます。

## Contact Role と Opportunity Team で関係者を追跡する

複雑な B2B 商談が 1 人の担当者だけで完結することは稀です。**Opportunity Contact Roles** を使えば、1 つの Opportunity に複数の Contact を紐づけ、`Decision Maker`、`Influencer`、`Technical Buyer` といった役割と 1 名の `Primary` 連絡先を記録できます。これにより正確なマルチタッチ帰属、メールアプローチ、Campaign Influence によるマーケティング ROI 分析が可能になります。

また Account Executive、Solutions Engineer、Renewal Specialist など複数の社内メンバーが大型商談で協働する場合は、**Opportunity Teams**(必要に応じて **Account Teams**)を有効化します。組織全体の OWD を緩めることなく、チームメンバーごとに定義された役割と Read または Read/Write 権限を商談単位で付与できます。

## Path と Validation Rule で実行をガイドする

Opportunity で **Lightning Path**(Setup > User Interface > Path Settings)を有効化し、ステージ全体の明確な進捗バーを提供します。各ステージでは最大 5 つの **Key Fields**(例: `Amount`、`CloseDate`、`NextStep`)を選び、次フェーズへ進む前に満たすべき終了条件を短い **Guidance for Success** 箇条書きで示します。

絶対に譲れないゲート条件(例: `StageName = Closed Lost` のときに `Loss_Reason__c` を必須化)にはピンポイントの **Validation Rule** を組み合わせ、初期フェーズの通常項目は任意に保つことで営業担当が CRM を継続的に最新化できるようにします。

:::warning Account Team と Opportunity Team は使用前に有効化が必要
Account Team や Opportunity Team は、Setup で有効化して既定のチームアクセスルールを設定するまで Page Layout に現れません。チーム共有は加算的であり、Opportunity の OWD が `Private` でも Opportunity Team 経由で Solutions Engineer に Read/Write を付与できます。
:::

:::predict 営業担当が新しい Opportunity を作成したとき、自身のドロップダウンには Stage 値が 4 つしか出ないのに、エンタープライズチームの同僚には 8 つ表示されています。管理者は最初にどこを確認すべきですか。
各 Opportunity に割り当てられた **Record Type** と、その Record Type に紐づく **Sales Process** を確認してください。どの `Stage` 選択リスト値が使えるかを制御するのは Sales Process です。
:::

## 実際の商談ウォークスルーで営業設定を検証する

新しい Sales Process と Path 設定を本番展開する前に、Sandbox で標準営業担当として Enterprise 商談と Partner Referral 商談のテストレコードを `Qualification` から `Closed Won` まで通してください。各遷移で確率、Forecast Category、Path の Key Fields、Contact Role、Validation Rule が期待どおり動作し、パイプライン集計レポートに両モーションが正しく合算されることを確認します。

## Opportunity 項目履歴、大型商談、分割クレジットを設定する

成熟した営業組織では、Sales Process と Path に加えて 2 つの保護策をよく求められます。第 1 に、`Amount`、`CloseDate`、`StageName`、`ForecastCategoryName` で **Field History Tracking** を有効にし、Close Date が 3 四半期連続で後ろ倒しされた案件などを商談レビューで正確に把握できるようにします。

第 2 に、大手企業グループへ販売する場合は早い段階で **Account Hierarchy** と **Partner Account** を整えます。`Parent Account` で地域子会社を紐づければ、請求エンティティを 1 つの肥大化した Account に統合せずとも傘下全体のオープンパイプラインを一覧できます。また複数担当者が共同で大型契約を受注し実績を 60/40 で分ける場合は、パイプライン総額を水増しする重複商談を作らずに **Opportunity Splits**(売上分割・オーバーレイ分割)を検討してください。

あわせて **Lead から Opportunity への引き継ぎ規律** も定期的に見直し、`Qualification` を抜ける前に `CloseDate`、`Amount`、次アクションを必須化することで、金額ゼロのプレースホルダー案件がパイプラインに溜まるのを防ぎます。

## 四半期レビューで Sales Process の整合性を監査する

四半期に一度、営業責任者および財務部門とともに有効な **Opportunity Stage**、既定の **Probability**、**Forecast Category** を点検します。廃止製品の古いステージを整理し、各オープンステージの確率重み付けが現実的か確認し、**Path** の `Guidance for Success` が現在の適格基準と一致しているか検証してください。Change Set で **Sales Process** や **Record Type** の更新を展開するときは、変更した `StageName` 選択リスト値と新しい **Lightning Path** 設定も忘れず同梱し、ステージングと本番の完全な整合性を保ちます。

:::exam-lens Sales Process、Record Type、Forecast Category を結びつける
試験では、Opportunity(および Lead、Case、Solution)が **Record Type** へ紐づける前に **Process** オブジェクト(**Sales Process**)で `Stage` 選択リスト値を制御するルールが頻出します。**Opportunity Contact Roles** が帰属分析のために Contact を商談へ結びつけること、そして **Forecast Category** がパイプライン集計の正確性を決める点も押さえてください。
:::
