---
id: sfadmin-l-5.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.2]
lang: ja
title: "Activities、Calendar、Task、およびメール生産性"
summary: "Task と Event、WhoId と WhatId、Shared Activities(最大 50 Contact)、Activity Timeline、およびアーカイブを解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 営業運用チケット: チーム横断で Task、Event、Activity Timeline を統一する
営業マネージャーから、今週どの Account にフォローアップ電話をしたのか分からないと報告が上がりました。チームの半分は個人のノートに To-Do を書き、数名は Opportunity ではなく Contact に Task を記録し、カレンダー招待も Salesforce 内に現れません。**Activity Settings** を設定し、**Task** と **Event** の運用を標準化し、**Activity Timeline** を最適化し、**Roll up activities to a contact's primary account** を有効化して、リーダーが顧客接点を 1 箇所で正確に把握できるようにする必要があります。
:::

## Task、Event、Log a Call を区別する

Salesforce は 2 つの中核 Activity オブジェクトで顧客接点を表現します。

| 活動種別 | 時間形状 | 代表的な用途 | 主な項目 |
|---|---|---|---|
| **Task** | 期限日を持つ時点アクション | フォロー電話、契約書送付、デモ準備 | `Subject`、`ActivityDate`(期限日)、`Status`、`Priority`、`WhoId`、`WhatId` |
| **Event** | 開始・終了日時を持つ予定 | ディスカバリー会議、QBR、訪問ワークショプ | `Subject`、`StartDateTime`、`EndDateTime`、`Location`、`Attendees` |
| **Log a Call** | `Status = Completed` の完了済み Task | 直前の通話メモを記録 | `CallOutcome`、`Comments`、`WhoId`、`WhatId` |

すべての Task と Event に存在する 2 つの重要なポリモーフィックルックアップ項目を押さえてください。

- **`WhoId`(Name)**: **人物**レコード(**Contact** または **Lead**)のみを指します。
- **`WhatId`(Related To)**: **非人物**レコード(**Account**、**Opportunity**、**Case**、**Campaign**、または **Allow Activities** が有効なカスタムオブジェクト)を指します。

`WhoId` と `WhatId` の違いを知っていれば、`Name` 項目に `Opportunity` を入れられない理由(Opportunity は `Related To` に入る)がすぐ分かります。また `WhoId` に `Lead` を入れた場合、変換前の Lead は独立して存在するため `WhatId` は入力不可となります。

## Activity Settings とロールアップを最適化する

**Setup > Feature Settings > Sales > Activity Settings** を開き、組織全体の生産性挙動を制御します。

- **Enable Activity Reminders**: 期限到来 Task や直近 Event のブラウザ通知を表示します。
- **Enable Group Tasks**: マネージャーが 1 つの Task を複数ユーザーへ同時割り当てし、各自が自分の完了状況を追える独立コピーを作成します。
- **Allow Users to Relate Multiple Contacts to Tasks and Events(Shared Activities)**: 同じ会議を 10 回記録する代わりに、1 つの商談 Event や Task に最大 **50 名の Contact** を紐づけられます。
- **Roll up activities to a contact's primary account**: Contact や Opportunity に記録された活動を親 Account の **Activity Timeline** に自動表示し、経営陣へ Account 単位の完全な接点履歴を提供します。

## Lightning Activity Timeline を構成する

Lightning Experience では、**Activity Timeline** が **Next Steps**(予定されている未完了 Task と Event)と **Past Activity**(完了済み Task、通話ログ、送信メール、過去 Event)を明確に分けます。ユーザーは活動種別(`Calls`、`Emails`、`Events`、`Tasks`)や期間で絞り込めるため、更新件数の多い Account でも読みやすく保てます。

もしチームから「Tasks タブには完了履歴があるのに、カスタムオブジェクト上の Activity Timeline が見えない」と言われたら、Object Manager で該当カスタムオブジェクトの **Allow Activities** がオンになっていること、および Lightning Record Page に **Activity** コンポーネントが配置されていることの 2 箇所を確認してください。

## カレンダー共有と繰り返し Task / Event

Salesforce カレンダーでは、個人予定と並行して **Public Calendar**(`HQ Demo Room` や `Customer Training Schedule` など共有リソース用)を管理できます。個人カレンダー共有はユーザー自身の設定で `Hide Details`、`Show Details`、`Full Access` を選びます。

