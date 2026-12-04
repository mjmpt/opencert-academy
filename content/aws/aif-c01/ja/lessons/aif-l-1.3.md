---
id: aif-l-1.3
exam: aif-c01
lang: ja
title: "AI/ML 開発ライフサイクル: パイプラインの各段階、モデルソース、本番運用の選択肢"
summary: "ビジネス目標から監視までの ML パイプラインの各段階、モデルの入手元、本番環境での提供方法、および各段階を支える AWS サービスを解説します。"
---

## シナリオ

ある電力会社は、今後 90 日以内に故障する可能性が高い変圧器を予測し、停電前に現場チームが交換できるようにしたいと考えています。データサイエンティストが前四半期にノートブックで有望なモデルを作成しましたが、それを本番環境へ移行する方法、所有者、精度を維持する方法を誰も把握していません。運用マネージャーはチケットを起票しました。「フェーズ 2 の予算を承認する前に、データから本番モデルまでの再現可能なプロセスを、明確な段階と AWS サービス名付きで整理してほしい。」クラウドアーキテクトがライフサイクルを設計します。

## 押さえておくべきこと

### ML パイプラインの各段階

AWS Well-Architected Machine Learning Lens では、ML ライフサイクルを一連のフェーズとして整理しています。平易に言うと次のとおりです。

1. **ビジネス目標と問題設定（Problem framing）**: モデルがどの意思決定を支援し、成功をどう測定するかを定めます。「計画外の変圧器停電を 20 パーセント削減する」が目標です。問題設定ではこれを ML タスクへ落とし込みます（90 日以内に故障するかどうかの二値分類）。
2. **データ収集**: センサー計測値、保守記録、気象データ、設備の経過年数などをソースシステムから Amazon S3 などの中央ストアへ集約します。
3. **データ準備（前処理）**: 欠損値の補完、単位の統一、データソースの結合を行い、トレーニング・検証・テストセットに分割します。
4. **特徴量エンジニアリング**: 生データをモデルが学習できる入力へ変換します（「過去 30 日間の平均油温」「前回点検からの経過年数」など）。特徴量はフィーチャーストアに保存して共有できます。
5. **ラベリング**: 教師あり学習では、各トレーニング例に正解が必要です。この例では、計測時点から 90 日以内にその変圧器が故障したかどうかです。
6. **モデルトレーニング**: トレーニングデータに対してアルゴリズムを実行します。
7. **ハイパーパラメータチューニング**: アルゴリズムの設定値（木の深さや学習率など）を複数試し、最良の組み合わせを採用します。
8. **評価**: 問題設定時に決めた指標を用いて、未知のデータに対するモデル性能を測定します。
9. **デプロイ**: エンドポイント、バッチジョブ、または API としてモデルを推論に利用できる状態にします。
10. **監視とフィードバック**: 本番環境でモデルを監視し、データや品質のドリフトを検出し、新たにラベル付けされたデータを再トレーニングへ戻します。

パイプラインは一方向の線ではなくループです。監視の結果がデータ収集やトレーニングへとフィードバックされます。

### 各段階を支える AWS サービス

| 段階 | AWS サービスまたは機能 |
|---|---|
| データの収集と保存 | Amazon S3、AWS Glue |
| データの準備 | SageMaker Data Wrangler、AWS Glue |
| 特徴量の保存と共有 | SageMaker Feature Store |
| データのラベリング | SageMaker Ground Truth |
| トレーニングとチューニング | SageMaker AI トレーニングジョブ、自動モデルチューニング |
| ノーコードでの構築 | SageMaker Canvas |
| 事前トレーニング済みおよびオープンモデル | SageMaker JumpStart、Amazon Bedrock |
| モデルの登録と承認 | SageMaker Model Registry |
| デプロイ | SageMaker AI エンドポイント、バッチ変換 |
| 監視 | SageMaker Model Monitor |
| 全体フローの自動化 | SageMaker Pipelines |

試験ガイドでは、ビジネスユーザーがデータ・レポート・AI アシスタントを扱うワークスペースである **Amazon Quick**、および開発者のコード作成・変更を支援する AWS の AI ツールである **Kiro** も挙げられています。それぞれの位置付けを把握しておけば十分です。Quick はビジネスユーザー側、Kiro は開発者側、Bedrock と SageMaker AI はモデルの構築と実行側です。

### モデルの入手元

- **オープンソースまたはサードパーティの事前トレーニング済みモデル**: 大規模データで他の組織がトレーニングしたモデルから開始します。SageMaker JumpStart や Amazon Bedrock で多数提供されており、時間とトレーニングコストを節約できます。
- **ファインチューニング済みモデル**: 事前トレーニング済みモデルをベースに、自社データで追加トレーニングして独自タスクに適応させます。
- **ゼロからトレーニングするカスタムモデル**: 自社データでモデルを最初から構築します。変圧器故障予測のような表形式データの課題では一般的かつ低コストです。一方、大規模な基盤モデルをゼロからトレーニングすることは、コストに見合うケースがほとんどありません。

