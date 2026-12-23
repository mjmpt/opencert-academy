---

id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: ja
title: "Cloud Storage のストレージクラス、Autoclass、データベースの Google Cloud への移行"
summary: "Standard、Nearline、Coldline、Archive が、ストレージ料金とアクセスのコストをどのようにトレードオフするか、Autoclass が何をするか、既存のデータベースを移行またはモダナイズする方法を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/storage/docs/availability-durability
    title: "Data availability and durability (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["asynchronous", "replication"]
  - url: https://cloud.google.com/database-migration/docs/mysql/promote-migration
    title: "Promote a MySQL migration (Database Migration Service documentation)"
    checked: 2026-12-23
    expect: ["Stop all writes", "replication delay"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES
    title: "gcloud storage objects describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a Cloud Storage object", "--raw"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES
    title: "gcloud storage buckets describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["Describe a Cloud Storage bucket", "--raw"]
  - url: https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status
    title: "View a bucket's Autoclass status (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["terminalStorageClass", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket
    title: "Get the lifecycle configuration for a bucket (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["lifecycle_config", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects#resource
    title: "Cloud Storage JSON API Objects resource"
    checked: 2026-12-23
    expect: ["storageClass", "timeCreated"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/buckets#resource
    title: "Cloud Storage JSON API Buckets resource"
    checked: 2026-12-23
    expect: ["autoclass.terminalStorageClass", "lifecycle"]
  - url: https://cloud.google.com/storage/docs/object-holds
    title: "Object holds (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["individual objects", "temporary holds"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["SetStorageClass", "object hold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 保管費用レビューと保証期限が迫るMySQL
地域の法律事務所には、案件ファイルを終了後最低7年間保持する社内方針があります。進行中の案件は弁護士が毎日開き、終了済みの案件は控訴のときだけ参照します。3年以上前のファイルはほとんど開かれませんが、削除はできません。同時に、請求アプリはハードウェア保証が次四半期で切れる古い自社管理MySQLサーバー上で動いています。IT管理者は2つの関連チケットを受け取りました。長期ストレージ費用を安全に下げること、停止時間を抑えて請求DBを期限切れサーバーから移すことです。
:::

## Cloud Storageクラス: アクセス頻度に価格を合わせる

**Cloud Storage**内のすべてのオブジェクトには**ストレージクラス**があります。重要なのは、**4クラスとも高い耐久性とミリ秒単位の高速アクセスを提供する**ことです。Archiveからの読み取りも時間単位ではなくミリ秒単位です。クラスによって変わるのは**月額保存料金**、**データ取得料金**、**最低保存期間**です (期間前に削除または移行した場合、残り日数分が請求されます)。

| ストレージクラス | 最低保存期間 | 想定アクセス頻度 | 法律事務所の例 |
|---|---|---|---|
| **Standard** | なし | 頻繁 (ホット) | 進行中案件ファイル、Webサイト資産 |
| **Nearline** | **30日** | 月1回程度かそれ以下 | 直近の月次バックアップ |
| **Coldline** | **90日** | 四半期に1回程度かそれ以下 | 1～3年前に終了した案件 |
| **Archive** | **365日** | 年1回未満 | 3～7年前の法的保持アーカイブ |

低温クラスほど**GB単位の保存料金は安く**、**読み取りや取得料金は高く**なります。毎朝読むレポートをArchiveへ置くと、取得料金が増えて月額請求がかえって高くなることがあります。

### Object Lifecycle ManagementとAutoclassの違い

Cloud Storageには、時間経過に合わせてオブジェクトのクラスを自動変更する方法が2つあります。

- **Object Lifecycle Management**: 管理者が明示的に定義したルールを実行します (例: 365日後にColdline、1,095日後にArchiveへ移行)。保持規則とアクセス減少時期が予測可能な場合に向きます。
- **Autoclass**: 実際のアクセス状況を監視し、未使用オブジェクトを低温階層へ移し、アクセスされたオブジェクトをAutoclassの移行規則に沿ってStandardへ戻します。どのフォルダが次に低温化するか予測できないバケットに向きます。

コンプライアンス規則で固定日程が必要なら**Object Lifecycle Management**、過去のアクセス頻度が不明または大きく変動するなら**Autoclass**を選びます。

## Google Cloud CLIでオブジェクトクラスとバケット方針を確認

バケットを変更する前に、オブジェクトのメタデータと今後の移行を制御するバケット設定を調べます。法律事務所の架空の`oca-law-review-2026`プロジェクトには、シミュレーション用バケットが2つあります。`firm-case-files`には明示的なライフサイクル規則があり、`firm-scans-misc`では弁護士が古いスキャンを不規則に開くためAutoclassを有効にしています。名称と出力は教材用に調整したもので、実リソースではありません。

端末のコマンドはすべて読み取り専用です。現在有効なgcloud設定に依存しないよう、各コマンドに`--project`があります。`--raw`はCloud Storage APIが返す形式のメタデータを要求します。raw出力では`storageClass`、`timeCreated`、`terminalStorageClass`などAPI名を使います。`--raw`なしではCLIが`storage_class`のような形式へ正規化します。表示値はAPI形式を一部省略したシミュレーションで、実際の値はバケットにより異なります。

最初にオブジェクト自身の`storageClass`と`timeCreated`を調べます。例のオブジェクトは2024年6月に作成され、現在は`COLDLINE`です。後で見るバケット規則では365日後にColdline、1,095日後にArchiveへ移るので、結果はその設定と整合します。バケットのデフォルトクラスからオブジェクトのクラスを推測しないでください。Autoclassバケットでは、その`autoclass`設定を別に確認します。`storageClass: STANDARD`はAutoclassで必要となるバケットのデフォルトであり、既存オブジェクトがすべて現在Standardであることを示しません。オブジェクトのメタデータを読む操作だけではAutoclass移行は起こりません。

```oca-lab
{
  "id": "cdl-l-2-2b-gcloud-storage-evidence",
  "type": "terminal",
  "title": "Cloud Storageのオブジェクトとバケットメタデータを調べる",
  "prompt": "法律事務所の模擬バケットについて、オブジェクトのメタデータ、Autoclass設定、ライフサイクル規則を読み取ります。リソースは変更しません。",
  "promptText": "gcloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulated project: oca-law-review-2026",
  "welcome": "Google Cloud CLIのシミュレーションです。すべて読み取り専用です。名称と出力は調整した例で、実リソースではありません。",
  "helpText": "現在の課題に必要な正確なコマンドはHintで確認します。コマンドは模擬メタデータを調べるだけです。",
  "trademark": "Google CloudとCloud StorageはGoogle LLCの商標です。OpenCert Academyは独立した組織です。",
  "commands": {
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nbucket: firm-case-files\nname: closed/2024/appeal-0042/brief.pdf\nsize: '1048576'\ntimeCreated: '2024-06-15T09:30:00+00:00'\nstorageClass: COLDLINE",
    "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-scans-misc\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nautoclass:\n  enabled: true\n  terminalStorageClass: ARCHIVE\n  toggleTime: '2026-12-01T10:00:00+00:00'",
    "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-case-files\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nlifecycle:\n  rule:\n  - action:\n      type: SetStorageClass\n      storageClass: COLDLINE\n    condition:\n      age: 365\n  - action:\n      type: SetStorageClass\n      storageClass: ARCHIVE\n    condition:\n      age: 1095",
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/missing.pdf --project=oca-law-review-2026 --raw": "# SIMULATED NEGATIVE PATH\nERROR: object not found (simulated HTTP 404; exact CLI diagnostics vary by SDK version).",
    "gcloud storage objects describe --help": "# SIMULATED HELP EXCERPT, based on the official command reference\ngcloud storage objects describe URL [--raw] [GCLOUD_WIDE_FLAG ...]\nDescribe a Cloud Storage object.\n--raw: Shows metadata in the format returned by the API instead of standardizing it."
  },
  "tasks": [
    {
      "id": "inspect-object-class",
      "prompt": "マイルストーン1: 2024年に終了した控訴案件のファイルを調べ、報告されたstorageClassとtimeCreatedを記録します。バケットのデフォルトからクラスを推測しないでください。",
      "hint": "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+objects\\s+describe\\s+gs://firm-case-files/closed/2024/appeal-0042/brief\\.pdf\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "オブジェクト自身はstorageClass COLDLINEと2024年6月のtimeCreated値を報告します。現在のクラスを示す証拠はオブジェクトのメタデータです。",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files",
          "why": "バケットメタデータが示すのはデフォルトとライフサイクル規則であり、このオブジェクトの現在のクラスではありません。objects describeでオブジェクトURIを調べてください。"
        },
        {
          "match": "missing\\.pdf",
          "why": "この調整済みのパスは意図的に存在せず、シミュレーションの404を返します。バケット名とオブジェクト名を確認して、一覧にあるbrief.pdf URIを再試行してください。"
        }
      ]
    },
    {
      "id": "inspect-autoclass",
      "prompt": "マイルストーン2: firm-scans-miscを調べます。Autoclassが有効か確認し、terminalStorageClassを特定します。バケットのSTANDARD storageClassが分かることと分からないことを説明します。",
      "hint": "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-scans-misc\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Autoclassは有効で、ARCHIVEがterminal classです。STANDARDはバケットのデフォルトであり、各オブジェクトの現在のクラスを示すものではありません。",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+objects\\s+describe",
          "why": "オブジェクトメタデータは1つのオブジェクトへの回答です。この課題ではバケットレベルのAutoclass設定を調べます。"
        }
      ]
    },
    {
      "id": "inspect-lifecycle",
      "prompt": "マイルストーン3: firm-case-filesを調べます。age 365とage 1095のSetStorageClassルールをオブジェクトの現在のCOLDLINEクラスと比較します。次に設定されている移行先を答え、ライフサイクル処理は非同期であることも確認します。",
      "hint": "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "設定済みルールは、対象オブジェクトをage 365でCOLDLINE、age 1095でARCHIVEへ移します。この変更はストレージクラスの移行だけを設定します。フィクスチャの2024年オブジェクトはCOLDLINEと表示されます。バケットメタデータは、期間境界で即時に移ることを保証しません。"
    }
  ]
}
```


コマンドパターンは3つの別の質問に答えます。オブジェクト自身は今どのクラスを報告するか、Autoclassは別バケットをどう管理するか、法的アーカイブにはどんなライフサイクル操作が設定されているかです。Google公式の[`gcloud storage objects describe`コマンド](https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES)は`--raw`をサポートし、[`gcloud storage buckets describe`コマンド](https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES)でバケットを調べられます。Cloud Storageガイドには[Autoclass状態の確認コマンド](https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status)と[バケットのライフサイクル設定取得手順](https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket)があります。ライフサイクルガイドでは標準化されたCLIフィールドに`lifecycle_config`を使い、raw API表現ではバケットフィールドを`lifecycle`と呼びます。`--help`と存在しないオブジェクトのフィクスチャは、公式構文と誤ったパスを見分けるために用意しました。名称や出力値はすべてシミュレーションです。

## 企業データベースを移行または近代化する3つの方法

既存DBを古い機器からGoogle Cloudへ移すには、移行速度と長期的な運用削減のバランスを取る3つの一般的な方法があります。

| 移行方法 | 実装負荷 | 継続運用の担当 | 適する事業状況 |
|---|---|---|---|
| **VMへリフトアンドシフト** (Compute Engine) | 低 | 顧客 (OS、パッチ、バックアップ) | データセンターの早期退去、未対応の旧DBビルド |
| **同じエンジンのマネージドサービス** (Cloud SQL / AlloyDB) | 低から中 | Google Cloud (パッチ、HA、バックアップ) | 標準的なMySQL、PostgreSQL、SQL Server |
| **新しいエンジンへ近代化** (AlloyDB / Spanner) | 高 | Google Cloud | 高価な独自ライセンスの解消、グローバル拡張 |

**Database Migration Service (DMS)**は、2つのマネージド移行経路を**短い停止時間**で進めるのに役立ちます。最初の全量スナップショットに続いて変更データキャプチャ (CDC)を継続レプリケーションします。短い切替時間まで稼働中DBで取引を続けられます。

- **同種移行**: 移行元と移行先で同じエンジン系統を使います (MySQLからCloud SQL for MySQL、PostgreSQLからCloud SQLまたはAlloyDB for PostgreSQLなど)。リスクが低く、アプリ変更も少なくできます。
- **異種移行**: 異なるエンジンへ移します (旧OracleからAlloyDBまたはCloud SQL上のPostgreSQLなど)。Geminiによる変換支援を含むスキーマ、コード変換機能が役立つ場合があります。

## バケットの場所とストレージクラスを合わせる

コスト最適化では**ストレージクラス**と**バケットの場所**を合わせます。**リージョン**バケットは単一リージョン内に冗長保存し、料金を抑えてBigQueryやGKEなど近くの計算処理に低遅延で使えます。**デュアルリージョン**バケットは特定の2リージョン間で非同期に複製します。複製時間とリージョンが復旧、データ所在地の要件に合うか確認します。**マルチリージョン**バケットはEUやUSなど広い地域にコピーを分散し、世界中の読み手へ配信します。可用性、遅延、データ所在地の義務を満たす最小範囲の場所を選びます。

:::predict 毎朝ダッシュボードが読む日次アプリログを、開発者が「保存料を節約する」ためArchiveへ置きました。請求はどうなりますか？
月額請求は下がらず、**上がる可能性があります**。**Archive**はGB単位の取得料金が高く、**最低365日間の保存**が必要です。毎日の読み取りや早期移行で料金が発生し、低い基本保存料を打ち消すことがあります。頻繁に読むホットログはアクセスが減るまで**Standard**へ置きます。
:::

## 法律事務所の変更要求CR-2208を実行

```text
CR-2208: 案件ファイル保管の最適化と請求DBの移行

Part A: Cloud Storageの最適化
  バケット: firm-case-files (リージョン: europe-west2)
    初期アップロードクラス: Standard
    ライフサイクル規則1: age 365日   -> Coldline
    ライフサイクル規則2: age 1,095日 -> Archive
    削除は今回の変更に含めない。保持期間は案件終了から計算する
  バケット: firm-scans-misc -> アクセス頻度が予測できないためAutoclass有効

Part B: 請求データベース移行
  移行元: 保証期限が切れる事務所サーバー上の自社管理MySQL 8.0
  移行先: Cloud SQL for MySQL (リージョン高可用性を有効化)
  ツール: Database Migration Service (同種の継続レプリケーション)
  切替: 全量コピー -> 継続CDC同期 -> レポート確認 ->
        金曜18:00に短い書き込み停止 -> レプリカ昇格 -> アプリDNS更新
  想定停止時間: 切替リハーサルで測定
```

**同種移行**と**ライフサイクル自動化**を組み合わせると、弁護士の日常ソフトウェアを変えずに機器保守を減らし、ITのMySQLパッチ作業をなくし、長期保存費を抑えられます。

## 切替テストを計画し、最小停止時間を検証

成功する**Database Migration Service**案件では、切替を危険な賭けではなくリハーサル済みの変更時間として扱います。

1. **ネットワークとIAM準備**: Cloud VPN、Interconnect、VPCピアリングなどのプライベート接続を検証し、移行元に最小権限のレプリケーションアカウントを作成します。
2. **初期ロードとCDC遅延の確認**: ライブのピーク負荷で継続複製を進め、レプリケーション遅延がほぼゼロ秒へ下がることを確認します。
3. **アプリのスモークテスト**: 昇格したドライラン複製先へステージング版を向け、クエリ計画、遅延、文字コード、夜間レポート出力を検証します。
4. **短い書き込み停止と昇格**: MySQL移行元への書き込みを止め、レプリケーション遅延がゼロになるまで待ちます。Cloud SQL移行先を昇格してからアプリを新しいプライマリへ向けます。
5. **フォールバック準備**: 起動後、移行元を読み取り専用に保ちます。新プライマリが書き込みを受けた後に戻すには、書き込みを照合または逆方向に複製する計画が必要です。請求データの整合性を保つため、変更時間前にその手順もリハーサルします。

## 保持と法的ホールドのガバナンスガードレール

削除は今回の変更に含めません。事務所は案件終了日から保持期間を計算しますが、ライフサイクルの`age`条件はオブジェクト作成日を基準にします。削除規則を提案する前に、記録された案件終了日を確認してください。一時的な[オブジェクトホールド](https://cloud.google.com/storage/docs/object-holds)は個々のオブジェクトに設定し、有効な間は削除や置換を防ぎます。適用される保持ポリシーは別途確認します。ストレージクラス移行が成功したかサンプルのオブジェクトメタデータを調べ、Cloud Billingで想定外の料金を確認します。

:::warning Archiveは読み取りが速く、テープ式のオフライン保管ではない
何時間も取り出しを待つオフラインテープ保管と異なり、**Cloud Storage Archive**はオブジェクトを**ミリ秒単位の低遅延で読み取れます**。トレードオフは料金体系です。高い読み取り料と**最低365日の保存期間**により、頻繁な読み取りや早期削除は高くつきます。
:::

:::exam-lens Cloud Digital Leaderがcdl-2.2bで問う内容
最低保存期間 (**Standard**はなし、**Nearline**は30日、**Coldline**は90日、**Archive**は365日)を覚えます。ルールベースの**Object Lifecycle Management**とアクセスに応じる**Autoclass**を区別します。VMへのリフトアンドシフト、同じDBエンジンのマネージド移行、近代化を選び、**Database Migration Service**の同種と異種移行を理解します。
:::
