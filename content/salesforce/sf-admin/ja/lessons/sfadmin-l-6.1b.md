---
id: sfadmin-l-6.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.1]
lang: ja
title: "重複管理、Matching Rule、およびデータ品質ガバナンス"
summary: "Matching Rule と Duplicate Rule の分離、Allow/Report と Block、共有バイパス設定、Merge(最大 3 件)を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データ品質チケット: マーケティングインポートからの重複 Contact を止める
営業担当から、Acme Corp の同じ VP of Engineering に対して 3 つの別々の Contact レコードが存在し、メールスレッド、Task、Campaign レスポンスが 3 箇所へ分散していると報告が上がりました。マーケティングが展示会 CSV をアップロードするたびに重複が増えています。完全一致のメールとあいまい一致の氏名＋会社名の両方を捕捉できるよう **Matching Rule** と **Duplicate Rule** を設定し、**Allow** と **Block** の挙動を選び、既存レコード向けに **Duplicate Record Set** と **Merge** 整理を整える必要があります。
:::

## Matching Rule は「何を重複とみなすか」を定義する

Salesforce Duplicate Management はデータ品質管理を 2 つの部品に分けます。

1. **Matching Rule**: **比較ロジック**(どの項目を比較するか、**Exact** か **Fuzzy** か、および **Match Blank Fields** 設定)を定義します。
2. **Duplicate Rule**: Matching Rule がヒットした際の**実行アクション**(**Create** / **Edit** 時に Allow + Alert/Report か Block か、および信頼済み Integration User をバイパスするなどの **Conditions**)を定義します。

Matching Rule が*検出器*、Duplicate Rule が*執行器*と考えると整理しやすくなります。1 つの Matching Rule を複数の Duplicate Rule で再利用できます(たとえば人間の営業には警告を表示し、API インポートでは静かに記録だけ行うなど)。

```oca-walkthrough
{
  "id": "sfadmin-l-6-1b-dup-rule-pipeline",
  "mode": "flow",
  "platform": "Salesforce Duplicate Management",
  "title": "Matching Rule と Duplicate Rule の評価フロー",
  "caption": "Create/Edit 時に条件判定、Matching Rule 評価、Allow/Alert/Report または Block 実行へ進む流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "save", "label": "Record Create / Edit", "sub": "UI, API, or Import"},
    {"id": "cond", "label": "Duplicate Rule Conditions", "sub": "Optional bypass logic"},
    {"id": "match", "label": "Matching Rule", "sub": "Exact & Fuzzy scoring"},
    {"id": "action", "label": "Alert / Report / Block", "sub": "Duplicate Record Set"}
  ],
  "steps": [
    {"label": "1. 保存起動", "note": "営業が UI で Contact を作成するか、Data Loader が展示会 CSV を upsert します。", "activeNodes": ["save"]},
    {"label": "2. 条件評価", "note": "任意の Duplicate Rule 条件(例: Data Migration Profile はスキップ)を確認します。", "activeNodes": ["cond"]},
    {"label": "3. Matching Rule 実行", "note": "有効な Matching Rule が Email(完全一致)や氏名/会社名(あいまい一致)でスコアを算出します。", "activeNodes": ["match"]},
    {"label": "4. アクション実行", "note": "設定に応じて保存を Block するか、Alert 付きで Allow して Duplicate Record Set を記録します。", "activeNodes": ["action"]}
  ]
}
```

## Allow、Alert、Report と Block を意図的に選ぶ

| Duplicate Rule アクション | 保存時のユーザー体験 | Duplicate Record Set を作るか | 最適な場面 |
|---|---|---|---|
| **Block** | 即座に保存拒否し、一致レコードを表示 | いいえ(保存されないため) | 確度の高い一意キー(Contact の完全一致 `Email` など) |
| **Allow + Alert + Report** | 警告バナー表示、ユーザーが保存続行可能 | はい | 例外があり得るあいまい一致(大手企業の同姓同名など) |
| **Allow + Report(警告なし)** | 静かに保存し、裏で監査記録を保存 | はい | 警告画面が邪魔になる自動インポートや Data Loader 実行 |

新しい **Matching Rule** を **Block** へ切り替える前には、必ず 1 から 2 週間 **Allow + Report** モードで試行運用してください。強すぎるあいまい一致は誤検知(同じ姓を持つ正当な社員 2 名を誤ってブロックするなど)を起こしやすいため、カスタムレポートタイプで **Duplicate Record Set** を確認してから有効化します。

## クロスオブジェクト一致と共有設定

Duplicate Rule は**オブジェクトをまたいだ一致**も可能です(たとえば新規入力された **Lead** を既存の **Contact** や **Account** と突合し、SDR が既存顧客へコールドメールを送る事故を防げます)。

各 Duplicate Rule の **Record-Level Security** 設定に細心の注意を払ってください。

