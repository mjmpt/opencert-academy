---
id: gail-l-2.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.2
lang: ja
title: 日常業務のための生成 AI：Gemini Enterprise、Gemini Notebook for business、Workspace
summary: 消費者向け Gemini、Gemini Enterprise の各エディション、Agent Gallery、Gemini Notebook for business、Gemini for Google Workspace、Gemini for Google Cloud
  が、それぞれ異なる購入者にどのように適合するかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - multimodal search interface
  - prebuilt connectors
- url: https://docs.cloud.google.com/gemini/enterprise/docs/editions
  title: Compare editions of Gemini Enterprise
  checked: 2026-12-06
  expect:
  - Consumer Gemini
  - Workforce Identity Federation
- url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
  title: Gemini Notebook for business, Gemini Enterprise, or both?
  checked: 2026-12-06
  expect:
  - Gemini Notebook for business
  - Enterprise-wide search
- url: https://docs.cloud.google.com/gemini/enterprise/docs/agent-gallery
  title: Browse agents with Agent Gallery
  checked: 2026-12-06
  expect:
  - Agent Gallery
  - Workflow Builder
- url: https://docs.cloud.google.com/gemini/docs/overview
  title: Google Cloud with Gemini overview
  checked: 2026-12-06
  expect:
  - Gemini Cloud Assist
  - Gemini Code Assist
  - Gemini in BigQuery
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
中規模の小売グループが社内調査を完了したところ、従業員が無料の一般向け Gemini の Web サイトにベンダー契約書を貼り付けている一方で、エンジニアは BigQuery とコードエディター内で AI の支援を求めていることがわかりました。一方、商品企画チームは、店舗マネージャーに経営陣のフォルダを見せることなく SharePoint、Jira Cloud、ServiceNow を検索できる 1 つのアシスタントを求めています。法務リサーチグループは、回答が承認済みのコンプライアンス PDF 30 件だけから厳密に得られる、隔離されたワークスペースを求めています。月曜日の調達レビューで、IT 責任者は、一般向け Gemini、Gemini Enterprise、Gemini Notebook for business、Gemini for Google Workspace、Gemini for Google Cloud の違いと、それぞれを誰が購入すべきかを示す明確な地図を求めています。
:::

## 押さえておくべきこと

### 一般向け Gemini と Gemini Enterprise の比較

公開されている一般向け Gemini の Web アプリケーション（`gemini.google.com`）と **Gemini Enterprise** は、根本的に異なる購入者を対象としています。

- **一般向け Gemini（`gemini.google.com`）** は、個人の一般向け Google アカウント（`@gmail.com`）を対象としています。一般向けの利用規約に従い（アカウントの設定によっては、やり取りがレビューされ、Google の製品やモデルの改善に使用される場合があります）、主に Google 検索と個人向けの一般向け拡張機能にグラウンディングされ、VPC の境界、顧客管理の暗号化キー（CMEK）、監査ログ、組織ポリシーの制御は提供されません。サポートは、Google Cloud の SLA ではなく、一般向けの Gemini Apps ヘルプセンターから提供されます。
- **Gemini Enterprise** は、組織向けに構築された社内検索、AI アシスタント、エージェント型のプラットフォームです。顧客のプロンプト、応答、企業データは基盤モデルのトレーニングには使用されず、Google Cloud のエンタープライズ向けプライバシー規約に従って管理されます。アイデンティティとアクセスは、管理者が **IAM**、**Workforce Identity Federation（SSO）**、およびソースシステムのアクセス制御リスト（ACL）を通じて管理します。セキュリティとコンプライアンスのオプションには、**VPC Service Controls**、**CMEK**、**データの所在地**（`us`、`eu`、または `global`）、**Access Transparency**、**Cloud Audit Logs** があり、Google Cloud の SLA と Cloud Customer Care に支えられています。

### Gemini Enterprise のコアとなる構成要素と Agent Gallery

Gemini Enterprise は、Google と、**Confluence**、**Jira Cloud**、**Microsoft SharePoint**、**ServiceNow** などのサードパーティの SaaS データソースを、権限を考慮した、単一のマルチモーダルな検索とアクションの体験に接続します。そのアーキテクチャは、いくつかの主要な概念を中心に組み立てられています。

