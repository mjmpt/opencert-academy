---
id: sfadmin-l-5.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-5.1]
lang: ja
title: "Chatter Feed、Group、およびコラボレーションガバナンス"
summary: "Chatter グループの公開範囲、Feed Tracking(最大 20 項目)、@mention/Topic/Stream、および共有境界を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief コラボレーションチケット: ガバナンスの効いた Chatter グループで社内メールノイズを減らす
部門横断のローンチチームが毎週 90 通もの「FYI」メールに大きなスライド資料を添付して送り合っているため、意思決定が 10 個のスレッドに埋もれ、新メンバーが経緯を把握できなくなっています。経営陣から、**Chatter** フィード、**Public / Private / Unlisted グループ**、および Opportunity と Case の **Feed Tracking** を展開しつつ、機密の社内価格メモが外部顧客に見えないよう統制してほしいと依頼されました。
:::

## 適切な Chatter グループの公開範囲を選ぶ

Chatter グループはプロジェクト、テリトリー、製品単位の集中コラボレーションチャネルとして機能します。最初に適切なアクセス種別を選べば、意図しないデータ露出を防げます。

| グループ種別 | 検索で見つけられる人 | 投稿とファイルを見られる人 | 参加方法 | 主な用途 |
|---|---|---|---|---|
| **Public** | 全社内ユーザー | 全社内ユーザー | 全社内ユーザー(Join をクリック) | 全社アナウンス、リリースノート、Admin Tips |
| **Private** | 全社内ユーザー(名前と説明のみ) | メンバーのみ | 申請し、所有者/管理者が承認 | 地域ディールデスク、人事オンボーディング |
| **Unlisted** | メンバーと `Manage Unlisted Groups` 保持者 | メンバーのみ | 招待のみ | M&A レビュー、経営陣インシデント対応 |
| **Private(Allow Customers)** | 社内ユーザー(オレンジ色の顧客バッジ表示) | メンバー(招待した外部ゲスト含む) | 招待のみ | パートナーや代理店との直接協業 |

Private グループで **Customer** アクセスを有効化するのは、ガバナンス方針で外部協業が明示承認されている場合**のみ**にしてください。また社内専用チャネルと誤認しないよう、`EXT: Acme Implementation` のような明確な命名規則を徹底します。

## オブジェクトの Feed Tracking を意図的に構成する

**Feed Tracking**(Setup > Feature Settings > Chatter > Feed Tracking)は、Opportunity や Case などの項目変更をリアルタイムの Chatter 投稿へ変換します。`StageName`、`Amount`、`CloseDate`、`OwnerId`、`Status` などシグナルの強い意思決定項目を追跡対象にしてください。`Last_Sync_Timestamp__c` や内部スコアのように頻繁に自動更新されるノイズ項目を有効化すると、フィードがあふれてユーザーが通知を丸ごとミュートしてしまいます。

プラットフォーム制限として、Chatter Feed Tracking で追跡できるのは **1 オブジェクトあたり最大 20 項目**までです。

## @mentions、Topics、Streams、Files でシグナルを高める

チャットアプリやメールへ文脈を散らさず、Chatter 標準の習慣をチームへ定着させましょう。

- **`@mentions`**: 特定のユーザーやグループ全体へ通知します(ニッチな質問で全社巨大グループをメンションしないよう指導します)。
- **ハッシュタグ `#Topics`**: 投稿やレコードをオブジェクト横断で分類します(例: `#Q3Launch`、`#SecurityReview`)。経営陣は 20 件の Opportunity を開かずにトピックフィードを追えます。
- **Chatter Streams**: フォローしているレコード、人、グループを最大 25 件まで 1 つのカスタムフィードへ統合できます(例: マネージャーの `Top 10 Renewal Deals`)。
- **Salesforce Files**: バージョン管理と共有権限付きで添付ファイルを保管します(`Pricing_v4.pdf` を 5 回メール添付せず、1 回アップロードしてリンクを共有します)。

## モデレーション、保持、アーカイブを統治する

健全な Chatter 運用にも軽量な管理ガードレールが必要です。

- すべての有効な Private / Unlisted グループに **Group Owner と Manager** を割り当てます(休暇や退職で孤立しないよう常に 2 名以上を維持)。
- **Group Archival** 設定を見直し、一定期間(例: 90 日間)非アクティブなプロジェクトグループは検索・コンプライアンス履歴を残したまま自動アーカイブします。
- **Chatter レコードフィードはレコードレベルの共有を厳格に尊重する**ことを周知します。ユーザーが Opportunity の投稿を見られるのは、OWD、Role Hierarchy、Sharing Rule、または Team 経由でその Opportunity にアクセス権がある場合だけです。

