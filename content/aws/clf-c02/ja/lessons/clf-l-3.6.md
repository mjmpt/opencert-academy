---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: ja
title: "AWS storage: S3、EBS、file system、lifecycle、backup"
summary: "object/block/file storage、S3 storage class、lifecycle rule、versioning と backup 確認材料 の違いを解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 法律事務所の storage 移行と 10 年 retention
法律事務所は server room を閉じ、頻繁に読む契約書、EC2 database 用 persistent disk、Windows SMB share、支店 WAN cache、central backup を移行します。object、block、file、hybrid、backup service を用途に合わせます。
:::

ある法律事務所がサーバールームを閉鎖しようとしています。スキャンした契約書は最初の 1 か月間は弁護士が頻繁に開きますが、その後はめったに使われず、1 年を過ぎるとほとんど開かれません。ただし、事務所はそれらを 10 年間保管する必要があります。文書管理アプリは EC2 上で動作し、データベース用に高速なディスクを必要としています。Windows ユーザーは現在と同じフォルダ権限を持つ共有ドライブを求めています。回線が遅い 2 つの支社は、最近のファイルにローカルでアクセスしたいと考えています。IT リードに次のチケットが割り当てられました。「各要件に 1 つずつストレージサービスを選び、契約書のコスト計画と、すべてをカバーするバックアップ計画を作成してください。」

## AWS の object、block、file storage

### 3 種類のストレージ

| 種類 | データの格納方法 | AWS サービス | アクセス方法 |
|---|---|---|---|
| **オブジェクト** | フラットなバケット内にメタデータ付きのオブジェクト単位で格納 | **Amazon S3** | 権限があればどこからでも HTTP API 経由 |
| **ブロック** | ハードドライブのようにボリューム上の固定サイズブロックで格納 | **Amazon EBS**、インスタンスストア | EC2 インスタンスにアタッチ |
| **ファイル** | 共有ファイルシステム内のファイルとフォルダ | **Amazon EFS**、**Amazon FSx** | NFS または SMB 経由で複数サーバーからマウント |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** は、オブジェクトを**バケット**に格納します。各オブジェクトにはキー（名前）、データ、メタデータが含まれます。S3 は容量計画不要でスケールし、データを冗長化して格納することで非常に高い耐久性を実現するよう設計されています。バックアップ、データレイク、静的 Web サイト、メディア、アプリケーションファイルなどに利用されます。アクセスは IAM ポリシー、バケットポリシー、ブロックパブリックアクセス設定で制御します。

### S3 ストレージクラス

| クラス | 適した用途 | 特徴 |
|---|---|---|
| **S3 Standard** | 頻繁にアクセスされるデータ | 取り出し料金なし |
| **S3 Intelligent-Tiering** | アクセスパターンが不明または変化するデータ | アクセス階層間でオブジェクトを自動移動 |
| **S3 Standard-IA** | アクセス頻度は低いが即座に読み取る必要があるデータ | ストレージ料金は安いが取り出し料金あり |
| **S3 One Zone-IA** | 低頻度かつ再作成可能なデータ | 1 つのアベイラビリティゾーンのみに保存 |
| **S3 Express One Zone** | 単一 AZ 内で頻繁に使うデータの超低レイテンシー処理 | 高パフォーマンスクラス |
| **S3 Glacier Instant Retrieval** | 四半期に 1 回程度読み取り、ミリ秒単位で必要なアーカイブ | アーカイブ価格で即時アクセス |
| **S3 Glacier Flexible Retrieval** | ほとんど読まれず、数分から数時間の待機が許容されるアーカイブ | 低コスト |
| **S3 Glacier Deep Archive** | 年 1、2 回しか読まれず、数時間の待機が許容される長期保管 | 最も低コスト |

### S3 ライフサイクル

**S3 ライフサイクル**ルールは、経過日数に応じてオブジェクトを安価なクラスへ移動し（**移行アクション**）、不要になったら削除します（**有効期限アクション**）。ルールはバケット全体、プレフィックス、またはタグ付きオブジェクトに適用できます。これにより、手作業でファイルを移動することなく契約書の保管計画を運用できます。

### Amazon EBS とインスタンスストア

**Amazon Elastic Block Store (Amazon EBS)** は、EC2 インスタンス向けのブロックストレージボリュームを提供します。Single-AZ ボリュームは同じアベイラビリティーゾーンの EC2 インスタンスにアタッチします。EBS Multi-AZ は、対応する gp3 と io2 のボリュームを同じリージョン内の別のゾーンに同期レプリケーションします。スタンバイレプリカが読み書きに対応するのはフェイルオーバー後です。インスタンスを停止してもデータは保持されます。**スナップショット**は AWS に保存されるボリュームのポイントインタイムバックアップであり、他のリージョンへコピーできます。ボリュームタイプは汎用 SSD から高負荷データベース向けのプロビジョンド IOPS SSD まで、性能と価格が異なります。

