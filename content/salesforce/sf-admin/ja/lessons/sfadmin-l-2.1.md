---
id: sfadmin-l-2.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: ja
title: "Object Manager でのオブジェクトと項目の設計"
summary: "標準/カスタムオブジェクトの選択、適切なデータ型、External ID、Global Value Set、および FLS とページレイアウトの違いを解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 構築チケット: Object Manager でカスタム Warranty レコードをモデリングする
サービス運用チームは現在、ハードウェア保証をスプレッドシートで管理しています。標準の Case は個別の障害対応しか記録できず、保証期間、シリアル番号、製品ティアといった契約本体を保持できないためです。Object Manager でカスタムオブジェクト `Warranty__c` を作成し、ERP 連携用の External ID やステータス用 Global Value Set など適切なデータ型を選び、Field-Level Security を意図通りに設定したうえで、標準の Account や Product データとの重複項目を作らないようにする必要があります。
:::

## 標準オブジェクトとカスタムオブジェクトの使い分け

Salesforce には `Account`、`Contact`、`Lead`、`Opportunity`、`Case`、`Campaign`、`Product2` などの**標準オブジェクト**が最初から備わっています。標準オブジェクトには Lead Conversion、Opportunity Stage、Case Assignment Rule、Campaign といったネイティブ機能が組み込まれています。業務プロセスが標準オブジェクトの本来の目的に合致するなら、必ず標準オブジェクトをカスタム項目で拡張し、標準の自動化とレポート機能を維持してください。

一方、独自のライフサイクル、所有者、レコード件数、共有要件を持つ別個の業務エンティティを表現するときに**カスタムオブジェクト**(API 名の末尾が `__c`、例: `Warranty__c`)を作成します。今回のケースでは、1 つの Account が異なる有効期限や関連 Case を持つ数十件のハードウェア保証を保有します。これらの項目を Account に置いてしまうと、古い保証が上書きされたり、`Warranty_1__c` や `Warranty_2__c` といったアンチパターンで画面が肥大化したりします。

Object Manager でカスタムオブジェクトを作成するときは、次の 4 つの設定を最初から意図的に決定します。

- **Record Name データ型**: ユーザーが人間可読なタイトルを入力するなら **Text**、`WRN-{0000}` のような連番 ID を保証したいなら **Auto Number** を選びます。
- **Allow Reports**: 新オブジェクトでレポートやダッシュボードを作成できるようにチェックを入れます。
- **Allow Activities**: 保証レコードに Task、Event、メールログを紐づけるならチェックを入れます。
- **Allow Search**: グローバル検索結果に表示させるためチェックを入れます(忘れるとデータが見当たらないという問い合わせになります)。

あわせて、アプリのナビゲーションバーから開けるよう **Custom Tab** をすぐに作るかどうかと、初期の **Organization-Wide Default** 共有モデル(業務要件で開放が必要になるまでは通常 `Private` または `Controlled by Parent`)も決めておきます。

## データ投入前に項目データ型を慎重に選ぶ

データ型を誤ると、後からつらいデータ移行が発生します。Text から Text Area のような変換は許可されますが、データ損失を伴う変換や、Apex、Flow、外部連携から参照された後に完全にブロックされる変換もあります。

| 項目の要件 | 推奨データ型 | 管理上の重要ポイント |
|---|---|---|
| ERP 保証キーによる一意な Upsert | `Text` + **External ID** + **Unique** | Salesforce の 18 桁 ID なしで Data Loader Upsert が可能になる |
| 複数オブジェクト間で共有するステータス一覧 | **Global Value Set** を使った `Picklist` | 1 箇所の更新で Warranty、Asset、Case の値を同期できる |
| 製品カテゴリに応じた保証期間 | **Dependent Picklist**(制御項目と連動項目) | 複雑な検証ルールなしで正しい組み合わせへ誘導できる |
| 期限切れまでの残日数の自動計算 | `Formula (Number)` | 読み取り専用で常に最新、ストレージ消費ゼロ、Flow を直接起動しない |
| 交換費用の金額 | `Currency` | 組織およびレコードの通貨書式とマルチ通貨換算に従う |
| 長文のトラブルシューティング履歴 | `Long Text Area` | レポートでのフィルターや多くの数式項目での参照は不可 |

構造化された日付、数値、選択リストに安易に `Text` 項目を使ってはいけません。`"Jan 5"`、`"01/05/26"`、`"Active "` のような表記ゆれが混入すると、並び替え、範囲フィルター、自動化条件がすべて破綻します。

## Field-Level Security、必須設定、Page Layout の違いを理解する

