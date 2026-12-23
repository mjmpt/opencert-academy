---
id: sfadmin-l-1.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.1]
lang: ja
title: "会社情報、Locale、通貨、会計年度の設定"
summary: "すべてのユーザーが統一された組織全体の値を参照できるよう、会社情報、Locale と言語、通貨、会計年度、検索設定を構成します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更チケット: 四半期決算時の通貨不一致と会計期間のずれ
四半期決算のタイミングで、財務部門から複数の問題が報告されました。パイプラインレポートでユーロと米ドルが単純合算されている、Opportunity の完了予定日が誤った会計四半期に集計されている、さらにフランクフルトの新規子会社に既定で米国形式の日付と英語ラベルが表示されています。承認されたメンテナンスウィンドウは 2 時間です。Setup を変更する前に、組織全体の会社情報と個人ユーザー設定を切り分け、通貨換算への影響を確認し、会計年度定義を検証し、実レコードを変更せず標準ユーザーセッションで結果を確認してください。
:::

## 会社情報とユーザー設定を切り分ける

Salesforce の Setup 変更で最も多いミスは、組織レイヤーとユーザーレイヤーを混同することです。会社情報(Setup > Company Settings > Company Information)は、組織名、主連絡先、所在地、組織 ID、ストレージ使用量、ライセンス数、既定の Locale、既定の言語、既定のタイムゾーン、および法人通貨といった組織全体の事実を保持します。会社情報を変更すると、新規作成ユーザーの既定値と組織基準が変わります。

個々のユーザーレコードには、Locale、言語、タイムゾーンの個人オーバーライドが保存されます。Locale は日付、時刻、住所、数値の表示形式(`12/05/2026` と `05/12/2026`、`1,250.50` と `1.250,50` など)を制御します。言語は標準ボタンやタブ、Setup メニュー、翻訳ラベルのテキストを切り替えます。タイムゾーンはデータベース内の UTC 時刻を変更せず、`CreatedDate` やカレンダー予定の表示時刻だけをシフトさせます。

| 設定レイヤー | Setup の管理場所 | 影響範囲 | よくあるチケット症状 |
|---|---|---|---|
| **組織の既定 Locale** | Company Information | 新規ユーザー(個人設定がない場合) | 新規拠点チーム全員の日付形式が初回ログインから誤っている |
| **ユーザー Locale** | ユーザー詳細レコード(My Settings) | 1 人のユーザー | 1 人の営業担当が `03/04/2026` を誤読する |
| **組織の既定言語** | Company Information | 個人オーバーライドのない新規ユーザー | 新規子会社がプロビジョニング後にドイツ語 UI を期待 |
| **法人通貨** | Company Information / Manage Currencies | レポート換算の基準通貨 | 財務が EMEA と米国のパイプラインを単一合計で比較 |
| **ユーザー通貨** | ユーザー詳細レコード(マルチ通貨組織) | 新規レコードの既定通貨 | 担当者が EUR ではなく USD で Quote を作成 |
| **会計年度** | Fiscal Year 設定 | すべての会計レポート、予測、ダッシュボード | 日次完了日は正しいが Q1 と Q2 の合計がずれる |

表示形式に関するチケットを受けたときは、最初に「全員に起きているか、1 人だけか」を確認してください。1 人ならユーザーレコード、新規拠点全体なら Company Information の既定値とプロビジョニング手順が原因です。

## 単一通貨とマルチ通貨を安全に構成する

単一通貨組織では、Company Information の Locale がすべての通貨項目の記号と小数形式を暗黙に決めます。全レコードが同じ通貨単位のため換算は発生しません。

ユーロ、ポンド、ドルなど複数通貨で取引する場合は、**Multiple Currencies**(および必要に応じて日付付き換算レート用の **Advanced Currency Management**)を有効にします。有効化すると通貨項目を持つ標準/カスタムオブジェクトに `CurrencyIsoCode` 項目が追加され、レコードごとに通貨を選択してレポートやリストビューで法人通貨(および個人通貨)へ換算できるようになります。

