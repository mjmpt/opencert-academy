---
id: aif-l-2.3
exam: aif-c01
lang: ja
title: "生成 AI アプリケーション構築のための AWS サービス、インフラ、コストのトレードオフ"
summary: "各生成 AI 要件に適した AWS サービス（Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick、Kiro）、マネージドサービスの利点、およびオンデマンド・バッチ・Provisioned Throughput・リージョン・カスタムモデルによるコスト変化を解説します。"
---

## シナリオ

ある中堅保険会社では 4 つの生成 AI アイデアが承認されましたが、プラットフォームチームは小規模です。保険金請求部門はドキュメント要約ツールを求めています。データサイエンスチームは内部を検証できるオープンウェイトモデルで実験したいと考えています。IT 部門はサービスデスクのチケットを起票する社内エージェントを望んでいます。ビジネスアナリストは自然言語でデータに質問できる環境を求めています。プラットフォームリードは使用すべき AWS サービスを推奨する必要があり、財務担当者は本番稼働前のコストモデルを求めています。「何をいつ支払うのか、利用量が 2 倍になったら請求額はどう変わるのか。」

## 押さえておくべきこと

### 生成 AI 向けの主要 AWS オプション

| サービス | 概要 | 最適な用途 |
|---|---|---|
| Amazon Bedrock | AWS や他社プロバイダーの基盤モデルを単一 API で利用できるフルマネージドサービス。Knowledge Bases、Guardrails、評価、モデルカスタマイズも提供 | 大半の生成 AI アプリ: インフラを管理せずに FM を呼び出す |
| Amazon SageMaker AI | 選択したインスタンス上でモデルの構築、トレーニング、ファインチューニング、ホスティングを行うプラットフォーム | モデル、トレーニング、ホスティングを完全に制御したい場合 |
| SageMaker JumpStart | 自身のアカウント内にデプロイ・ファインチューニングできる事前トレーニング済みモデルやオープンモデルを集めた SageMaker AI 内のハブ | 自社エンドポイント上でオープンモデルを実験したい場合 |
| Amazon Bedrock AgentCore | 任意のフレームワークやモデルでエージェントを大規模にデプロイ・運用するためのプラットフォームサービス（Runtime、Memory、Gateway、Identity、Policy、Observability） | 本番環境のエージェント運用 |
| Strands Agents | コードでエージェントを構築するための AWS 製オープンソース SDK | AgentCore などで動作するエージェントロジックの開発 |
| Amazon Quick | ビジネスユーザー向けの AI ワークスペース（リサーチ、自動化フロー、ダッシュボード、アシスタント） | コーディングなしで自社データと AI を活用したいビジネスユーザー |
| Kiro | エージェントを活用してコードの作成・変更を行う AWS の AI 開発ツール | アプリケーションを構築する開発者 |

### AWS 生成 AI サービスの利点

- **アクセシビリティと低い導入障壁**: GPU クラスタを構築せずに API からモデルを呼び出せます。
- **効率性と市場投入までのスピード**: 検索、ガードレール、評価などのマネージド機能により、数か月分の独自開発を省けます。
- **コスト効率**: オンデマンドの従量課金により、プロトタイプ段階で遊休ハードウェアを抱える必要がありません。
- **ビジネス目標への適合性**: 多様なモデルから選べるため、ユースケースごとに品質と価格のバランスを最適化できます。

### AWS インフラストラクチャの利点

- **セキュリティ**: IAM によるアクセス制御、AWS KMS による暗号化、AWS PrivateLink によるプライベート接続、AWS CloudTrail によるログ記録。
- **コンプライアンス**: AWS サービスは多数のコンプライアンスプログラムに対応しており、レポートは AWS Artifact から入手できます。
- **責任共有モデル**: AWS がインフラストラクチャを保護し、顧客がデータ、アクセス、プロンプト、アプリケーションを保護します。
- **安全性**: Amazon Bedrock Guardrails などのツールにより有害なコンテンツをフィルタリングできます。
- **データの取り扱い**: Amazon Bedrock では、モデルプロバイダーが Bedrock のモデルデプロイアカウント内にある顧客のプロンプトや生成結果へアクセスしないことが明記されています。

### コストのトレードオフ

