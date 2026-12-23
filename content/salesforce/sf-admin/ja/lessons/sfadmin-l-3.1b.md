---
id: sfadmin-l-3.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.1]
lang: ja
title: "Opportunity Product、Quote、および営業生産性"
summary: "Product、Standard/Custom Price Book、Quote Syncing、マルチ通貨価格表、Product Schedules を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief イネーブルメントチケット: グローバル商談向けに Quote、Price Book、Product を標準化する
営業担当者が現在、別々のスプレッドシートで見積書を作成しているため、SKU の不一致、未承認の値引き、Salesforce Opportunity 上での製品明細合計の欠損が頻発しています。財務ディレクターから、**Product**、**Price Book**(Standard 1 つと地域別 USD / EUR)、**Opportunity Product**、および **Quote**(Opportunity への Quote Syncing 付き)を設定し、さらに **Schedule** や **Big Deal Alert** が契約送付前の価格レビューにどう役立つか明確にするよう依頼されました。
:::

## Product、Price Book、Price Book Entry のつながり

Salesforce 内で明細ベースの販売を行うには、次の 3 つの関連オブジェクトを理解する必要があります。

1. **Product(`Product2`)**: マスターカタログ項目(例: `Enterprise Platform Subscription`、`Onboarding Workshop`)。名前、Product Code(SKU)、Product Family、有効状態を保持します。
2. **Price Book(`Pricebook2`)**: 製品の価格表です。すべての組織には既定定価を持つ **Standard Price Book が必ず 1 つ**存在し、地域、顧客ティア、パートナー割引ごとに **Custom Price Book**(例: `EMEA Partner Price Book`)を作成できます。
3. **Price Book Entry(`PricebookEntry`)**: 1 つの **Product** と 1 つの **Price Book** を特定の **List Price**(マルチ通貨組織では特定の **Currency**)で結びつける中間レコードです。

価格設定には絶対に外せない基本ルールがあります。**Product は Custom Price Book に追加する前に、必ず Standard Price Book 内で有効な Entry を持っていなければならない**という点です。営業担当が Quote 作成時に新 SKU を見つけられないときは、次の 3 点を順に確認してください。Product が `Active` か、Standard Price Book に該当通貨の有効な Entry があるか、そして Opportunity で選択した Custom Price Book に該当通貨の有効な Entry があるかです。

| オブジェクト | 役割 | 管理上の重要制約 |
|---|---|---|
| **Product(`Product2`)** | マスターカタログ項目(SKU、Family、説明) | 過去レコード保護のため、廃止 SKU は削除せず無効化する |
| **Standard Price Book** | 全製品の基準定価リスト | 最初に存在し、有効な Entry を持つ必要がある |
| **Custom Price Book** | 地域別・ティア別・パートナー別の価格表 | 1 つの Opportunity が参照できる Price Book は**同時に 1 つだけ** |
| **Opportunity Product(`OpportunityLineItem`)** | 商談の明細行(数量、販売価格、割引) | 追加されると Opportunity `Amount` を自動で駆動する |
| **Quote & Quote Line Items** | Opportunity に紐づく正式な顧客見積書 | Quote を **Syncing** すると Opportunity Product と `Amount` を上書き |

## Opportunity Product で一貫した価格管理を強制する

営業担当が Opportunity で Price Book を選択し **Opportunity Product** を追加すると、Salesforce は Opportunity の `Amount` 項目を明細行の合計(販売価格 × 数量、割引反映後)へロックします。営業担当は明細と矛盾する適当な総額を `Amount` へ直接手入力できなくなります。

商談途中で Price Book を切り替える際の厳しい制限にも注意してください。既に Opportunity Product が存在する Opportunity で Price Book を変更すると、**その商談の既存 Opportunity Product がすべて削除されます**。明細を作り始める前に、まず正しい地域またはパートナーの Price Book を選ぶよう営業チームへ徹底してください。

## Quote と Quote Syncing を清潔に設定する

Setup > Feature Settings > Sales > Quotes > Quote Settings で **Quotes** を有効化すると、1 つの Opportunity の配下に複数バージョンの見積案(例: `1-Year Standard`、`3-Year Discounted`、`Optional Add-On Bundle`)を作成できます。各 Quote は Opportunity の Price Book と明細行を引き継ぎ、コードなしでカスタマイズ可能な **Quote Template**(ロゴ、列、契約条件、署名欄)から顧客送付用 PDF を直接生成できます。

