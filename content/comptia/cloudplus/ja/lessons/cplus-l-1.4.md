---
id: cplus-l-1.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.4]
lang: ja
title: "オブジェクト、ブロック、ファイル ストレージを、合う階層とディスクで選ぶ"
summary: "オブジェクト、ブロック、ファイルのストレージを比較し、ホットからアーカイブまでの階層を実際のクラスと最小保管期間に対応づけ、IOPS とスループットで SSD と HDD をどう分けるかを示します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Storage classes for Amazon S3 (AWS)"
    checked: 2027-01-02
    expect:
      - "s3 standard-ia and s3 one zone-ia"
      - "minimum storage duration"
      - "amazon s3 charges a retrieval fee for these objects"
  - url: https://learn.microsoft.com/en-us/azure/storage/common/storage-introduction
    title: "Introduction to Azure Storage (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "block-level storage volumes for azure vms"
      - "object store for text and binary data"
      - "managed file shares for cloud or on-premises deployments"
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2027-01-02
    expect:
      - "minimum storage duration"
      - "99.999999999% annual durability"
      - "low-cost, highly durable storage service"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "deliver a consistent baseline throughput performance of 125 mib/s"
      - "maximum of 2,000 mib/s"
      - "can provision additional iops"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "volume throughput up to 4,000 mib/s"
      - "provisioned iops up to 256,000"
      - "nitro-based instances"
  - url: https://aws.amazon.com/s3/pricing/
    title: "Amazon S3 pricing and minimum storage durations (AWS)"
    checked: 2027-01-02
    expect:
      - "S3 Glacier Deep Archive"
      - "180 days"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types (AWS)"
    checked: 2027-01-02
    expect:
      - "99.99999999% (10 nines)"
      - "99.9999% (6 nines)"
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS)"
    checked: 2027-01-02
    expect:
      - "synchronously replicates your data across two availability zones"
      - "two availability zones in the same aws region"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Alderbridge University の画像アーカイブ

同大学の研究所は、40 TB の顕微鏡画像を 2 台の分析サーバーに付けたブロック ボリュームに置いています。各実験の画像は 6 週間は集中的に読まれ、その後はほとんど読まれませんが、すべての TB が同じ汎用 SSD に残っています。助成金のレビューでは、データ量がほぼ同じなのに請求が増えた理由が問われました。研究所の管理者は 1 週間で、最近の画像を速いまま保ち、残りを安い場所へ移しても参照ツールを壊さない階層化計画を出す必要があります。

:::

## 3 つのストレージ種別と、それぞれが公開するもの

オブジェクト ストレージは、キーの下にオブジェクト全体を保持し、HTTP で提供します。Azure Blob Storage はテキストとバイナリ データのオブジェクト ストアと説明され、S3 と Google Cloud Storage も同じモデルです。オブジェクトは書き込み、読み取り、コピー、削除ができますが、マウントはしません。メタデータが一緒に移動するので、画像、バックアップ、ログ、静的アセットに向きます。

ブロック ストレージは、VM にディスクのように振る舞うボリュームを公開します。Azure のマネージド ディスクは Azure VM 向けのブロックレベル ストレージ ボリュームで、Amazon EBS は EC2 に同じものを提供します。ボリュームをインスタンスに付け、ファイル システムを置くと、OS からデバイスに見えます。遅延が低くサイズは固定で、データベースが求めるのはこれです。

ファイル ストレージは、ネットワーク プロトコル経由で共有ディレクトリを公開します。Azure Files は、クラウドとオンプレミスの展開向けにマネージド共有を提供し、SMB、NFS、REST で到達でき、Windows、Linux、macOS といった OS からマウントできます。クラウドへ移した後も、従来のアプリが同じファイル API を呼び続けられるのは、この種別です。

| 種別 | 扱う単位 | プロトコル | 典型的なワークロード | Azure の例 |
|---|---|---|---|---|
| オブジェクト | キーの下のオブジェクト全体 | HTTP REST | 画像、バックアップ、ログ、静的サイト | Azure Blob Storage |
| ブロック | ディスクとしてフォーマットするボリューム | VM に接続するデバイス | データベース、ブート ボリューム、分析サーバー | Managed Disks |
| ファイル | 共有ディレクトリ | SMB、NFS | 従来のアプリ、共有構成、ホーム ドライブ | Azure Files |

## 階層はアクセス パターンと最小期間に従います

クラウド ストレージは容量だけでなくアクセスにも課金します。ホット階層は 1 GB あたりの単価が高く、読み取りはほぼ無料です。コールド階層は 1 GB あたりが安い代わりに、取得料金と最小保管期間が加わります。落とし穴は期間です。早く削除しても移しても、最小期間の分は課金されます。

