---
id: focp-l-2.1b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.1]
lang: ja
title: "FOCUS データセット：4 つのコスト列と明細を識別するキー"
summary: "共通の請求スキーマで ListCost、ContractedCost、BilledCost、EffectiveCost を使い分け、ID 列から明細の担当チームを特定します。"
origin: ai-draft
sources:
  - url: https://focus.finops.org/focus-specification/
    title: "FOCUS Specification (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "focus is an open specification for billing data"
      - "defines a common schema for billing data"
  - url: https://focus.finops.org/focus-columns/
    title: "FOCUS Column Library (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "contracted cost contracted unit price effective cost list cost"
      - "resource id resource name resource type tags"
  - url: https://learn.microsoft.com/en-us/azure/cost-management-billing/dataset-schema/cost-usage-details-focus
    title: "FOCUS cost and usage details file schema (Microsoft Learn)"
    checked: 2026-12-31
    expect:
      - "a charge serving as the basis for invoicing, inclusive of all reduced rates and discounts"
      - "the amortized cost of the charge after applying all reduced rates, discounts"
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/charge-category/
    title: "FOCUS 1.5 Charge Category (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["including refunds"]
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/resource-id/
    title: "FOCUS 1.5 Resource ID (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["a charge is not related to a resource"]
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/allocated-tags/
    title: "FOCUS 1.5 Allocated Tags (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["allocated tags column represents"]
