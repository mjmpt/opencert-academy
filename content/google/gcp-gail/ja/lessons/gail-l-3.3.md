---
id: gail-l-3.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: ja
title: 'モデル出力のグラウンディング: Google Search、Agent Search、RAG'
summary: グラウンディングが、Google Search、Agent Search、RAG Engine を使って Gemini の応答を、検証可能な社内データ、サードパーティデータ、世界のデータに結び付ける仕組みを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
  title: Grounding overview
  checked: 2026-12-06
  expect:
  - Reduces model hallucinations
  - Anchors model responses
  - configurable managed RAG service
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-06
  expect:
  - world knowledge
  - Google Search Suggestions
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-06
  expect:
  - Grounding with Agent Search
  - responses include grounding metadata
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
  title: Ground responses using RAG
  checked: 2026-12-06
  expect:
  - Grounding generation API
  - Check grounding API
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
ある地方銀行は、支店のアドバイザー向けの FAQ アシスタントをパイロット運用しています。運営委員会の会議で、コンプライアンス担当者が重大な失敗を指摘しました。アドバイザーが 3 日前に発表された手数料変更について質問したところ、モデルは静的な学習データから、もっともらしく聞こえる手数料免除の方針を作り出していたのです。さらに、このパイロットは、PDF フォルダに保存された社内の住宅ローンのチェックリストを扱うのにも苦労し、どの文書が個々の主張の根拠になっているのかを示せませんでした。経営陣はロールアウトを一時停止し、AI リーダーに対して、公開されている Web 上の事実と銀行の社内方針を区別し、監査人に明確な情報源リンクを提供するグラウンディング戦略の設計を求めています。
:::

## 押さえておくべきこと

### グラウンディングとは何か、そしてなぜ重要か

基盤モデルは、学習中に得たパターンから回答を生成します。そのため、知識カットオフが生じ、企業の非公開文書は見えません。生成 AI において、グラウンディングとは、モデルの出力を検証可能な情報源に結び付ける能力のことです。特定のデータソースへのアクセスを与えると、モデルの応答はそれらの事実に結び付けられ、作り話が含まれる可能性が下がります。

Gemini Enterprise Agent Platform では、グラウンディングによって、次の 3 つの実務的なビジネス上の利点が得られます。

- **ハルシネーションの減少。** グラウンディングはモデルのハルシネーションを減らします。ハルシネーションとは、モデルが事実ではないのに流暢な内容を生成してしまう現象です。
- **根拠に基づく回答。** 応答は、一般的な学習パターンではなく、承認済みのデータソースに結び付いたままになります。
- **監査可能性。** グラウンディングされた応答は、グラウンディングサポートを返すことができます。これには、特定の主張を裏付ける情報源のチャンクを示すリンクやメタデータが含まれます。

プロンプトが Agent Search のデータストアに正しくグラウンディングされると、応答には `groundingMetadata` が含まれます。このメタデータには、取得された情報源の項目である `groundingChunks` と、応答の各部分をチャンクのインデックスと対応付けた `groundingSupport` が含まれます。以前のモデルでは、各主張について 0 から 1 までの信頼度スコアも返されていましたが、Gemini 2.5 以降では信頼度スコアは利用できません。情報源の関連性が低い場合や情報が不完全な場合には、グラウンディングのメタデータが省略され、その応答はグラウンディングされていないことになります。

### 社内の第一者データ、サードパーティデータ、世界のデータ

適切なグラウンディングの情報源を選ぶには、まず、ビジネス上のユースケースにおける事実がどこにあるのかを分類することから始まります。

