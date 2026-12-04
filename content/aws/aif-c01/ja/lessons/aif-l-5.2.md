---
id: aif-l-5.2
exam: aif-c01
lang: ja
title: "AI のガバナンスとコンプライアンス: AWS サービス、データガバナンス、およびガバナンスプロセス"
summary: "ガバナンスとコンプライアンスを支援する AWS サービス（AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail、AWS Trusted Advisor）、AI のデータガバナンス戦略、および Generative AI Security Scoping Matrix などのフレームワークを用いたガバナンスレビューの進め方を解説します。"
---

## シナリオ

ある欧州の保険会社では、公開の生成 AI アプリを使った社員向けチャットボットから、独自の不正検知モデル、Amazon Bedrock 上でファインチューニングした保険金請求要約ツールまで、11 件の AI プロジェクトが進行しています。新しく着任した最高コンプライアンス責任者（CCO）は、これらの一元的な台帳も、共通のレビュープロセスも、監査人向けの一貫した証跡も存在しないことに気付きました。取締役会からは 1 四半期以内に AI ガバナンスプログラムを策定するよう求められました。どのプロジェクトにどのリスクがあり、何を証明すべきか、どの頻度でレビューし、どの AWS サービスから証跡を取得するのかを明確にする必要があります。

## 押さえておくべきこと

### ガバナンスとコンプライアンスのための AWS サービス

| サービス | 概要 | AI ガバナンスでの用途 |
|---|---|---|
| AWS Config | リソースの構成と変更履歴を記録し、ルールに照らして評価する | トレーニングデータ用バケットが暗号化かつ非公開のまま維持されていることを証明し、承認済み設定からの逸脱を検出する |
| Amazon Inspector | EC2、コンテナイメージ、Lambda 関数向けの自動脆弱性管理 | AI アプリを実行するコンテナや関数に含まれる脆弱なパッケージを検出する |
| AWS Artifact | AWS のコンプライアンスレポートや契約書を取得するセルフサービスポータル | 外部監査人向けに AWS の監査レポート（SOC や ISO レポートなど）をダウンロードする |
| AWS CloudTrail | アカウント内の API アクティビティを記録する | 誰がどのモデルを呼び出し、ガードレールを変更し、トレーニングジョブを開始したかを追跡する |
| AWS Trusted Advisor | セキュリティ、コスト、パフォーマンス、耐障害性のベストプラクティスに照らしてアカウントをチェックする | 公開されたアクセス設定、MFA 未設定、アイドル状態のリソースを検出する |

さらに AWS Audit Manager を使えば、証跡を継続的に収集し、各種コンプライアンスフレームワークに対応付けることもできます。

### データガバナンス戦略

- **データライフサイクル**: トレーニングデータ、プロンプト、出力、埋め込みを含め、データの作成、利用、アーカイブ、削除の流れを定義します。
- **ロギング**: アクセスやモデルとのやり取り（CloudTrail、モデル呼び出しログ）を保護されたストレージに記録します。
- **データレジデンシー（Residency）**: 法令や契約で求められる AWS リージョン内にデータを保持し、推論がどこへルーティングされるかも確認します。
- **モニタリング**: 設定、アクセス、モデルの振る舞いを継続的に監視します。
- **オブザベーション（Observation）**: 利用パターン、出力、インシデントを定期的に確認し、新たなリスクを発見します。
- **リテンション（保持期間）**: データやログは必要かつ規定された期間だけ保持し、その後削除します。

### ガバナンスプロセス

- **ポリシー**: AI の許容される利用方法、承認済みモデルとプロバイダー、利用可能なデータ分類、人間による監督要件を明文化したルール。
- **レビュー頻度（Review cadence）**: リスクに応じたレビュー間隔。たとえば高リスクは四半期ごと、低リスクは年次、さらに大きな変更のたびに実施します。
- **レビュー戦略**: 技術レビュー（セキュリティ、評価結果）、ビジネスレビュー（目標を引き続き満たしているか）、法務・倫理レビュー（公平性、知的財産権、プライバシー）。
- **ガバナンスフレームワーク**: AI システムを分類・評価するための体系的な枠組み。試験では AWS の **Generative AI Security Scoping Matrix** が挙げられています。
- **透明性基準**: モデルカード、AI が使用されていることの利用者への通知、公開ポリシー。
- **チームトレーニング要件**: AI を構築または利用するスタッフは、ポリシー、リスク、自身の責任についてトレーニングを受ける必要があります。

### Generative AI Security Scoping Matrix

このマトリクスは、他社製アプリを利用する形態から独自モデルを一から構築する形態まで、ソリューションのうち自社が所有・管理する範囲の大きさによって生成 AI の利用を分類します。自社が所有する範囲が広いほど、セキュリティとガバナンスの責任も大きくなります。