**インスタンスストア**はホストに物理的に接続された一時ディスクです。インスタンスを停止または終了するとデータは失われます。キャッシュや一時データのみに使用してください。

### ファイルストレージ: Amazon EFS と Amazon FSx

- **Amazon EFS** は、NFS 経由の Linux ワークロード向けサーバーレス・エラスティックファイルシステムです。複数のアベイラビリティゾーンにまたがる多数のインスタンスから同時にマウントでき、容量は自動的に伸縮します。
- **Amazon FSx** は一般的なファイルシステムをベースとしたフルマネージドファイルシステムを提供します。**FSx for Windows File Server**（SMB、Active Directory 統合、Windows 権限）、**FSx for Lustre**（ハイパフォーマンスコンピューティング）、**FSx for NetApp ONTAP**、**FSx for OpenZFS** があります。

### ハイブリッドストレージ: AWS Storage Gateway

**AWS Storage Gateway** は、オンプレミスアプリケーションからクラウドストレージへのアクセスを提供します。**Amazon S3 File Gateway** は、S3 バケットをオフィス内の NFS または SMB ファイル共有として提示し、最近のファイル用にローカルキャッシュを備えます。他にもボリュームや仮想テープバックアップを提供するゲートウェイタイプがあります。

### バックアップ: AWS Backup

**AWS Backup** は、EBS、EFS、FSx、RDS、DynamoDB、S3 などのサービスを横断してバックアップを一元化・自動化します。**バックアッププラン**でスケジュール、保持期間、コピールールを定義し、タグでリソースを割り当てます。バックアップボールトが復旧ポイントを保持し、別のリージョンやアカウントへコピーすることもできます。

## 適切な Amazon S3 Storage Class を選ぶ

## bucket を変更せずに storage control を読み取る

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "versioning と lifecycle の設定を確認する",
  "prompt": "保管用 bucket の versioning 状態を確認し、次に lifecycle transition を調べます。書き込み、削除、bucket 設定の変更は行いません。",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell で storage 設定を読み取り専用で確認",
  "envBadge": "ローカル模擬データ",
  "welcome": "training archive fixture。Bucket は oca-training-archive-example です。この simulation は AWS request を送らず、bucket 状態を変更しません。",
  "helpText": "手順 1 では versioning を読みます。手順 2 では lifecycle rule を読みます。移行 rule は backup/restore の成功を証明するものではありません。",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "手順 1: 対象の保管用 bucket について versioning Status を取得します。",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "模擬結果では versioning が有効です。上書き後も以前の object version を保持できますが、復元試験を行ったことや別 backup が存在することは示しません。",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "この作業依頼では読み取り専用の確認を行います。bucket versioning の設定は変更しないでください。"
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "例に示された bucket、status の抽出指定、Region をそのまま使ってください。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "最初の手順は versioning の確認です。lifecycle rule より先に状態を読み取ります。"
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "手順 2: versioning の確認後、同じ bucket の lifecycle rule ID、state、prefix、transition を一覧します。",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "模擬 rule は logs/ prefix に適用され、対象 object を 90 日後に移行します。変更する前に prefix と日数が承認済み保管方針に一致することを確認します。",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "versioning の読み取りは完了しています。同じ保管用 bucket の lifecycle 読み取りに進みます。"
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "この演習は設定変更ではなく調査です。get command で現在の rule を読み取ります。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "作業依頼と照合できるよう、bucket、prefix の抽出指定、出力形式をそのまま使います。"
        }
      ]
    }
  ]
}
```

有効な `GLACIER` transition は backup job 完了とは別です。Lifecycle は storage class transition と expiration、AWS Backup は対応 resource の backup plan と recovery point を管理します。versioning は overwrite 後の旧 version を残せますが、restore test や別 backup を保証しません。承認済み recovery point を隔離先へ restore し、object と access control、所要時間を確認します。live contract bucket を上書きして試さないでください。fixture の logs/ 90 日 rule は 10 年 contract retention を表しません。expiration 前に legal hold と versioned bucket の current/noncurrent version behavior を records owner と確認してください。

## S3 Lifecycle rule で契約書の経年管理を自動化する

IT リードはストレージ計画を作成します。

```text
要件                          サービス                        設定
スキャン済み契約書            Amazon S3 バケット              下記のライフサイクルルール
                              contracts-prod