- **第一者の社内データ。** 社内の方針、製品カタログ、HR のハンドブック、組織が所有する顧客向けの Web サイトなど。Gemini Enterprise Agent Platform では、このデータを Grounding with Agent Search または Grounding with RAG Engine で接続します。
- **サードパーティデータ。** Google の公開検索インデックスの外で管理されている、外部パートナーのインデックス、専門的な Web インデックス、または既存の検索システム。Agent Platform は、Grounding with Elasticsearch、自社の検索 API を使った Grounding、LLM 向けに最適化された Web インデックスを使う Grounding with Parallel web search、そして規制の厳しい業界向けにコンプライアンス管理を備えた Web インデックスを使う Web Grounding for Enterprise をサポートしています。
- **世界のデータ。** オープンな Web 上の、広く公開されている情報や時事問題、または位置情報に応じた地理的コンテキスト。モデルは Grounding with Google Search で世界の知識に接続し、Grounding with Google Maps で地理空間のコンテキストを追加します。

### Grounding with Google Search

アプリケーションが世界の知識、幅広いトピックの範囲、または最新の公開 Web 情報を必要とする場合は、Grounding with Google Search を使います。Agent Studio でトグルを切り替えて有効にするか、Gemini API で Google Search ツールを指定できます。最適な結果を得るため、ドキュメントでは temperature を `1.0` にすることが推奨されています。特定のドメインを除外することもでき、緯度と経度の座標を使って、エンドユーザーの地理的な位置に合わせて結果をカスタマイズできます。

Google Search のグラウンディングには、次の 3 つの運用上およびポリシー上のルールが適用されます。

- **Google Search Suggestions。** 応答に Search Suggestions が含まれる場合、Service Specific Terms and Pricing のページにある省略条件を満たさない限り、本番のアプリケーションでそれを表示しなければなりません。API は `webSearchQueries` と、`renderedContent` に準拠した HTML と CSS を返します。提案は変更せずに表示し、グラウンディングされた回答と並べて見えるようにし、タップしたユーザーは余計な中間画面を挟まずに直接 Search の結果ページへ移動させる必要があります。
- **発行者による管理とクォータ。** Grounding with Google Search は、`robots.txt` で `Google-Extended` を禁止している Web ページは使用しません。また、Google Cloud サポートに追加の申請をしない限り、1 日あたりの Grounding Prompts は 100 万件が上限です。
- **ツールの組み合わせと請求。** Gemini API では、`googleSearch` のような検索ツールを、関数呼び出しや RAG Engine の取得ツールのような検索以外のツールと、同じ `generateContent` リクエストで組み合わせることはできません。Gemini 3 モデルでは、Gemini が生成して Search に送信する検索クエリごとに請求されます。また、1 つの複雑なプロンプトで複数の検索クエリが発生することがあります。

### Agent Search、RAG Engine、コンポーネントとしての RAG API

企業の非公開コンテンツには、検索拡張生成（RAG）を使うことが推奨されます。RAG のワークフローでは、ソーステキストの意味を埋め込んだインデックスを検索し、最も一致する一節を上位から取り出して、生成の前にモデルに与えます。

Google Cloud は、2 つのマネージドな RAG の経路と、モジュール式の構成要素を提供しています。

- **Grounding with Agent Search。** AI Applications で作成された、Google 管理の検索エンジンを使います。URL パターン（任意の包含と除外のルールを含む）から、またはウェブサイトや Cloud Storage 上の PDF、HTML、TXT などの非構造化文書から、データストアを構築します。同期の頻度や解析のオプションは設定できます。グラウンディングは、1 回のリクエストで最大 10 個の Agent Search データソースをサポートし、Grounding with Google Search と組み合わせることができます。アクセスには `discoveryengine.servingConfigs.search` 権限が必要で、これは Discovery Engine Viewer または Editor の IAM ロールで付与されます。
- **Grounding with RAG Engine。** Gemini Enterprise Agent Platform 上の、構成可能なマネージド RAG サービスです。コーパスと取得の設定を直接管理したいチーム向けです。Agent Studio では、コーパスを選択し、既定値が 20 の Top-K Similarity を設定します。
- **RAG API の組み合わせ。** Agent Search Builder API を使うと、チームは個々の構成要素からカスタムの RAG パイプラインを組み立てられます。具体的には、取得と生成をつなぐ Grounding generation API、複雑な文書向けに Document AI と Gemini を組み合わせる Document layout parser、高性能なベクトル保存のための Gemini Enterprise Agent Platform Vector Search、そして RAG の出力を取得済みの事実と比較し、回答をユーザーに返す前に各文が根拠に基づいていることを確認する Check grounding API です。

