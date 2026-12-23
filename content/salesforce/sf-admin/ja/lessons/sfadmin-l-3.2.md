---
id: sfadmin-l-3.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: ja
title: "マーケティング向け Campaign と Lead 管理"
summary: "Web-to-Lead、Lead Assignment Rule、Queue、Campaign、Campaign Member Status、Marketing User 設定を解説します。"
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

:::brief マーケティングチケット: Web リードの割り当てとキャンペーン ROI の計測
マーケティング部門が埋め込み Web フォームから 1,500 件の登録を見込む Q3 ウェビナーキャンペーンを開始します。これまでリードは誰も監視していない 1 つの受信箱に届き、重複登録が地域営業間で混乱を招き、どのウェビナーが実際の成約売上を生んだのか把握できていませんでした。**Web-to-Lead**、**Lead Assignment Rule** とフォールバック用 **Lead Queue**、そしてカスタム **Campaign Member Status** を持つ **Campaign** を設定し、営業とマーケティングが 1 つの清潔なファネルを共有できるようにする必要があります。
:::

## Lead を系統的に獲得して割り当てる

**Lead** は、まだ本物の営業商談として精査されていない見込み客や問い合わせ(ウェビナー参加者や展示会の名刺スキャンなど)を表します。未精査の Lead を適格済みの Account、Contact、Opportunity から分離しておくことで、中核の顧客データベースを清潔に保てます。

自社サイトから直接問い合わせを取り込むには、**Web-to-Lead**(Setup > Feature Settings > Marketing > Web-to-Lead)で HTML フォームを生成します。収集する項目を選び、フォールバック作成コンテキストとなる **Default Lead Creator** を指定し、必要に応じてスパム対策の reCAPTCHA と完了後の戻り先 URL を設定します。日次制限にも注意してください。標準の Web-to-Lead が取り込める上限は **24 時間あたり 500 リード**です(超過分は Default Lead Creator 宛て通知にキューイングされるため、大型ローンチ前には上限緩和申請が可能です)。

| 割り当てコンポーネント | 役割 | 管理上の重要ルール |
|---|---|---|
| **Lead Assignment Rule** | 順序付き条件に基づき受信 Lead を User または **Queue** へ割り当て | 同時に **Active** にできるのは **1 つのルールだけ** |
| **Lead Queue** | 未所有の地域/インバウンド Lead を置く共有バケット | メンバーが取得可能。休暇中の特定担当者への滞留を防ぐ |
| **Auto-Response Rule** | Email Template を使って確認メールを自動送信 | 上から順に評価し、**最初**に一致したエントリで停止 |
| **Default Lead Owner** | どの割り当て条件にも一致しない場合の安全網所有者 | 必ず**アクティブ**な User または Queue にする |

**同時に有効化できる Lead Assignment Rule は 1 つだけ**であるため、3 つの地域ルールを別々に有効化しようとするのではなく、1 つのルール内に順序付きエントリ(1、2、3...)として地域別・製品ライン別の条件を統合してください。Salesforce は上から順に評価し、**最初**に一致したエントリで処理を止めます。

## Campaign と Member Status でマーケティング施策をモデル化する

**Campaign** はアウトバウンド/インバウンドのマーケティング施策(ウェビナー、メール配信、展示会、リスティング広告など)を、開始・終了日、予算、実績コスト、見込み売上とともに追跡します。Campaign に紐づく人物は **Campaign Member** として記録され、**Lead と Contact の両方**を含められます。

標準の Campaign Member Status は既定で `Sent` と `Responded` です。イベントに合わせて値を調整し(例: `Invited`、`Registered`、`Attended`、`No Show`)、どのステータスを **Responded** とみなすか明示することで、欠席した登録者まで反応率に混ざるのを防ぎ、マーケティングダッシュボードの精度を高めます。

Campaign Member を運用する際、マーケティング運用チームのユーザーレコードで **Marketing User** チェックボックスがオンになっていることを確認してください(Profile/Permission Set の Campaign CRUD 権限とは別要件です)。このライセンス機能チェックが外れていると、`Edit` 権限を持っていても Campaign 作成やメンバーインポート、管理ウィザードを使えません。

:::warning Campaign 管理者には Marketing User チェックボックスを忘れない
よくあるヘルプデスクチケットが「Profile で Campaign の Read/Create/Edit を持っているのに、新規 Campaign 作成やメンバーインポートができない」です。User 詳細ページの **Marketing User** チェックボックスを直接確認してください。
:::