### 本番環境でモデルを利用する方法

| オプション | 内容 | トレードオフ |
|---|---|---|
| マネージド API サービス | Amazon Bedrock の基盤モデルなど、プロバイダーがホストするモデルを呼び出す | インフラ管理不要、従量課金、ランタイムの制御範囲は狭い |
| セルフホスト API | SageMaker AI エンドポイントや自社管理コンテナなど、自身のエンドポイントにモデルをデプロイする | 完全な制御とカスタマイズが可能、サイズ設計・スケーリング・パッチ適用・キャパシティ課金は自社負担 |

## 実際の仕組み

アーキテクトはフェーズ 2 向けのライフサイクル計画を作成しました。

```text
Transformer failure model: lifecycle plan (ticket OPS-3310)

Goal       Cut unplanned transformer outages by 20% in 12 months
Framing    Binary classification: fail within 90 days (yes/no), weekly score per asset
Data       SCADA sensor exports + maintenance system + weather -> s3://grid-ml-raw/
Prepare    Glue job nightly: clean, join, aggregate per asset per week
Features   oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store (shared with the reliability team)
Labels     From outage records: failed_within_90d = 1 / 0
Train      SageMaker AI training job, XGBoost built-in algorithm, tuning on recall
Evaluate   Hold-out year 2025, minimum recall 0.75 at precision 0.30
Register   SageMaker Model Registry, status PendingManualApproval
Deploy     Batch transform every Monday 05:00 -> list for field crews
Monitor    SageMaker Model Monitor on input data; quarterly review of recall
Retrain    Every quarter, or when drift alarm fires
```

### このケースでバッチとセルフホストを選んだ理由

現場チームは月曜の朝に 1 週間の作業計画を立てます。ミリ秒単位での応答は誰も必要としないため、週次のバッチ変換の方がリアルタイムエンドポイントより低コストです。また、電力会社の独自データに基づくカスタム XGBoost モデルであるため、マネージド FM API を呼び出すのではなく SageMaker AI 上にセルフホストします。

### 責任分担の明確化

計画では段階ごとに責任者を定めました。データ収集と準備はデータエンジニアリングチーム、トレーニングと評価はデータサイエンティスト、レジストリでのモデル承認は運用マネージャー、デプロイと監視はプラットフォームチームが担当します。責任の明確化によって、ノートブックが本番プロダクトへと変わりました。

## よくある落とし穴

- **問題設定を省くこと。** 明確な目標と成功指標がなければ、モデルが十分かどうか判断できません。
- **テストデータをトレーニングに混入させること（データリーク）。** テストセットがトレーニングや特徴量設計に影響すると、評価スコアが実性能より高く見えてしまいます。
- **デプロイをゴールとみなすこと。** データの変化に伴いモデルは劣化します。監視と再トレーニングはライフサイクルの一部です。
- **基盤モデルをゼロからトレーニングすること。** 事前トレーニング済みモデルから始めて適応させる方がはるかに低コストです。
- **Ground Truth と Model Monitor を混同すること。** Ground Truth はトレーニング前のデータラベリング、Model Monitor はデプロイ後のモデル監視に使います。

## 試験のポイント

- ML パイプラインの各段階を正しい順序に並べ、各段階で何を生成するかを説明できるようにする。
- 指定された段階を支援する AWS サービス（Ground Truth、Feature Store、Data Wrangler、Model Registry、Model Monitor、Pipelines）を挙げらるようにする。
- モデルの入手元（オープンソースの事前トレーニング済みモデル、ファインチューニング済みモデル、カスタムトレーニング）を説明する。
- 本番環境でのモデル利用において、マネージド API サービスとセルフホスト API を比較する。
- Amazon Bedrock、SageMaker AI、Amazon Quick、Kiro のそれぞれの位置付けを認識する。

## まとめ

- ML ライフサイクルは、ビジネス目標からデータ、特徴量、トレーニング、評価、デプロイ、監視へと進み、ループして戻ります。
- SageMaker AI は Ground Truth、Feature Store、トレーニング、Model Registry、エンドポイント、Model Monitor、Pipelines など大半の段階をカバーします。
- モデルは事前トレーニング済みソース、ファインチューニング、またはカスタムトレーニングから得られます。
- マネージド API はインフラ運用を不要にし、セルフホストエンドポイントは運用負荷と引き換えに高い制御性を提供します。
- モデルを継続的に維持するため、各段階に明確な責任者を割り当てます。