review:
  expert: { by: "Codex Japanese AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief 買収した会社のファイルは列名が違う
Northwind が買収した会社は 3 つ目のプロバイダーで運用しており、請求行をそのプロバイダー独自の語彙で届けてきます。チームは 2 つのデータセットを 1 つのクエリで結合し、統合したコスト パックを財務に渡したいと考えています。最初の試みは、片方のファイルに存在しない列名で結合しようとしました。2 回目の試みは、誰も保守できないスプレッドシートへ手作業ですべてを対応付けました。エンジニアリング リードはターゲット スキーマとして FOCUS の列セットを提案し、レポートが実際に必要とする列はどれかをアナリストに尋ねます。
:::

## 1 つのスキーマ、複数のデータセット

FOCUS は「請求データのためのオープンな仕様」です。「請求データのための共通スキーマを定義」し、「請求データに対する最小限の要件セットを定義」します。その狙いは、請求データを生成する側に明確なガイドラインを与え、準拠したデータセットであればどれに対してもチャージバック、配賦、予算編成、予測を実行できるようにすることです。この仕様は製品でもツールでもありません。列の契約です。

バージョン 1.5 では、データ モデルは 1 枚のフラットなテーブルではなくデータセットに分かれています。コストと使用量、請求期間、請求書の明細、契約コミットメント、SKU 価格です。ほとんどのプラクティスはコストと使用量から始めます。列ライブラリはそれらの列を、アカウント、配賦、請求、課金、契約、請求書、ロケーション、価格、リクエスタ、リソース、サービス、SKU、時間軸といったファミリにまとめています。ターゲット テーブルを設計するときは、これらのファミリから選んでいます。

## 4 つのコスト列

列ライブラリは 4 つのコスト列を挙げており、それぞれが同じ課金について別の問いに答えます。

| 列 | 何のためにあるか | 答える問い |
|---|---|---|
| ListCost | プロバイダーの公開価格でのコスト | 割引がまったくない場合、いくらだったか |
| ContractedCost | 合意した単価と課金数量の積 | 全量に交渉済みの単価を適用したときの金額はいくらか |
| BilledCost | 「すべての割引率と割引を含み、請求書作成の基準となる課金」。前払い費用の償却前 | 請求書に載っているのはいくらか |
| EffectiveCost | 「すべての割引率と割引を適用した後の課金の償却コスト」に、前払い購入の該当部分を加えたもの | この期間にこの課金は実際いくらかかったか |

押さえておきたい点が 2 つあります。BilledCost は前払い費用の償却を含まないため、前払いコミットメントは期間全体に分散されず、1 つの期間の購入行として現れます。EffectiveCost が償却後の列です。Microsoft は自社の FOCUS エクスポートについてこの点を直接説明しています。effective cost は、割引率、割引、そしてその課金をカバーした関連する前払い購入の該当部分を適用した後の課金の償却コストです。

古い資料や会話では、いまも AmortizedCost という名前に出会います。現在の列ライブラリでは、償却後の見方は EffectiveCost が提供します。学習ガイドが AmortizedCost を列として挙げていたら、それを使うクエリを書く前にライブラリで確認してください。

コミット済みの料金で 1 つのリソースを使う例で見てみます。

| 列 | 金額 | 読み方 |
|---|---|---|
| ListCost | 1,200 | 12.00 で 100 単位の公開価格 |
| ContractedCost | 1,020 | 合意単価 1 単位あたり 10.20 |
| BilledCost | 1,020 | その期間の請求書に載る課金 |
| EffectiveCost | 1,020 | 前払い購入がカバーしていないため、ここでは同じ値 |

1 つ条件を変えると表が変わります。前払いコミットメントがこのリソースをカバーしていた場合、購入は独自の BilledCost を持つ独自の行に置かれ、使用量の行は償却分を含む EffectiveCost を持ちますが、その BilledCost はゼロになり得ます。スキーマが 1 つではなく 2 つの列を必要とする理由は、まさにこれです。

## 行は請求書の 1 行ではなく 1 つの課金

コストと使用量のデータセットでは、ChargeCategory で Usage、Purchase、Tax、Credit、Adjustment を区別します。返金は元の分類のまま負の金額で記録されることがあります。たとえば購入代金の返金でも ChargeCategory は Purchase のままで、Refund という独立した分類はありません。ChargeClass は過去の請求期間に請求された金額の訂正を識別します。ChargePeriodStart と ChargePeriodEnd で課金の対象期間を確認し、請求期間と比較して、いつ請求書に反映されたかを調べます。

したがって 1 枚の請求書は複数の課金期間の課金を含むことができ、1 つの課金期間は訂正の後に後の請求期間へ再び現れることがあります。請求書と合わないレポートの議論は、たいていここで終わります。請求期間でグループ化するのか課金期間でグループ化するのかを決めるまで、同じものと比べていることになりません。

## 行を利用可能にするキー

配賦と異常検知の作業のほとんどを、4 つの ID 列が担います。

- ServiceName は「プロバイダーから購入できる提供物」で、仮想マシン サービスや SaaS データベースといったプロバイダーのサービス ラベルを与えます。
- ResourceId は課金と使用率や資産台帳の記録を結び付ける手掛かりです。結合前にプロバイダーとアカウントを確認します。リソースに関連しない課金の ResourceId は null です。
- SkuId は、プロバイダーのカタログで同じ製品に属する複数の料金をまとめる識別子です。同じ SKU の課金を比べるときは、適用された料金と単位を確認します。費用を負担するチームは別の情報で特定します。
- Tags はキーと値の組を JSON オブジェクトに格納します。データ生成元が課金を分割した場合は、配賦された部分に固有のメタデータを AllocatedTags で確認します。

補助的な 2 つの列も同じくらい重要です。SubAccountId は、アクセスやコストを管理するために使われるリソースのグループを識別し、多くのプロバイダーではビジネス ユニットがすでに所有しているアカウント、サブスクリプション、プロジェクトに対応します。BillingAccountId は支払者を識別します。階層がサブアカウントで止まっていても、支出のほとんどは配賦できます。タグが空の場合は、確認済みのリソースとアプリケーションの対応表を使い、それでも配賦できない費用を明示します。

:::warning Tags 列はタグ付けの取り組みではない
Tags 列はタグ付けの準拠率を改善しません。リソースが所有者タグなしで起動されたなら、Tags の値は空か短いままで、仕様はその欠落を忠実に運びます。フレームワークのデータ取り込みケイパビリティは、クラウド プラットフォームで作成されたタグやラベルを収集し、社内の配賦メタデータに対応付けることをプラクティスに求めています。対応付けはあなたの仕事で、列はその輸送手段です。財務に「すべての行に所有者がある」と約束する前に、サブアカウントの所有権やリソースとアプリケーションの対応表といった代替経路を計画してください。
:::

:::exam-lens 適切なコスト列を選ぶ
この目標は、スキーマを暗唱できるかではなく、問いに合ったコスト列を選べるかを試します。よくある罠が 3 つあります。1 つ目は、前払いコミットメントが絡むときに月次のチーム トレンドへ BilledCost を使うことです。購入が 1 か月に落ち、そのチームの数字が跳ねます。2 つ目は実際の負担額を ListCost で比較することです。ListCost は公開価格に基づき、割引を反映しません。割引と償却を含めるには、同じ期間と同等の使用条件で EffectiveCost を比較します。3 つ目は、EffectiveCost を見積りや予測として扱うことです。それは課金をカバーした購入から作られた実際のコストの見方です。請求書との照合に触れる問題では BilledCost を探します。前払いの償却に触れる問題では EffectiveCost を探します。交渉前の価格に触れる問題では ListCost を探します。
:::

:::predict 財務が、コミットメントを買っても動かないコスト センターごとの 1 つの数字を求める
質問：どの列とどのグループ化を渡しますか。その理由は。
回答：SubAccountId と Tags を通じてコスト センターでグループ化した EffectiveCost で、レポートには償却後であることを明記します。BilledCost は購入の月に動きますが、EffectiveCost は購入を対象の課金期間に分散するので、月次の数字は比較可能なままです。請求書に両方を結び付けられるよう、BilledCost の見方も並べておきます。
:::

## Northwind がスキーマですること

Northwind は 2 つのプロバイダーをコストと使用量のデータセットに対応付け、4 つのコスト列を仕様どおりの名前で保持し、どのレポートがどれを使うのかを文書にします。買収先の奇妙な列名はパイプラインの端で消え、結合はただの SELECT になります。チームは、まだ使っていない列やデータセット（契約コミットメント データセットなど）も書き留め、次のレポートでそれを再発見しなくて済むようにします。

得られるものは優雅さではありません。数字についての問いに答えが 1 つになることです。どの列か、どのグループ化か、どの期間か。それがあるからこそ、同じデータセットが財務、プラットフォーム チーム、異常レビューのすべてに、互いに矛盾する 3 つのコスト定義なしで提供できます。

費用列の例は Microsoft の Microsoft Learn [FOCUS スキーマ](https://learn.microsoft.com/en-us/azure/cost-management-billing/dataset-schema/cost-usage-details-focus)（[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)）を翻訳、編集したものです。
