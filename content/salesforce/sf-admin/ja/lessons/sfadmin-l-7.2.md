---
id: sfadmin-l-7.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: ja
title: "データを守る Validation Rule と Formula Field"
summary: "Validation Rule(TRUE = エラー)、Formula Field、Cross-Object Formula、および保存の実行順序 (Order of Execution) を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=sf.fields_validation_considerations.htm&language=en_US&type=5
    title: "Validation Rule Considerations (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Validation Rule Considerations", "ISCHANGED"]
  - url: https://help.salesforce.com/s/articleView?id=000384239&language=en_US&type=1
    title: "Triggers and Order of Execution (Salesforce Developers)"
    checked: 2026-12-23
    expect: ["Order of Execution", "custom validation rules"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データ整合性チケット: 不正な Opportunity クローズを止め動的リスク指標を出す
過去日の `CloseDate` での `Closed Won` や、`Loss_Reason__c` なしの `Closed Lost` をブロックし、読み取り専用の `Days_Open__c` と `Deal_Size_Tier__c` を自動計算します。**Validation Rules**、**Formula Fields**、および **Order of Execution** を理解して実装してください。
:::

## Validation Rule は「TRUE = エラー」で保存をブロックする

Validation Rule は UI、Flow、API、Data Loader すべての保存時に評価され、数式が **`TRUE`** になると保存を阻止してエラーメッセージを表示します。`ISBLANK()`、`ISPICKVAL()`、`ISCHANGED()`、`NOT(REGEX(field, pattern))` を活用します。

```text
AND(
  ISPICKVAL(StageName, "Closed Lost"),
  ISBLANK(TEXT(Loss_Reason__c)),
  ISCHANGED(StageName)
)
```


別の Rule では、StageName が変更されるときに限り、過去日の CloseDate で `Closed Won` へ進む操作を拒否できます。式は `AND(ISPICKVAL(StageName, "Closed Won"), CloseDate < TODAY(), ISCHANGED(StageName))` です。今日は許可し、昨日は拒否、明日は許可されることを Sandbox で保存して確認します。すでに Closed Won の Opportunity でメモだけを更新するケースも試し、StageName を変更しない操作が不要に止まらないことを確認します。CloseDate が空欄の場合の扱いは実際の業務要件に合わせて決めてから有効化します。


過去の `CloseDate` で `Closed Won` へ進む保存を止める式は次のとおりです。

```text
AND(
  ISPICKVAL(StageName, "Closed Won"),
  CloseDate < TODAY(),
  ISCHANGED(StageName)
)
```

今日は許可し、昨日は拒否、明日は許可されることを Sandbox で確認してください。

## Formula Field はストレージ 0 でリアルタイム計算

**Formula Field** は表示/クエリ時に都度計算される読み取り専用項目で、ストレージ消費は 0 です。**Cross-Object Formula** で親 `Account.Industry` 等を参照できますが、**数式の計算値変化だけでは Record-Triggered Flow は直接起動しません**(`TODAY()-CreatedDate` の日替わり等)。

| 機能 | Formula Field | Validation Rule | Before-Save Flow |
|---|---|---|---|
| **DB へ値保存？** | いいえ(都度計算) | いいえ(真偽値チェック) | はい(項目書込) |
| **不正保存ブロック？** | いいえ | **はい**(数式 = `TRUE`) | Custom Error 時のみ |
| **自動化トリガー？** | いいえ | いいえ | 後続処理が参照可能 |
| **ユーザー編集可否** | 常に読み取り専用 | 対象外 | FLS 次第 |

## Salesforce の保存の実行順序 (Order of Execution)

```oca-walkthrough
{
  "id": "sfadmin-l-7-2-order-of-execution",
  "mode": "flow",
  "platform": "Salesforce Core Save Engine",
  "title": "簡略化した Salesforce 保存の実行順序",
  "caption": "レコードの Insert/Update 時に実行される主要な宣言的マイルストーン。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "sys", "label": "1. System Validation", "sub": "Required & format checks"},
    {"id": "before", "label": "2. Before-Save Flows", "sub": "Fast Field Updates"},
    {"id": "val", "label": "3. Custom Validation", "sub": "Validation Rules run"},
    {"id": "save", "label": "4. Save & After-Save", "sub": "DB save, Flows, Commit"}
  ],
  "steps": [
    {"label": "1. System Validation", "note": "自動化より前に項目形式、最大長、完全必須項目を確認します。", "activeNodes": ["sys"]},
    {"label": "2. Before-Save Flows", "note": "Fast Field Updates(および before トリガー)が実行され、Custom Validation Rule より前に $Record の既定値を設定できます。", "activeNodes": ["before"]},
    {"label": "3. Custom Validation Rules", "note": "Validation Rule と Duplicate Rule が実行されます。TRUE を返すルールがあれば保存は即停止します。", "activeNodes": ["val"]},
    {"label": "4. Save, After-Save & Commit", "note": "DB 保存(ID 発番)後、After-Save Flow、割当/自動返信/エスカレーションルール、Roll-Up Summary、最後に Commit とメール送信が行われます。", "activeNodes": ["save"]}
  ]
}
```

:::warning Validation Rule は Lead 変換や Data Loader にも適用される
移行用バイパスが必要な場合はルール全体を止めず、Custom Permission(`NOT($Permission.Bypass_Opportunity_Validation)`)を使って限定的に回避してください。
:::

:::predict `Open` のみ許可したい意図で `ISPICKVAL(Status, "Open")` と書いた Validation Rule があります。ユーザーが `Open` で保存するとどうなりますか。
**ブロックされます。** Validation Rule では **`TRUE` がエラー**です。`NOT(ISPICKVAL(Status, "Open"))` と書いてください。
:::

## 有効化前に境界値テストを行う

数式のコンパイル文字数上限(15,000 文字)を意識し、深い `IF()` 入れ子は `CASE()` へ置き換え、`BLANKVALUE()` で空欄を明示処理します。本番展開前には正常値、境界値、空欄、Data Loader 200 件、および標準ユーザー画面を必ず検証してください。

## 保守しやすい Formula Field とコンパイル上限

Formula Field は読み取り時に評価されるため、入力項目の変更で保存された値が古くなることはありません。ただし、時間経過そのものではレコード保存が発生しません。たとえば「作成から何日経過したか」を表示する `Days_Open__c` は `TODAY()-DATEVALUE(CreatedDate)` と計算できますが、29 日から 30 日への変化を知らせる Flow はこの数式項目だけでは起動しません。毎日通知が必要なら、スケジュール済み Flow など別の起動条件を設計してください。

規模区分のような表示専用値なら、数式で範囲を明示できます。例として、金額が 1,000,000 以上なら Enterprise、250,000 以上なら Mid、それ未満なら Small とする場合、`IF(Amount >= 1000000, "Enterprise", IF(Amount >= 250000, "Mid", "Small"))` とします。空欄を 0 として扱う要件なら `BLANKVALUE(Discount__c, 0)` を使い、空欄を維持する要件なら数式の戻り値型と空欄条件を先に決めます。深い `IF()` の連鎖は読みにくくなり、コンパイル済み文字数の上限 15,000 にも近づきます。複数の単純な選択肢を対応づける場合は `CASE()` を検討し、Formula Field を別の Formula Field から何度も参照してコンパイル長を増やさないようにします。

## リリース後に Validation Rule と数式を監査する

営業プロセスや連携が変わると、以前は正しかったルールが保存を止めたり、誤った表示を残したりします。半年ごとに Sales Ops と Support Ops とレビューし、廃止済み Stage や製品区分を参照するルールは Sandbox で依存 Flow を確認してから停止します。エラーメッセージには直す項目と期待値を具体的に書き、「Invalid input」のような曖昧な文言を避けます。

Cross-Object Formula では任意の Lookup が空のレコードも試し、レポート上の空欄が意図した状態かを確認します。移行用 Custom Permission は `Bypass_Opportunity_Validation` の割当ユーザーを監査し、Data Loader 実行後に一時的な Permission Set 割当を外します。新しいルールを本番へ出す前に System Administrator だけでなく、本番と同じ Profile の一般営業担当者でも保存し、エラーを `Top of Page` と対象 Field のどちらに表示するかまで確認します。Recurring Data Loader と Screen Flow が対象項目を書き換える場合も、導入前のテストに含めます。

:::exam-lens 「TRUE = エラー」と Order of Execution を覚える
Validation Rule は **`TRUE` で阻止**、Formula Field は**読み取り専用・ストレージ 0・Flow 起動不可**、**Before-Save Flow は Custom Validation Rule より前**、After-Save/割当ルール/Roll-Up は DB 保存後に実行されます。
:::
