---
id: sfadmin-l-4.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.1]
lang: ja
title: "サポートチーム向け Case と Service Console"
summary: "Email-to-Case、Web-to-Case、Case Assignment/Escalation Rules、Queues、Lightning Service Console を解説します。"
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

:::brief サポート運用チケット: 顧客メールを Service Console 内の Case へ取り込む
カスタマーサポートチームが共有 Outlook メールボックスで製品問い合わせを処理しているため、二重返信、緊急チケットの見落とし、エージェント負荷の不透明さが発生しています。経営陣から、**Email-to-Case** と **Web-to-Case** を展開し、**Case Assignment Rule** と **Support Queue** を構成し、滞留する高優先度 Case 向けの **Escalation Rule** を作成して、エージェント業務を **Lightning Service Console** 上へ統合するよう依頼されました。
:::

## インバウンドチャネルを自動で追跡可能な Case に変換する

Service Cloud では、**Case** が顧客の質問、不具合報告、障害を初回連絡から解決まで追跡する中核レコードです。2 つの宣言的取り込みチャネルにより手作業の起票をなくせます。

- **On-Demand Email-to-Case**: Salesforce が専用転送メールアドレスを生成し、`support@company.com` からの転送メールを自動的に Case 化します。メールスレッドと添付ファイルも紐づき、メールアドレスで一致する Contact へ自動リンクされます。ファイアウォール内へエージェントを入れる必要なくクラウドだけで完結します(添付サイズ制限に注意してください)。
- **Web-to-Case**: 自社サイトやポータル用の HTML フォームを生成し、Salesforce 内に直接 Case を作成します(既定上限: **24 時間あたり 5,000 Case**、超過分は確認用にキューイング)。

| Service Cloud ルール | 役割 | 試験上の重要挙動 |
|---|---|---|
| **Support Process** | Record Type ごとに使える `Case.Status` 値を定義 | Case Record Type に紐づく(Opportunity の Sales Process と同様) |
| **Case Assignment Rule** | 新規 Case を User または **Queue** へ割り当て | 同時に **Active** にできるのは **1 ルールのみ**、最初の一致が採用 |
| **Auto-Response Rule** | Web/Email からの Case 作成時に即時受領メールを送信 | 同時に **Active** にできるのは **1 ルールのみ**、最初の一致で停止 |
| **Escalation Rule** | しきい値を超えて滞留した Case を自動再割り当て・通知 | **Business Hours** に基づき経過時間を正確に計算 |
| **Case Teams** | 重要 Case で追加の専門家へ協働アクセスを付与 | Case 所有者を超えた加算的共有 |

## Queue と Escalation Rule で業務をルーティングする

エージェントのスキルに合わせて **Case Queue**(例: `Tier 1 Billing`、`Tier 2 Technical`、`Critical Outages`)を作成します。Case を Queue へ割り当てておけば全 Queue メンバーから見えるため、特定の担当者が昼休みや休暇に入っても顧客を待たせません。

**Escalation Rule**(Setup > Feature Settings > Service > Escalation Rules)には明確な経過時間しきい値を設定します。たとえば `Priority = High` かつ `Status` が `Closed` でないまま **4 営業時間**経過したら、`Tier 2 Technical` Queue へ再割り当てして Support Manager へアラートメールを送る設定にします。金曜夕方のチケットが土曜深夜 1 時に不当にエスカレーションされないよう、必ず **Business Hours** と **Holidays** に紐づけてください。

## エージェントが Lightning Service Console を好む理由

**Standard Navigation** アプリでは 1 レコードごとに 1 ブラウザタブが開くため、サポート担当者は通話中に 20 枚のタブを行き来することになります。**Lightning Service Console** は **split view**、**primary workspace tab**、および **subtab** を備えた **Console Navigation** を採用し、1 つの Account をプライマリタブに開いたまま関連する 3 件の Case や Asset を配下のサブタブとして整然と扱えます。

さらに Console 下端には常駐の **Utility Bar** を配置でき、**Softphone(CTI)**、**Omni-Channel**、**Macros**、**Notes**、**History** といったツールへ顧客レコードを離れずにワンクリックでアクセスできます。

:::warning Case Assignment Rule はチェックまたは自動トリガー時のみ実行される
エージェントが Lightning Experience 内で手動で Case を作成する場合、**Assign using active assignment rule** チェックボックスがルール実行の有無を決めます(Page Layout プロパティで既定オンや非表示にできます)。Web-to-Case と Email-to-Case では、明示的に上書きしない限り有効な割り当てルールが自動適用されます。
:::

