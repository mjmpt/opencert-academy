---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ja
title: "堅牢なデータ層: RDS Multi-AZ、Aurora、DynamoDB、S3 耐久性、RDS Proxy"
summary: "データ保護とフェイルオーバーの選択肢を選び、アプリケーションの再接続と確定済み注文の保護を検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データベース再起動後に注文がオフラインのままになった
ある小売企業はステートレス Web 層と単一 RDS for MySQL データベースを使用しています。メンテナンス中に DB が再起動し、Web サーバーが一斉に接続を開いた結果チェックアウトが 20 分間停止しました。確定済み注文を保護しながら DB インスタンス障害からの復旧を短縮し、誤った一括更新からも復元できることを証明する必要があります。
:::

## 各データストアに復旧要件を割り当てる

注文行は DB ホスト障害後も存続すべきトランザクションを表します。顧客が再サインインできるならセッションは別の復旧要件を持ち得ます。請求書オブジェクトには永続保持と上書き時に旧バージョンを取得する手段が必要です。項目ごとに損失と復旧の期待値を分けて定義すると、ストレージポリシーと事業要件を比較しやすくなります。

耐久性は保存バイトが生き残るか、可用性は要求時に成功するかを指します。Amazon S3 Standard は年間耐久性 99.999999999%、可用性 99.99% で設計され、1 AZ 全体の喪失に耐えます。S3 One Zone-IA は 1 AZ 内で冗長保存するため、その AZ 喪失時に再作成できるデータに適します。請求書履歴には AZ 要件を満たすクラスを選び、上書き後に旧版が必要なら S3 Versioning を有効化してください。運用者が旧版を見つけて復元する手順もテストします。

単一 AZ の EBS ボリュームを持つ EC2 インスタンスはそのボリュームの AZ 境界に従います。スナップショットは別ボリュームを作る復旧点になりますが、その時点以降の注文は再生しません。対応する gp3 および io2 の Multi-AZ ボリュームはスタンバイ AZ へ同期レプリケーションできます。[EBS Multi-AZ ボリュームガイド](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) がボリュームフェイルオーバー、スタンバイインスタンスへのマウント、アプリ再起動手順を説明しています。スタンバイレプリカはフェイルオーバーまで読み書き不可です。複数インスタンスで AZ 横断の共有ファイルが必要なら Regional Amazon EFS や対応プロトコルの Multi-AZ Amazon FSx を評価してください。

## データベース構成とエンドポイントを選ぶ

RDS Multi-AZ DB インスタンスは別 AZ に同期スタンバイを 1 台持ち、RDS がそこへフェイルオーバーできます。スタンバイはフェイルオーバー用のため読み取りはプライマリを使います。スタンバイからも読み取りたい場合、対応エンジンの RDS Multi-AZ DB クラスターは 3 AZ にライター 1 台と読み取り可能スタンバイ 2 台を提供します。エンジン、バージョン、リージョンを確認してください。非同期リードレプリカは別方式の読み取りオフロードであり、独自のレプリカ遅延と昇格動作を持ちます。

Aurora は DB インスタンスが 1 台でも複数 AZ のストレージノードへクラスターボリュームを複製します。コンピュートフェイルオーバー向けにはライターと別 AZ に Aurora Replica を配置してください。既存レプリカがあれば昇格でき、なければ新規作成となるため時間がかかります。注文書き込みにはクラスターエンドポイントを使い、昇格後も同じエンドポイントで再接続させます。遅延許容レポートにはリーダーエンドポイントを使います。接続をレプリカへ分散するため、持続接続を 1 本保つクライアントはクエリごとに別レプリカへ移るとは期待しないでください。

Aurora Global Database は読み取りと災害復旧向けにセカンダリリージョンを追加します。プライマリリージョンからのレプリケーションは非同期です。計画的スイッチオーバーと非計画フェイルオーバーは異なる操作です。障害演習では最新復旧トランザクションと選択リージョンでの書き込み再開時間を測定してください。

## フェイルオーバーテスト前に接続設定を調べる

[Aurora エンドポイントガイド](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) は `describe-db-clusters` でエンドポイント属性を取得する方法を示しています。この読み取り専用版はサンドボックスクラスター 1 つを対象にエンドポイントとメンバーを表示します。`orders-training` とリージョンを置き換えてください。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

演習前にライターとマークされたメンバーとエンドポイントを記録し、承認済みフェイルオーバー後に再度確認します。選択メンバーがライター役割を持ち、アプリが引き続きクラスターエンドポイントまたは想定プロキシを使っていることを確かめてください。各メンバーのインスタンスと AZ も記録します。メンバー一覧だけでは別 AZ 配置や顧客向けチェックアウト復旧までは証明できません。

RDS Proxy は DB 接続をプール・再利用します。短命なアプリ接続の急増による枯渇を防ぎ、新ライターへの切り替え時の影響を軽減できます。一部のアプリ動作はクライアントセッションを接続へ固定（pinning）します。小さなプールで共有できると仮定せず、実際のドライバーとクエリパターンで接続数と pinning を測定してください。中断トランザクションはエラーを返し得るため、結果不明時は安定したクライアント送信 ID で注文存在を確認し、DB 制約で重複を防ぎます。

コミット確認応答を受け取る前に接続が切れた場合、同じ送信 ID での再試行で確認できます。遅延レプリカでの見落としを避けるため結果確認にはライターエンドポイントを使ってください。プール待機、昇格、重いクエリのどれが遅延原因か分かるよう、接続取得エラーとトランザクション実行エラーを別々に計測します。

## フェイルオーバー、レプリケーション、ポイントインタイムリカバリを分ける

複数リージョンからアクセスする DynamoDB セッションでは、グローバルテーブル作成時に整合性モードを選びます。Multi-Region eventual consistency（MREC）は非同期複製し last-writer-wins で競合解決します。Multi-Region strong consistency（MRSC）はレプリカ配置とリージョン要件を伴う別オプションです。対応リージョンとレイテンシ予算に合うか確認してください。単一リージョンテーブルでも 1〜35 日の DynamoDB ポイントインタイムリカバリ（PITR）を使えます。新テーブル復元時はリクエスト受付前に接続先と設定を確認してください。

誤った SQL 更新は冗長コピーへほぼ即座に反映されます。分離 DB で意図的な誤更新前の既知時点へ復元するリハーサルを行い、注文 ID と合計のサンプルを照合してください。別個のフェイルオーバー演習では、最終確認済み注文時刻、最初の再接続、障害後最初の成功書き込み、重複送信数を記録します。

:::exam-lens 説明された障害に対応する機構を選ぶ
自動フェイルオーバーにはスタンバイ配置、読み取りトラフィックには読み取り可能レプリカまたはリーダーエンドポイント、論理データ損失には復旧ポイントを使います。接続圧迫が原因なら RDS Proxy を追加します。DB モード選択前に、必要なレジリエンスが AZ 範囲かリージョン全体かを確認してください。
:::
