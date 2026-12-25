---
id: snowcsa-l-3.5
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.5]
lang: ja
title: "メール通知とテンプレートの設定"
summary: "適切なレコード イベントで発火する通知を作成し、テンプレートと変数を安全に使い、受信者を意図どおりに選択する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-security/r_EmailLogs.html
    title: "System email log and mailboxes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Every notification email that the instance creates or receives is recorded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 通知障害チケット: 「On Hold」申請者メールの不達と担当者への重複アラート
申請者からは届くはずの「Incident On Hold」メールが届かないと報告があり、一方の担当者からはチケットを更新するたびに同じメールが重複して届くと苦情が入っています。通知定義を監査すると、`When to send` 条件の不備と `${field}` テンプレート変数のタイプミスが見つかりました。ServiceNow の 3 タブ構成の通知設計と **`sys_email`** ログを併せて追跡することで、メール不達と通知ノイズの問題を確実に切り分けられます。
:::

## 3 タブ構成の通知パイプラインと `sys_email` 監査証跡

ServiceNow のすべてのメール通知（`sysevent_email_action`）は 3 つのタブ（**When to send**、**Who will receive**、**What it will contain**）で設定され、送受信されたすべてのメールは **`sys_email`** に永続記録されます。

```oca-walkthrough
{
  "id": "snowcsa-l-3-5-notification-flow",
  "mode": "flow",
  "title": "ServiceNow メール通知パイプライン: トリガー -> 受信者 -> テンプレート -> sys_email",
  "caption": "レコード更新またはイベントが通知をトリガーし、受信者とユーザー設定を解決して Email Template からテーブル変数を展開し、監査可能な sys_email レコードを書き出す流れを追跡します。",
  "trademark": "Original OpenCert Academy instructional diagram based on ServiceNow Email Notification and System Email Log documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "when", "label": "1. When to Send", "sub": "挿入/更新 | イベント | トリガー" },
    { "id": "who", "label": "2. Who Will Receive", "sub": "ユーザー/グループ/フィールド + 個人設定" },
    { "id": "what", "label": "3. What It Contains", "sub": "Email Template + ${field} 変数" },
    { "id": "log", "label": "4. sys_email ログ", "sub": "Outbox -> Sent | 種別と受信者" }
  ],
  "edges": [
    { "from": "when", "to": "who" },
    { "from": "who", "to": "what" },
    { "from": "what", "to": "log" }
  ],
  "steps": [
    {
      "active": ["when"],
      "label": "ステップ 1: When to send がトリガーと条件を評価する",
      "note": "Record inserted or updated（例: State changes to On Hold）、gs.eventQueue() で発火された名前付き Event、または Flow Designer トリガーで起動します。以降の編集での重複スパムを防ぐため 'Is' ではなく 'Changes to' を使います。"
    },
    {
      "active": ["who"],
      "label": "ステップ 2: Who will receive が対象者を解決し個人設定を尊重する",
      "note": "静的な Users/Groups または動的なレコード フィールド（Caller、Assigned to、Watch list、Assignment group）を指定します。受信者には有効なメールアドレスと通知設定の有効化が必要であり、'Send to event creator' は操作者本人へ送るかどうかを制御します。"
    },
    {
      "active": ["what"],
      "label": "ステップ 3: What it will contain が Email Template とスキーマ変数を展開する",
      "note": "Email Template（またはインライン HTML）を再利用し、${number}、${short_description}、ドットウォーキングした ${caller_id.first_name} などの変数を展開します。無効な変数名はエラーを出さず空欄として描画されます。"
    },
    {
      "active": ["log"],
      "label": "ステップ 4: プラットフォームが sys_email に永続的な監査行を書き込む",
      "note": "メール不達のトリアージでは常に最初に System Logs > Emails (sys_email) を確認します。行が存在しなければトリガーまたは受信者チェックが失敗しており、Sent になっていれば障害箇所は ServiceNow の外側（SMTP や迷惑メール フィルター）にあります。"
    }
  ]
}
```

## 不達通知と重複通知を体系的に診断する方法