定期的な顧客定例には **Recurring Tasks** と **Recurring Events**(隔週チェックイン通話など)を有効化します。繰り返しシリーズを編集すると将来の予定も一貫して更新され、Opportunity クローズ後に孤立した予定が残るのを防げます。

:::warning 活動の自動アーカイブは履歴レポートに影響する
プラットフォーム性能維持のため、Salesforce は通常 365 日以上経過した完了済み Task および終了済み Event を標準クエリや標準 UI ビューから自動アーカイブします。アーカイブ済み活動もレコードの Activity Timeline 上での閲覧や **Data Loader(Export All)** / SOQL `ALL ROWS` でのエクスポートは可能なため、コンプライアンスレポート設計時に考慮してください。
:::

:::predict 営業担当がカスタムオブジェクト `Project__c` を作成し、フォローアップ Task を記録したいと考えています。Lightning App Builder を開いたところ **Activity** コンポーネントに `New Task` や `Log a Call` が表示されません。どの設定が抜けていますか。
Object Manager の `Project__c` カスタムオブジェクト定義で **Allow Activities** チェックボックスがオフになっています。**Allow Activities** を有効にすると、Task、Event、および Activity Timeline コンポーネントが使えるようになります。
:::

## 営業ペルソナ横断で活動衛生を検証する

Sandbox で、Contact へのテスト通話ログ、**Shared Activities** で 3 名の Contact と Opportunity を紐づけた Event、そして期限付き Task を作成します。営業マネージャーとして親 **Account** を開き、3 件すべてが Activity Timeline にロールアップされること、リマインダー通知が動くこと、`Activities with Accounts` レポートタイプで正確に集計されることを確認してください。

## Task Type、Priority 選択肢、Event 公開範囲を標準化する

初期状態の Salesforce では `Task` Status(`Not Started`、`In Progress`、`Completed`、`Waiting on someone else`、`Deferred`)と `Priority`(`High`、`Normal`、`Low`)が用意されています。営業マネージャーが活動の内訳を分析できるよう、`Type` 選択リスト(`Discovery Call`、`Renewal Follow-Up`、`Executive Check-In`、`Support Escalation`)をカスタマイズしましょう。

新しい管理者がつまずきやすい **活動レポート** の注意点は 2 つです。

- **Tasks vs Events フィルター**: 標準の `Tasks and Events` レポートでは、常に **Show** フィルター(`Open Activities`、`Completed Activities`、`Open & Completed Activities`)と `Date` 範囲境界を確認します。
- **Event 公開範囲と Private Event**: ユーザーは人事面談や通院など機密の予定をカレンダー上で **Private** にでき、時間枠だけブロックしつつ件名や詳細を同僚(カレンダー UI を直接見る管理者を含む)から隠せます。

`Type` や `Status` を自動入力する軽量な **Lightning Quick Action**(`New Discovery Call`、`Log Executive QBR`)を組み合わせ、煩雑なドロップダウン操作を減らすことが定着率向上への最短ルートです。

## コンプライアンスと連携して活動移行とアーカイブ保持を計画する

買収やシステム統合でレガシー CRM の活動を移行する際は、Data Loader 実行前に **WhoId**(Contact/Lead)と **WhatId**(Account/Opportunity/Case)のマッピングを慎重に確認してください。`Lead` に紐づく Task / Event は `WhatId` を同時設定できないこと、そして 365 日超の完了活動はインポート後に標準 UI と標準レポートから自動アーカイブされることを覚えておきます。法務・コンプライアンス部門と早めに協議し、**Data Loader(Export All)** や外部アーカイブ基盤で何年保持すべきか文書化してください。まず Sandbox で 20 行テスト投入を行い、`ActivityDate`、`Status`、`OwnerId`、**Activity Timeline** の表示を確かめます。

四半期監査では **Shared Activities** レポートが期待と合致し、主要なカスタム活動項目が標準の `Activities with Accounts` および `Activities with Opportunities` レポートタイプに含まれていることも点検してください。

:::exam-lens WhoId と WhatId、Shared Activities、Allow Activities を押さえる
**`WhoId`(Name)** = Lead または Contact(人物)、**`WhatId`(Related To)** = Account、Opportunity、Case、またはカスタムオブジェクト(レコード)、**Shared Activities** は 1 Task/Event に最大 **50 Contact**、**Group Tasks** は担当者ごとに独立コピーを作成、そしてカスタムオブジェクトで Task/Event を使うには **Allow Activities** が必須である点を確実に覚えておきましょう。
:::
