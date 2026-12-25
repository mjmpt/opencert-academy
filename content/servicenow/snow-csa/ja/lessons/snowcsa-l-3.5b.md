---
id: snowcsa-l-3.5b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.5]
lang: ja
title: "通知の診断: 設定、ログ、受信メール"
summary: "設定、メール ログ、トリガー ロジックを通して不達や重複の通知を追跡し、インバウンド メール アクションを安全に処理する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/r_EmailLogs.html
    title: "System email log and mailboxes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Every notification email that the instance creates or receives is recorded"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-administration/c_InboundEmailActions.html
    title: "Inbound email actions (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["inbound email action"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief メジャー インシデント ブリッジからのエスカレーション: アラート不達、二重送信、重複チケットを生んだ転送メール
進行中の P1 障害対応において、3 人の関係者にメジャー インシデント メールが届かず、1 人のエンジニアには 2 通届き、さらにマネージャーが転送（Forward）したメール返信が既存チケットを更新せず新しい重複インシデントを生成してしまいました。厳密な 4 段階トリアージ手順（**Generation -> Content -> Recipients -> Delivery**）と **Inbound Email Action** の一致ルールを適用することで、当て推量で設定を壊さずにすべての障害を切り分けられます。
:::

## 4 段階の通知トリアージ ラダー

証拠を正しい順序で読まずに、トリガーや SMTP リレーを推測で変更してはなりません。

| 段階 | 診断のための問い | 確認すべき正確な場所 | 判明する事実 |
|---|---|---|---|
| **1. Generation（生成）** | ServiceNow は `sys_email` 行を作成したか | **System Logs > Emails (`sys_email.list`)** | 0 行 = 通知条件、非アクティブなルール、または送信無効化。2 行 = 重複通知、または Flow + Notification の二重発火 |
| **2. Content（内容）** | 変数と件名は正しく展開されたか | 生成された `sys_email` レコード（`Body` / `Headers`）を開く | 空欄箇所は無効な `${variable}` 名またはスキーマ列の欠落を示す |
| **3. Recipients（受信者）** | 特定ユーザーがなぜ含まれたか/除外されたか | 通知の **Who will receive** + ユーザーの `sys_user` メール + **Notification Preferences** + **Preview Notification** | 同僚には届いているのに 1 人だけ欠落 = 個人の受信拒否設定、メール空欄、または `Send to event creator` オフ |
| **4. Delivery（配信）** | メッセージは ServiceNow から外へ出たか | `sys_email` の `Type`（`sent` vs `send-ready` vs `send-ignored`）および SMTP ログ | `Type = sent` なら ServiceNow は SMTP へ引き渡し済み。Exchange/Proofpoint/迷惑メール対策側へエスカレーション |

### `sys_email` で重複生成件数を正確に数える

```javascript
var gr = new GlideRecord('sys_email');
gr.addQuery('subject', 'CONTAINS', 'Major incident');
gr.addQuery('type', 'sent');
gr.query();
gs.info('Sent messages matching Major incident: ' + gr.getRowCount());
```

まったく同じ状態遷移に対して 2 つの異なる `sys_email` 行が存在する場合は、`incident` 上の `sysevent_email_action` 定義**と**そのテーブルで発火する Workflow Studio Flow の `Send Email` アクションの**双方**を棚卸ししてください。また競合する通知の **Weight（重み）** 値も確認します。同じイベントまたは条件で同じ受信者を対象とする通知が 2 つある場合、ServiceNow は Weight の低い通知を抑止します（高い Weight が優先されますが、Weight `0` は他の通知に関係なく常に送信される点に注意してください）。

### 非本番インスタンスにおける送信の安全性

DEV や TEST で送信通知をテストする前にメール プロパティを確認し、テスト保存によって実顧客へメールが飛ばないようにしてください。
- **`glide.email.test.user`**: DEV または TEST で値が設定されている場合、実際の `Caller` や `Watch list` アドレスではなく、**すべての**送信メールを 1 つの安全なテスト用メールボックスへリダイレクトします。
- **DEV での SMTP 送信無効化**: 多くの組織では、インスタンス外へ送信せずに `sys_email` 内部で内容（`send-ready` / `send-ignored`）を確認できるよう、DEV で `glide.email.smtp.active` を無効化しています。非本番インスタンスが実メールを飛ばすかどうかを当て推量せず、必ず `sys_properties` を確認してください。

## Inbound Email Actions（`sysevent_in_email_action`）がメールを分類する仕組み

インスタンスのメールボックスにメールが到着すると、ServiceNow はそれを **New**、**Reply**、**Forward** のいずれかに分類してから、一致する **Inbound Email Actions** を **`Order`** の昇順で評価します（`Stop processing` にチェックが入ったアクションに達するまで継続）。

- **Reply（返信）の検出**: メール本文に埋め込まれた **Watermark（透かし: `Ref:MSG0012345`）**、または有効なレコード番号（`INC0012345`）と `Re:` 接頭辞に一致 -> 既存レコードの `Comments` または `Work notes` へメール本文を追記する **`Reply`** インバウンド アクションにルーティングされます。
- **Forward（転送）の検出**: `Fw:` / `Fwd:` 接頭辞を検出 -> 既存チケットを更新するのではなく**新規レコードを作成する**設定になっている **`Forward`** インバウンド アクションを呼び出すことがよくあります（障害スレッドを転送したら重複インシデントが生まれたのはこのためです）。
- **New（新規）メール**: ウォーターマークも一致するレコードもなし -> **`New`** インバウンド アクション（通常は新規インシデント起票）を呼び出します。
- **送信者識別とセキュリティ**: ServiceNow は `From` メールアドレスを `sys_user` と照合します。送信者がアクティブなユーザーと一致した場合、Inbound Action がゲストや未知の送信者を明示的に処理しない限り、そのユーザーのロールと ACL が適用されます。