| グラウンディングの選択肢 | データソース | 管理モデル | 最適なビジネス用途 |
|---|---|---|---|
| Grounding with Google Search | 公開 Web データと世界の知識 | Google 管理の Web インデックス | 市場ニュース、公開情報、時事問題 |
| Grounding with Agent Search | 企業の Web サイトと Cloud Storage の文書 | Google 管理の検索エンジンとデータストア | 社内方針、顧客サポートの FAQ、製品マニュアル |
| Grounding with RAG Engine | 取得を調整可能なカスタムコーパス | 構成可能なマネージド RAG サービス | チャンク分割と Top-K Similarity を調整するチーム |
| Web Grounding for Enterprise | 規制対応の Web インデックス | コンプライアンスを重視した Web グラウンディング | 公開 Web の確認が必要な、規制の厳しい業界 |
| Elasticsearch または検索 API | 既存のサードパーティまたは社内のインデックス | 顧客管理またはパートナーのインデックス | 既存の検索基盤を再利用する組織 |

## 実際の仕組み

地方銀行は、アドバイザー向けアシスタントのルーティング計画を設計します。アプリケーションは、クエリを Gemini に送る前に質問の種類を分類し、それぞれのプロンプトが適切なグラウンディングの情報源に届き、監査ルールを満たすようにします。

```text
アドバイザーの質問振り分けと検証記録

1. 社内規則の質問: "プレミア口座の現在の電信手数料免除規則は何ですか？"
   -> 情報源: Agent Searchによるグラウンディング（データストア: bank-retail-policies-prod）
   -> 確認: groundingMetadataにgroundingChunksとgroundingSupportが含まれることを確認
   -> 出力: 規則の PDF の第 4.2 節をクリック可能な情報源リンク付きで引用

2. 公開市場の質問: "中央銀行は今週、基準金利を変更しましたか？"
   -> 情報源: Google Searchによるグラウンディング（temperature = 1.0, exclude_domains = []）
   -> 確認: renderedContentのSearch Suggestionsを変更せず回答の横に表示
   -> 出力: 最新の金利判断、文中のWebリンク、検索候補チップ

3. 高リスクのコンプライアンス文案: "顧客向け書簡に載せる新しい手数料表を要約してください。"
   -> 情報源: RAG Engine のコーパス（Top-K Similarity = 20）+ Check grounding API
   -> 確認: 生成した主張をすべて取得済みポリシー チャンクと照合
   -> 出力: Check グラウンディングで裏付けを確認してからアドバイザーに文案を公開
```

社内のルールと外部のニュースにまたがる質問については、銀行は Grounding with Agent Search と Grounding with Google Search を併用します。ただし、Gemini API では `googleSearch` を検索以外のツールと同じリクエストで混在させられないため、関数呼び出しは別のツールのステップに分けて実行します。

:::predict 支店の担当者が公表された基準金利と社内限定の割引規則を必要としています。それぞれどこから根拠を取得しますか。
基準金利は日付のある公式の公開情報で確認し、承認済みの社内規則は担当者のアクセス権の範囲で取得します。出典を分けて示し、どちらかが欠ければ計算を保留します。
:::

