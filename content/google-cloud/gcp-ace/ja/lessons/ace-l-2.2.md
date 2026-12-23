---
id: ace-l-2.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: ja
title: "Cloud Storage バケット、クラス、アクセス制御"
summary: "適切な場所とストレージ クラスを使用してバケットを作成し、均一なバケット レベルのアクセス、IAM、署名付き URL のいずれかを選択します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2026-11-23
    expect: ["standard", "nearline", "coldline", "archive"]
  - url: https://cloud.google.com/storage/docs/creating-buckets
    title: "Create buckets (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage buckets create"]
  - url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
    title: "Uniform bucket-level access (Google Cloud)"
    checked: 2026-11-23
    expect: ["uniform bucket-level access"]
  - url: https://cloud.google.com/storage/docs/discover-object-storage-gcloud
    title: "Discover object storage with the gcloud CLI (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
あるメディア企業は、一日中読まれる製品の写真、めったに読まれない毎月の請求書、そして何年も保存しなければならない法的記録を保管しています。代理店は、Google アカウントを持たずに 1 週間、いくつかのファイルをアップロードする必要もあります。場所とストレージ クラスを選択し、アクセスを設定し、安全なアップロード方法を代理店に提供します。
:::

## ストレージクラス、ロケーション、アクセス制御

### バケットとオブジェクト

**Cloud Storage** は **オブジェクト** (ファイルとメタデータ) を **バケット** に保存します。バケット名はグローバルに一意であり、変更できません。実際のフォルダーは存在せず、コンソールやツールではフォルダーのように表示されますが、`2026/11/invoice.pdf` のようなパスはオブジェクト名の一部にすぎません。オブジェクトは不変です。変更するには新しいオブジェクトを書き込む必要があるため、バージョニング (レッスン 3.2) が有効なセーフティ ネットになります。

バケットには **ロケーション タイプ** があります。

| ロケーション タイプ | 例 | 用途 |
|---|---|---|
| リージョン | `europe-west4` | コンピューティングに近いデータ、低コスト、データ常駐要件 |
| デュアルリージョン | `eur4` (オランダおよびフィンランド) | 2 つのリージョンにまたがる高可用性 (リージョン選択または事前定義ペア) |
| マルチリージョン | `EU`、`US` | 大陸全体へのコンテンツ配信、最高の可用性 |

バケットを作成すると、そのロケーションは永続的になり変更できません。データを移動するには、新しいバケットにコピーします。

### ストレージ クラス

すべてのクラスは同じ API と同じミリ秒レベルのアクセス レイテンシを備えています。異なるのは GB あたりの料金、最小保存期間、および取得料金です。

| クラス | 想定されるアクセス頻度 | 最小保存期間 |
|---|---|---|
| Standard | 頻繁なホット データ | なし |
| Nearline | 月に 1 回程度 | 30 日 |
| Coldline | 四半期に 1 回程度 | 90 日 |
| Archive | 年に 1 回未満 | 365 日 |

コールドなクラスほど保存コストが安く、読み取りコストが高くなります。また、最小保存期間より前にオブジェクトを削除しても残りの期間分の料金が請求されます。バケットには **デフォルト クラス**があり、個々のオブジェクトには別のクラスを設定することもできます。**Autoclass** はアクセス パターンに基づいてクラス間でオブジェクトを自動的に移動するため、アクセス パターンが予測できないデータに適しています。**ライフサイクル ルール** (レッスン 3.2) は、経過日数などに応じてクラスを変更したり削除したりします。

### アクセス制御

2 つの仕組みが存在します。**IAM** はプロジェクト、バケット、またはマネージド フォルダー レベルでロールを付与します。**ACL** は従来のオブジェクト単位の仕組みです。**均一なバケットレベルのアクセス** を有効にすると ACL が無効化されて IAM のみになり、こちらが推奨設定で監査も簡単です。組織のポリシーによって強制することもできます。

代表的なロール: `roles/storage.objectViewer` (オブジェクトの読み取り)、`roles/storage.objectCreator` (作成のみ)、`roles/storage.objectUser` (オブジェクトの読み取り、書き込み、一覧表示)、および `roles/storage.admin`。データを公開するとは `allUsers` に読み取りロールを付与することを意味し、**パブリック アクセス防止** でこれをブロックできます。

Google アカウントなしで一時的なアクセスを提供するには、**署名付き URL** を使用します。署名を行う ID の権限を使って 1 つのオブジェクトに対する期限付きアクセスを付与します。ブラウザのフォーム アップロードには **署名付きポリシー ドキュメント** を使用します。

### 暗号化

データは保存時にデフォルトで Google 管理の暗号鍵で暗号化されます。ポリシーで鍵の管理制御が求められる場合は、Cloud KMS の **顧客管理の暗号鍵 (CMEK)** を使用できます。

## Cloud Storage バケットを作成・保護する

均一なアクセスとパブリック アクセス防止を備えた 3 つのデータ タイプに対して 3 つのバケットを作成します。

```bash
gcloud storage buckets create gs://retail-photos-prod --location=EU \
  --default-storage-class=STANDARD --uniform-bucket-level-access --public-access-prevention

gcloud storage buckets create gs://retail-invoices-prod --location=europe-west4 \
  --default-storage-class=NEARLINE --uniform-bucket-level-access

gcloud storage buckets create gs://retail-legal-prod --location=europe-west4 \
  --default-storage-class=ARCHIVE --uniform-bucket-level-access
```

`gcloud storage` を使用してファイルをコピーして検査します。これは、ほとんどの作業で古い `gsutil` ツールを置き換えます。