モダンなインスタンスでは、よりきめ細かな条件分岐や添付ファイル制御を行うために **Workflow Studio Inbound Email Triggers** も利用できます。本番のインバウンド アクションを編集する前には、必ず**非本番テスト インスタンス**で `New`、`Reply`、`Forward` の各メール形式をテストしてください。

### 典型的な失敗モードと試験選択肢の見分け方

CSA のシナリオ問題では次の 3 つのメール トラブルシューティングの罠が繰り返し出題されます。

- **Watermark（`Ref:MSG...`）の欠落による重複チケット**: 外部メール ゲートウェイが ServiceNow の隠しウォーターマークを削除したり件名を完全に書き換えたりすると、ServiceNow は顧客からの返信を **`Reply`** ではなく **`New`** として分類し、既存スレッドを更新する代わりに新しいインシデントを開いてしまいます。
- **専用 Inbound Action での `Stop processing` 忘れ**: セキュリティ アラートを専用テーブルへ振り向ける個別 Inbound Action（`Order: 10`）を作成した際、**Stop processing** にチェックを入れ忘れると、直後に既定の `Create Incident` アクション（`Order: 100`）も実行されて 1 通のメールから 2 件のチケットが生成されます。
- **`sys_email` 内の `send-ignored` の誤読**: `send-ignored` は通知トリガーが一致しなかったという意味ではなく、受信者が通知を無効化している、有効なメールアドレスがない、あるいはインスタンス上でメール送信が無効化/フィルタリングされているなどの理由でプラットフォームが意図的にメッセージをブロックまたは破棄したことを意味します。

### 不達および重複メールの 4 段階インシデント トリアージ実践例

Platform Admin キューに 2 件のチケットが同時に届いたとします。ある VIP 申請者は `INC0041200` を起票したのに確認メールが **0 通**しか届かないと言い、別のネットワーク リードは障害が `Resolved` になるたび同一のアラート メールを **2 通**受け取っていると報告しています。

4 段階ラダーに沿って辿ると、両方の原因を 5 分で特定できます。
- **ステージ 1（`sys_email` での生成確認）**: `Target = INC0041200` で検索すると 0 件 -> VIP の `sys_user` レコードを確認すると `Notification` フィールドが `Disable` に設定されており、送信前にスキップされていたことが判明します。
- **ステージ 2・3（重複する `Resolved` アラート）**: ネットワーク リードのメールアドレスで `sys_email` を検索すると、わずかに件名が異なる **2 件の `sent` 行**が 2 秒間隔で記録されている -> `sysevent_email_action` を確認すると、旧来の `Incident Resolved` 通知（`Weight = 0`）と新しい Workflow Studio Flow の `Send Email` ステップが同時に発火していました（`Weight = 0` の通知は競合を無視して常に送信されます）。DEV で冗長なルールを非アクティブ化して更新セットで昇格させれば、他のキューを壊さず重複アラートを解消できます。

本番環境で当て推量するのではなく、必ず TEST 環境で `sys_email`、`glide.email.test.user`、および制御された `New`/`Reply`/`Forward` テスト ペイロードを使って送受信の変更を検証してください。

:::predict 設定を変更する前に診断してください: TEST 環境で `INC0012345` に対する送信側の `sys_email` 行が `Type = send-ignored` かつ `Recipients = (empty)` となっています。なぜでしょうか。
受信者が `sys_user` レコードまたは個人の **Notification Preferences** で**通知を無効化**しているか、メールアドレスが空欄か、あるいは本人自身が更新を行ったときに **`Send to event creator`** がオフになっていたかのいずれかです。`When to send` 条件を書き直すのではなく、対象ユーザーの個人設定と **Preview Notification** を確認してください。
:::

:::warning 通知と受信メールのトリアージにおけるよくある落とし穴
- **障害中に `sys_email` を読む前に、動いている通知トリガーを書き換えてしまう**: まず生成（Generation）の事実を確認してください。
- **「1 人だけ届かない」と「全員に届かない」を同じ原因と考える**: 1 人だけ不達なら個人 Preferences / `sys_user.notification`、全員不達ならトリガー条件、`Active = false`、または送信無効化（`glide.email.smtp.active`）が疑われます。
- **Workflow Studio Flows を確認せずに重複通知の片方だけを無効化する**: Notification を止めても Flow の `Send Email` アクションが二重送信を続ける場合があります。
- **Inbound Email Actions で Watermark と `Fwd:` 接頭辞を見落とす**: 転送メールは元のチケットを更新せず `Create Incident` を起動することがよくあります。
- **非本番環境の送信設定を誤ったままにする**: 非本番インスタンスでは実顧客にテストメールが飛ばないよう、通常は単一の受け皿テスト アドレス（`glide.email.test.user`）へルーティングされます。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.5 通知診断チェックリスト
- **`sys_email`**（`sent`、`send-ready`、`send-ignored`、`received`）を使い、4 段階のトリアージ手順（**Generation -> Content -> Recipients -> Delivery**）を実行できること。
- 単一ユーザーのオプトアウト（Preferences）、全体の不達（トリガー/プロパティ）、重複送信（重複 Notification + Flow / Weight 0）を診断できること。
- **Inbound Email Actions**（`New`、`Reply`、`Forward`）、**Watermarks**、実行 `Order`、`Stop processing`、および転送メールが重複レコードを生成しうる理由を説明できること。
:::
