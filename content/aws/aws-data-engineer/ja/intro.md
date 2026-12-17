---
exam: aws-data-engineer
lang: ja
domain_names:
  awsdeng-ingest: "データの取り込みと変換"
  awsdeng-store: "データストア管理"
  awsdeng-ops: "データ運用とサポート"
  awsdeng-security: "データのセキュリティとガバナンス"
level: アソシエイト
summary: データ取り込み、変換、データストア、運用、セキュリティ、ガバナンスを網羅し、DEA-C01に備えます。
audience: データフロー図を読み、AWSサービスを運用できる、DEA-C01に備えるデータエンジニア。
goal: 鮮度、信頼性、再実行の要件を満たすデータ取り込み経路と処理方式を選択します。
topics:
- バッチおよびストリーミングのデータ取り込み方式
- Kinesis Data Streams、Amazon Data Firehose、Amazon S3
- 配信の再試行、重複の処理、冪等性のある処理
- AWS Glue ETLとジョブブックマーク
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: DEA-C01 Domain 1 task statements (AWS)
  checked: '2026-12-13'
  expect:
  - 'Task 1.1: Perform data ingestion.'
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams? (AWS)
  checked: '2026-12-13'
  expect:
  - collect and process large streams of data records in real time
---

このコースでは、DEA-C01の出題範囲全体に備えるデータエンジニアを支援します。バッチおよびストリーミングのデータ取り込み、変換、オーケストレーション、プログラミングの概念、ストレージの選択、カタログ化、スキーマ、パイプライン運用、データ品質、アクセス制御、暗号化、プライバシー、監査の準備を扱います。レッスンでは運用シナリオを用いて、各AWSサービスの選択を鮮度、信頼性、復旧、コスト、ガバナンスの要件と結び付けます。技術的な説明はすべて、公開されているAWSドキュメントに基づき、架空の職場設定を使用しています。