- **データソース、データストア、アプリ。** 接続された各データソースは、エンティティの種類（たとえば、Jira の課題、添付ファイル、コメント、作業ログ）をサポートし、Gemini Enterprise はエンティティごとに別々のデータストアを作成します。**Gemini Enterprise アプリ** は、データストアと多対多で接続します。1 つのアプリに複数のデータストアを接続すると、**ブレンド検索** が可能になります。
- **アシスタント、アクション、スキル。** アプリ内の **アシスタント** は、接続されたデータストアに基づいて引用付きの質問に答え、アップロードされた PDF や画像を要約し、画像を生成し、ストリーミング形式のリサーチレポートを作成します。**アクション** を使うと、Gemini Enterprise は、Google カレンダーのイベントの作成や Jira Cloud の課題の編集など、接続されたシステム内のレコードを直接変更できます。**スキル** は、チームがコードを書かずに作成、保存、共有できる、再利用可能な指示と標準化されたプロンプトを提供します。
- **Agent Gallery と Workflow Builder。** **Agent Gallery**（Web アプリの **Agents** から開きます）を使うと、従業員はエージェントを検索、絞り込み、固定、実行できます。また、`@agent_name` を使ってインラインで呼び出すこともできます。フィルターのチップには、**All**、**Pinned**、**Made by Google**（**Deep Research**、**Gemini Notebook for business**、**Co-Scientist** など）、**From your organization**、**Your agents**（**Workflow Builder** でチャットエージェントまたは多段階の自動化ワークフローとして作成されたもの）、**Marketplace**（Google Cloud Marketplace のサードパーティのパートナーエージェントで、ユーザーは管理者にリクエストできます）があります。

### Gemini Enterprise のエディションと Gemini Notebook for business

Gemini Enterprise は、組織の規模、IT の設定、従業員の役割に合わせて調整された、5 つのエディションで販売されています。

- **Gemini Enterprise Business。** `business.gemini.google` で提供される Software as a Service（SaaS）の Web アプリで、1 人から 500 人のユーザーを対象とします（ユーザーごとに 25 GiB の共有ストレージとデータインデックスが付きます）。管理者は、Google Cloud コンソールへのアクセス、プロジェクト番号、プロジェクトレベルの IAM ロールを必要としません。
- **Gemini Enterprise Standard と Plus。** 1 人以上のユーザーが必要です（Standard ではユーザーあたり 30 GiB の共有、Plus では 75 GiB の共有）。どちらも、Google Cloud コンソールへのアクセス、**Gemini Notebook for business** ノートブックの作成と公開、カスタムのフルコードのエージェント、AI 開発者ツール、データコネクタのエコシステム全体を追加します。**Plus** には、最新の Gemini モデルへの優先アクセスも含まれます。
- **Gemini Enterprise Pay-as-you-go。** 1 シートの最小数から始まり、ストレージ、インデックス作成、利用量を、前払いクレジットまたは月次請求書で請求します。事前のシートプールを必要とせず、エンタープライズの全機能をサポートします。
- **Gemini Enterprise Frontline。** Standard または Plus のユーザーが 150 人以上いる組織向けに構築されています（ユーザーあたり 2 GiB の共有）。Frontline のユーザーは、共有スキルをインストールし、管理者がプロビジョニングしたエージェントを実行できますが、カスタムスキルを作成またはアップロードすることはできず、**Made by Google** のエージェントにもアクセスできません。

**Gemini Notebook for business**（Standard と Plus に含まれるか、単独でも利用可能）は、厳選された手動で選ばれたドキュメント、Web サイト、ソースを対象とする、AI を活用したリサーチとナレッジのアシスタントです。すべてのエンタープライズシステムを横断する Gemini Enterprise の幅広い検索とは異なり、Notebook は Q&A を選択されたノートブックのソースだけに厳密に限定します。FAQ、学習ガイド、タイムラインなどのアーティファクトをワンクリックで生成し、書かれたソースを対話型の音声ポッドキャストに変換します。2 つの製品は互いに補完し合います。ユーザーは Gemini Enterprise で社内システム全体のドキュメントを発見し、それらのソースを厳選されたノートブックに追加します。

### Gemini for Google Workspace と Gemini for Google Cloud

一般向け Gemini と Gemini Enterprise に加えて、Google は生成 AI を生産性とクラウドエンジニアリングのスイートに直接組み込んでいます。