Salesforce は項目のアクセス権と必須制約を独立した複数の層で強制します。これらを混同すると、「Page Layout で項目を隠したのに、なぜ API から編集できるのか」という定番チケットが発生します。

- **Page Layout Required**: その特定のクラシック Page Layout から保存するとき**だけ**必須を強制します(API、Data Loader、Flow、別レイアウトには効きません)。
- **Universally Required**(項目定義自体の必須チェック): API、Data Loader、Apex、Flow を含む**あらゆる**入力経路で必須を強制します。本当に全レコードで永遠に存在しなければならないデータだけに使ってください。
- **Field-Level Security(FLS)**: Profile と Permission Set で設定し、UI、List View、レポート、API、検索の**すべての経路**で読み取り・編集可否を制御します。Page Layout 上で非表示にしても画面から消えるだけで、セキュリティ対策にはなりません。

## Field History Tracking と Schema Builder レビューを活用する

`Status__c`、`Expiration_Date__c`、`Coverage_Tier__c` など価値の高い項目について、1 オブジェクトあたり最大 20 項目まで **Field History Tracking** を有効にしましょう。誰がいつ値を変更し、変更前後が何だったかを監査人が確認できます。なお、履歴記録は有効化した時点から将来に向かってのみ保存され、過去分には遡りません。

設計レビューでは **Schema Builder**(Setup > Objects and Fields > Schema Builder)を使うと、Account、Warranty、Product、Case 間のリレーションを視覚的に把握できます。ただし実務上の注意点として、Schema Builder から直接作成した項目は Page Layout 配置や FLS 設定を自動では尋ねてこないため、作成後に Object Manager で必ず両方を確認してください。

:::warning カスタム項目の削除は 15 日間ゴミ箱に保持される
Object Manager から項目を削除すると、完全消去前に **Deleted Fields** へ 15 日間移動します(数式、Flow、Apex から参照されている場合は削除がブロックされます)。本番環境で項目を削除する前には、必ずデータのバックアップを出力し、Object Manager の **Where is this used?** で参照元がないことを確認してください。
:::

:::predict 管理者がサポート担当者に仕入原価を見せないため、Support Agent の **Page Layout** から `Internal_Cost__c` 項目を外しました。しかし担当者はレポートを作成して `Internal_Cost__c` 列を追加できてしまいました。なぜでしょうか。
Page Layout は画面上の配置だけを制御し、セキュリティ境界ではありません。レポート、List View、検索、API クエリを含めて `Internal_Cost__c` の閲覧を防ぐには、Profile または Permission Set の **Field-Level Security(FLS)** から **Read** アクセスを外す必要があります。
:::

## Sandbox でカスタムオブジェクトの準備完了を検証する

`Warranty__c` を Change Set にまとめる前に、API 名がチーム規約に合っていること、項目と一緒に **Global Value Set** も Change Set に含まれていること、Profile の複製ではなく専用 Permission Set で FLS を付与していること、**Allow Search** と **Allow Reports** が有効であること、そして廃止予定項目について **Where is this used?** が空であることを確認してください。標準ユーザーでテストレコードを作成し、グローバル検索と基本カスタムレポートの両方に現れることを確認して仕上げます。

## Picklist、Record Type、連動項目の衛生管理

複数の **Record Type** で既に利用されている Picklist 項目へ新しい値を追加するとき、Salesforce は**どの Record Type で新値を使えるようにするか**の確認を求めます。対象 Record Type のチェックを忘れると、該当ユーザーから「ドロップダウンに新しい選択肢が出てこない」というチケットが上がります。

同様に **Dependent Picklist** を運用する場合は、制御項目の設計を明快に保ち、値を追加・無効化するたびに依存マトリクスを点検します。不要になった選択リスト値は削除せず**無効化(deactivate)**して過去レコードの集計値を守るか、Setup の **Replace** を使って承認済みの有効値へ全レコードまとめて置換してください。

本番環境で新しいカスタム項目を作る前には、必ず 3 つのガバナンス質問に答えてください。同じ目的の標準項目が既に存在しないか、インデックス化や Data Loader Upsert(External ID)が必要か、そしてどの Permission Set に `Read` と `Edit` の FLS を付与するのか。この 3 点を最初に整理しておけば、Object Manager を長年にわたり清潔に保てます。

:::exam-lens FLS と Page Layout の違いおよび External ID を押さえる
試験では **Page Layout**(UI 上の利便性)と **FLS**(UI、レポート、API 全体での真のセキュリティ)の区別が頻出します。**External ID** 項目は Upsert とインデックス検索を高速化し、**Global Value Set** は複数オブジェクトで選択値を共有し、**Schema Builder** で項目作成すると FLS とレイアウトの自動案内が省略される点も覚えておいてください。
:::