| オプション | 課金方式 | トレードオフ |
|---|---|---|
| オンデマンド（On-demand） | 入力トークンおよび出力トークン単位 | コミットメント不要で使った分だけ支払い。クォータと共有キャパシティの制約あり |
| バッチ推論（Batch inference） | オンデマンドより割安なトークン単価 | 結果は後から返る。大規模なオフラインジョブに最適 |
| Provisioned Throughput | モデルユニットあたりの時間課金（1 か月または 6 か月のコミットメント選択可） | 安定した高ボリューム向けにキャパシティを保証。アイドル時も課金される。一部カスタムモデルで必須 |
| サービスティア | Priority は Standard より高価、Flex は安価 | 価格とレイテンシー優先度のトレードオフ |
| クロスリージョン推論 | 同一地理領域内の複数リージョンへリクエストをルーティング | 可用性とスループットが向上。データレジデンシー要件を確認する必要あり |
| カスタムモデル | 処理トークンあたりのトレーニング費、月次モデル保管費、推論費 | タスク性能が向上するが、追加コストと保守が必要 |
| SageMaker AI でのセルフホスティング | インスタンス時間課金 | 完全な制御が可能だが、利用の有無にかかわらずキャパシティに課金される |

試験範囲には他にも、**応答性**（高速なモデルや優先キャパシティは高価）、**可用性と冗長性**（マルチリージョン構成は高価）、**性能**（大型モデルほどトークン単価が高い）、**リージョンカバレッジ**（すべてのモデルが全リージョンで利用できるわけではない）といった要因が含まれます。

## 実際の仕組み

プラットフォームリードは推奨構成とコストモデルをまとめました。

```text
GenAI platform recommendation (PLAT-58)

1. Claims document summarizer
   Service: Amazon Bedrock, on-demand, mid-size text model
   Nightly backlog of old claims: Bedrock batch inference (lower price)
2. Open-weights experiments
   Service: SageMaker JumpStart, deploy to a SageMaker AI endpoint in the data science account
   Cost control: auto-stop dev endpoints at 19:00
3. Service desk agent
   Service: Strands Agents code on AgentCore Runtime, ticket API via AgentCore Gateway
4. Analyst questions on data
   Service: Amazon Quick for business users

Cost model for item 1 (monthly)
  New claims: 40,000 x (3,000 input + 400 output tokens)
  Input:  120 M tokens    Output: 16 M tokens   -> on-demand price list x volume
  Backlog: 200,000 claims once -> batch inference at the discounted batch price
  If usage doubles: on-demand cost doubles linearly
  Review point: if steady volume passes the break-even with Provisioned Throughput,
                compare 1-month commitment price per model unit with on-demand spend
```

### 損益分岐点の考え方

オンデマンドのコストはトークン数に比例して直線的に増えます。Provisioned Throughput はモデルユニットごとの定額時間課金です。利用量が少ない場合やスパイクがある場合は、アイドル時の課金がないオンデマンドの方が安価です。一方、安定的かつ大量の利用がある場合は定額課金の方がトークン課金より安くなる可能性があり、キャパシティも保証されます。プラットフォームリードは月次レビューを設定し、要約ツールのオンデマンド支出が必要なモデルユニットのコストを上回った時点でテストを実施して判断することにしました。

### リージョンの選択

この保険会社は請求データを EU 内に保持する義務があります。チームは選択したモデルが利用可能な EU リージョンを選び、クロスリージョン推論を使用する場合もリクエストが EU リージョン内に留まるよう EU の地理プロファイルを選択しました。

## よくある落とし穴

- **パイロット段階で Provisioned Throughput を購入すること。** コミットメントは安定した実績ボリューム向けです。まずはオンデマンドから始めてください。
- **大量のバックログにリアルタイム呼び出しを使うこと。** 結果を待てる場合はバッチ推論の方が安価です。
- **SageMaker AI エンドポイントを起動したまま放置すること。** セルフホストエンドポイントはトラフィックがなくても時間単位で課金されます。
- **すべてのモデルがすべてのリージョンにあると思い込むこと。** 設計前にモデルの提供状況とデータレジデンシーを確認してください。
- **セキュリティにおける顧客側の責任を忘れること。** AWS はクラウド自体を保護し、顧客はデータ、アクセス、アプリケーションを保護します。

## 試験のポイント

- 要件を Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick、Kiro に対応付ける。
- マネージド生成 AI サービスの利点（導入障壁の低減、スピード、効率、コスト）を説明する。
- AWS インフラストラクチャのセキュリティ、コンプライアンス、責任共有モデルの利点を説明する。
- オンデマンド、バッチ、Provisioned Throughput、カスタムモデルのコストと、レイテンシー・可用性・リージョンの影響を比較する。

## まとめ

- Bedrock は多数の FM へのマネージドな入り口であり、SageMaker AI と JumpStart はオープンモデルの完全な制御を提供します。
- AgentCore はエージェントを運用し、Strands Agents はエージェントを構築し、Amazon Quick はビジネスユーザー向け、Kiro は開発者向けです。
- オンデマンドはトークン課金、バッチはオフライン処理向けに割安、Provisioned Throughput は時間課金で固定キャパシティを確保します。
- カスタムモデルにはトレーニング費と保管費が加わり、セルフホストエンドポイントはアイドル中も課金されます。
- リージョン、可用性、レイテンシーの選択はいずれも請求額に影響します。
