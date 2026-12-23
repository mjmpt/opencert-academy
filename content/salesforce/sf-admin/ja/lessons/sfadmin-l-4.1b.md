---
id: sfadmin-l-4.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-4.1]
lang: ja
title: "Case Feed、List View、および Console 生産性"
summary: "Case Feed フィルター、Quick Text、Quick Actions、Macros、Split View と Compact Layouts を解説します。"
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

:::brief 生産性チケット: Case Feed 内の定型返信を高速化する
パスワードリセットや配送状況確認を担当するエージェントが、毎日 50 回も同じ 4 文をメールへコピー＆ペーストしており、ときどき Case Status を `Waiting on Customer` に変え忘れたり送信記録を残し忘れたりしています。サポートリードから、**Quick Actions**、**Quick Text**、**Macros**、そして整理された **List View** で Service Console の **Case Feed** を整え、項目更新漏れゼロのまま 2 クリックで定型チケットを解決できるようにしてほしいと依頼されました。
:::

## Case Feed で Case 更新を効率化する

Lightning Experience では、**Case Feed** が 1 つの Case 上のあらゆるやり取りを時系列タイムラインに集約します。送受信メール、通話ログ、社内 Chatter 投稿、ステータス変更、テキスト更新が 1 画面にまとまるため、エージェントは 40 個の無関係な項目をスクロールせずに顧客との経緯を上から下まで把握できます。

エスカレーション通話中に素早く **Emails**、**Internal Posts**、**Call Logs** へ絞り込めるよう **Feed Filter** を活用してください。機密の社内デバッグメモを誤って外部顧客へ送らないよう、**社内 Chatter 投稿**と顧客向け **Email** アクションは明確に分離して運用します。

## Quick Actions、Quick Text、Macros を比較する

Service Cloud には管理者が宣言的に構成できる 3 つの補完的な生産性ツールがあります。適切なものを選ぶことで保守がシンプルになり定着率も高まります。

| 生産性ツール | 自動化する対象 | 代表的なサポート用途 | コード要否 |
|---|---|---|---|
| **Quick Text** | 差し込み項目付きの再利用テキストスニペット | 標準挨拶、返金ポリシー文、トラブル手順リンク | 不要 |
| **Quick Action** | 既定値入りの単一レコード作成/更新/メールボタン | 優先度と所有者を 1 クリック変更する「Tier 2 へエスカレーション」 | 不要 |
| **Macro** | Case Feed アクションをまたぐ複数手順の記録シーケンス | メールテンプレート送信 + Quick Text 挿入 + `Closed` 更新 + メモ記録 | 不要 |
| **Split View List View** | Console 左レールに常駐する Case Queue セレクター | 作業タブを失わず `My Open Priority Cases` を順次処理 | 不要 |

**Quick Text** は Email 作成画面、Chatter 投稿、Task、チャット内で利用でき、Case Number や Contact の名といった差し込み項目に対応します。各エージェントがバラバラな個人スニペットを持たないよう、フォルダで **Share Quick Text** を有効にして承認済み文面を中央管理しましょう。

**Macros** はさらに一歩進み、複数の UI 操作を 1 クリックに束ねます。たとえば `Close Resolved Password Reset` マクロなら、**Email** アクションを選んで `Password Reset Complete` テンプレートを差し込み、返信を送信(または確認のため一時停止)し、`Status` を `Closed` にして保存するまでを一気に実行できます。なお Macros を使うには Service Console の **Utility Bar** に **Macros** 項目を配置し、エージェントに適切な Macro フォルダ/CRUD 権限を付与する必要があります。

## Case List View とピン留めリストを統治する

Service Console 内の **Split View** では、エージェントがお気に入りの List View(例: `Tier 1 Billing Queue` や `My Open SLA Cases`)を左レールにピン留めできます。`T1_`、`T2_`、`Escalated_` のように明確な接頭辞を付けたチーム共有 List View を厳選して用意し、**Manage Public List Views** を制限して個人用の実験リストが公式 Queue を埋め尽くさないようにします。

あわせて Case の **Compact Layout** を慎重に設定し、Highlights Panel と Split View の各行で最も役立つ 4 つの識別子(`CaseNumber`、`Subject`、`Status`、`Priority` または `Account`)が一目で読めるようにしてください。適切な Compact Layout はピーク時間帯のクリック数を劇的に減らします。

## Case Feed の隣で Knowledge 検索を有効にする

