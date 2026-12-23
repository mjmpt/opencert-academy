---
id: sfadmin-l-5.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.2]
lang: ja
title: "Email Template、Activity 設定、および生産性連携"
summary: "Lightning Email Template、Enhanced Email、EAC と Outlook/Gmail 連携比較、Deliverability、Email Log 調査を解説します。"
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

:::brief イネーブルメントチケット: Email Template の標準化と Outlook / Gmail カレンダー連携
アカウントエグゼクティブが Gmail や Outlook から古い添付資料と不統一な価格定型文でフォローアップメールを送っています。マネージャーから、**Lightning Email Template** を中央管理し、**Enhanced Email** と **Email Log** による切り分け手順を整理したうえで、メールと予定を Salesforce へきれいに同期するため **Einstein Activity Capture** と **Outlook / Gmail Integration** アドインの選択指針を示すよう依頼されました。
:::

## 共有フォルダで再利用可能な Lightning Email Template を作る

**Lightning Email Template** を使うと、営業やサポートチームが Handlebars Merge Language(HML)の**差し込み項目**(例: `{{{Recipient.FirstName}}}`、`{{{Sender.Name}}}`)を用いて一貫したパーソナライズメールを数秒で送れます。テンプレートは **Public** またはロール共有された **Email Template Folders**(`Sales Discovery`、`Renewal Outreach`、`Support Resolutions`)に整理し、個人下書きではなく承認済みライブラリを使わせましょう。

ユーザーから「新しい `Q3 Renewal` Email Template が見えない」と報告されたら、Profile または Permission Set に **Access Lightning Email Templates** 権限があるか、そして対象テンプレートを含む **Folder** がその User、Role、または Public Group に少なくとも `Viewer` 権限で共有されているかの 2 点を順に確認します。

なお **Classic Email Template**(Text、HTML、Custom、Visualforce)はレガシーの Workflow / Approval メールアラートや Web-to-Case 自動応答で引き続き使われる一方、**Lightning Email Template** はドラッグ＆ドロップの **Email Template Builder** と Lightning 作成画面での HML 差し込みに対応するという違いを押さえておいてください。

## メール・カレンダー連携: Integration アドインと Einstein Activity Capture

管理者は **Outlook / Gmail Integration** と **Einstein Activity Capture(EAC)** を混同しがちです。両者の違いを理解して、関係者へ正確なアーキテクチャ提案を行いましょう。

| 特徴 | Outlook / Gmail Integration(アドイン) | Einstein Activity Capture(EAC) |
|---|---|---|
| **動作方式** | Outlook / Gmail 内のサイドパネル | Salesforce と Microsoft 365 / Google 間の自動バックグラウンド同期 |
| **ユーザー手間** | 特定メールや予定を手動クリックで記録 | メール、予定、連絡先の自動キャプチャ |
| **メール保存先** | Salesforce の `EmailMessage` / `Task`(標準レポート可) | AWS 上に保管(Activity Timeline に表示。エディション・レポート制限に注意) |
| **適したチーム** | 選択的かつ恒久的な CRM メール記録を求めるチーム | ゼロクリックの予定同期と自動タイムライン記録を求めるチーム |

**Einstein Activity Capture** では **Excluded Addresses**(例: `@company.com` の社内メール、人事スレッド、個人銀行ドメイン)を設定できるため、機密の社内議論が顧客 Account タイムラインに載らないよう展開**前に**必ず組織全体の除外リストを構成してください。

## Enhanced Email を有効化して追跡精度を高める

**Enhanced Email**(Setup > Feature Settings > Sales > Enhanced Email)を有効にすると、送受信メールが簡素な `Task` 行ではなく完全な **`EmailMessage`** オブジェクトとして保存されます。HTML 書式保持、CC/BCC/送信者ヘッダー項目、添付ファイル、スレッドリンク、高精度なメールベースレポートと Flow トリガーが利用できるようになります。

## Email Log と Deliverability でメール配信トラブルを切り分ける

ユーザーから「Salesforce から Auto-Response や承認アラートメールが届かない」とチケットが上がったら、Email Template を疑う前に次の 3 ステップを順に確認します。

1. **Deliverability を確認**(Setup > Email > Deliverability): Sandbox は既定で **System email only**(または **No access**)になっており、テスト時に **All email** へ切り替えるまでユーザー操作や自動化のメールがすべてブロックされます。
2. **SPF / DKIM / Email Relay を確認**: 適切な DKIM 署名や SPF 整合のない送信ドメインは、企業メールサーバー側で静かに隔離されます。
3. **Email Log を取得**(Setup > Email > Email Log Files): 過去最大 30 日分(1 回の要求につき最大 7 日幅)の CSV 配信ログをダウンロードし、`250 OK` や `550 Relay denied` など Salesforce と受信側サーバー間の正確な SMTP ステータスを確認します。