アプリ用データベースディスク  Amazon EBS gp3 ボリューム       暗号化、日次スナップショット
Windows 共有ドライブ          FSx for Windows File Server     事務所の AD に参加、マルチ AZ 配置
支社オフィス                  Amazon S3 File Gateway          SMB 共有、ローカルキャッシュ
バックアップ                  AWS Backup                      タグ backup=daily によるプラン
```

### 契約書のライフサイクルルール

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

読み取り専用のコマンドで、研修用バケットのバージョニングの状態を調べます。例のルールでは、スキャンを 30 日後に Standard-IA、365 日後に S3 Glacier Deep Archive に移行します。Deep Archive のオブジェクトを参照するには復元リクエストが必要です。本番の削除条件は、記録管理の担当者と保存の起算日と期間を確認してから別途決めます。S3 Lifecycle の日数はオブジェクトの作成時刻を基準とし、契約の締結日や終了日を計算しません。削除防止が必要な場合は、バージョン単位の [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) の保持期限やリーガルホールドを検討します。

### バックアッププラン

AWS Backup プランは毎日 01:00 に実行され、日次バックアップを 35 日間、月次バックアップを 7 年間保持し、月次の復旧ポイントを第 2 リージョンへコピーします。すべての EBS ボリュームと FSx ファイルシステムにタグ `backup=daily` を付与しているため、新しいリソースも自動的に対象に含まれます。

### よくある落とし穴

- **保持が必要なデータにインスタンスストアを使用すること。** インスタンス停止時にデータは失われます。
- **EBS ボリュームを複数インスタンスや別 AZ にアタッチできると考えること。** 共有ファイルには EFS または FSx を使用し、ボリュームの移動にはスナップショットを使用します。
- **Windows ファイル共有に EFS を選ぶこと。** EFS は Linux 向けの NFS です。Windows の SMB 共有には FSx for Windows File Server を使用します。
- **数分以内に必要なデータを Deep Archive にアーカイブすること。** 復元には数時間かかります。Glacier Instant Retrieval または Standard-IA を使用してください。
- **重要なデータの唯一のコピーを One Zone-IA に保存すること。** 単一 AZ にのみ保存されるため、再作成可能なデータのみに使用してください。

### 試験のポイント

- オブジェクト、ブロック、ファイルストレージを区別し、それぞれ S3、EBS、EFS または FSx に対応づける。
- アクセス頻度と取り出し時間から適切な S3 ストレージクラスを選ぶ。
- S3 ライフサイクルルールがオブジェクトを移行および削除する仕組みを説明する。
- インスタンスストアは一時的であり、EBS はインスタンスから独立して永続化することを把握する。
- ハイブリッドアクセスには Storage Gateway、バックアップの一元管理には AWS Backup を識別する。

### まとめ

- S3 はバケット単位のオブジェクトストレージ、EBS は単一インスタンス向けのブロックストレージ、EFS と FSx は共有ファイルシステムです。
- S3 ストレージクラスは、頻繁なアクセス向けの Standard から最も低コストな Glacier Deep Archive まで揃っています。
- ライフサイクルルールは、経過日数、プレフィックス、タグに基づいてオブジェクトを自動で移行および削除します。
- FSx for Windows File Server は Windows 権限付きの SMB 共有を、EFS は Linux 向けの NFS を提供します。
- Storage Gateway はオンプレミス拠点とクラウドストレージを接続し、AWS Backup はバックアッププランを一元管理します。

:::predict 確認前に予測する: 15 台の Windows EC2 が SMB と Active Directory permission を使って同時 mount する共有 file system と、access pattern が全く予測できない S3 data に適する storage class は何ですか。
**1. Amazon FSx for Windows File Server** は SMB/AD の共有 file system です。**2. Amazon S3 Intelligent-Tiering** は access pattern の変化に応じて tier を移します。
:::
:::warning AWS storage のよくある混同
- EC2 Instance Store は stop/terminate で失われる ephemeral storage です。persistent block disk には EBS を使います。
- EFS は Linux NFS、Windows SMB/AD share は FSx for Windows File Server です。
- S3 One Zone-IA は単一 AZ なので、再作成可能な data に限ります。
- Glacier Deep Archive は restore に時間がかかります。即時読み取りが必要なら Glacier Instant Retrieval を検討します。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.6) の確認点
- S3 object、EBS persistent block、Instance Store temporary block、EFS/FSx shared file を区別します。
- Intelligent-Tiering は未知/変化する access、One Zone-IA は再作成可能、Glacier Instant は即時、Flexible は分〜時間、Deep Archive は低価格で時間単位の取得です。
- Lifecycle は transition/expiration、Storage Gateway は hybrid cache、AWS Backup は centralized backup plan を扱います。
:::