:::predict サポートチームが `Priority = High` の Case を **2 時間**後にエスカレーションする設定にしました。高優先度 Case が金曜 16:30 に到着し、Business Hours は金曜 17:00 終了、月曜 09:00 再開です。Business Hours を尊重する場合、Case はいつエスカレーションされますか。
**月曜日の午前 10:30** にエスカレーションされます。金曜午後に 30 分(16:30 から 17:00)進み、週末は一時停止し、月曜朝に残りの 90 分(09:00 から 10:30)を積算します。
:::

## Sandbox でサポートデスクの流れ全体を検証する

顧客メールを本番転送する前に、Sandbox で取り込み経路全体を確認します。既存 Contact を模擬した Email-to-Case メールを 1 通送信し、`Priority = High` の Web-to-Case フォームを 1 件提出し、両方が意図した Queue へ届いて Auto-Response が発火すること、**Lightning Service Console** で標準サポート担当として開いた際に Utility Bar ツールが正しく読み込まれることを検証してください。

## Email-to-Case スレッディング、自動応答、サポート時間を管理する

**On-Demand Email-to-Case** を本番の DNS 転送ルールへ切り替える前に、2 つの運用詳細を確認します。第 1 に **Case Threading**(`Ref` トークンまたはメッセージヘッダーによる最新の Lightning Email Threading)を構成し、顧客からの返信が毎回新規 Case にならず**既存の** Case レコードへ正しく追記されるようにします。第 2 に自動の不在応答メールや社内メーリングリストが **Auto-Response Rule** を発火させないよう除外します(さもないと顧客の自動応答と無限ループします)。

1 つの組織で複数地域(`AMER`、`EMEA`、`APAC`)のサポート拠点を運用する場合、`Case.Status` のワークフロー自体が異なる場合(例: ハードウェアサポート専用の `RMA Pending`)だけ別々の **Support Process** を作成します。それ以外は 1 つの簡潔な Support Process を共有し、ルーティングの違いは **Case Assignment Rule** と **Queue** で表現してください。

手動の Queue ピッキングを超える規模へ成長したら、**Lightning Service Console** に **Omni-Channel** ルーティングを組み合わせます。Omni-Channel はエージェントのオンライン **Presence Status** と **Capacity**(例: 最大チャット 5 件、Case 10 件)を監視し、対応可能なスキル保持者へ直接業務をプッシュすることで簡単なチケットのつまみ食いを防ぎます。

定期的に **Setup > Support Settings** の **Automated Case User** も点検し、自動エスカレーション更新やシステム Case コメントが正しく記録されるよう、アクティブな連携アカウントまたは管理者ペルソナを指していることを確かめてください。

## 本番稼働前に Support Cloud Sandbox テストマトリクスを実行する

実際の顧客メールを Salesforce へ流す前に、全優先度とエッジケースを網羅したテストマトリクスを Sandbox で実行します。

- **Email-to-Case 経由の通常問い合わせ**: 一致する Contact に紐づく新規 Case が作成され、有効な **Auto-Response Rule** が発火し、既定 Queue へ届くこと。
- **既存 Case への返信**: **Case Threading** により重複チケットを生まず既存 Case へ追記されること。
- **高優先度の Web-to-Case 提出**: **Case Assignment Rule** で Tier 2 または Critical Outages Queue へ割り当てられ、**Business Hours** に従って **Escalation Rule** タイマーが始まること。
- **週末・祝日到着**: 設定された **Holidays** の間はタイマーが停止し、翌営業日朝に再開すること。
- **Lightning Service Console での手動作成**: 電話受付時などに **Assign using active assignment rule** チェックボックスが期待どおり動作すること。

有効な Case Queue メンバー一覧、Escalation Rule しきい値、Email-to-Case ルーティングアドレスを簡潔なサポート運用ランブックへ記録し、大規模な組織改編後にも見直して緊急インシデントが未監視 Queue や退職リーダーへ飛ばないよう防いでください。

:::exam-lens Web-to-Case 上限、Queue、単一有効ルールを押さえる
試験では **Web-to-Case** の既定上限が **5,000 Case/日**であること、**Case Assignment** と **Auto-Response** がそれぞれ**同時に 1 ルールのみ有効**(ファーストマッチ)であること、**Support Process** が Case `Status` 選択リスト値を制御すること、そして **Console Navigation** が高速サポート向けにワークスペースタブとサブタブを使うことが問われます。
:::