Multiple Currencies の有効化は**不可逆な設計判断**として扱ってください。本番で一度有効化すると、単一通貨へ簡単に戻すトグルは提供されません。Setup で有効化する前に、財務部門の書面承認を取得し、Full Copy Sandbox で検証し、外部連携が `CurrencyIsoCode` を正しく投入するか、下流の BI 出力が換算前後のどちらを使うかを確認してください。

月次換算レートの更新には、過去全 Opportunity に遡及適用される静的換算レートと、Opportunity および Opportunity Product に期間別のレートを固定する **Advanced Currency Management**(日付付き換算レート)を使い分けます。日付付き換算レートは Opportunity 系レポートに適用され、カスタムオブジェクトや Account には直接適用されない点に注意してください。

## レポート作成前に標準/カスタム会計年度を定義する

会計年度設定は、予測、Opportunity レポート、ダッシュボードの日付フィルターが四半期や年度をどう区切るかを決めます。Salesforce には 2 つのモデルがあります。

- **Standard Fiscal Year**: グレゴリオ暦(12 か月、各 3 か月×4 四半期)に従い、開始月(例: 小売業なら 2 月 1 日)と年度表記(開始年/終了年)を選択します。
- **Custom Fiscal Year**: 4-4-5、4-5-4、13 期間カレンダーなど、四半期が暦月と一致しない会計体系に対応します。

Custom Fiscal Year の有効化も不可逆です。一度有効化すると Standard Fiscal Year へ戻せず、ユーザーが予測や完了処理を行う前に将来の会計年度を先回りして定義しておく必要があります。経営ダッシュボードやテリトリー割当の前に必ず財務部門と合意してください。

:::warning 会計年度設定の変更は過去レポートの集計期間を書き換える
会計年度の開始月変更やカスタム会計モデルへの移行は、既存 Opportunity レポートや予測の期間グループを直ちに再計算します。本番変更の前に Sandbox で Q1〜Q4 の基準合計をエクスポートして保存してください。
:::

## Business Hours と Holidays を合わせて監査する

Locale、通貨、会計年度と並び、Company Settings には **Business Hours** と **Holidays** があります。サポート部門は Case エスカレーションタイマー、Entitlement Milestone、滞留時間計算でこれらを参照します。たとえばフランクフルト子会社に中央ヨーロッパ時間の営業時間と現地祝日を設定すれば、現地の祝日に届いたケースが誤って SLA 違反になることを防げます。

各拠点の営業時間スケジュールにタイムゾーン、稼働日、適用祝日リストを文書化し、明示的なオーバーライドがない場合に適用される既定の Business Hours を明確にしてください。

:::predict ロンドンの営業担当が個人 Locale を `English (United States)` から `English (United Kingdom)` に変更しました。Opportunity に保存されている `CloseDate` や金額の値は変わりますか。
いいえ。Locale は UI 上の日付、時刻、数値の表示形式を制御するだけです。データベースに保存された日付や金額自体は変更されず、通貨換算も発生しません。
:::

## 標準ユーザーセッションで変更を検証する

Sandbox で設定を変更した後、System Administrator 画面だけでチケットを閉じないでください。フランクフルト子会社の標準ユーザーとしてログインし、次の 4 点を確認します。

1. 新規 Opportunity で想定した通貨コードを選べ、サマリーレポートで法人通貨へ正しく換算される。
2. 日付項目が組織既定値ではなくユーザー Locale 形式で表示される。
3. `Fiscal Period` でグループ化したレポートが、四半期境界日のサンプルを財務承認済みの四半期へ集計する。
4. 変更前の既存レコード合計がエクスポートした事前基準値と一致する。

本番適用スケジュールを組む前に、変更前後の Setup 値、Sandbox テストユーザー名、タイムスタンプ付きレポート出力をチケットに添付してください。

:::exam-lens 組織全体の既定値と個人オーバーライドを切り分ける
試験では、1 ユーザーの表示不整合と地域全体のセットアップ不整合がよく混在して出題されます。個人の Locale、言語、タイムゾーン、通貨はユーザーレコード側が優先され、Company Information は新規ユーザーの既定値と組織基準を持ちます。Multiple Currencies と Custom Fiscal Years の有効化は不可逆であることを覚えてください。
:::