| 症状 / 確認したい疑問 | 確認すべき正確なテーブル / 設定 | 典型的な根本原因と修正方法 |
|---|---|---|
| **そもそも通知が発火したか** | **`sys_email.list`**（System Logs > Emails） | 行がない -> `When to send` 条件（`Changes to On Hold`）、`Active = true`、および下位環境の送信設定を確認 |
| **保存のたびに重複メールが届く** | `When to send` 条件 | **`State changes to On Hold`** ではなく `State is On Hold` を使っている、または同じテーブルで 2 つの通知が重複発火している |
| **メール本文のフィールドが空欄になる** | `What it will contain` / Email Template | `${variable_name}` のタイプミス、またはテーブル スキーマからの項目名変更/欠落。**Preview Notification** で事前検証する |
| **特定の 1 ユーザーだけメールが届かない** | ユーザーの `sys_user` メールアドレス + Notification Preferences + `Send to event creator` | ユーザーが Preferences で受信拒否している、メールアドレス未設定、または本人が更新した際に `Send to event creator` がオフになっている |
| **チーム全員に想定外のメールが大量送信される** | `Who will receive` | **`Assigned to`**（単一担当者）ではなく **`Assignment group`**（グループ全メンバーへ送信）を選択している |

### 信頼できる通知（`sysevent_email_action`）の構造

安定した通知はすべて、意図した受信者へ必要なタイミングの 1 回だけ送信されるよう 3 つのタブをバランスよく設計します。

1. **When to send**: 直接的なテーブル変更には **Record inserted or updated**（例: `Priority changes to 1`）、Workflow Studio Flow の `Send Notification` アクションには **Triggered**、ビジネス ルールがカスタム イベント（`gs.eventQueue()`）をキューに入れる場合は **Event is fired** を選びます。なお、**`Changes to`**（値が遷移した瞬間に 1 回だけ発火）と **`Is`**（条件が真である限り*以降のあらゆる保存のたびに*発火）を常に意識して使い分けてください。
2. **Who will receive**: 動的なフィールド（`Assigned to`、`Caller`、`Watch list`）または静的なグループ・ユーザーを正確に指定します。重要な 2 つのチェックボックスにも注意してください。**Send to event creator** はレコードを更新した本人もメールを受け取るべきとき（パスワード リセット確認など）のみオンにし、**Subscribable** はユーザーが個人設定で購読オン/オフを管理できるようにしたいときに使用します。
3. **What it will contain**: プレーン テキスト、HTML 書式、再利用可能な **Email Templates（`sysevent_email_template`）**、そして `${field}` 構文（`${assignment_group.manager}` のようなドットウォーキング項目やクリック可能なレコード リンク `${URI_REF}` を含む）を組み合わせます。

### `sys_email` 送信ログと User Notification Preferences が重要である理由

ユーザーから「ServiceNow からメールが来ない」と言われたとき、管理者は通知ルールを書き換える前にまず **`sys_email`**（`System Logs > Emails`）を確認します。`sys_email` を確認することで、**未生成**（`When to send` 条件に一致せず行が 0 件）、**受信者スキップ**（`Send to event creator` がオフ、またはユーザーが通知設定を無効化/メールアドレス未登録）、**SMTP 配信遅延**（`send-ready` vs `sent`）を瞬時に切り分けられます。また、非本番インスタンス（DEV と TEST）ではテスト チケットが実顧客へ誤送信されないよう、通常 `glide.email.test.user` でテスト用アドレスへリダイレクトするか、送信自体を無効化している点も押さえておいてください。