- **Enforce sharing rules**: 保存実行ユーザーが既に閲覧権限を持つ重複レコードだけを警告対象にします。
- **Bypass sharing rules**: ユーザーが一致レコードの Read 権限を持たなくても組織全体から重複を検知します(非表示レコードの機密項目値は露出しません)。OWD が `Private` で地域チーム同士が同じ企業を重複開拓しがちな組織では、**Bypass sharing rules** が最も安全です。

## Potential Duplicates と Merge で既存重複を掃除する

組織に既に存在する重複については、Account、Contact、Lead の Lightning Record Page に **Potential Duplicates** コンポーネントを配置します。営業担当やデータスチュワードは **View Duplicates** をクリックして最大 **3 件**まで横並び比較し、残すマスターレコードと勝ち項目値を選んで **Merge** できます。

Salesforce の **Merge** 中、子レコード(Opportunity、Case、Activity、Note、Attachment)は生き残るマスターレコードへ自動で付け替えられ、敗れたレコードは 15 日間 **Recycle Bin** へ移動します。

:::warning Duplicate Rule は Matching Rule 有効化後にのみ評価される
新規 Matching Rule は作成直後は `Inactive` です。Salesforce が既存レコードの一致キー生成を完了し、完了通知メールが届いてから依存先の Duplicate Rule を有効化してください。
:::

:::predict Account の OWD が `Private` の組織で、西海岸担当者が東海岸チーム所有の既存 `GlobalTech Inc.` Account を重複作成しようとしています。Duplicate Rule が **Enforce sharing rules** の場合、何が起きますか。
共有ルールによって東海岸 Account が隠れているため、Duplicate Rule は重複を検知できず作成を許してしまいます。Record-Level Security を **Bypass sharing rules** に切り替えると、非公開レコード詳細を漏らさずに全社的な重複を検知できます。
:::

## 四半期データ品質スコアカードを作る

Duplicate Rule の **Report** ログを組み合わせ、`Open Duplicate Record Sets`、`Top Duplicate Sources`、`Contacts Missing Email` を表示するシンプルなダッシュボードを構築します。書式検証(電話番号・メール形式や州コード)向けの **Validation Rule** と組み合わせ、入口からきれいなデータを保ちましょう。

## あいまい一致、Match Blank Fields、API への影響を理解する

カスタム **Matching Rule** を調整するときは、`Block` にする前に現実の汚れた CSV で全項目組み合わせを検証します。

- **Exact と Fuzzy**: `Email`、`Tax_ID__c`、`DUNS_Number__c` のような一意キーには **Exact** を、`First Name`、`Company Name`、`Street` のタイポや愛称(`Bob` と `Robert`)、法人格ゆれ(`Inc.` と `Incorporated`)には **Fuzzy** を使います。
- **Match Blank Fields**: `Phone` や `Website` のような任意項目ではチェックを外しておきます。オンにすると電話番号が空欄のまったく無関係な Contact 同士が重複スコア上で近づいてしまいます。
- **有効化の遅延**: 数十万件規模の Account / Contact がある組織では、一致キー生成がバックグラウンドで非同期実行されます。ピークインポート時間を避けて有効化してください。

最後に、API クライアントへの影響も周知しましょう。Duplicate Rule が **Block** の場合、Data Loader や REST 連携は該当行で `DUPLICATES_DETECTED` エラーを受け取ります(条件で Integration User Profile を除外するか、API 側で `DuplicateRuleHeader.allowSave` を送る場合を除く)。大量移行ユーザーを **Allow + Report** にしておけば、移行を止めずに `DuplicateRecordSet` レポートで後からスチュワードが精査できます。

## 安全な Account / Contact マージをデータスチュワードへ教育する

技術で新規重複の大半を止められても、複雑な過去データの統合には人間の判断が欠かせません。週次で新規 **Duplicate Record Set** を確認する軽量な **Duplicate Steward** 運用を整えましょう。

- **どちらをマスターとして残すか**(通常は有効な契約、請求書、ERP External ID に紐づく古い方)を確認する。
- **Merge** 前に競合する `Phone`、`Email`、`BillingAddress`、`OwnerId` を慎重に比較し、確認済みの新しい電話番号を古い無効値で上書きしないようにする。
- **Account / Contact のマージが Validation Rule や Flow を発火させることがある**点を意識し、マージ後に **Field History** と **Related Lists** で Opportunity、Case、Activity の付け替えを確認する。
- 万一誤ってマージした場合、敗れたレコードは **15 日間 Recycle Bin** に残りますが、子リレーションの手動復元には元のバックアップ情報が必要になります。

月次で `DuplicateRecordSet` 例外率を Marketing Ops と Sales Ops で確認し、問題のある Web フォームやパートナー連携を上流で改善して継続的な信頼性を保ちましょう。

:::exam-lens Matching Rule と Duplicate Rule を明確に分ける
試験では、**Matching Rule** が*どのように*比較するか(Exact / Fuzzy)、**Duplicate Rule** が*何が起きるか*(Allow/Alert/Report と Block、Enforce と Bypass sharing rules)を決める点が繰り返し問われます。ネイティブでは一度に最大 **3 レコード**までマージでき、敗れたレコードは 15 日間 Recycle Bin に保持されます。
:::
