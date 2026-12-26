---
id: pcse-l-3.2
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-3.2
lang: ja
title: 保存時、転送時、使用時の暗号化の管理
summary: Googleデフォルト暗号化、CMEK、Cloud HSM、Cloud EKMの選択、鍵のローテーション、失効、インポートの管理、Cloud Storageオブジェクトライフサイクルポリシーの構成、Confidential Computingの有効化を行います。
origin: ai-draft
sources:
- url: https://cloud.google.com/docs/security/encryption/default-encryption
  title: Default encryption at rest (Google Cloud)
  checked: 2026-12-08
  expect:
  - default encryption
- url: https://cloud.google.com/docs/security/encryption-in-transit
  title: Encryption in transit (Google Cloud)
  checked: 2026-12-08
  expect:
  - encryption in transit
- url: https://cloud.google.com/kms/docs/cmek
  title: Customer-managed encryption keys (CMEK) (Google Cloud)
  checked: 2026-12-08
  expect:
  - cmek
- url: https://cloud.google.com/kms/docs/ekm
  title: Cloud External Key Manager (Google Cloud)
  checked: 2026-12-08
  expect:
  - external key manager
- url: https://cloud.google.com/kms/docs/hsm
  title: Cloud HSM (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud hsm
- url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
  title: Confidential Computing overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - confidential computing
- url: https://cloud.google.com/storage/docs/lifecycle
  title: Object Lifecycle Management (Google Cloud)
  checked: 2026-12-08
  expect:
  - object lifecycle management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
欧州の銀行規制当局がフィンテック企業のGoogle Cloud環境を監査し、3つの要件を指摘しました。1つ目は、Cloud Storage、BigQuery、Persistent Diskのコア元帳データはGoogle管理のデフォルト鍵のみに依存できないため、銀行が鍵のローテーションを制御し、暗号学的なキルスイッチを持つ必要があること、さらに極めて機密性の高い1つの規制対象保管庫については、鍵をGoogle Cloudの完全に外側にある銀行のオンプレミスHSM内に保管する必要があることです。2つ目は、Cloud Storage内の一時的なトランザクションステージングオブジェクトを、ローテーションされた鍵で暗号化されていても保持期限後に低コストのアーカイブストレージへ移行し、クリーンにパージする必要があることです。3つ目は、メモリ上で暗号化されていない不正検知モデルを処理する分析ワークロードについて、インフラレベルの検査から**使用中のデータ**を保護する必要があることです。各要件に対して適切な暗号化モデルと鍵ライフサイクル設計を選択する必要があります。
:::

## 押さえておくべきこと

### 保存時の暗号化: デフォルト暗号化、CMEK、CSEK、Cloud EKM

Google Cloudは、構成不要でエンベロープ暗号化（通常AES-256のKey Encryption Key（KEK）によって暗号化されたData Encryption Key（DEK））を使用して、**保存されているすべての顧客データをデフォルトで暗号化**します。規制により顧客側でKEKをより厳密に制御する必要がある場合は、次のモデルから選択します。

- **Google管理のデフォルト暗号化**: GoogleがKEKを自動的に作成、保存、ローテーションします。運用負荷ゼロ、追加のKMSコストゼロですが、顧客側のキルスイッチはありません。
- **Cloud KMS**経由の**顧客管理の暗号鍵（CMEK）**: ユーザー自身がCloud KMS内でKEKを所有および管理します（ロケーション、ローテーションスケジュール、IAM権限、無効化/破棄ライフサイクルの選択）。Google Cloudサービスはサービスエージェント（`roles/cloudkms.cryptoKeyEncrypterDecrypter`）経由でCloud KMSを呼び出し、DEKをラップ/アンラップします。CMEK鍵バージョンを無効化または破棄すると、（キャッシュ/バッファウィンドウ後に）データが読み取り不能になります。
- **顧客指定の暗号鍵（CSEK）**: Compute EngineディスクとCloud Storageでサポートされています（レガシー/特殊パス）。すべてのAPI呼び出しまたはVM起動時に生の256ビットAES鍵を提供し、Googleはディスク上に鍵を一切保存しません。鍵を紛失するとデータが永久に失われるため、運用リスクが高くなります。
- **Cloud External Key Manager（Cloud EKM）**: ユーザーのKEKは、サポートされているサードパーティのEKMパートナーまたはオンプレミスHSM（VPCまたはインターネット経由で接続）内の**Google Cloudの外部**に留まります。Google Cloudサービスは外部鍵マネージャーにラップ/アンラップリクエストを送信し、Googleインフラ内にKEKを永続化することはありません。鍵が要求された*理由*を示す**Key Access Justifications**をサポートしています（不正な理由を自動拒否することも可能です）。

### ソフトウェア鍵、Cloud HSM、鍵のインポート

Cloud KMS内では、CryptoKeyの作成時に**保護レベル**を選択します（注意: 保護レベルは作成後に変更できません）。

- **ソフトウェア（`SOFTWARE`）**: Cloud KMSソフトウェアモジュール内で生成・保存され、GoogleのKMS階層によって保存時に暗号化される鍵です。低レイテンシかつ低コストの一般的なCMEKワークロードに最適です。
- **ハードウェア（`HSM` / Cloud HSM）**: Googleが管理するFIPS 140-2 Level 3認定ハードウェアセキュリティモジュール内でのみ生成、保存、使用される鍵です。外部鍵インフラを運用せずにFIPS 140-2 Level 3ハードウェアの裏付けが規制で求められる場合にCloud HSMを選択します。
- **外部（`EXTERNAL` / `EXTERNAL_VPC`）**: 鍵を顧客所有の外部HSMに保持しなければならない場合にCloud EKMで使用されます。
- **鍵のインポート（BYOK）**: Cloud KMSでは、オンプレミスで生成した独自の鍵マテリアルをインポートできます（`import-job`）。Cloud KMSに到達する前に保護されるよう、転送中はRSA-OAEP / AES-KWPを使用してラップされます。注意: インポートされた鍵はCloud KMSの自動ローテーションスケジュールを**サポートしていない**ため、ローテーション時には手動で新しい鍵バージョンをインポートします。

### 鍵のローテーション、失効、Cloud KMSガバナンス

- **対称鍵のローテーション**: **新しい**データを暗号化するために使用される**プライマリ鍵バージョン**のみを更新します。既存の暗号文は古い鍵バージョンで暗号化されたまま残るため、意図的に暗号化消去を行いたい場合や、すべてのオブジェクトを新しいプライマリ鍵バージョンで再暗号化した場合を除き、**古い鍵バージョンを絶対に破棄しないでください**。
- **鍵の失効と破棄**: Cloud KMSは、鍵バージョンの破棄をリクエストした際に**（最小）24時間のスケジュールされた破棄遅延**（最大120日まで構成可能）を強制し、永久的な暗号化消去の前に誤ってスケジュールされた鍵を復元（`restore`）するための安全ウィンドウを提供します。鍵バージョンの無効化は（サービスのキャッシュ間隔内で）即座に有効になり、元に戻すことができます。
- **キーリングと鍵の分離**: KMSキーリングはデータプロジェクト（`prod-data-01`）とは別の専用**セキュリティ/KMSプロジェクト**に配置し、`roles/cloudkms.admin`がデータバケットにアクセスできず、データオーナーがKMS鍵を破棄できないよう職務分離を強制してください。また、`constraints/gcp.restrictNonCmekServices`またはCMEK組織ポリシー（`constraints/gcp.restrictCmekCryptoKeyProjects`）も強制します。

### 転送時の暗号化

Google Cloudは2つのレイヤーで**転送中のデータ**を暗号化します。

- **ユーザーからGoogle Front End（GFE）**: インターネット上のTLS 1.2/1.3。
- **Googleのネットワーク内部**: WAN経由でGoogleデータセンター間を移動するデータは、ネットワーク/トランスポート層で自動的に認証および暗号化され（パスに応じてALTS、IPsec、またはTLS）、Googleの物理ネットワーク内のVM間の**Compute Engine VPCトラフィック**は顧客の設定なしでネットワーク層で透過的に暗号化されます。エンドツーエンドのアプリケーション暗号化や顧客管理証明書を必要とする規制ワークロードでは、**mTLS**（Cloud Service Mesh / Certificate Authority Service経由）または**HA VPN / MACsec**を重ねてください。

### 使用時の暗号化: Confidential Computing

保存時および転送時の暗号化を行っていても、CPUがデータを処理する間は通常ホストRAM内でデータが復号されます。**Confidential Computing**は、**AMD SEV / SEV-SNP**や**Intel TDX**などのCPUメモリ暗号化技術を使用して、ハードウェアベースの**Trusted Execution Environment（TEE）**内部で**使用中のデータ**を暗号化します。

- **Confidential VM**: CPU内部で管理されるハードウェア生成のエフェメラル鍵でRAM内のVMメモリを保護し、ハイパーバイザーおよびホストOSからゲストメモリを分離します。サポートされているマシンファミリー（`n2d`、`c2d`、`c3`、`c3d`、`c4`）で`--confidential-compute-type`を指定して有効にします。
- **Confidential GKE Nodes**: GKEワーカーノードプール全体でConfidential VMを有効にし、メモリ上のコンテナワークロードを保護します。
- **Confidential Space**: TEEと暗号学的**アテステーション（証明）**を組み合わせることで、複数の組織が互いやワークロード運用者に平文データやモデルを露出することなく、機密データに対する共同分析やMLトレーニングを実行できるようにします。

### Cloud Storageオブジェクトライフサイクルポリシー

**オブジェクトライフサイクル管理**は、オブジェクトの経過日数、作成日、または非現行バージョンの数に基づいて、保持、ストレージクラスの移行（`Standard` -> `Nearline` -> `Coldline` -> `Archive`）、および削除（`Delete`アクション）を自動化します。コンプライアンス上、削除が許可される前にWORM（Write Once, Read Many）の不変性が必要な場合は、ライフサイクル削除ルールを**バケットロック（保持ポリシー）**または**オブジェクトホールド**と組み合わせ、ローテーションされたCMEK鍵がライフサイクル移行を妨げないことを確認してください（注: 既存のオブジェクトを書き換えて新しいCMEK鍵バージョンに再暗号化すると、新しいオブジェクト世代/コストが発生します）。

### 保存時および使用時の暗号化モデルの比較

| モデル | 鍵の保管場所と所有者 | ハードウェア / TEE保証 | キルスイッチ / 失効 | 最適なユースケース |
|---|---|---|---|---|
| Googleデフォルト暗号化 | Google管理 | Googleインフラ | なし | 鍵管理要件のない標準ワークロード |
| Cloud KMS CMEK（ソフトウェア） | Google Cloud KMS（顧客ライフサイクル） | ソフトウェアKMS | バージョンの無効化/破棄 | 規制上のCMEK管理、ローテーション、一元監査 |
| Cloud HSM CMEK | Google Cloud KMS FIPS 140-2 L3 HSM | FIPS 140-2 Level 3 HSM | バージョンの無効化/破棄 | クラウドでのFIPS 140-2 Level 3ハードウェア裏付け義務 |
| Cloud EKM | 外部パートナーまたはオンプレミスHSM | 顧客管理の外部HSM | 外部鍵の失効 / 正当化 | 厳格な主権要件（鍵が顧客環境から外に出ない） |
| Confidential VM / Space | CPUハードウェアメモリ暗号化 + アテステーション | AMD SEV-SNP / Intel TDX TEE | アテステーションポリシー / 鍵リリース | **使用中の暗号化**、マルチパーティ分析およびAIプライバシー |

## 実際の仕組み

フィンテックプラットフォーム向けに3つの規制制御を実装します。

まず、分離された`sec-kms-01`プロジェクト内（データレジデンシに合わせて`europe-west4`）に専用のKMSキーリングを作成し、標準の元帳CMEK用に90日間の自動ローテーション期間を持つ**Cloud HSM**鍵を作成して、Cloud Storageのサービスエージェントがそれを使用できるようバインドします。

```bash
# Create a KMS keyring in europe-west4 inside the dedicated KMS project
gcloud kms keyrings create ledger-keyring \
  --location=europe-west4 \
  --project=sec-kms-01

# Create an HSM-backed CMEK key with 90-day automatic rotation and 30-day destroy schedule
gcloud kms keys create ledger-hsm-key \
  --keyring=ledger-keyring \
  --location=europe-west4 \
  --purpose=encryption \
  --protection-level=hsm \
  --rotation-period=90d \
  --next-rotation-time="2027-03-08T00:00:00Z" \
  --destroy-scheduled-duration=30d \
  --project=sec-kms-01

# Grant the Cloud Storage service agent permission to encrypt/decrypt with this key
gcloud kms keys add-iam-policy-binding ledger-hsm-key \
  --keyring=ledger-keyring \
  --location=europe-west4 \
  --member="serviceAccount:service-222222222222@gs-project-accounts.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter" \
  --project=sec-kms-01
```

鍵をGoogle Cloudの外部に保持する必要がある極めて機密性の高い規制対象保管庫については、**Cloud EKM**接続にリンクされた**external-VPC**鍵（`--protection-level=external-vpc`）を作成し、Key Access Justificationsを有効にします。

2番目に、Cloud Storageステージングバケット（`gs://fintech-ledger-staging`）上で**オブジェクトライフサイクル管理**（`lifecycle.json`）を構成し、30日後にファイルをArchiveへ移行し、365日後に削除するようにします。

```json
{
  "lifecycle": {
    "rule": [
      {
        "action": { "type": "SetStorageClass", "storageClass": "ARCHIVE" },
        "condition": { "age": 30 }
      },
      {
        "action": { "type": "Delete" },
        "condition": { "age": 365 }
      }
    ]
  }
}
```

ライフサイクルポリシーを適用し、バケットのデフォルトCMEK鍵を設定します。

```bash
gcloud storage buckets update gs://fintech-ledger-staging \
  --default-encryption-key="projects/sec-kms-01/locations/europe-west4/keyRings/ledger-keyring/cryptoKeys/ledger-hsm-key" \
  --lifecycle-file=lifecycle.json \
  --project=prod-fintech-01
```

3番目に、モデルの重みと顧客レコードが実行中もメモリ上で暗号化されたままになるよう、AMD SEV-SNP（`--confidential-compute-type=SEV_SNP`）を使用して**Confidential VM**上に不正検知モデル推論ワークロードをデプロイします。

```bash
gcloud compute instances create fraud-scorer-cvm \
  --zone=europe-west4-a \
  --machine-type=n2d-standard-8 \
  --confidential-compute-type=SEV_SNP \
  --maintenance-policy=TERMINATE \
  --shielded-secure-boot \
  --no-address \
  --image-family=ubuntu-2204-lts \
  --image-project=ubuntu-os-cloud \
  --project=prod-fintech-01
```

:::predict 監査チケットには、元帳バケットの現在のCMEKバージョンが昨日ローテーションされた一方、古いオブジェクトの読み取りでは以前のバージョンが引き続き使われ、成功しているとあります。この証拠から何が分かりますか。また、管理者は何を保持する必要がありますか。
ローテーションにより、新しい暗号化処理に使うプライマリバージョンが選択されました。読み取りが成功していることから、古い暗号文は以前の鍵バージョンに依存していると分かります。そのバージョンで暗号化されたデータが残っている間は、それらのバージョンを有効な状態で保持してください。あるいは、古いバージョンの破棄を予定する前に、対象オブジェクトを再暗号化し、生成された世代を検証します。
:::

```oca-lab
{
  "id": "pcse-l-3-2-ledger-key-response",
  "type": "branch",
  "title": "元帳鍵のアラートへの対応",
  "prompt": "オブジェクトと鍵バージョンの証拠を使い、元に戻せる統制された対応を選択してください。",
  "start": "read-failure",
  "nodes": {
    "read-failure": {
      "prompt": "オペレーターがCMEKバージョンを無効にした後、元帳オブジェクトの読み取りが失敗し始めました。オブジェクトの世代は変わっておらず、書き換えの記録もありません。調査中に取る最も安全な初動は何ですか。",
      "choices": [
        {
          "label": "読み取れないオブジェクトを削除し、ライフサイクルルールが後で代替を作成することに頼る。",
          "verdict": "avoid",
          "outcome": "鍵の利用可能性を解決せず、既知の唯一の暗号文コピーを失うおそれがあります。",
          "explain": "ライフサイクルルールは削除した元帳データを再作成しません。また、このオブジェクトの復号には元の鍵バージョンが必要です。オブジェクトを保持し、承認済みの変更プロセスに従って鍵バージョンの復旧を調整してください。"
        },
        {
          "label": "正確な鍵バージョンとオブジェクトの依存関係を確認し、承認されている場合はそのバージョンを復元してから、追加変更の前に読み取りを検証する。",
          "next": "archive-transition",
          "verdict": "best",
          "outcome": "変更されていない暗号文に対して、元に戻せる鍵の状態を確認します。",
          "explain": "世代が変わっておらず書き換えもないことから、元の暗号文は以前の鍵バージョンに依存していると分かります。承認済みの手順で対象バージョンだけを復元し、アクセスを検証して依存関係を記録してください。"
        }
      ]
    },
    "archive-transition": {
      "prompt": "別のステージングオブジェクトは明日Archiveへ移行する予定です。バケットポリシーには移行ルールがありますが、このオブジェクトにはコンプライアンスホールドが有効です。運用担当者はどう見込むべきですか。",
      "choices": [
        {
          "label": "ライフサイクルアクションが必ず実行されるものとして扱い、予定どおりオブジェクトのクラスを変更するために今すぐホールドを解除する。",
          "verdict": "avoid",
          "outcome": "ストレージ最適化を強制するために保持制御を解除しています。",
          "explain": "有効なホールドはコンプライアンス制御であり、適用される承認に従って扱う必要があります。ストレージクラスの移行を早めるために解除してはいけません。記録管理責任者とホールドの目的および許可されるライフサイクル動作を確認してください。"
        },
        {
          "label": "ホールドを維持し、オブジェクトに適用されるライフサイクル条件を確認して、後日の移行を記録管理責任者と調整する。",
          "verdict": "best",
          "outcome": "ライフサイクルの適格性を確認しながら、保持要件を維持します。",
          "explain": "オブジェクト単位のホールドは、削除や移行の時期を確認する必要があることを示す重要な証拠です。ホールドを維持し、運用変更を予定する前にルールと保持要件を検証してください。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **ローテーション直後に古いCMEK鍵バージョンを破棄すること。** Cloud KMS鍵をローテーションしても、新しい書き込み用のプライマリバージョンが変更されるだけです。既存のデータは以前の鍵バージョンでラップされたまま残ります。再暗号化する前に古いバージョンを破棄すると、過去のデータが永久に読み取り不能になります。
- **インポートされた（BYOK）鍵で自動ローテーションが機能すると期待すること。** Cloud KMSの自動ローテーションは、Googleが生成したKMS鍵（`SOFTWARE`または`HSM`）でのみ機能します。インポートされた鍵およびCloud EKM鍵は、外部鍵マネージャーのワークフローまたは新しいインポートを通じてローテーションする必要があります。
- **データと同じプロジェクトにCloud KMS鍵を配置し、アプリチームに`roles/owner`または`roles/cloudkms.admin`を付与すること。** アプリチームが鍵を失効させたり監査証跡を無効化したりできないよう、KMS管理は専用のセキュリティプロジェクトに分離してください。
- **Confidential VMの作成時に`--maintenance-policy=TERMINATE`を省略すること。** メモリ鍵は物理CPUの内部に存在するため、Confidential VMはライブマイグレーションをサポートしていません。`TERMINATE`が構成されていないと作成に失敗します。
- **Cloud KMS鍵が保護対象のリソースと同じロケーションに存在しなければならないことを忘れること。** `us-central1`の鍵は`europe-west4`のバケットやBigQueryデータセットを暗号化できません（マルチリージョンリソースには、サポートされている場合、一致するマルチリージョン鍵または`global`鍵が必要です）。
:::

:::exam-lens 試験のポイント
- **Googleデフォルト暗号化**（構成不要）、**CMEK**（顧客によるローテーション、IAM制御、無効化/破棄）、**Cloud HSM**（FIPS 140-2 Level 3ハードウェア）、**Cloud EKM**（鍵がGoogle Cloud外に留まる + Key Access Justifications）、および**CSEK**（すべての呼び出しで鍵を送信、Googleには保存されない）から適切に選択する。
- Cloud KMS鍵のライフサイクルの事実を把握する: **ローテーションは新しい書き込みにのみ影響する**、**最小24時間のスケジュールされた破棄ウィンドウ**（期限切れ前は`restore`可能）、および**保護レベルは作成後に変更できない**。
- シナリオで（RAM内の）**使用中のデータの暗号化**やマルチパーティのアテステーションが求められる場合は、常に**Confidential Computing**（`Confidential VM`、`Confidential GKE Nodes`、`Confidential Space`）を使用する。
- ストレージ階層化、コンプライアンスの不変性、スケジュール削除を管理するために、**オブジェクトライフサイクル管理**と保持ポリシー（`バケットロック`）を組み合わせる。
:::

## まとめ

- Google Cloudは保存時および転送時のデータをデフォルトで暗号化します。CMEK、Cloud HSM、Cloud EKMは、鍵の保管、ハードウェアの裏付け、外部主権に対する段階的な制御を顧客に提供します。
- 常にCloud KMSキーリングを別のセキュリティプロジェクトに分離し、鍵のロケーションをリソースのロケーションに一致させ、既存の暗号文が再暗号化されるまで古い鍵バージョンを保持してください。
- Confidential Computing（Confidential VM、Confidential GKE Nodes、Confidential Space）はハードウェアTEE（AMD SEV-SNP / Intel TDX）とアテステーションを使用して、RAM上の使用中のデータを保護します。
- Cloud Storageオブジェクトライフサイクル管理は、CMEKおよび保持ポリシーと並行してクラスの移行と期限切れ削除を自動化します。