```oca-lab
{
  "id": "gail-3.3-review",
  "type": "branch",
  "title": "根拠を示した回答を点検する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "両方のリンクは開きますが、基準金利のページは前四半期のものです。何を変える必要がありますか。",
      "choices": [
        {
          "label": "指定日を対象にした情報源を取得する。",
          "verdict": "best",
          "outcome": "該当期間の金利を照合できます。",
          "explain": "リンクが開くことから分かるのは、そのページを閲覧できることだけです。",
          "next": "second"
        },
        {
          "label": "ページに最初に出てくる数字を使う。",
          "verdict": "avoid",
          "outcome": "古い金利を適用するおそれがあります。",
          "explain": "検索順位から適用日は判断できません。"
        }
      ]
    },
    "second": {
      "prompt": "担当者には割引規則を閲覧する権限がありません。何を回答できますか。",
      "choices": [
        {
          "label": "他支店の例から割引を推定する。",
          "verdict": "avoid",
          "outcome": "適用できる規則の裏付けがない結果になります。",
          "explain": "支店ごとに条件が異なる場合があります。"
        },
        {
          "label": "確認済みの基準金利を示し、必要なアクセス権を説明する。",
          "verdict": "best",
          "outcome": "公開部分の情報は引き続き役立ちます。",
          "explain": "社内の計算には権限に基づいて参照できる情報源が必要です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Search のグラウンディングがすべてのツールで動くと思い込むこと。** `googleSearch` を関数呼び出しや RAG Engine の取得ツールと、1 回の `generateContent` 呼び出しで組み合わせると、Gemini API では失敗します。
- **Google Search Suggestions を隠すこと。** Search Suggestions を省略したり、そのスタイルを変更したりすると、ユースケースが Service Specific Terms and Pricing の条件に該当しない限り、本番の表示ルールに違反します。
- **機微な出力で Check grounding のステップを省くこと。** チャンクを取得するだけでは、要約のすべての文が情報源に忠実であることは保証されません。Check grounding API は、明示的な検証のステップを追加します。
- **10 個のデータストアの上限を超えること。** 1 つのグラウンディングのリクエストで 10 個を超える Agent Search のデータストアに接続することはサポートされていません。関連する文書のコレクションは、AI Applications の中で統合してください。
- **データストアの IAM 権限を無視すること。** `discoveryengine.servingConfigs.search` を持たないユーザーやサービスプリンシパルは、Agent Search からグラウンディングされた結果を取得できません。
:::

:::exam-lens 試験のポイント
- グラウンディングがハルシネーションを減らし、出力を承認済みの情報源に結び付け、`groundingMetadata` を通じて監査可能性をサポートすることを理解する。
- 第一者の社内データ（Agent Search、RAG Engine）、サードパーティのインデックス（Elasticsearch、カスタム検索 API、Web Grounding for Enterprise）、世界のデータ（Google Search、Google Maps）を区別する。
- 事前構築済みの Agent Search による RAG と、構成可能な RAG Engine やモジュール式の API（Document layout parser、Vector Search、Grounding generation API、Check grounding API）を比較する。
- Google Search のグラウンディングのルールを覚える。具体的には、Search Suggestions の表示要件、推奨 temperature の 1.0、1 日 100 万件のプロンプトの上限、ツールの混在の制限である。
:::

## まとめ

- グラウンディングは、生成 AI の応答を検証可能な情報源に結び付けて、ハルシネーションを減らし、情報源へのリンクを提供します。
- 公開されている世界の知識には Google Search を、第一者の文書には Agent Search または RAG Engine を、特殊なサードパーティのニーズには Web Grounding for Enterprise または外部の検索 API を選びます。
- Agent Search は、Web サイトや非構造化の Cloud Storage ファイルで構成される最大 10 個のデータストアをサポートし、Google Search のグラウンディングと組み合わせることができます。
- モジュール式の RAG API を使うと、Document layout parser、Vector Search、Grounding generation API、Check grounding API を組み合わせて、より厳格な検証ができます。
- Search Suggestions、IAM 権限、Gemini API のツールの組み合わせに関する本番環境のルールは、常に守ってください。