### `sys_email` 内の最新生成メールを確認する

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'On hold');
gr.orderByDesc('sys_created_on');
gr.query();
if (gr.next()) {
  gs.info('Latest sys_email: ' + gr.getValue('sys_created_on') +
          ' type=' + gr.getValue('type') +
          ' recipients=' + gr.getValue('recipients'));
}
```

本番で通知を有効化する前に、DEV/TEST のテスト用インシデントを対象に通知フォーム上の **Preview Notification** を直接実行し、生成される件名、展開後の `${variables}`、および算出された受信者リスト（誰がなぜスキップされたかを含む）を確認してください。

### 典型的な失敗モードと試験選択肢の見分け方

CSA のシナリオ問題では、次の 3 つの通知トラブルを明確に見極めてください。

- **`Is` と `Changes to` によるメール洪水**: `Changes to` を付けずに `Priority is 1 (Critical)` を設定すると、P1 障害が続くあいだ作業メモやフィールドを保存するたびにメールが発火します。状態遷移を知らせる通知には必ず **`Priority changes to 1 (Critical)`**（または **`State changes to Resolved`**）を組み合わせてください。
- **`Assignment group` と `Assigned to` の一斉送信**: `Who will receive` で `Assignment group` を選ぶとそのグループの全メンバーへメールが飛びます。未割り当ての新着通知（`Assigned to is empty`）には適切ですが、担当者が決まった後の通常更新のたびに全員へ送るとアラート疲れを引き起こします。
- **`Preview Notification` が実メールを送信すると思い込む**: **Preview Notification** は実際の SMTP トラフィックを送らずにフォーム ダイアログ内で受信者評価・件名・本文のシミュレーションを描画する安全な検証機能です。必ず DEV/TEST でテスト条件を検証し、プレビュー表示を本番メール配信の実証として扱わないでください。

### P1 重大インシデント通知の実践設計ウォークスルー

インシデントが `Priority = 1 (Critical)` へエスカレーションした際に Duty Manager グループへ通知するルールを設計する流れを考えてみます。

1. **When to send**: Table = `Incident [incident]`、Trigger = `Record inserted or updated`、`Inserted = true`、`Updated = true`、Condition = `Priority changes to 1 (Critical)` と設定します（後続の作業メモ更新では再発火しません）。
2. **Who will receive**: `Assignment group`（または `Duty Managers` グループ）を動的に指定し、自己エスカレーションしたエンジニア自身にも確認メールが必要な場合を除いて `Send to event creator` はオフにし、重複する Major Incident 通知との間で `Weight` を調整します。
3. **What it will contain**: 整った企業用 **Email Template** を適用し、`${number}`、`${short_description}`、`${priority}`、`${caller_id.name}`、`${URI_REF}` を埋め込みます。外部ウォッチャーが宛先に含まれる可能性がある場合は機密の社内調査情報を含めないようにします。
4. **TEST でのプレビューと `sys_email` 確認**: サンプル P1 レコードで **Preview Notification** を実行し、TEST 環境（`glide.email.test.user` 有効下）でテスト遷移を 1 回発生させ、変数欠落のないクリーンな `sys_email` 行が 1 件生成されることを確認します。

:::predict SMTP 設定を編集する前に診断してください: 申請者が `INC0012345` の「On Hold」メールを受け取っていないと言っており、`sys_email.list` を確認すると `INC0012345` を参照するレコードが 0 件でした。原因はどこにありますか。
原因は**配信前、つまり ServiceNow の内部**にあります。`When to send` 条件が一致しなかったか、通知が非アクティブ（`Active = false`）か、受信者が除外されたか（通知設定の無効化、あるいは自分自身で更新テストした際に `Send to event creator` がオフだったなど）のいずれかです。`sys_email` に 1 件も入っていない以上、SMTP リレーが原因ではありません。
:::

:::warning ServiceNow メール通知におけるよくある落とし穴
- **`State changes to On Hold` の代わりに `State is On Hold` を使う**: インシデントが On Hold である限り、後続の作業メモやフィールド保存のたびに通知が再発火します。
- **`sys_email` を確認する前に SMTP や Outlook の迷惑メール設定を調査する**: `sys_email` を見れば「生成されなかった」のか「生成され送信された」のかを即座に切り分けられます。
- **自己テスト中に `Send to event creator` を忘れる**: 自分が Caller でもあるインシデントを更新してテストすると、`Send to event creator` がオンでない限り ServiceNow は既定で自分宛てメールを抑止します。
- **担当者個人だけへ通知すべき場面で `Assignment group` を選ぶ**: チケット更新のたびに 30 人グループの全員へメールが飛んでしまいます。
- **User Notification Preferences と Subscribable オプトインを見落とす**: 受信側が通知を受け取るには、対象チャネルの設定が有効になっている必要があります。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.5 通知チェックリスト
- 通知の 3 タブ（**When to send**: Inserted/Updated、Event、Triggered、`Changes to` vs `Is`、**Who will receive**: Users/Groups/Fields、`Send to event creator`、User Preferences、Subscribable、**What it will contain**: 再利用可能な Email Templates + `${field}` / ドットウォーキング変数）を設定できること。
- テスト レコードで通知をプレビューし、**`sys_email`**（`System Logs > Emails`）ですべての送受信メッセージを監査してトリガー障害と配信障害を切り分けられること。
:::