:::warning Sandbox リフレッシュで Email Deliverability はリセットされる
Sandbox の作成やリフレッシュのたびに、テスト自動化が実顧客へ誤送信しないよう Salesforce は意図的に **Deliverability** を **System email only** へ戻します。安全な社内アドレスや `.invalid` アドレスで検証するときだけ **All email** へ戻してください。
:::

:::predict 営業マネージャーが 10 名のチームに **Einstein Activity Capture** を有効化し、直後に Outlook から取り込まれた全メールを数える標準の **Tasks and Events** レポートを求めました。なぜ標準レポートからメールが欠ける可能性があるのでしょうか。
Einstein Activity Capture は Activity Timeline へ自動同期しますが、従来は取り込んだメールデータを標準の Salesforce `Task` / `EmailMessage` ストレージ外へ保管します(CRM ストレージ向けに構成された新しい同期モードを使用する場合を除く)。完全な CRM 保存ベースの評価レポートが必須なら、**EAC Activity Metrics** または **Enhanced Email / Outlook Integration** 記録を確認してください。
:::

## テンプレートと同期設定を四半期ごとに監査する

四半期に一度 Email Template フォルダを点検して古い価格文言をアーカイブし、**DKIM** キーが有効のままか確認し、**EAC Sync Status** ダッシュボードでパスワード変更後に OAuth 接続が切れたユーザーを把握します。連携健全性を可視化しておけば顧客タイムラインの欠損を防げます。

## Email-to-CRM コンプライアンスと送信者検証を統治する

営業担当に Salesforce 経由で自動・テンプレートメール送信を許可する前に、**Setup > Email** で 3 つのセキュリティ・コンプライアンス制御が有効か確認してください。

1. **メールアドレスのテストと確認**: なりすまし `From` ヘッダーを防ぐため、Salesforce サーバー経由で送信する前に返信先アドレスの確認が必須です。
2. **Bounce Management**: **Activate bounce management** と **Return bounced emails to sender** を有効化し、無効な顧客メールアドレスを Lead / Contact 上(`IsEmailBounced`)で可視化して送信者レピュテーションを守ります。
3. **Compliance BCC**: すべての送信 CRM メールを外部コンプライアンス保管庫へ保存する必要がある規制業界(金融・医療など)では、**Compliance BCC Email** を構成して全送信メールを自動コピーします。

また **Einstein Activity Capture(EAC)** 展開時には、連絡先と予定の **Sync Direction**(`Both Directions`、`Salesforce to Exchange/Google`、`Exchange/Google to Salesforce`)を明確に文書化してください。誤った同期方向を選ぶと個人連絡先の重複や Salesforce の正しい電話番号の上書きにつながります。

## ヘルプデスク向けの再現可能なメール切り分けランブックを作る

Tier 1 管理者の当て推量をなくすため、社内 Wiki に簡潔な配信トラブルシュート手順を掲載しましょう。

1. **作成画面にテンプレートが出ない**: **Access Lightning Email Templates** 権限と **Email Template Folder** の `Viewer` 以上アクセスを確認。
2. **差し込み項目が空になる**: 送信ユーザーの該当項目 **FLS** と対象レコードの実値を確認。
3. **Sandbox で自動メールが届かない**: **Setup > Email > Deliverability** が `System email only` ではなく **All email** か確認。
4. **外部受信者に届かない**: 対象期間の **Email Log File** を取得して SMTP 応答コードを読み、**SPF**、**DKIM**、**Email Relay** をメール運用チームと確認。
5. **機密の社内スレッドが Account へ同期された**: 社内ドメインやメールボックスを **EAC Excluded Addresses** に追加し、混入項目を直ちに削除。

IT メッセージングチームとメールリレー更新や送信認証変更を行った後は、検証済み外部テスト受信箱を使って Sandbox と本番で素早く送信テストを行い、Case 受領メールや承認アラートが迷惑メールフォルダに落ちないことを確認してください。

:::exam-lens Deliverability、Email Log、EAC 除外設定を押さえる
試験で定番の 3 シナリオは、**Deliverability** が `System email only` で Sandbox メールが飛ばない問題、**Email Log Files**(1 回 7 日幅・過去 30 日まで)による SMTP 診断、そして私的・社内メールを顧客タイムラインから外す **EAC Excluded Addresses** です。
:::