- **Gemini を搭載した Google Workspace** は、日常の生産性のために、Gemini の AI を活用した支援を Google Workspace のコラボレーションのワークフローに直接もたらします。
- **Gemini for Google Cloud** は、ビルダー、オペレーター、アナリストのために、生成 AI を Google Cloud のツール内に直接組み込みます。

- **Gemini Cloud Assist。** クラウドアプリケーションのセキュリティ設定の設計、最適化、運用、管理を支援します。
- **Gemini Code Assist。** コードを生成してデバッグし、ユニットテストを書き、最適化を提案し、Salesforce、MySQL、Pub/Sub などのシステムとの統合を構築します。
- **BigQuery の Gemini。** データキャンバス、データインサイト、SQL または Python のコード生成により、データの準備と分析を支援します。
- **Colab Enterprise の Gemini。** マネージドノートブック内で、Python のコード補完と「コードの作成を手伝う」ツールを提供します。
- **Looker の Gemini と Data Studio の Gemini。** ユーザーがデータと会話し、可視化と計算フィールドを作成し、カスタムのデータエージェントを構築し、LookML のパラメータを生成し（Looker）、レポートの図を Google スライドにエクスポートできるようにします（Data Studio）。

| 提供内容 | 対象の購入者とユーザー | データの範囲と主な機能 | ガバナンスと管理モデル |
|---|---|---|---|
| 一般向け Gemini（`gemini.google.com`） | 個人の消費者 | Google 検索と個人向けの一般向け拡張機能 | 個人の `@gmail.com` アカウント。一般向けの規約。CMEK や VPC-SC はなし |
| Gemini Enterprise | 社内検索、アシスタント、エージェントを必要とする組織 | Google と、サードパーティの SaaS アプリ、アクション、Agent Gallery、Workflow Builder をまたぐブレンド検索 | SSO、IAM、ソースの ACL、VPC-SC、CMEK、Cloud Audit Logs（または Business エディションでは SaaS の管理者） |
| Gemini Notebook for business | 研究者、プロジェクトチーム、コンテンツ作成者 | 厳選されたノートブックのソースに厳密に限定された Q&A、FAQ、タイムライン、音声ポッドキャスト | アクセス制御の下にあるデータ。外部のモデルのトレーニングには使用されない |
| Gemini for Google Cloud | クラウド開発者、データエンジニア、アナリスト、運用担当者 | Cloud コンソール、Code Assist、BigQuery、Colab Enterprise、Looker、Data Studio 内の組み込み支援 | Google Cloud のプロジェクトのガバナンスとコンプライアンス |

## 実際の仕組み

調達チームは、アンケートの結果を具体的な購入者向けのルーティングシートに変換し、各部門がデータ漏えいなしに適切なツールを得られるようにします。

```text
小売グループの購入担当者向け選定表

1. 一般向けの gemini.google.com に会社の契約書を貼り付ける操作を遮断。
   理由: 一般向けの利用条件には企業向けの ACL、CMEK、VPC-SC、学習に利用しないという保証がない。

2. 商品企画と店舗運営 -> Gemini Enterprise（Plus と Frontline）
   * 商品企画（Plus）: ACL を適用して SharePoint、Jira Cloud、ServiceNow に接続。
   * 店長（Frontline、Standard/Plus が 150 以上の環境）: 管理者が用意したエージェントだけを実行。

3. 法務のコンプライアンス調査 -> Gemini Notebook for business（Plus に含まれる）
   * 承認済みのコンプライアンス関連 PDF 30 件を選んでノートブックを作成。
   * 回答の根拠をその 30 件に限定し、ワンクリックで FAQ や時系列表を生成。

4. データ分析と開発チーム -> Gemini for Google Cloud
   * BigQuery の分析担当者は Gemini in BigQuery を使い、SQL と Python でデータを準備。
   * アプリケーション開発者は Gemini Code Assist と Gemini Cloud Assist を利用。
```

それぞれの購入者は、企業のプライバシー、アイデンティティ、請求の境界の内側にとどまりながら、目的に合わせて構築された機能を得られます。

