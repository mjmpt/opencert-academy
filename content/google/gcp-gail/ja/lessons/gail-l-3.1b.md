---
id: gail-l-3.1b
exam: gcp-gail
lang: ja
title: "本番環境での生成 AI の監視、評価、管理"
summary: "モデルのバージョンと廃止を管理し、オフラインとオンラインでエージェントを評価し、品質ドリフトと KPI を追跡し、Cloud Observability で監査し、Feature Store で RAG を拡張する方法を解説します。"
---

## シナリオ

Gemini Enterprise Agent Platform で顧客サポートエージェントを公開してから 6 か月後、ある E コマース企業では、解決率の低下と顧客からの苦情の増加に気づきました。返品ポリシーのルールは先月変更され、トラフィックはモバイルの音声トランスクリプトへと移行しました。さらに、エンジニアリングチームには、基盤となる Gemini モデルのバージョンが来四半期に廃止日を迎えるという通知が届きました。オペレーションのリーダーは、主要業績評価指標（KPI）を追跡し、品質ドリフトを自動で検出し、ワークフローを壊さずにモデルのバージョンを更新し、エージェントのすべての操作をセキュリティの観点から監査し、カタログの拡大に合わせて RAG の検索を高速に保つための明確な計画を求めています。

## 押さえておくべきこと

### モデルのバージョン、廃止スケジュール、アップグレード

生成 AI モデルは急速に進化するため、本番環境のチームは、デプロイしたエンドポイントを恒久的なものとして扱うのではなく、モデルのライフサイクルを積極的に管理する必要があります。Gemini Enterprise Agent Platform では、一般提供（GA）のモデルは 2 つのライフサイクル階層に分かれます。

- **標準の 12 か月モデル。** 最初のリリースから少なくとも 12 か月間利用できます。公表された廃止日が早められることはありません。
- **利用期間の短いモデル。** 置き換えモデルがリリースされ、廃止日が発表されるまで利用可能な状態が続きます。スケジュールが決まった後は、移行のために少なくとも 45 日間が与えられます。

廃止されるモデルのバージョンごとに、推奨される置き換えモデル ID が示されます。正確なモデルのバリアントと置き換え先は、ライフサイクル表で確認してください。Gemini 2.5 Pro、Flash、Flash-Lite は 2026-10-20 に廃止されました。これらは過去の例であり、新しい作業で選ぶエンドポイントではありません。現在の廃止に対応するときは、アプリケーションの構成を推奨される置き換え先に更新し、重要な機能とプロンプトの回帰テストを実行してから、標準のリリースパイプラインでデプロイしてください。

### デプロイ前後の構造化されたエージェント評価

エージェントを評価するには、マルチターンの会話全体にわたって、最終的な回答と中間のツール呼び出しの両方を確認する必要があります。Gemini Enterprise Agent Platform の Gen AI 評価サービスでは、評価を 4 つのフェーズに分けて整理しています。

1. **設計。** エージェントのタスク、会話のコンテキスト、任意のユーザーシミュレーションの計画を指定して、評価ケースを定義します。
2. **実行。** エージェントに対して推論を実行し、実際または模擬の会話トレースを生成します。
3. **採点。** 自動評価者を使ってメトリクスを算出します。参照ベースのメトリクス（Exact Match など）は、出力を既知の正解と比較します。一方、参照フリーのメトリクス（Helpfulness、Task Success、Safety など）は、本番環境のトレースや模擬トレースを直接評価します。
4. **改善。** 判定結果と失敗のパターンを分析し、プロンプトの最適化またはツールの修正を適用して再テストします。

チームは、このフレームワークをローカルでの開発の反復時と、過去のトレースや合成ベンチマークに対するデプロイ済みエージェントの評価の両方で使います。手作業でのテスト作成なしにカバレッジを広げるために、3 つの機能が役立ちます。マルチターンの対話を合成する **シナリオ生成とユーザーシミュレーション**、モックのツールデータや模擬の HTTP 503 エラー、レイテンシのスパイクを注入する **環境シミュレーション**、そしてセッション全体で指示への順守を検証するために自動評価者を使う **マルチターン評価** です。

### オンラインモニター、品質ドリフト、本番環境の KPI

リリース前のテストに合格しても、品質が長期間保たれるとは限りません。本番環境では、エージェントは **品質ドリフト**、つまり利用者の行動の変化、新しい俗語、外部データソースの変化によって、時間とともに性能が観測可能な形で低下する現象に直面します。

**Online Monitors** は、通常 10 分ごとにスケジュールされた評価ループを実行して、ドリフトを継続的に検出します。

- **クエリ。** Cloud Trace と Cloud Logging からライブの会話トレースを抽出します。期間やトークン使用量などの任意のフィルタを使用できます。
- **評価。** Gemini Enterprise Agent Platform の Evaluation Service を使い、応答の品質、安全性、ハルシネーション率などのメトリクスで、抽出したトレースを非同期に採点します。
- **報告。** 判定結果を Cloud Logging に書き込み、数値のスコアを Cloud Monitoring のダッシュボードにエクスポートします。

