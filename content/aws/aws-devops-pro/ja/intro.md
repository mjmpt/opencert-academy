---
exam: aws-devops-pro
lang: ja
domain_names:
  awsdop-1: "SDLC の自動化"
  awsdop-2: "構成管理と IaC"
  awsdop-3: "耐障害性の高いクラウドソリューション"
  awsdop-4: "モニタリングとログ記録"
  awsdop-5: "インシデントとイベントへの対応"
  awsdop-6: "セキュリティとコンプライアンス"
level: プロフェッショナル
summary: DOP-C02 の全範囲にわたり、安全で信頼性が高く、可観測な AWS デリバリーシステムを設計、運用する準備をします。
audience: デリバリー、インフラストラクチャ、レジリエンス、運用、インシデント対応、セキュリティの各分野で、AWS 認定 DevOps エンジニア プロフェッショナルの取得を目指すエンジニアと管理者。
goal: ソフトウェアデリバリー、インフラストラクチャの自動化、レジリエントなシステム、モニタリング、イベント対応、セキュリティガバナンスに適した AWS サービスと運用管理策を選択します。
topics:
- CI/CD パイプライン、自動テスト、アーティファクト管理、デプロイ戦略
- Infrastructure as Code、構成管理、アカウントガバナンス、フリートの自動化
- 高可用性、スケーリング、バックアップ、復旧、モニタリング、ログ記録、トラブルシューティング
- イベント駆動型のインシデント対応、アイデンティティ管理、セキュリティ管理策、監査証跡
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement CI/CD pipelines
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipeline-types.html
  title: Pipeline types
  checked: '2026-12-13'
  expect:
  - V2 type pipelines have the same structure as a V1 type
---

リリースに失敗し、ある AWS リージョンで古いビルドが稼働したままになっています。まず、パイプラインを通じてコミットを追跡し、各アカウントにどのアーティファクトが届いたか、デプロイをどのロールが承認したかを確認します。次に、メトリクス、ログ、デプロイイベントを使って、ロールバックするか続行するかを判断します。

このコースでは、DOP-C02 の各ドメインにわたってその作業を学びます。デプロイ戦略を比較し、Infrastructure as Code を管理し、障害に備え、インシデント対応を自動化します。各段階で権限と監査記録を確認します。本番環境に適用する前に、サンドボックスで変更を練習します。