交渉中に 1 つの Opportunity が 3 件の下書き Quote を抱えることは珍しくありませんが、同時に **Syncing** できるのは **1 つの Quote だけ**です。**Start Sync** をクリックするとその Quote の明細と合計が Opportunity にコピーされ、停止または別 Quote へ切り替えるまで双方向同期が維持されます。これにより経営陣のパイプラインフォーキャストは常に最新交渉案と一致します。

## 任意の拡張機能: Product Schedule と Big Deal Alert

標準の Sales Cloud 機能のうち、カスタムコードなしで企業のよくある見積課題を解く機能が 2 つあります。

- **Product Schedule**(Quantity Schedule / Revenue Schedule): 長期複数月契約を、段階的な収益認識スケジュールや分割納品予定へ分解します。
- **Big Deal Alert**: Opportunity が設定した `Amount` と `Probability` のしきい値(例: `Amount >= 250,000` かつ `Probability >= 70%`)を超えたとき、営業責任者へ自動でメール通知します。

:::warning 過去の Opportunity に載っている Product を削除してはいけない
過去のクローズ商談から参照されている Product や Price Book Entry を削除すると、履歴レポートが壊れたりプラットフォーム側でブロックされたりします。廃止された SKU は必ず **deactivate(無効化)**し、新規商談での選択を防ぎつつ過去実績を正確に保ってください。
:::

:::predict 営業担当が `EUR` 通貨で新しい Opportunity を作成し、`EMEA Custom Price Book` を選んで新 SKU `PRO-2026` を追加しようとしました。`PRO-2026` は Active なのに検索結果が 0 件です。最も可能性の高い欠落レコードは何ですか。
`PRO-2026` が **Standard Price Book** 内に `EUR` の有効な **Price Book Entry** を持っていないか、`EMEA Custom Price Book` 内に `EUR` の有効な Entry として追加されていないかのどちらかです。一致する通貨で両方の Entry が必須です。
:::

## Quote 展開前にカタログの健全性を監査する

Sandbox で標準営業担当として見積サイクル全体を通してテストします。地域 Price Book を選び、Opportunity Product を 2 つ追加し、競合する 2 つの Quote バージョンを作り、Quote Template で PDF を生成し、Quote B を同期して Opportunity の `Amount` が自動更新されることと、無効化済み SKU が選択画面から消えていることを確認してください。Quote の共有設定(既定は Controlled by Parent)が Opportunity と一致し、権限ある商談チームだけが交渉価格を閲覧できることも確かめます。

## マルチ通貨 Price Book と見積承認を扱う

**Multiple Currencies** が有効なグローバル組織では、すべての `PricebookEntry` が **単一通貨**(`USD`、`EUR`、`GBP` など)に属します。`EMEA Custom Price Book` に `USD` Entry を追加しても `EUR` Entry が自動作成されるわけではありません。財務部門がグローバル新 SKU を発売するたびに、まず**すべての有効通貨**で Standard Price Book Entry を登録してから、対応する Custom Price Book Entry を追加してください。

また明細行の大幅値引きを交渉する場合は、すべての Quote Line Item の割引率 `MAX` を集計する `Max_Line_Discount__c` Roll-Up Summary 項目に紐づけた **Approval Process** と **Quotes** を組み合わせます。これによりマネージャー承認前に高割引の顧客 PDF が送付されるのを防げます。最後に Opportunity を `Closed Won` にする直前に、採用された最終 Quote が **Syncing** 状態になっているか確認するよう営業へ周知してください。

## Quote Syncing と PDF テンプレートの問題を切り分ける

営業担当から「Quote PDF に新しい請求免責事項が出ない」「Opportunity の Amount が更新されなくなった」というチケットが届いたら、3 つの項目を順に確認します。第 1 に PDF プレビューダイアログで更新済みの **Quote Template** を選択しているか(古い下書きは無効化するまで選択可能です)。第 2 に Opportunity の **Quotes** 関連リストでどの Quote に `Syncing` チェックが入っているか(同期できるのは同時に 1 件だけです)。第 3 にカスタム **Validation Rule** や **Roll-Up Summary** 不整合が明細同期を妨げていないか。Price Book 更新後に毎回 Sandbox で 1 件テスト同期しておくと、四半期末の最終日トラブルを未然に防げます。

:::exam-lens Standard Price Book ルールと Quote Syncing を習得する
試験では次の 3 点が繰り返し問われます。すべての Product は Custom Price Book に載せる前に有効な **Standard Price Book** Entry が必要であること、1 つの Opportunity が一度に使える Price Book は**1 つだけ**(切り替えると既存明細が削除)であること、そして同時に Opportunity と同期できるのは **1 つの Quote だけ**であり Opportunity Product と Amount を自動更新することです。
:::