## Lead 割り当てと Campaign 追跡を連携させる

Q3 ウェビナー公開時は、Web-to-Lead フォームに隠し項目の `Campaign_ID`(または Flow ルックアップ)を含め、すべての登録が Salesforce 内に Lead **かつ** `Registered` ステータスの Campaign Member として同時に作成されるようにします。Lead Assignment Rule が Lead を `EMEA Inbound Queue` へ振り分ければ、地域 SDR が有望参加者を Queue から拾える一方、マーケティングは Campaign レコード上で登録者数の増加をリアルタイムに確認できます。

:::predict ある企業が `EMEA_Routing` と `APAC_Routing` という 2 つの Lead Assignment Rule を作成しました。管理者が `EMEA_Routing` 設定後に `APAC_Routing` を有効化したところ、直後から欧州の Web リードが EMEA 担当ではなく Default Lead Owner へ落ち始めました。なぜでしょうか。
Salesforce 組織で同時に有効にできる **Lead Assignment Rule は 1 つだけ**です。`APAC_Routing` を有効化したことで `EMEA_Routing` が自動的に無効化されました。両地域を 1 つの有効な Lead Assignment Rule 内の順序付きエントリに統合してください。
:::

## 公開日前に Web-to-Lead を一気通貫でテストする

マーケティング部門がウェビナーのランディングページを公開する前に、Sandbox で Web-to-Lead フォームをテストします(テスト中は Sandbox 固有の `oid` と送信先 URL を使用します)。EMEA 条件に一致するリード、APAC 条件に一致するリード、そして意図的に未一致としたフォールバック確認用リードの 3 件を送信し、Auto-Response 確認メール到着、Campaign Member Status が `Registered` であること、Queue メンバーへの通知メール到達を検証してください。

## Web-to-Lead のスパムと重複ノイズを防ぐ

公開 Web-to-Lead フォームはインターネットに露出しているため、自動化スパムボットの標的になりやすいポイントです。公開ページへ埋め込む前に必ず Setup > Web-to-Lead で **reCAPTCHA v2** を有効にし、怪しいドメインや空欄会社名の急増がないか日次 **Lead Creation** レポートで監視します。

また **Lead Assignment Rule** には適切な **Queue 通知** とインバウンド向け **Duplicate Rule**(あいまい一致で正規見込み客を無言破棄しないよう `Block` ではなく `Allow + Report` を推奨)を組み合わせます。正規の顧客問い合わせが厳しすぎるカスタム Validation Rule に引っかかると、Salesforce は挿入を拒否して **Default Lead Creator** へ失敗データをメール通知します。公開後やサイト改修後はその受信箱を定期的に確認してください。

## Campaign と Lead Assignment の公開前チェックリスト

大型ウェビナー、展示会、季節プロモーションの前には、Marketing Ops と一緒に次の 5 項目を点検します。

1. **Campaign** が `Active` であり、必要に応じて **Parent Campaign** 階層へ紐づけられ、カスタム **Campaign Member Status**(`Registered`、`Attended`、`No Show`)と `Responded` フラグが正確であること。
2. **Web-to-Lead** HTML フォームが本番の `oid` を指し、**reCAPTCHA** を含み、すべてのカスタム入力項目 API 名が正確に一致していること。
3. 唯一の有効な **Lead Assignment Rule** に新キャンペーンまたは地域向けの順序付きエントリがあり、フォールバックの **Default Lead Owner** が有効なユーザーまたは監視中の **Lead Queue** であること。
4. すべてのマーケティング担当者の User レコードで **Marketing User** チェックボックスと Campaign CRUD 権限が有効であること。
5. 明らかにテストとわかるリード(`TEST_Delete_Me`)を 1 件送信し、正しい Queue、Auto-Response メール、Campaign Member レコードへの反映を確認後、外部公開前に削除すること。

:::exam-lens 単一有効ルール制限と Marketing User チェックボックスを押さえる
試験では、同時に **1 つだけ有効**にできる Lead Assignment Rule(および Auto-Response Rule)、上から順のファーストマッチ評価、共有インバウンド所有のための **Queue**、Web-to-Lead の既定上限 **500 リード/日**、Lead と Contact の両方を受け入れる **Campaign Member**、そして User レコードの **Marketing User** チェックボックスが問われます。
:::
