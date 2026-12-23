---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: ja
title: "高性能ブロック・ファイルストレージ: EBS、instance store、EFS、FSx"
summary: "ブロックまたはファイルストレージを選ぶ前に、IOPS、スループット、レイテンシ、共有、障害要件を整理します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief チームに 4 つの異なるストレージ要望がある
ある分析企業は EC2 上で PostgreSQL データベースを運用しており、ピーク時に安定したレイテンシを要する小さなランダム書き込みがあります。バッチワーカーは大きなシーケンシャルファイル向けのスループットが必要です。複数 AZ の Linux アプリサーバーは 1 つのレポートディレクトリを同時マウントする必要があります。Windows チームは Active Directory 制御の SMB アクセスを必要としています。購買依頼では 4 つすべてを高速ストレージと呼んでいますが、変更チケットではそれぞれ別の性能・アクセス目標を定義する必要があります。
:::

## 性能単位と共有モデルを定義する

IOPS は毎秒の操作数、スループットは毎秒のバイト数、レイテンシは 1 操作の所要時間を測ります。アプリが平均 16 KiB の操作を毎秒 18,000 回発行する場合、帯域幅は単純計算で約 281 MiB/s です。いずれか一方の上限に当たると完了操作数が期待を下回るため両方の数値を確認します。リクエストサイズが変われば同じ操作数でも転送量は変わります。読み書き比率、キュー深度、パーセンタイルレイテンシを測定してください。

ブロックデバイスは OS にボリュームを提示し、ファイルサービスは NFS や SMB などのプロトコルで共有パスを公開します。別マシンのプロセスが 1 ディレクトリへ同時読み書きする必要があるか判断してください。ブロックボリュームのアタッチだけでは共有ファイルセマンティクスは生まれません。共有ブロック対応クラスタでも適切な協調制御が必要です。

| ワークロード | 候補 | テストすべき内容 |
|---|---|---|
| EC2 ブートディスクや汎用ブロック | EBS gp3 | ボリュームとインスタンスの IOPS・スループット上限 |
| 厳しいレイテンシ要件の持続的トランザクション I/O | 対応インスタンス上の EBS io2 Block Express | テスト時キュー深度での書き込みレイテンシとスループット |
| EBS 上の大容量シーケンシャルファイル | 適合する場合 EBS st1 | バースト残量を含む実行全体の性能 |
| 再生成可能な一時スクラッチデータ | EC2 instance store | 再構築時間とワーカー消失時の動作 |
| AZ を跨ぐ Linux レポートディレクトリ同時アクセス | Regional Amazon EFS | NFS マウント、操作レイテンシ、スループットモード |
| ディレクトリ ID で共有する Windows ユーザー | Amazon FSx for Windows File Server | SMB パス、Active Directory 権限、必要可用性 |
| Lustre インターフェースと S3 統合の分散計算 | Amazon FSx for Lustre | 並列処理時のスループットと出力の永続化方法 |

## EBS 構成を実際のインスタンス上限と比較する

[EBS gp3 リファレンス](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) はベースライン 3,000 IOPS・125 MiB/s を示しています。現在の AWS リージョン上限は十分なボリュームサイズと必要比率を満たせば最大 80,000 IOPS・2,000 MiB/s に達します。AWS Outposts は別上限です。プロビジョニング性能の引き上げは論理ディスク拡張とは別操作です。たとえば 500 IOPS/GiB の比率では、80,000 IOPS の上限には最低 160 GiB の容量が必要です。

AWS は以前のボリュームを含むすべての io2 ボリュームが Block Express アーキテクチャを使うと説明しています。対応 Nitro ベースインスタンスでは条件を満たせば最大 256,000 IOPS・4,000 MiB/s をサポートできます。[EBS ボリュームタイプ表](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) では gp2 や io1 の上限も区別されます。設計ではインスタンスの帯域幅と IOPS 上限を使ってください。ボリューム側だけ増やしても小さいインスタンスの EBS 上限は超えられません。

シングル AZ ボリュームは自 AZ 内に冗長保存されます。対応構成では gp3 および io2 Multi-AZ ボリュームが別スタンバイ AZ へ同期複製できます。スタンバイレプリカはフェイルオーバーまで読み書き不可です。スタンバイ AZ でのアプリとインスタンス復旧手順を事前リハーサルし、AZ 間コピーの書き込みレイテンシも計測してください。

## テストで使う EBS 構成を調べる

[AWS CLI describe-volumes 例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples) にならい、ボリューム ID を直接指定してプロビジョニング済み IOPS、スループット、接続 AZ を読み取り専用で確認します。例示 ID とリージョンをサンドボックスリソースへ置き換えてください。

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

このシミュレーション gp3 構成は、必要量に対して意図的に不足させた例です。アプリが 18,000 IOPS と約 281 MiB/s を求める場合、両方のプロビジョニング値を上回っています。

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

io2 に課金する前に、適切にサイジングした gp3 と io2 を同じ代表テストで比較してください。使い捨てボリュームに実負荷の読み書き比率を流して、パーセンタイルレイテンシ、操作数、帯域幅、EC2 インスタンスタイプを記録します。他ボリュームも同時に動かしてインスタンスレベルの競合を確認してください。

大きなブロックを流すバッチ処理では、最高 1 分間ではなく入力全体の持続スループットを記録します。1,024 GiB を 1 時間で読むだけでも平均約 291 MiB/s のディスク帯域が必要です。読み書きが同じ経路を共有するなら書き込み分を加え、アプリ処理時間も残してください。キャッシュウォーム後と低速ストレージ特性が表れる大規模データの両方で比較します。

## ファイルパスと障害動作を検証する

Linux レポートディレクトリでは、クライアントがいる各 AZ に Regional Amazon EFS マウントターゲットを配置します。変動負荷で需要に追従させたいなら Elastic スループットを選び、運用モデルに合うなら Provisioned や Bursting も評価してください。2 つの別サブネットからマウントし、アプリ ID で読み書きできることを確認します。Windows と Active Directory 認証なら FSx for Windows File Server で SMB アクセスをテストしてください。

レポートを開く時間と内容を読む時間の両方を記録します。大きなファイル転送はスループットを測りますが、多数の小ファイル一覧・オープンはメタデータ操作にも負荷をかけます。

instance store はホスト接続の一時ブロックデバイスです。永続入力から再構築できるスクラッチ領域には適しますが、途中状態が必要な場合にジョブ末尾の予定コピーだけでは不十分です。永続ストレージへのアプリチェックポイントを使って再起動をリハーサルしてください。S3 連携の高速並列ファイルシステムが必要なら FSx for Lustre を想定クライアント数で評価します。

:::exam-lens I/O 要件とアクセス要件をストレージタイプに一致させる
ボリュームとインスタンスの両方で IOPS、スループット、レイテンシを個別に確認します。ブロックデバイスにはブロックストレージ、共有ファイルへの同時アクセスには EFS や適切な FSx サービスを選んでください。AZ レジリエンスは同時アクセスやポイントインタイムリカバリとは別に検証します。
:::