Amazon S3 がその型を決めています。Standard は新しいオブジェクトの既定クラスです。Standard-IA と One Zone-IA は、長期保持でめったに読まれないデータ向けです。オブジェクトは今でもミリ秒アクセスが可能で、S3 は取得料金を課金します。どちらのクラスも最小保管期間は 30 日で、128 KB より小さいオブジェクトは 128 KB として課金されます。アーカイブ側には 3 つのクラスが加わります。Glacier Instant Retrieval (ms アクセス)、数分で取り出せる Glacier Flexible Retrieval、ほとんど読まれないデータ向けの S3 Glacier Deep Archive です。

GB 単位で課金する同じ形を、Google Cloud のストレージも名前と期間を変えて使います。Standard はホット データ向け、Nearline は月 1 回未満しか読まれないデータ向け、Coldline と Archive はさらに冷たいデータ向けです。表には、GB 単位の取得料金と、Nearline の 30 日、Coldline の 90 日、Archive の 365 日という最小期間が載ります。すべてのクラスが年間耐久性 99.999999999% という同じ高い値を共有するので、階層間の違いは可用性と取得で、データ損失のリスクではありません。

| 実務上の階層 | Amazon S3 のクラス | Google Cloud のクラス | 最小期間 | 取得 (GB 単位) |
|---|---|---|---|---|
| ホット | S3 Standard | Standard | なし | 料金なし |
| ウォーム | S3 Standard-IA | Nearline | 30 日 | 料金あり (GB 単位) |
| コールド | Glacier Instant Retrieval | Coldline | 90 日 | 料金あり (GB 単位) |
| アーカイブ | S3 Glacier Deep Archive | Archive | Deep Archive は 180 日、Google Archive は 365 日 | 料金あり。S3 は先に復元が必要 |

プロバイダーがその階層を何と呼んでも、データを移す前に 3 つの列を読みます。GB あたりの料金、取得料金、最小期間です。

## 小さいランダム読み取りには SSD、ストリーミングには HDD

ディスクの種類は、コストの判断の前に性能の判断です。AWS によれば、SSD ボリュームは小さな読み書きが多いトランザクション ワークロード向きで、そこでは IOPS が重要です。HDD ボリュームは大きなストリーミング ワークロード向きで、そこではスループットが重要です。

汎用 SSD の gp3 は基準性能として 3,000 IOPS と 125 MiB/s を提供します。ボリューム容量とは別に性能を調整でき、AWS の現行ドキュメントでは 1 ボリュームあたり最大 80,000 IOPS、2,000 MiB/s とされています。ただし IOPS とスループットの比率、および接続先インスタンスの上限が適用されます。プロビジョンド IOPS SSD の io2 は、より安定した低遅延 I/O が必要なワークロード向けです。AWS は、対応する Nitro ベースのインスタンスで io2 Block Express が最大 256,000 IOPS、4,000 MiB/s に達すると記載しています。インスタンス側の上限で実効値が低くなる場合があります。従来の 64,000 IOPS と 1,000 MiB/s は、対応する io2 Block Express の現行最大値ではありません。サイズを決める前に、ボリュームとインスタンスの現行表を確認してください。

覚えやすい型があります。HDD は 1 MiB の I/O で測るのは大きなブロックを順に動かす作りだからで、SSD は 16 KiB の I/O で測るのは小さなランダム操作を多数こなす作りだからです。

## IOPS、スループット、ボリューム コストをまとめて見積もる

両者は I/O サイズで結び付きます。片方にもう片方を掛けると上限が出ます。

```text
gp3 at 16,000 IOPS, 16 KiB per I/O
throughput = 16,000 x 16 KiB = 256,000 KiB/s
           = 256,000 / 1,024 = 250 MiB/s   (the gp3 cap)

st1 at 500 IOPS, 1 MiB per I/O
throughput = 500 x 1 MiB = 500 MiB/s       (the st1 cap)
```

同じ計算で、ワークロードの I/O パターンとプロバイダーの上限を分けて考えられます。16,000 IOPS、1 回あたり 16 KiB なら、算術上は 250 MiB/s です。この値は gp3 の現行上限である 1 ボリュームあたり 2,000 MiB/s を下回ります。したがって 300 MiB/s の要件は、gp3 ボリュームの上限だけでは否定できません。ボリュームを選ぶ前に、プロビジョニングした IOPS とスループットの比率、および接続先インスタンスの EBS 帯域を確認します。インスタンス側の上限に達しているなら IOPS を増やしても改善しません。

同じ算術はオブジェクトにも当てはまります。1 枚 60 KB ほどのサムネイルを 100,000 枚アップロードする研究所は、およそ 5.7 GiB を保存しますが、低頻度アクセス クラスでは全オブジェクトが 128 KB の最小値で課金されます。

