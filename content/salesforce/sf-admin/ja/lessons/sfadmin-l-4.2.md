---
id: sfadmin-l-4.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.2]
lang: ja
title: "Entitlement、Milestone、およびサービスレベル"
summary: "Entitlement Management による SLA 自動追跡、Milestone の Recurrence Type、Business Hours、および完了自動化を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SLA チケット: Entitlement と Milestone で契約応答時間を強制する
エンタープライズ顧客は、Priority 1 の Case に対して初回応答時間 1 時間、解決時間 24 時間を保証するサポート契約を結んでいます。現在、サポートマネージャーは四半期ビジネスレビューの際にスプレッドシートを出力して初めて SLA 違反に気づく状態です。**Entitlement Management** を有効化し、顧客契約を **Entitlement** として表現し、**Milestone** に **Warning** と **Violation** アクションを備えた **Entitlement Process** を定義して、Service Console 内にライブカウントダウンタイマーを表示する必要があります。
:::

## Entitlement Management が SLA を自動追跡する仕組み

Salesforce の **Entitlement Management** は、契約で約束された内容(**Entitlement**)と個々の **Case** に付く自動カウントダウンタイマー(**Milestone**)を結びつけます。

契約からライブタイマーまでの 4 つの構成要素を階層で捉えてください。

1. **Entitlement**: 特定の `Account`(および任意の `Contact` や `Asset`)を、有効なサポート期間(`Start Date`、`End Date`)、残 Case 件数(任意)、**Business Hours**、割り当てられた **Entitlement Process** と結びつけます。
2. **Entitlement Process**: 条件一致した Case に**どの** Milestone を適用し、いつ開始・停止し、**Business Hours** を適用するかを定義するバージョン管理された設計図です。
3. **Milestone**: 個別の時間制限付き SLA 目標(例: `First Response` = 60 分、`Resolution` = 24 時間)。**Recurrence Type**(**No Recurrence**、**Independent**、**Sequential**)で分類します。
4. **Milestone Actions**: 正確に 3 つのタイミングで発火する自動アクションです。**Success Actions**(期限内完了)、**Warning Actions**(例: 期限 15 分前)、**Violation Actions**(期限超過)。

```oca-walkthrough
{
  "id": "sfadmin-l-4-2-entitlement-milestone",
  "mode": "flow",
  "platform": "Salesforce Service Cloud",
  "title": "Entitlement Process と Milestone SLA ライフサイクル",
  "caption": "Case が Entitlement に一致し、Milestone タイマー開始、Warning 通知、Success または Violation 記録へ進む流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Service Cloud are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "ent", "label": "Active Entitlement", "sub": "Account + Process link"},
    {"id": "case", "label": "Case Matches Criteria", "sub": "Priority = P1 / Status"},
    {"id": "warn", "label": "Warning Action", "sub": "15 min before SLA"},
    {"id": "end", "label": "Success / Violation", "sub": "Completed or breached"}
  ],
  "steps": [
    {"label": "1. Entitlement 紐付け", "note": "Case を顧客の有効な Entitlement に関連付けます(手動または Flow/自動化)。", "activeNodes": ["ent"]},
    {"label": "2. Milestone 開始", "note": "Case 項目が Milestone 条件(例: Priority = High)に一致すると、Business Hours に従ってタイマーが始まります。", "activeNodes": ["case"]},
    {"label": "3. Warning 通知", "note": "残り 15 分で Warning Action がサポートマネージャーへメールまたは Flow 通知を送ります。", "activeNodes": ["warn"]},
    {"label": "4. 完了または違反", "note": "期限内に初回返信して Milestone を Completed にすれば Success Action、超過すれば Violation Action が起動します。", "activeNodes": ["end"]}
  ]
}
```

## 適切な Milestone Recurrence Type を選ぶ

Setup で Milestone を作成するとき、Salesforce は **Recurrence Type** の選択を求めます。

| Recurrence Type | Case 上での挙動 | SLA ユースケース例 |
|---|---|---|
| **No Recurrence** | 1 Case あたり **1 回のみ**発生 | 初回の `First Response` または最終の `Case Resolution` |
| **Independent** | Case 条件が満たされるたびに発火(複数タイマー並行可) | Priority = P1 の間に行う `2 時間ごとの顧客更新` |
| **Sequential** | 前の発生が完了するたびに順番に繰り返す | Case クローズまでの `日次フォローアップ` |

見落としやすい運用要件として、**エージェントが返信しただけでは Milestone は自動完了になりません**。アウトバウンド Email Message 送信時や `Status` が `Closed` へ変わった際に **Record-Triggered Flow** で `CaseMilestone.CompletionDate` を更新するか、エージェントが Case Record Page の **Milestones** コンポーネントで **Mark Completed** をクリックする運用が必要です。

## Business Hours と一時停止条件を公平に設定する

サポート契約は通常、**24×7 実時間**(Severity 1 障害向け)と**営業時間ベース SLA**(Severity 3 質問向け)を区別します。Entitlement Process または個別の Milestone に適切な **Business Hours** レコードを割り当て、夜間や設定済みの **Holidays** にタイマーが自動停止するようにしてください。