| スコープ | 説明 | 例 |
|---|---|---|
| 1 コンシューマーアプリ | 公開されている生成 AI サービスを利用する | 社員が公開チャットボットを利用する |
| 2 エンタープライズアプリ | 生成 AI 機能を備えたサードパーティ製業務アプリを利用する | AI 機能が組み込まれた SaaS ツール |
| 3 事前トレーニング済みモデル | API 経由で既存の FM 上に自社アプリを構築する | Amazon Bedrock の FM を呼び出すアプリ |
| 4 ファインチューニング済みモデル | 自社データで FM をカスタマイズする | ファインチューニングした請求要約モデル |
| 5 自社トレーニングモデル | 独自モデルを一からトレーニングする | 自社データのみでトレーニングしたモデル |

スコープ 1 と 2 では、利用ポリシー、共有するデータ、ベンダー規約がガバナンスの中心になります。スコープ 3〜5 では、アプリケーションセキュリティ、データ保護、モデルカスタマイズ、評価、運用全般まで自社の責任範囲が広がります。

## 実際の仕組み

コンプライアンス責任者は次のような AI ガバナンスプログラムを策定します。

```text
AI governance program (board paper GOV-2026-04)

1. Inventory (all 11 systems) with scoping matrix level, owner, data classes, risk tier
   ID   System                    Scope  Risk   Review cadence
   A01  Staff public chatbot      1      Med    6 months + usage policy
   A04  CRM with AI email drafts  2      Med    6 months + vendor review
   A06  Claims Q&A on Bedrock     3      High   Quarterly
   A07  Fine-tuned summarizer     4      High   Quarterly + on retrain
   A09  Fraud model (SageMaker)   5      High   Quarterly + on retrain

2. Policies: acceptable use, approved models list, no customer data in scope 1 tools,
   human review for decisions affecting customers

3. Evidence (per AWS account)
   AWS Config rules: S3 encryption, no public buckets, CloudTrail enabled
   CloudTrail organization trail -> central log archive account
   Bedrock model invocation logging for A06, A07 (encrypted, 1-year retention)
   Inspector on all AI app containers and Lambda functions
   Trusted Advisor security checks reviewed monthly
   AWS Artifact reports supplied to external auditors

4. Data governance: EU Regions only; retention: prompts 1 year, training data per
   contract; deletion procedure tested twice a year

5. Training: all AI project staff complete the AI policy course yearly
```

### A07 の四半期レビュー

レビュー資料パックには、モデルカードと最新の評価結果、トレーニングデータ用バケットの AWS Config 準拠状況、カスタムモデルやガードレールを変更した人物の CloudTrail 記録、アプリコンテナに対する Inspector の検出結果（重大な未対応項目がないこと）、請求担当者による出力サンプルレビュー、前回レビュー以降のインシデントが含まれます。委員会は承認、条件付き承認、または一時停止を判断します。

## よくある落とし穴

- **台帳（インベントリ）がないこと。** 社員による公開ツールの利用を含め、把握していない AI システムは統制できません。
- **すべてに画一的なレビュープロセスを適用すること。** リスクとスコープ水準に応じて労力を配分する必要があります。
- **AWS Artifact と CloudTrail を混同すること。** Artifact は AWS のコンプライアンスレポートを提供し、CloudTrail は自社アカウントの API アクティビティを記録します。
- **AWS Config と Amazon Inspector を混同すること。** Config はリソース構成の準拠状況を追跡し、Inspector はソフトウェアの脆弱性を検出します。
- **保持ルールなしでログを取ること。** ポリシーと法令が求める期間だけ保護して保持し、予定どおり削除する必要があります。

## 試験のポイント

- AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail、AWS Trusted Advisor をそれぞれのガバナンス要件と対応付ける。
- データガバナンス戦略（ライフサイクル、ロギング、レジデンシー、モニタリング、オブザベーション、リテンション）を説明する。
- ガバナンスプロセス（ポリシー、レビュー頻度、レビュー戦略、フレームワーク、透明性基準、トレーニング）を説明する。
- Generative AI Security Scoping Matrix を使ってソリューションの位置付けと責任範囲を判断する。

## まとめ

- AWS Config は構成準拠を証明し、Inspector は脆弱性を検出し、Artifact は AWS のレポートを提供し、CloudTrail はアクティビティを記録し、Trusted Advisor はベストプラクティスをチェックします。
- データガバナンスはライフサイクル、ロギング、レジデンシー、モニタリング、リテンションをカバーします。
- ガバナンスプログラムには台帳、ポリシー、リスクベースのレビュー頻度、スタッフ教育が必要です。
- Scoping Matrix はコンシューマーアプリから自社トレーニングモデルまでを分類し、所有範囲が広いほど責任が増えます。
- AWS サービスから得られる証跡により、レビューと監査を再現可能な形で運用できます。
