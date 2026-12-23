---

id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: ja
title: "自社データで構築する: Gemini Enterprise Agent Platform、Agent Studio、AutoML、BigQuery ML"
summary: "Gemini Enterprise Agent Platform が何をするか、Agent Studio と AutoML によってチームが自社データでモデルとエージェントを構築する方法、そして BigQuery ML が SQL で機械学習を実行する仕組みを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Gemini Enterprise Agent Platform", "AutoML"]
  - url: https://cloud.google.com/vertex-ai/docs/beginner/beginners-guide
    title: "Beginner's guide to AutoML (Gemini Enterprise Agent Platform documentation)"
    checked: 2026-11-24
    expect: ["AutoML"]
  - url: https://cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to AI and ML in BigQuery (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["SQL", "BigQuery ML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 既存のSQLスキルでジム会員を維持
地域のフィットネスクラブチェーンは、新年の入会急増後に毎年1月に会員を失います。来店、クラス予約、支払い、苦情の記録はすでにすべて**BigQuery**にきれいに保存され、事業分析担当者はSQLに精通していますがPythonのMLフレームワークには不慣れです。別途、マーケティングチームは公式クラブ方針とクラス予定だけを根拠に会員の質問へ答えるWebアシスタントを求めています。運営責任者は厳しい制約を示します。新しいデータサイエンスチームを雇わず、両方を早く提供することです。
:::

## Gemini Enterprise Agent PlatformとAgent Studio

**Gemini Enterprise Agent Platform**は、個別のポイントツールを継ぎ合わせず、Google CloudのAI/MLライフサイクル全体を統制された環境にまとめます。

- **モデルアクセス (Model Garden)**: 一貫したAPIからGemini、パートナー基盤モデル、オープンウェイトモデルを選ぶ。
- **エージェントと生成AIアプリ**: プロンプトを設計し、社内文書やDBを根拠に回答させ、ツール統合を接続し、安全に挙動を試す。
- **カスタム学習**: 低コードの**AutoML**またはPyTorch/TensorFlowによる独自コードで予測モデルを構築する。
- **デプロイと提供**: IAMとVPC制御の背後でスケーラブルなマネージド予測エンドポイントを公開する。
- **MLOpsライフサイクル**: パイプライン、モデルレジストリの版管理、ドリフト監視、ガバナンスを自動化する。

プラットフォーム内の**Agent Studio**は開発者、分析担当者、製品管理者が協力できるビジュアル作業環境です。プロンプトを試作し、モデル応答を横に並べ、社内の知識ソースへ**グラウンディング**し、顧客向け公開前に評価テストを実行します。

## AutoMLとBigQuery MLを比較

大規模MLエンジニアチームを持たない組織も、独自データから予測モデルを構築する方法を選べます。

| 能力 | **Agent Studio (Gemini)** | **AutoML** | **BigQuery ML** | **カスタム学習** |
|---|---|---|---|---|
| 主な構築者 | 開発者、製品チーム | 分析担当、開発者 | **SQL分析担当者** | MLエンジニア |
| データの場所 | 接続した文書とDB | Agent Platformデータセット | **BigQuery内** | 任意の保存先 |
| 向く用途 | ナレッジアシスタントとエージェント | 画像/表データの低コードML | SQLでの解約予測や予測分析 | 新しい独自アーキテクチャ |
| 必要なコーディング | 少ない (画面とプロンプト) | ごく少ない (UI/API) | 標準SQLのみ | Python/フレームワーク全般 |

**AutoML**は特徴量エンジニアリング、アルゴリズム選択、ハイパーパラメータ調整を自動化し、主に3種類の目的を扱います。**分類**は「解約する/継続する」などカテゴリを予測し、**回帰**は翌月支出など連続値を予測し、**時系列予測**は週ごとのクラス需要など将来の推移を予測します。整ってラベル付けされた学習データは、引き続き最終品質を決めます。

**BigQuery ML**は、よく知る**SQL** (`CREATE MODEL`、`ML.PREDICT`)でウェアハウス内にモデルを作成、評価、実行し、不要なデータ移動をなくします。機微な顧客テーブルをBigQueryの統制境界から出さず、コンプライアンスリスクを下げながら数週間の試験を午後の作業に短縮できます。SQLから**Gemini**を呼び出して大量のテキスト意見を要約することもできます。

## 公開日後もMLOpsが重要な理由

最初の学習が終わっても予測モデルは「完成」しません。季節性、料金変更、競合の登場により精度が徐々に下がる**モデルドリフト**が起きます。**MLOps**はAIへ本番運用の技術規律を適用します。データセットとモデル成果物の版管理、定期再学習パイプラインの自動化、稼働中予測品質の監視、劣化モデルの安全なロールバックです。本番モデルごとに精度と費用に責任を持つ所有者を1人定めます。