:::warning 顧客有効化グループの外部ユーザーは CRM レコードを見られない
外部クライアントを **Private(Allow Customers)** グループへ招待しても、閲覧できるのは**そのグループ内で共有された投稿とファイルだけ**です。組織内の Account、Opportunity、Case、レポートへのアクセス権は一切付与されません。それでも、機密の社内原価や競合メモを顧客有効化グループに貼らないよう営業へ徹底してください。
:::

:::predict 営業担当が `EMEA Legal Reviews` という **Private** Chatter グループを作成し、機密 Opportunity のリンクを投稿しました。グループメンバーの同僚がリンクをクリックしたところ Insufficient Privileges エラーが出ました。なぜですか。
Chatter グループのメンバーシップはグループ内投稿へのアクセスを許可しますが、リンク先 CRM レコードへのアクセスは付与**しません**。同僚は Salesforce の共有モデル(OWD、Role Hierarchy、Sharing Rule、Opportunity Team)を通じてその Opportunity の Read 権限を持っている必要があります。
:::

## 絞ったパイロットで Chatter を立ち上げる

全社告知の前に、稼働中のプロジェクトチーム 1 つとディールデスクグループ 1 つでパイロットを実施します。Opportunity ステージ変更時に Feed Tracking が読みやすい更新を出すこと、`All with access` と `Company only` の公開フラグが意図どおり動くこと、そしてメールダイジェスト既定値(**Every Post** ではなく **Daily Digest**)が受信箱の過負荷を防ぐことを確認してください。

## Chatter の承認、アナウンス、モバイル習慣を管理する

Chatter グループは雑談だけでなく日々の運用フローにも自然に組み込めます。**Group Announcements** を有効化すると、プロジェクトリードやサポートマネージャーが「土曜 02:00 UTC 計画 ERP メンテナンス」といった期限付き重要通知をフィード最上部へピン留めし、重要な連絡が流れてしまうのを防げます。

展開ウィンドウの選択や FAQ 文言の投票など、非同期の意思決定には返信メールを 20 通往復させる代わりに **Chatter Poll** を使います。**Salesforce Mobile App** 展開時には、訪問直後に車内や駐車場から Opportunity フィードへメモを音声入力し、`@mention` で即座に Solutions Engineer へ共有できる点を紹介してください。

四半期ごとの **Chatter ガバナンス監査** では 3 点を確認します。`Manage Unlisted Groups` 権限保持者がコンプライアンス観点で **Unlisted Group** を点検していること、退職者が Private グループ所有者から外れていること、そして重複する大型動画や資料で **File Storage** が逼迫していないことです。

## Chatter、メール、Case の使い分けマナーを定着させる

Chatter を第 2 の騒がしい受信箱にしないためには、明確な運用合意が欠かせません。1 ページの簡潔なコラボレーションガイドを公開し、用途ごとの正解ツールを示しましょう。

- **顧客対応の問い合わせや SLA チケット**: Entitlement、Escalation Rule、レポートが機能するよう、必ず **Case** で記録・返信する。
- **社内の商談戦略、経営承認の背景、素早いチーム共有**: **Opportunity** の Chatter フィードまたは範囲を絞った **Private Chatter Group** に投稿し、直接依頼は `@mention` を使う。
- **正式な外部ポリシー文書や版管理された契約書**: **Salesforce Files** に 1 回アップロードし、Chatter やメールでは安全なリンクを共有する。
- **明確な担当者と期限を持つアクション項目**: Home Page リマインダーと活動レポートに出るよう **Task** を作成する。

新入社員オンボーディングでこの 4 つの習慣を伝えるだけで、重複連絡が大幅に減り、検索可能な組織知識が Salesforce 内に蓄積されます。

半期ごとに部門マネージャーと短いレビューを開き、完了したローンチグループのアーカイブ、Private グループ所有者からの非アクティブユーザー削除、顧客有効化グループに現役外部パートナーのみが残っているかの確認を行ってください。

:::exam-lens Public、Private、Unlisted と共有境界を押さえる
試験では **Public**、**Private**、**Unlisted**、**Customer 有効化 Private** グループの比較が頻出します。**Unlisted** の管理には `Manage Unlisted Groups` が必要なこと、**Chatter Feed** が基盤の**レコード共有**に従うこと、**Feed Tracking** は **1 オブジェクト最大 20 項目**であること、そして **email digest** で通知疲れを防ぐことを覚えておきましょう。
:::