```bash
gcloud storage cp ./photos/*.jpg gs://retail-photos-prod/catalog/
gcloud storage ls --long gs://retail-photos-prod/catalog/
gcloud storage rsync ./photos gs://retail-photos-prod/catalog --recursive
gcloud storage objects describe gs://retail-photos-prod/catalog/shoe-001.jpg
```

グループとサービス アカウントを使用して、Web アプリケーションに読み取りアクセスを付与し、コンテンツ チームに書き込みアクセスを付与します。

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="serviceAccount:web-frontend-sa@ecom-web-prod-4821.iam.gserviceaccount.com" \
  --role="roles/storage.objectViewer"
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="group:content-team@retail.example" --role="roles/storage.objectUser"
```

代理店向けには、7 日間アップロードを許可する署名付き URL を発行します。署名にはキー ファイルまたはサービス アカウントの権限借用 (impersonation) による ID が必要です。

```bash
gcloud storage sign-url gs://retail-photos-prod/agency/banner.png \
  --http-verb=PUT --duration=7d \
  --impersonate-service-account=signer-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

署名付き URL は署名者の権限を超えて有効にはならず、サービス アカウントで署名する場合の最長期間は 7 日間です。URL を知っている人は誰でも使用できるため、安全なプライベート チャネルで送信してください。

Terraform では、バケットは `google_storage_bucket` リソースとして定義します。

```hcl
resource "google_storage_bucket" "photos" {
  name                        = "retail-photos-prod"
  location                    = "EU"
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
}
```

### クラスの選択

3 つのデータ タイプの場合、製品写真は Standard (常時読み取り)、請求書は財務部門が再び開く頻度に応じて Nearline または Coldline、法的記録は保持ポリシーを設定した Archive (レッスン 3.2) を選択します。アクセス パターンが不明な場合は、Autoclass を使うと Google が自動で判断するため、誤って選択したクラスに対する早期削除料金を回避できます。

### データを移動するその他の方法

| ツール | 用途 |
|---|---|
| `gcloud storage cp` と `rsync` | サーバーやワークステーションからのスクリプトによるコピー |
| Storage Transfer Service | 他のクラウドやオンプレミスからの大規模なスケジュール転送 |
| Transfer Appliance | 非常に大規模なデータセットのオフライン転送 |
| コンソールからのアップロード | 散発的な手動ファイル転送 |

### バケット設計のレビューを進める

メディア企業向けの設計レビューでは、次の順序で 5 つの質問を確認します。ユーザーとコンピューティング リソースはどこにあるか (レイテンシを抑えデータ常駐ルール内に収めるため)、各データセットはどの程度の頻度で読み取られるか (アクセス パターンにクラスを合わせるため)、誰がどのアクセスを必要としているか (個人ではなくグループとサービス アカウントにロールを割り当てるため)、誤操作から何を守る必要があるか (バージョニング、論理削除、保持ポリシーを有効にするため、レッスン 3.2)、そしてデータはどのように取り込まれるか (適切な転送ツールを選ぶため)。作成前にこれらを文書化しておくことで、後から変更できない名前とロケーションの 2 つの失敗を防げます。

代理店によるアップロードについても検討します。1 つのオブジェクトに対する署名付き URL は単一ファイルには適していますが、代理店に 50 個のファイルがあり Google アカウントもない場合は、相手を認証してファイルごとに署名付き URL を発行する小規模な Cloud Run サービスや、権限借用で短命な認証情報を発行する専用バケットを使う方が良い設計です。試験では、アカウントの新規作成やバケットの公開を避ける最もシンプルな選択肢が正解になりやすい傾向があります。

コストの観点も重要です。ストレージは GB・月あたりで課金され、読み取りや書き込みなどの操作は 1,000 回単位で課金され、Google Cloud からインターネットや別の大陸へ出るデータにはネットワーク料金がかかります。CDN を介して米国のユーザーに配信する `EU` のバケットは、ストレージの節約分以上に下り (egress) コストがかかる可能性があるため、Cloud CDN の併用やより近いロケーションの選択が適しています。同じリージョン内のコンピューティングからデータを読み取る場合は下り料金が無料であり、これもバケットとワークロードを同じリージョンに置く理由の 1 つです。

## 運用上の注意点

- **推測でロケーションを選ぶこと。** 一度決めると変更できません。まずデータ常駐要件とレイテンシを確認してください。
- **頻繁に読み取られるデータを Archive に保存すること。** 取得料金と最小保存期間により割高になります。
- **ACL と IAM を混在させること。** 均一なバケットレベルのアクセスを有効にし、IAM のみを使用してください。
- **ファイルを共有するためにバケットを公開すること。** 代わりに署名付き URL または認証済みアクセスを使用してください。
- **プレフィックスを実際のフォルダーとして扱うこと。** 「フォルダー」名を変更すると、配下のすべてのオブジェクトがコピーされます。
- **バケット名がグローバルであることを忘れること。** 名前がすでに使われている場合があり、削除した名前もすぐには再利用できないことがあります。

:::exam-lens 試験で問われるポイント
- データ アクセス パターンを適切なストレージ クラスおよびロケーション タイプと対応付けます。
- 均一なバケットレベルのアクセスによって ACL が無効化され、IAM ロールのみで制御されることを理解します。
- 署名付き URL で一時的なアクセスを提供します。
- バケット作成、コピー、一覧表示、IAM 変更に `gcloud storage` コマンドを使用します。
- バケットのロケーションと名前は変更不可であることを把握します。
:::