組織で **Salesforce Knowledge** を利用している場合は、Service Console Record Page の右サイドバーへ **Knowledge** コンポーネントを配置します。Case の `Subject` に一致する公開済み Knowledge 記事を自動検索し、Case への記事リンク添付や、返信メール本文への記事内容の直接挿入が可能になります。

:::warning 展開前に Macro 権限と不可逆性をテストする
**不可逆マクロ(Irreversible Macro)**(`Send Email` や `Submit` を含むもの)は、エージェントに確認や取り消しの機会を与えずに即時実行されます。下書き保存だけのマクロとメールを実送信するマクロの違いを明確に教育し、誤って数百人の顧客へ一斉送信しないよう **Bulk Macro** の作成権限も厳しく絞ってください。
:::

:::predict エージェントが Service Console で新しく作られた **Macro** をクリックしたところ、`Status` 項目が `Waiting on Customer` に更新されない点を除いて成功しました。最も可能性の高い権限またはレイアウトのギャップは何ですか。
エージェントの Profile または Permission Set に `Case.Status` の **Edit** 権限(FLS)が欠けているか、Macro が参照している `Update Case` Quick Action が Case Page Layout / Lightning Record Page のパブリッシャーアクションに配置されていません。Macro は実行エージェントが利用可能な操作のみを実行します。
:::

## 実際のエージェント計測を伴って Console 生産性機能を展開する

新しい Quick Text フォルダと Macros を全社公開する前に、Sandbox で現場エージェント 2 名とともに現実的な Case 10 件を処理するパイロットを行います。削減クリック数を計測し、社内 Chatter メモが顧客メールへ漏れないこと、Split View の Queue リストが期待どおりの Case を返すこと、差し込み項目の不足がないことを確認します。承認済み Macro 名はチームのオンボーディングガイドへ明記してください。

## Service Console のサブタブルールとキーボード効率を整える

大量処理のサポートチームでは、1 Case あたり数秒の短縮が大きな効果を生みます。**Lightning App Builder** と **App Manager** で、通話中の不要なクリックを減らす 3 つの調整を行いましょう。

- **ナビゲーションルール**: `Case` を親 `Account` の **subtab** として開くよう設定し、複数の関連インシデントを扱いながらも顧客契約のコンテキストをプライマリタブに常に残します。
- **Related Record コンポーネント**: Case ページ左サイドバーに主要な `Account` と `Contact` 項目を配置し、タブを切り替えずに VIP ティア確認や電話番号更新ができるようにします。
- **カスタム Feed Filter**: `Customer Facing Only` や `Internal Escalation Notes` など役割別フィルターを作成し、複雑なチケットを引き継ぐエージェントが 10 秒で重要経緯を把握できるようにします。

複数のサポート Queue で共有する **Macros** は、**Macro Folders**(`Tier 1 Billing`、`Tier 2 Technical`)へ整理し、現場エージェントには `Viewer` 権限、チームリードと管理者にのみ `Editor` / `Manager` 権限を付与します。月次で `MacroUsage` レポート(有効時)を確認し、古いテンプレートを廃止して **Flow Builder** でさらに自動化すべき定型クリックを見つけましょう。

## Case Feed ガバナンスと権限境界を見直す

サポートセンターの拡大に伴い、誰が **Quick Text**、**Quick Actions**、**Macros** を作成できるか標準化します。現場 Tier 1 エージェントには承認済み共有フォルダへの閲覧・実行権限のみを付与し、法務的に適合した一貫した文面を全チャネルで維持します。Tier 2 チームリードと Support Operations 管理者には、新製品リリースや障害時に素早く文面を更新できるよう `Edit` と `Share` 権限を与えます。返信メール送信と Case クローズを同時に行うような **不可逆マクロ** は、必ず Sandbox のテスト用メールアドレスで検証してから全現場へ共有してください。最後に、四半期ごとに **Split View** の既定 List View と **Compact Layout** を点検し、通話中に Priority、Status、Account を探して無駄なクリックが生じないようにします。

:::exam-lens Quick Text、Quick Action、Macro を明確に区別する
試験シナリオでは、**Quick Text** が差し込み項目付きの再利用スニペット挿入、**Quick Action** が単一アクションの事前入力または作成/更新、**Macro** が複数 Feed/項目操作の 1 クリック連鎖(Console アプリの **Utility Bar** が必須)、そして **不可逆マクロ**(メール送信など)に特別な注意と権限管理が必要である点が繰り返し問われます。
:::
