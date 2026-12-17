---
exam: aws-security-specialty
lang: ja
domain_names:
  awsscs-detect: "検出"
  awsscs-incident: "インシデント対応"
  awsscs-infra: "インフラストラクチャのセキュリティ"
  awsscs-iam: "ID とアクセスの管理"
  awsscs-data: "データ保護"
  awsscs-governance: "セキュリティの基礎とガバナンス"
level: 専門知識
summary: 検知、インシデント対応、インフラストラクチャ、アイデンティティ、データ保護、ガバナンスに関する AWS セキュリティコントロールを計画し、運用します。
audience: AWS Certified Security Specialty (SCS-C03) の取得を目指すセキュリティエンジニアおよびクラウド管理者。
goal: 監視と対応からインフラストラクチャ、アイデンティティ、データ保護、ガバナンスまで、6つの試験ドメイン全体にわたって AWS セキュリティコントロールを選択、実装、トラブルシューティングします。
topics:
- アカウントとリージョン全体にわたる検知、ログ記録、監視、アラート
- インシデント対応の計画、テスト、調査、封じ込め、復旧
- エッジサービス、コンピューティングワークロード、ネットワークのインフラストラクチャセキュリティ
- 認証、認可、一時的な認証情報、最小権限
- 暗号化、データ整合性、保持、バックアップ、シークレット、キー管理
- アカウントの一元的なガバナンス、安全なデプロイ、コンプライアンス評価
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement monitoring and alerting solutions
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for network edge services
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain4.html
  title: 'Content Domain 4: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot authentication strategies
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: 'Content Domain 6: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Develop a strategy to centrally deploy and manage AWS accounts
---

このコースは AWS Certified Security Specialty SCS-C03 の試験範囲全体に沿っています。検知とログ記録、インシデント対応、インフラストラクチャセキュリティ、アイデンティティおよびアクセス管理、データ保護、セキュリティの基礎とガバナンスを扱います。各レッスンでは、公式の試験タスクを、テレメトリの検証、影響を受けたワークロードの封じ込め、アクセスコントロールの選択、キーとシークレットの保護、リソースのコンプライアンス評価など、運用上の判断に結び付けます。

練習問題を使って、アカウント、ワークロード、インシデントの各シナリオにおける判断を実践してください。サービスの動作や制限については引用されている AWS ドキュメントを確認し、本番環境に適用する前に、本番以外の環境で変更を検証してください。