さらに Entitlement Process 上で **Stopped/Paused Criteria**(例: `Status = Waiting on Customer`)を定義します。顧客からのログ提供待ちの間は解決 Milestone を一時停止することで、顧客側にボールがある間の不公平な SLA 違反統計を防ぎます。

## 有効な Entitlement Process をバージョン管理する

Flow と同じく、**既に Entitlement が紐づいている有効な Entitlement Process を大幅に変更することはできません**。Setup > Entitlement Settings で **Entitlement Versioning** を有効化すれば、稼働中プロセスを Version 2 として複製し、目標分数や Warning Action を安全に調整して Sandbox でテストし、Version 2 を有効化したうえで既存 Entitlement を移行するか新規契約のみへ適用するかを選べます。

:::warning Entitlement のない Case には Milestone タイマーが一切付かない
Setup で Entitlement Process を有効化しただけでは、実際の Case が有効な **Entitlement** レコード(`EntitlementId`)に紐づかない限り何も起きません。多くの組織では、エージェントの入力漏れを防ぐために Case 作成時のシンプルな Record-Triggered Flow で Account の有効な Entitlement を自動検索して設定します。
:::

:::predict 管理者が目標 60 分の `First Response` Milestone と、Support VP へアラートメールを送る **Violation Action** を設定しました。エージェントが 20 分後に返信したにもかかわらず、その 40 分後に VP へ違反メールが届きました。なぜでしょうか。
`CaseMilestone` レコードを **Completed** にする処理がなかったためです。送信メール作成はネイティブでは Milestone を自動完了しません。最初の送信メール作成時に `CaseMilestone` の `CompletionDate` を刻印する Record-Triggered Flow(または Apex トリガー)を構成してください。
:::

## Service Console に Milestones コンポーネントを配置する

Service Console の Case Record Page に標準の **Milestones** コンポーネントを追加し、Case Feed の隣に赤・黄・緑のライブカウントダウンを表示します。本番契約を有効化する前に、Sandbox で短いテスト Milestone(例: 目標 5 分、警告 2 分)を使って **Success** と **Violation** の両経路を検証してください。

## SLA 達成率をレポート化し Milestone の健全性を監視する

本番で数週間運用すると、サポート責任者から月次 SLA 達成ダッシュボードを求められます。`Cases with Case Milestones` の **Custom Report Type** を作成し、次の指標を Summary レポートで追跡しましょう。

- **初回応答遵守率 %**: `First Response` Milestone で `IsViolated = False` だった P1/P2 Case の割合。
- **平均残り時間と経過時間**: **Queue**、**Account Tier**、**Product Family** 別に分解し、ピーク時間帯の人員ボトルネックを可視化。
- **違反間近のオープン Case**: アクティブ Milestone の目標期限が今後 60 分以内に迫っている Case。

**契約更新**と **期限切れ Entitlement** にも注意してください。`EndDate` を過ぎた Entitlement は新規 Case への一致を自動で停止し、顧客が更新契約を結んだ直後でもタイマーが付かない状態になります。月次レポート(または `EndDate` の 30 日前に発火する **Schedule-Triggered Flow**)で CSM と Support Ops へ事前通知してください。

有効な Entitlement があるのに Milestone が起動しない Case を切り分ける際は、Case に `EntitlementId` が入っているか、Entitlement の `Status` が `Active`(期間内)か、Case 項目が Milestone の開始条件(`IsClosed = False` や Priority 含む)に合致するか、そして紐づく **Entitlement Process** バージョンが `Active` かを順に点検します。

## Support、法務、更新チーム間で Entitlement 更新を連携させる

正確な SLA 運用は初期設定だけで終わりません。新しく受注したエンタープライズ **Opportunity** から、適切なサポートティア(`Gold 24x7` と `Standard Business Hours`)の **Entitlement Process** に紐づく **Entitlement** レコードを After-Save **Record-Triggered Flow** で自動作成・更新できるよう Customer Success および更新担当と連携してください。月次で `Entitlement = Blank` のままクローズされた Case の例外監査を行い、P1 障害前に未登録顧客を素早く捕捉します。新年度向けに **Entitlement Process** を Version 2 へ更新するときは、既存契約を次更新まで Version 1 に残すか即時移行するか変更チケットに明記し、四半期をまたいだ SLA 集計の一貫性を守ってください。

Case の Email や Status 選択リストを変更した後は `CaseMilestone` 完了 Flow も必ず点検し、自動刻印が静かに止まらないようにします。さらに `Gold 24x7` と `Standard Business Hours` の清潔なコピーを Sandbox に保持し、将来の契約ティアを迅速に複製テストできるようにしてください。

また新しく追加されたサポートエージェントが、デスクトップと分割画面の両方で Service Console 内の **Milestones** カウントダウンを見られることも定期的に確認しましょう。

:::exam-lens Entitlement、Process、Milestone、完了自動化を結びつける
正確な関連チェーン(**Account > Entitlement > Entitlement Process > Milestones > CaseMilestones**)を押さえてください。3 種類の Recurrence Type(**No Recurrence**、**Independent**、**Sequential**)、**Warning/Success/Violation Actions**、**Pause Criteria**(例: Waiting on Customer)、**Business Hours**、そして Milestone 完了マークには通常 **自動化(Flow)** が必要である点が試験の定番です。
:::