```text
stored  = 100,000 x 60 KB  = 6,000,000 KB  = 5.7 GiB
billed  = 100,000 x 128 KB = 12,800,000 KB = 12.2 GiB
```

同じバイト数で課金額が 2 倍を超え、しかもこれは取得料金の前です。小さなオブジェクトは標準クラスに置くか、階層を下げる前に大きなオブジェクトへまとめます。AWS は S3 Intelligent-Tiering でこれを明示し、128 KB 未満のオブジェクトは監視されず、頻繁アクセス階層にとどまります。

## 耐久性、冗長性、ゾーンの問い

耐久性と可用性は別の約束です。耐久性はバイトが今も存在する確率で、可用性は今すぐ到達できる確率です。AWS は、すべての S3 ストレージ クラスが高い耐久性を備えるとしたうえで、回復性で区別しています。Standard-IA は複数の可用性ゾーン (AZ) にデータを置き、One Zone-IA は 1 つのゾーンに置いてそのゾーンを失うと残りません。書面上は Standard-IA と同じ耐久性でも、実際の可用性は低く、AWS が再現可能なデータとレプリカに勧めるのはそのためです。

Azure は別の道を取ります。データの複数のコピーを保存し、データセンター間や地理的なリージョン間でレプリケートするかを選べます。冗長性のオプションはストレージ アカウントに属するので、リージョン コピーが要る設計は早めにアカウント構成を計画します。

EBS は、単一 AZ と Multi-AZ ボリュームで異なる耐久性目標を示しています。単一 AZ の io2 は 99.999%、他の単一 AZ ボリューム種別は 99.8% から 99.9% を目標に設計されています。Multi-AZ の gp3 は 99.9999%、io2 は 99.99999999% を目標に設計されています。Multi-AZ は、第 2 の可用性ゾーンにある待機系へ同期レプリケーションする明示的なボリューム構成です。すべての gp3 や io2 ボリュームに備わる性質ではありません。これらの数値を使う前に、ボリューム種別と構成を確認してください。リージョンをまたぐ復旧には、スナップショットとオブジェクト レプリケーションが別の選択肢として残ります。

## 参照を壊さずにデータを階層間で移す

オブジェクトを下の階層へ移す仕組みは 3 つあります。ライフサイクル ルールは、自分で書いたスケジュールで移行します。S3 Intelligent-Tiering はアクセスを監視し、30 日読まれなければ低頻度階層へ、90 日でアーカイブの即時アクセスへ、180 日でオプションのアーカイブ階層へ移します。Autoclass はバケットで同じ役割を果たします。3 つとも自動で、参照ツールには同じオブジェクト キーが見えます。

変わるのは遅延とコストです。Glacier Flexible Retrieval や Deep Archive への移行は、復元するまでオブジェクトを利用できなくし、復元には数分から数時間かかります。ミリ秒 (ms) アクセスを保つ Instant Retrieval クラスが、研究所の参照ツールの求めるものです。すると同大学の階層化計画は自然に決まります。6 週間未満の画像は性能重視のストレージか標準のオブジェクト クラスに残し、それより古い画像は即時取得のコールド クラスへ、毎日読まれるプロジェクトのメタデータはホットに置きます。取得料金は古い実験を開き直すまれな機会にだけ発生し、参照ツールはエラーを見ません。

:::warning 読み戻せない階層

チームがコスト削減のために 30 日より古いものをすべて深いアーカイブ クラスへ移すライフサイクル ルールを設定し、次の監査で、コンプライアンス ツールがそれらのファイルをオンデマンドで読む前提だと分かります。プレフィックス全体の復元には数時間かかり、節約を超える取得料金が出ます。ルールを書く前に、データの利用者と遅延要件を洗い出します。即時アクセスが要る利用者がいるなら、ルールは即時取得クラスで止めます。

:::

:::exam-lens 種別、階層、ディスクの順に合わせる

目標 1.4 は 3 つの別々の判断を扱い、1 つのシナリオがしばしばそれらを混ぜます。まずデータのアクセス方法で種別を選びます。HTTP でオブジェクト全体か、マウントするボリュームか、共有ディレクトリかです。次に読み取り頻度と、最小期間と取得料金で階層を選びます。最後に支配的な指標でディスクを選びます。小さなランダムなトランザクション I/O なら IOPS、大きなストリーミング I/O ならスループットです。よくある誤りは、ミリ秒で読める必要があるデータにコールド階層を選ぶこと、またはクラス ページが耐久性は同じで下がったのは可用性だと言うのに、安い階層ほど耐久性が弱いと想定することです。

:::
