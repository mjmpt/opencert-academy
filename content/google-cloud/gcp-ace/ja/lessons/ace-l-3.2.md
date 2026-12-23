---
id: ace-l-3.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: ja
title: "Cloud Storage の管理: バージョン管理、ライフサイクル、保持、転送"
summary: "バージョン管理、論理的な削除、ライフサイクル ルール、保持ポリシー、Storage Transfer Service を使用してオブジェクトを保護および管理します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/object-versioning
    title: "Object versioning (Google Cloud)"
    checked: 2026-11-23
    expect: ["versioning"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Google Cloud)"
    checked: 2026-11-23
    expect: ["lifecycle"]
  - url: https://cloud.google.com/storage/docs/bucket-lock
    title: "Bucket Lock and retention policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["retention policy", "bucket lock"]
  - url: https://cloud.google.com/storage/docs/soft-delete
    title: "Soft delete (Google Cloud)"
    checked: 2026-11-23
    expect: ["soft delete"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/update
    title: "gcloud storage buckets update reference"
    checked: 2026-12-23
    expect: ["lifecycle-file"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
インターンがバケットから請求書のフォルダーを削除し、財務チームはごみ箱がないことに気づきました。同時に、監査では署名済みの契約書を 7 年間保管し、誰も削除できないようにすることが求められており、また古いログのストレージ コストが上昇しています。自動化によって事故からデータを保護し、保持を強制してコストを削減します。
:::

## バージョニング、ライフサイクル、保持ロック

### 保護レイヤー

| 機能 | 役割 | 最適な用途 |
|---|---|---|
| **論理的な削除 (Soft delete)** | 削除されたオブジェクトを保持期間 (デフォルト 7 日間) 保持し、復元できるようにします | 誤削除への対策 |
| **オブジェクトのバージョン管理** | 上書きまたは削除されたオブジェクトの古い世代を保持します | 上書きや編集の取り消し |
| **保持ポリシー** | オブジェクトが最小保存期間に達するまで削除や上書きを禁止します | コンプライアンス記録 |
| **バケット ロック** | 保持ポリシーを永続化します | 規制上の不変性 (WORM) |
| **オブジェクトの保持 (Hold)** | 特定のオブジェクトに対するイベントベースまたは一時的な保持 | 訴訟ホールド |

**論理的な削除**は、新しいバケットではデフォルトで 7 日間の期間で有効になっており、7 ～ 90 日の間で設定または無効化できます。論理的に削除されたデータにも、保持期間が終了するまでストレージ料金がかかります。**バージョン管理**は非現行バージョンを保持しますが、各バージョンには現行オブジェクトと同じ料金がかかるため、古いバージョンを削除するライフサイクル ルールと組み合わせます。

**保持ポリシー**には 7 年などの期間を指定します。オブジェクトは経過期間がこの値を超えるまで削除または置換できません。ポリシーの**ロック**は不可逆であり、解除や短縮はできず、すべてのオブジェクトが保持期間を過ぎるまでバケットも削除できません。確実な場合にのみロックします。

### ライフサイクル管理

**ライフサイクル ルール**は、条件に一致した場合にアクションを適用します。アクションには `Delete`、`SetStorageClass` (よりコールドなクラスへの移行)、`AbortIncompleteMultipartUpload` があります。条件には `age`、`createdBefore`、`matchesStorageClass`、`numNewerVersions`、`isLive`、プレフィックスがあります。ルールは非同期で実行されるため、変更が反映されるまでに 1 日かかることがあります。一般的なポリシーでは、ログを 30 日後に Nearline へ、90 日後に Coldline へ移行し、365 日後に削除します。オブジェクトを移動する際は、レッスン 2.2 で学んだ最小保存期間に注意します。

### データの移動と同期

**Storage Transfer Service** は、バケット間、他のクラウド (AWS S3、Azure Blob)、およびエージェントを使用したオンプレミスのファイル システムから、スケジュールとチェックサム付きでデータをコピーします。小規模またはアドホックなコピーには `gcloud storage cp` や `rsync` が適しています。**Transfer Appliance** は、非常に大規模なデータセット向けにストレージ デバイスを出荷するサービスです。**クロスバケット レプリケーション**の選択肢としては、デュアルリージョンやマルチリージョンのロケーションがあり、デュアルリージョンでより短い復旧時点を実現するターボ レプリケーションもあります。

### アクセスとログ

バケット レベルの監査ログではデフォルトで管理アクティビティが記録され、オブジェクトの読み取りと書き込みを記録する**データ アクセス**監査ログはオプションで追加料金がかかります。**リクエスタ払い (Requester pays)** はダウンロード費用をリクエスタ側に負担させます。**均一なバケットレベル アクセス**により、IAM が唯一のアクセス制御経路として維持されます。

## バケット管理とデータ転送を自動化する

論理的な削除を使用して、インターンが削除したオブジェクトを復元します。論理的に削除されたオブジェクトを一覧表示し、復元します。

```bash
gcloud storage ls --soft-deleted gs://retail-invoices-prod/2026/10/
gcloud storage restore --all-versions gs://retail-invoices-prod/2026/10/*
```

バージョニングを有効にしてライフサイクルを設定します。最初のルールは、対象より新しい世代が、ライブ版を含めて3つ以上ある非現行のオブジェクトに削除を適用します。ログのルールでは経過日数に応じてストレージクラスを移行し、1年後の削除を指定します。更新するとバケットのライフサイクル設定が全体で置き換わるため、適用前にファイル全体を確認します。

```bash
gcloud storage buckets update gs://retail-invoices-prod --versioning
cat > lifecycle.json <<'EOF'
{
  "rule": [
    { "action": {"type": "Delete"},
      "condition": {"numNewerVersions": 3, "isLive": false} },
    { "action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
      "condition": {"age": 30, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
      "condition": {"age": 90, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "Delete"},
      "condition": {"age": 365, "matchesPrefix": ["logs/"]} }
  ]
}
EOF
gcloud storage buckets update gs://retail-invoices-prod --lifecycle-file=lifecycle.json
```

契約書バケットに 7 年間の保持ポリシーを設定し、法務レビュー後にロックします。

```bash
gcloud storage buckets update gs://retail-contracts-prod --retention-period=7y
gcloud storage buckets update gs://retail-contracts-prod --lock-retention-period
```

バケットの論理的な削除の保持期間を延長または短縮します。

```bash
gcloud storage buckets update gs://retail-invoices-prod --soft-delete-duration=30d
```

Storage Transfer Service を使用して S3 からバケットを毎晩スケジュールでコピーします。

```bash
gcloud transfer jobs create s3://legacy-s3-bucket gs://retail-archive-prod \
  --source-creds-file=aws-creds.json --schedule-repeats-every=1d --overwrite-when=different
```

認証情報ファイルにはシークレットが含まれるため、ソース管理に含めず、使用後に削除します。Terraform でも `google_storage_bucket` の `versioning`、`lifecycle_rule`、`retention_policy` ブロックで同じ設定をサポートしています。

### 保護の組み合わせの選択

| 要件 | 設定 |
|---|---|
| 誤削除を取り消す | 論理的な削除 (30 日間) |
| 上書きを取り消す | バージョン管理とバージョン数制限 |
| 7 年間削除不可にする | 保持ポリシー (ロック済み) |
| 古いデータのコストを下げる | ライフサイクルによるクラス移行 |
| リージョン間の高速な復旧 | ターボ レプリケーション付きデュアルリージョン |

### 3 種類のデータの保持設計

請求書については、財務部門が 1 か月間の取り消し機能を必要としているため、30 日間の論理的な削除と 3 バージョン上限のバージョン管理で削除と上書きに対応します。契約書については、保持ポリシーで制御します。7 年間の保持を設定し、プロジェクト オーナーであっても早期にバケットを空にできなくなるため、法務の同意を得た後にのみバケット ロックを適用します。ログについては、上記のライフサイクル ポリシーによりコストを抑えつつ 1 年で削除します。誰が削除したかを監査で確認する必要がある場合は、バケットのデータ アクセス監査ログに行為者と時刻が記録されますが、ログは遡って作成されないため、事象の前に有効にしておく必要があります。

機能の組み合わせには注意が必要です。オブジェクトの保持 (Hold) と保持ポリシーは相互に作用し、保持が設定されていると保持期間終了後も削除がブロックされます。バージョン管理と保持ポリシーを併用すると、各非現行バージョンも保持対象になります。まだ保持期間中のオブジェクトを削除しようとするライフサイクル削除ルールは、期間満了までブロックされるためコンプライアンス違反にはなりませんが、想定外のコストが残ることがあります。短い期間を設定した検証用バケットで組み合わせをテストしてから、本番の値を適用します。

```oca-lab
{
  "id": "ace-l-3-2-gcloud-storage",
  "type": "terminal",
  "title": "Cloud Storage でバージョニング有効化と lifecycle 適用を行う",
  "prompt": "模擬バケットの情報を確認してバージョニングを有効にします。設定値を確認し、lifecycle.json の内容を読んでから適用してください。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "promptText": "storage-ops$",
  "hostTitle": "gcloud storage 運用ラボ",
  "envBadge": "gcloud CLI シミュレーション",
  "welcome": "最新の gcloud storage CLI で gs://retail-eu-invoices を運用します。",
  "helpText": "バケットの変更はシミュレーションです。Hint で対応コマンドを、lifecycle.json でルールを確認できます。",
  "commands": {
    "gcloud storage buckets describe gs://retail-eu-invoices": "default_storage_class: STANDARD\nlocation: EU\nname: retail-eu-invoices\nuniform_bucket_level_access: true\nversioning_enabled: false",
    "gcloud storage buckets update gs://retail-eu-invoices --versioning": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"": "True",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing.json": "ERROR: lifecycle file missing.json was not found (simulated)."
  },
  "tasks": [
    {
      "id": "desc",
      "prompt": "gs://retail-eu-invoices の詳細を表示してバージョニングを確認します。",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices$"
      ],
      "success": "現在バージョニングは無効です。"
    },
    {
      "id": "ver",
      "prompt": "gs://retail-eu-invoices でバージョニングを有効化します。",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --versioning",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --versioning$"
      ],
      "success": "誤上書き保護のためバージョニングを有効化しました。"
    },
    {
      "id": "check",
      "prompt": "versioning_enabled が True か確認します。",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices --format=\"value\\(versioning_enabled\\)\"$"
      ],
      "success": "versioning_enabled=True を確認しました。"
    },
    {
      "id": "review",
      "prompt": "lifecycle.json を読み、非現行バージョンを削除するルールを確認してください。",
      "hint": "cat lifecycle.json",
      "accept": [
        "^cat lifecycle\\.json$"
      ],
      "success": "このファイルには世代数で判断するルールと、logs/ に限定したストレージクラス変更および削除ルールがあります。",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$",
          "why": "更新を送信する前に lifecycle.json を読んでください。"
        }
      ]
    },
    {
      "id": "life",
      "prompt": "lifecycle.json を gs://retail-eu-invoices に適用します。",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$"
      ],
      "success": "ライフサイクル設定を更新するシミュレーションが完了しました。ルールの反映は非同期です。",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing\\.json$",
          "why": "利用できるファイルは lifecycle.json です。ディレクトリとファイル名を確認してください。"
        }
      ]
    }
  ],
  "cwd": "/home/storage-ops",
  "files": {
    "/home/storage-ops/lifecycle.json": "{\n  \"rule\": [\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"numNewerVersions\": 3, \"isLive\": false} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"NEARLINE\"},\n      \"condition\": {\"age\": 30, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"COLDLINE\"},\n      \"condition\": {\"age\": 90, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"age\": 365, \"matchesPrefix\": [\"logs/\"]} }\n  ]\n}\n"
  }
}
```

## 運用上の注意点

- **誤って保持ポリシーをロックしてしまう。** 元に戻すことはできません。ロックする前に未ロックのポリシーでテストします。
- **クリーンアップ ルールのないバージョン管理。** コストが際限なく増加します。
- **論理的な削除をバックアップと思い込む。** 期限が切れるため、管理者がすべて削除して期間経過を待つような削除からは保護されません。
- **最小保存期間に違反するライフサイクル ルール。** 早期削除料金が発生します。
- **ライフサイクルが即座に動作すると期待する。** ルールは定期的に非同期実行されます。
- **広範な削除権限を付与する。** `objectUser` または `objectCreator` ロールを使用し、日常利用のユーザーには `storage.admin` を避けます。

:::warning Retention PolicyのBucket Lockはlock後に解除できない
Cloud Storage **Retention Policy**の**Bucket Lock**を有効にすると、Project OwnerやOrganization Adminでもretention期間を短くしたり、期間満了前にobjectを削除したりできません。productionのcompliance dataをlockする前に、non-production bucketでretention期間を十分に試験します。
:::

:::predict archive bucketに毎日数百万件のlog fileが入り、最初の15日間は頻繁にqueryし、その後75日間はほとんど使わず、1年後に削除します。cron scriptを運用せずstorage費用を抑えるにはどうしますか。
bucketに**Object Lifecycle Management** policyを設定します。15〜30日後にobjectを**Nearline**または**Coldline**へ移行し、365日後に**Delete** actionを実行します。
:::

AWS S3、Azure Blob、HTTP sourceから数TBのdatasetをCloud Storageへ移す場合は、workstationへ一度downloadして再uploadせず、**Storage Transfer Service**を使います。**object versioning**には、noncurrent versionを指定件数または経過日数で削除するlifecycle ruleを組み合わせます。上書きや削除で古いversionが際限なく増えてstorage費用にならないようにします。

新規bucketごとに**Uniform bucket-level access**と**Public access prevention**を確認します。IAM policyを分かりやすく保ち、誤ったanonymous readを防ぎます。

bucketのsoft-delete retention期間とobject versioning policyを合わせて確認します。誤削除からcompliance window内に復旧できるようにしつつ、inactive storage費用を不必要に増やさないようにします。

bucket location (regional、dual-region、multi-region) とegress想定を一緒に記録します。cross-region transfer料金でapplication teamが予想外の請求を受けないようにします。

:::exam-lens 試験で問われるポイント
- 論理的な削除、バージョン管理、保持ポリシー、バケット ロックを適切に使い分けます。
- ストレージ クラスの移行と削除のためのライフサイクル ルールを作成します。
- 保持ポリシーのロックが永続的であることを理解します。
- ソースとサイズに応じて Storage Transfer Service または Transfer Appliance を選択します。
- 削除または上書きされたオブジェクトを復元します。
:::