大量のトラフィックを扱うアプリで評価コストを抑えるため、管理者はサンプリング割合と、1 回の実行あたりの最大サンプル数の上限を設定します。Online Monitors は、OpenTelemetry のスパンとイベント（`gen_ai.agent.name`、`gen_ai.conversation.id`、`gen_ai.input.messages`、`gen_ai.output.messages`、`gen_ai.system_instructions`、`gen_ai.tool.definitions`）に依存しています。`OnlineEvaluator` はプロジェクトレベルのサービスアカウント（P4SA）で実行され、プロジェクト内のエージェントに接続できるため、作成権限は承認された管理者に限定すべきです。

オンライン評価と並行して KPI を追跡すると、品質を経営層向けのダッシュボードとして見える化できます。チームは、ビジネス KPI（タスク成功率、封じ込め率、顧客満足度）と、Cloud Observability で公開される技術 KPI（総セッション数、セッションあたりのターン数、入力トークンと出力トークンの使用量、レイテンシのパーセンタイル（p50、p95、p99）、エラー率、クォータ失敗）を組み合わせます。

### フルスタックの可観測性、監査、Feature Store

Cloud Observability は、Agent Platform、Agent Gateway、Model Armor にまたがるメトリクス、分散トレース、ログを一元化します。エージェントの Observability タブ内では、Overview、Evaluation、Models（モデルごとのレイテンシ、呼び出し数、クォータエラー）、Tools（ツールごとのレイテンシ、呼び出し回数、ツール未使用の頻度）、Usage（コンテナの CPU、メモリ、トークン）、生の Logs の専用ビューを確認できます。さらに、ステップごとの Traces と Topology の依存関係マップも利用できます。

| 機能 | 主な目的 | 主要なシグナルや出力 | 本番での頻度 |
|---|---|---|---|
| モデルのバージョンとライフサイクル | エンドポイントの廃止前に移行を計画する | リリース日、廃止日、置き換え ID | 利用期間が短いモデルは最低 45 日前の通知、GA は 12 か月以上 |
| エージェント評価 | マルチターンのタスク、ツール、耐障害性をテストする | トレース、Exact Match、Task Success、Safety の判定 | ローカルでの反復とリリース前またはトレース評価 |
| Online Monitors | 本番環境の品質ドリフトを自動で検出する | ハルシネーション、安全性、応答品質の時系列データ | スケジュールされたループ（通常 10 分ごと） |
| Cloud Observability と監査 | 稼働状況、レイテンシ、コスト、セキュリティ監査を追跡する | p50/p95/p99 のレイテンシ、トークン、`is_agentic=true` のログ | インラインのゲートウェイでの適用。ほぼリアルタイムのログ |
| Feature Store | RAG 向けに低レイテンシのベクトル埋め込みを提供する | BigQuery を基盤とする `FeatureOnlineStore` の類似度検索 | RAG Engine 向けのリアルタイムなオンライン検索 |

セキュリティとコンプライアンスの観点では、Gemini Enterprise Agent Platform は Cloud Logging に **デュアルアトリビューションロギング** を記録します。エージェントが利用者の代わりに動作するとき、監査ログと実行ログには、SPIFFE のエージェント ID と、操作を開始した人間の ID の両方が記録され、`is_agentic=true` のタグが付きます。チームは、ログを改ざん検知可能でロックされた Write-Once-Read-Many（WORM）ログバケット（1 日から 3,650 日までのエントリを保持）にルーティングするか、SIEM 分析のために Google SecOps、Pub/Sub、BigQuery にエクスポートできます。Agent Gateway と Model Armor のインラインの制御は、ポリシー違反をリアルタイムで同期的に遮断します。一方、**Agent Anomaly Detection** はセッションのテレメトリを非同期に評価し、Security Command Center に `AGENT_SESSION_ANOMALY` の検出結果を表示します。インシデントの対応中には、エージェントのランタイムを削除するか、リビジョンのトラフィックを別へ振り向けることで、即座の緊急停止として機能します。IAM と Unified Access Policy の更新は通常約 2 分で反映されますが、7 分以上かかる場合もあります。これらの更新は新しい送信呼び出しをブロックしますが、確立済みのストリームを必ず終了するわけではありません。即時に停止するには、Agent Runtime のデプロイを削除するか、既知の正常なリビジョンにトラフィックを振り向け、拒否ルールも適用してください。

低レイテンシの検索を実現する選択肢の一つが **Feature Store** です。`FeatureOnlineStore` としてプロビジョニングし、最適化されたオンラインサービングを有効にして、`FeatureView` 経由で BigQuery テーブルに接続すると、Feature Store は RAG Engine 向けのマネージドなベクトルデータベースとして機能します。大規模な文書コーパスに対して低レイテンシのベクトル類似度検索（`DOT_PRODUCT_DISTANCE` を使う近似最近傍探索）を実行し、VPC Service Controls と CMEK にも対応します。