## BigQuery内でジムの解約リスクを採点

フィットネスチェーンのSQL分析担当者はCSVを1つもエクスポートせず、ロジスティック回帰の解約モデルを学習してスコアを出します。

```sql
-- Train churn classifier directly inside BigQuery
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current active members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

毎朝、高リスク会員IDを店長への連絡リストへ渡し、Lookerダッシュボードで維持成果を追います。同時にマーケティングは**Agent Studio**でGeminiを公式方針PDFとクラス予定へ接続し、現実的な会員質問50件を試し、請求の異議では人への引継ぎができることを確認してからアシスタントを公開します。後に施設担当が壊れたトレッドミル写真を分類したければ、**AutoML**画像分類を使います。これは非構造化写真にSQLテーブルより適します。

## Agent Platform内のガバナンス、セキュリティ、評価

企業リーダーはモデルのデモだけでなく**データプライバシー、アクセス制御、監査可能性**を評価する必要があります。**Gemini Enterprise Agent Platform**では顧客データをGoogle Cloudプロジェクト境界の内側で管理し、**IAM最小権限**、**VPC Service Controls**、**Cloud Audit Logs**を使います。すべてのモデルエンドポイント、根拠付き知識コネクター、エージェントのツール呼び出しが標準の企業セキュリティ制御を継承し、IT管理外のシャドーAPIを作りません。

チームが**Agent Studio**で試作するときは、公開前評価スイートで4要素を確認します。

- **根拠に沿う事実性**: 回答が検証済み方針文書を引用し、存在しない会員規則や割引を作り出さない。
- **安全性と方針準拠**: 公開前に脱獄、攻撃的入力、個人情報抽出プロンプトを試す。
- **遅延と費用の予算**: 繁忙キャンペーンを予算内に保つため、応答時間中央値と会話あたりトークンを測る。
- **人への円滑な引継ぎ**: 請求問題、解約の脅し、怒りを含む発言などの明確な条件で、短い要約付きで訓練済みスタッフへつなぐ。

## MLOpsを測定可能な事業成果へ結び付ける

デプロイ済みの各モデルに簡単な**事業KPIスコアカード**を持たせ、エンジニアリングの精度指標とともに月次確認します。ジムチェーンにとって解約予測自体は目的ではなく、連絡電話で会員を維持して初めて成果です。**BigQuery ML**の予測を**Looker**の維持指標と組み合わせると、連絡作業の人件費が回収できたか、季節的解約の変化で再学習すべきか分かります。

## エージェントの引継ぎとデータフィードバックを運用化

耐久性のある企業AIでは、プロンプト、グラウンディングインデックス、モデル定義を**本番ソフトウェア**として扱います。テンプレートとSQLをGitに保存し、顧客向け指示の変更を相互レビューし、各データスナップショットに版を付け、精度低下時にすぐ戻せるエンドポイントを保ちます。**BigQuery ML**モデルが誤検知したり**Agent Studio**が未知の質問を人へ送ったりしたら、その例を評価用データへ加えます。月次リリースごとに賢く安全になり、事業目標へ近づけます。精度と遅延の自動アラートに加え、モデル所有者を決めると、顧客習慣が変わってもBigQuery ML、AutoML、Agent Studioの投資が劣化せず運用利益を積み上げます。

別のチームがゼロから独自ニューラルネットワークを学習したいと言ったら、最も簡単な段階を再確認します。**BigQuery MLのSQL**、低コードの**AutoML**、**Agent Studio**の根拠付きプロンプトです。多くの企業要件は、より速く統制しやすいこれらの層で解けます。

:::predict データ分析担当者が、BigQuery内のきれいな過去テーブルから次四半期のジム収益を予測したいと考えています。Pythonを学ばず、個人情報をウェアハウス外へ移動しない場合、どのツールが合いますか？
**BigQuery ML**です。分析担当者は標準**SQL**でBigQuery内のモデルを学習、評価、予測でき、データエクスポートをなくしてガバナンス方針を保てます。
:::

:::warning AutoMLとAgent Studioが減らすのはコードであり、評価の責任ではない
低コードツールでも、悪いラベルや試験不足は許されません。生成AIエージェントを有料顧客へ公開する前に、例外、安全方針、人への引継ぎ条件を含む評価スイートを必ず実行します。
:::

:::exam-lens Cloud Digital Leaderがcdl-3.2bで問う内容
**Gemini Enterprise Agent Platform**がモデル、エージェント、学習、提供、**MLOps**を統合する仕組みを説明します。ビジュアルなプロンプトとエージェントのグラウンディングを行う**Agent Studio**、低コードで分類/回帰/時系列予測を行う**AutoML**、エクスポートせずウェアハウス内でSQLを使う**BigQuery ML**、**カスタム学習**を比較します。
:::