:::predict 購買担当者が承認済みの見積書三通を比較しています。整った下書きに以前の入札価格が混ざっています。最初に何を変えますか。
比較対象を今回の三通に絞り、価格ごとに出典ページを求めます。表を共有する前に通貨、数量、有効期限を照合します。
:::

:::warning よくある落とし穴
- **社内の企業文書に一般向け Gemini を使うこと。** 一般向けのアカウントには、エンタープライズの IAM、ソースの ACL、CMEK、VPC Service Controls、Google Cloud の SLA による保護がなく、やり取りは一般向けの規約の下でレビューされる場合があります。
- **Gemini Enterprise と Gemini Notebook for business を混同すること。** 従業員が SaaS システム全体で回答がどこにあるかわからない場合や、エージェントに操作をさせる必要がある場合は Gemini Enterprise を選びます。応答を厳選されたソースだけに厳密に限定する必要がある場合は Notebook を選びます。
- **前提条件を満たさずに Frontline のライセンスを購入すること。** Gemini Enterprise Frontline には、Standard または Plus のエディションで 150 人以上のユーザーが必要であり、ユーザーがカスタムスキルをアップロードしたり、Made by Google のエージェントを実行したりすることは制限されます。
- **小規模な事業すべてに、フルのクラウド管理者のセットアップを与えること。** Google Cloud コンソールのプロジェクトやプロジェクトレベルの IAM を管理したくない 1 人から 500 人の組織は、`business.gemini.google` の SaaS の Web アプリとして **Gemini Enterprise Business** をデプロイできます。
- **Gemini for Google Cloud を社内検索ツールとして扱うこと。** Gemini Cloud Assist、Gemini Code Assist、BigQuery の Gemini は、全社規模の SaaS 検索やエージェントのギャラリーを置き換えるのではなく、技術的なクラウドのワークフローを加速します。
:::

:::exam-lens 試験のポイント
- **一般向け Gemini（`gemini.google.com`）** と **Gemini Enterprise** の違いを、プライバシー、アイデンティティ（SSO/ACL と `@gmail.com` の比較）、セキュリティ（VPC-SC、CMEK、監査ログ）、グラウンディング、SLA の観点から正確に把握する。
- **Gemini Enterprise** のコアの概念（**データストア**、**ブレンド検索**、**アシスタント**、**アクション**、**スキル**、**Agent Gallery**、**Workflow Builder**）と、5 つのエディション（**Business**、**Standard**、**Plus**、**Pay-as-you-go**、**Frontline**）を理解する。
- **Gemini Notebook for business**（厳選されたソース、限定された Q&A、ワンクリックのアーティファクト、対話型の音声）を、**Gemini Enterprise**（幅広いエンタープライズ検索と自律型のエージェントによるアクション）と対比し、両者がどのように連携するかを知る。
- **Gemini を搭載した Google Workspace** と、具体的な **Gemini for Google Cloud** の製品（**Gemini Cloud Assist**、**Gemini Code Assist**、**BigQuery の Gemini**、**Colab Enterprise の Gemini**、**Looker の Gemini**、**Data Studio の Gemini**）を認識する。
:::

## まとめ

- **一般向け Gemini** は一般向けの規約の下で個人のユーザーに提供され、**Gemini Enterprise** は Google Cloud のセキュリティと SLA に支えられた、権限を考慮した検索、AI アシスタント、アクション、エージェントを提供します。
- **Gemini Enterprise** は、エンティティごとのデータストアを通じて、Google と、サードパーティの SaaS データ（Jira Cloud、Confluence、SharePoint、ServiceNow など）を接続し、**ブレンド検索**、**アクション**、**スキル**、**Agent Gallery** をサポートします。
- 5 つの **Gemini Enterprise** のエディション（**Business**、**Standard**、**Plus**、**Pay-as-you-go**、**Frontline**）は、会社の規模、ガバナンスのニーズ、従業員の役割に合わせられます。
- **Gemini Notebook for business** は、手作業で選ばれたドキュメントに対して、厳密にソースに限定されたリサーチ、タイムライン、FAQ、音声ポッドキャストを提供し、Gemini Enterprise の幅広い発見機能を補完します。
- **Gemini を搭載した Google Workspace** は日常の Workspace の生産性を支え、**Gemini for Google Cloud** は Cloud Assist、Code Assist、BigQuery、Colab Enterprise、Looker、Data Studio に AI の支援を組み込みます。