## 実際の仕組み

E コマースの運用チームは、ドリフトを止め、次に予定されているモデルのアップグレードに備えるため、週次と自動化されたガバナンスのループを導入します。

```text
1. Continuous Drift Detection (Online Monitors + Cloud Observability)
   * Online Monitor runs every 10 minutes on 10% of live traces (capped per run).
   * Tracks Safety, Hallucination rate, and Task Success KPIs in Cloud Monitoring.
   * Tools view flags rising p95 latency on the order-lookup tool.

2. Retrieval Scaling (RAG Engine + Feature Store)
   * Updated return-policy chunks and embeddings are stored in BigQuery.
   * FeatureOnlineStore serves approximate nearest neighbor search at low latency.

3. Safe Model Version Upgrade (Model Lifecycle + Agent Evaluation)
   * Team updates staging config from retiring model ID to recommended replacement.
   * Agent evaluation replays multi-turn traces and simulates HTTP 503 tool errors.
   * After passing quality, safety, and latency thresholds, traffic shifts to the new revision.

4. Security Audit Trail (Cloud Logging + Security Command Center)
   * Dual-attribution logs (is_agentic=true) feed a locked WORM audit bucket and SIEM.
```

自動化されたオンラインのスコアリングと、アップグレード前のトレースの再生を組み合わせることで、チームは返品ポリシーのドリフトを修正し、置き換えモデルを検証し、監査人に対してコンプライアンスを証明できます。

## よくある落とし穴

- **エンドポイントが故障するまで、モデルの廃止通知を無視すること。** 公表された廃止日を過ぎるまで待つと、本番環境で突然エラーが発生します。置き換えモデルの ID を早めに追跡し、ステージング環境でアップグレードをテストしてください。
- **完全なエージェントのトレースではなく、最終的な回答だけを評価すること。** エージェントは、誤ったツールを呼び出した後や、静かに失敗した後にも、もっともらしい回答を返すことがあります。マルチターンのトレースとツール呼び出しのメトリクスを確認してください。
- **上限を設けずに、100% のトラフィックで Online Monitors を有効にすること。** 上限のないオンライン評価は評価コストを膨らませます。サンプリング割合、トレースのフィルタ、1 回の実行あたりの最大サンプル数を設定してください。
- **OpenTelemetry の環境属性を設定し忘れること。** エージェントが必要な `gen_ai.*` のスパンと推論イベントの詳細をエクスポートしない限り、Online Monitors と可観測性ダッシュボードは空のままです。
- **アクティブな侵害の最中に、IAM の拒否ルールが反映されるのを頼りにすること。** ポリシー更新には数分かかることがあり、確立済みのストリームを終了しません。ランタイムを削除するかトラフィックを振り向け、拒否ルールも適用して新しい呼び出しをブロックしてください。

## 試験のポイント

- Gemini Enterprise Agent Platform が GA モデルのライフサイクルのスケジュールと置き換えモデル ID を公開していること、そしてチームが廃止日より前にテストして移行する必要があることを理解する。
- エージェント評価の 4 つのフェーズ（設計、実行、採点、改善）と、ユーザーシミュレーション、環境シミュレーション（HTTP 503 やレイテンシのスパイクの注入）、マルチターンの自動評価者などの機能を理解する。
- Online Monitors が、サンプリングされたトレースを採点し、メトリクスを Cloud Monitoring にエクスポートすることで、本番環境の品質ドリフトを検出するスケジュールされた仕組みであると認識する。
- Cloud Observability を運用 KPI（レイテンシのパーセンタイル、トークン使用量、エラー率、ツールごとのメトリクス）およびデュアルアトリビューションの監査ログ（`is_agentic=true`）と結び付ける。
- Feature Store が、BigQuery を基盤とするマネージドのオンラインストアであり、大規模な RAG Engine 向けに低レイテンシのベクトル類似度検索を提供すると識別する。

## まとめ

- アクティブなバージョン管理では、モデルの廃止日を追跡し、切り替え前に推奨される置き換えモデルを、業務上重要なテストで検証します。
- エージェント評価では、参照ベースと参照フリーのメトリクスを使い、模擬ユーザーや障害を注入したツール環境とあわせて、マルチターンのトレースを採点します。
- Online Monitors は、稼働中の OpenTelemetry トレースを定期的にサンプリングし、品質ドリフトを検出して、KPI を Cloud Logging と Cloud Monitoring に報告します。
- Cloud Observability、デュアルアトリビューションロギング、ロックされた監査バケット、Security Command Center の異常検知によって、エンドツーエンドの運用とセキュリティの可視性が得られます。
- Feature Store は、BigQuery で管理される埋め込みに対して、RAG Engine 向けの低レイテンシのオンラインベクトル検索を提供します。
