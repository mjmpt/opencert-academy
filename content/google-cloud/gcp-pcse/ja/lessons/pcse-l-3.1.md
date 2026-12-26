---
id: pcse-l-3.1
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-3.1
lang: ja
title: 機密データの保護とデータ損失の防止
summary: Sensitive Data ProtectionでPIIを検出、分類、匿名化し、BigQuery、Cloud Storage、Cloud SQLへのアクセスを制限し、Secret Managerに認証情報を保存してCompute Engineメタデータを保護します。
origin: ai-draft
sources:
- url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
  title: Sensitive Data Protection overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - sensitive data protection
- url: https://cloud.google.com/sensitive-data-protection/docs/deidentify-sensitive-data
  title: De-identifying sensitive data (Google Cloud)
  checked: 2026-12-08
  expect:
  - de-identification
- url: https://cloud.google.com/secret-manager/docs/overview
  title: Secret Manager overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - secret manager
- url: https://cloud.google.com/compute/docs/metadata/overview
  title: About VM metadata (Google Cloud)
  checked: 2026-12-08
  expect:
  - metadata
- url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
  title: Uniform bucket-level access (Google Cloud)
  checked: 2026-12-08
  expect:
  - uniform bucket-level access
- url: https://cloud.google.com/bigquery/docs/column-level-security-intro
  title: Introduction to column-level access control (Google Cloud)
  checked: 2026-12-08
  expect:
  - policy tags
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
GDPRおよびPCI-DSS評価の準備を進めている小売企業が、分析およびコンピュート環境全体で4つのデータ露出リスクを発見しました。1つ目は、マスクされていない国民IDやクレジットカード番号を含む顧客エクスポートがCloud StorageとBigQueryに保存されており、下流の分析チームが平文のPIIを見ることなく顧客レコードを結合する必要があることです。2つ目は、2つのCloud Storageバケットに依然として`allUsers`に読み取りアクセスを付与するオブジェクトレベルのACLが残っていることです。3つ目は、データベースパスワードとサードパーティAPIトークンがCompute Engine VMのカスタムメタデータと平文の環境変数に保存されていることです。4つ目は、BigQueryの顧客テーブルでSQLクエリを実行するマーケティングアナリストが、購入合計のみを必要としているにもかかわらず、機密の`ssn`および`salary`列を読み取れてしまうことです。すべてのレイヤーを保護する必要があります。
:::

## 押さえておくべきこと

### Sensitive Data Protection（SDP）による検出と検査

**Sensitive Data Protection（SDP）**（旧Cloud Data Loss Prevention / Cloud DLP）は、Google Cloudおよび外部ソース全体で機密データを検出、分類、プロファイリング、変換します。

- **検出とデータプロファイリング**: 組織またはフォルダ全体のBigQuery、Cloud SQL、Cloud Storage、Vertex AI / データアセットを自動的にスキャンし、PII、認証情報、規制対象データがどこに存在するかの継続的なインベントリを構築し、機密性スコアとデータリスクスコアを割り当てます。
- **検査テンプレートとinfoType**: **infoType検出器**（`CREDIT_CARD_NUMBER`、`US_SOCIAL_SECURITY_NUMBER`、`EMAIL_ADDRESS`などの数百種類の組み込み検出器、およびカスタム正規表現や辞書検出器）を使用して、構造化テーブル、非構造化テキスト、または画像を検査します。
- **リスク分析**: サードパーティと共有する前に、構造化データセットに対して*k*-匿名性や*l*-多様性などの再識別メトリクスを計算します。

### 匿名化、仮名化、フォーマット保持暗号化

SDPが機密値を検出したら、**匿名化変換**によって分析上の有用性を保ちながらデータを保護します。

- **墨消しと文字マスキング**: 値を完全に削除（`Redaction`）または文字を置換（`Masking`、`****-****-****-1234`など）します。不可逆であり、元の値が二度と不要な場合に最適です。
- **バケット化と日付シフト**: 年齢を範囲（`20-29`）に一般化したり、顧客ごとに決定論的なオフセットで日付をシフトしたりして、実際の生年月日を露出することなく時系列の順序を保持します。
- **仮名化（トークン化）**: アナリストが引き続き`JOIN`および`GROUP BY`操作を実行できるよう、機密識別子をテーブル間で一貫性のある代理値に置き換えます。鍵付き方式には次のものがあります。
  - **CryptoHashConfig（HMAC-SHA-256）**: 一方向の決定論的仮名化です。同じ入力 + 鍵 = 同じトークンとなり、復元が不要な結合に最適です。
  - **CryptoDeterministicConfig（AES-SIV）**: 決定論的で**可逆的な**仮名化です。ラップされたKMS鍵を持つ認可されたパイプラインは元の値を再識別できます。
  - **フォーマット保持暗号化（FPE、`CryptoReplaceFpeFfxConfig`）**: 正確な文字セットと長さを維持したまま値を暗号化します（たとえば16桁のカード番号を別の16桁の番号に変換する）。これにより、レガシーデータベースのスキーマや検証チェックが壊れません。

### Cloud Storage、BigQuery、Cloud SQLへのアクセス制限

データサービスは、プロジェクト境界の下に組み込みの認可制御を提供します。

- **Cloud Storage**: **均一なバケットレベルのアクセス**（レガシーのオブジェクトACLを無効化）と**パブリックアクセス防止**（バケット設定または組織ポリシー`constraints/storage.publicAccessPrevention`による`enforced`）を有効にし、`allUsers`および`allAuthenticatedUsers`バインディングが失敗するようにします。
- **BigQuery**:
  - **データセットレベルのIAM**: プロジェクトレベルではなくデータセットレベルでロールを付与します。
  - **承認済みビュー、ルーチン、データセット**: 基盤となるソーステーブルに対する`bigquery.dataViewer`を付与することなく、特定の集計結果やフィルタリングされた行をコンシューマーに公開します。
  - **列レベルのアクセス制御**: 機密列（`ssn`、`credit_card`）に**Data Catalog / Dataplexポリシータグ**をアタッチします。そのポリシータグに対する`roles/datacatalog.categoryFineGrainedReader`が付与されたプリンシパルのみがそれらの列をクエリできます（または**動的データマスキング**ルールを適用して、認可されていない閲覧者にはクエリエラーの代わりにマスクされた値や`NULL`が表示されるようにします）。
  - **行レベルのアクセスポリシー**: 共有テーブル内でプリンシパルが読み取れる行をフィルタリングします（`CREATE ROW ACCESS POLICY`）。
- **Cloud SQL**: インスタンス上のパブリックIPv4を無効にし（`--no-assign-ip`）、SSL/TLS接続を必須にし（`--require-ssl`）、静的な共有DBパスワードの代わりに**IAMデータベース認証**と**Cloud SQL Auth Proxy**（またはCloud SQL言語コネクタ）を使用して、必要なDB認証情報はすべてSecret Managerに保存します。

### Secret Managerによるシークレットの保護

**Secret Manager**は、APIキー、データベースパスワード、OAuthクライアントシークレット、TLS証明書のためのGoogle Cloudの集中的で暗号化されたバージョン管理ストアです。

- **シークレットとバージョンの分離**: プロジェクト全体ではなくシークレットごとにIAM権限（`roles/secretmanager.secretAccessor`）を付与します。ローテーションごとに新しい**バージョン**（`1`、`2`、`latest`）が作成され、ロールバックや古いバージョンの無効化をクリーンに行えます。
- **自動ローテーション通知とCMEK**: Secret ManagerはPub/Subと統合してスケジュール通りにローテーション関数に通知し、Google管理鍵または**CMEK**でシークレットペイロードを暗号化し、すべてのシークレットアクセスをCloud Audit Logs（`Data Access`ログ）に記録します。
- **シークレットに環境変数やVMメタデータを決して使用しない**: `compute.instances.get`やCloud Run閲覧者権限を持つ人は誰でも、平文の環境変数やVMメタデータ属性を読み取ることができます。起動時にSecret Managerからシークレットを取得するか、Cloud Run / GKEでシークレットとしてマウントしてください。

### Compute Engineインスタンスメタデータの保護と管理

Compute Engineの**メタデータサーバー**（`metadata.google.internal` / `169.254.169.254`）は、VM上で実行されているプロセスにプロジェクト/インスタンスのメタデータと有効期間の短いサービスアカウントのOAuthトークンを公開します。

- **メタデータサーバーv1（`Metadata-Flavor: Google`）を強制する**: カスタムHTTPヘッダーを注入できないSSRF脆弱性がトークンを読み取るのに失敗するよう、Compute Engine VMおよびGKEノードプールでレガシーのv0.1およびv1beta1メタデータエンドポイントを無効化します（`disable-legacy-endpoints=true`）。
- **OS LoginでレガシーSSH鍵メタデータを無効化する**: 従来のプロジェクト/インスタンスの`ssh-keys`メタデータでは、`compute.instances.setMetadata`を持つ誰でもSSH鍵を注入できてしまいます。**OS Login**（`enable-oslogin=TRUE`または組織ポリシー`constraints/compute.requireOsLogin`）を有効にし、SSHアクセスがIAMロール（`roles/compute.osLogin` / `roles/compute.osAdminLogin`）と2SVによって厳格に管理されるようにします。
- **カスタムメタデータにシークレットを保存しない**: VM内のすべてのコード（および`compute.instances.get`を持つすべての閲覧者）がカスタムメタデータキーを読み取ることができます。代わりにSecret Managerを使用してください。

### SDP匿名化手法の比較

| 手法 | 可逆性 | 結合の保持 | 元の形式の保持 | 主なユースケース |
|---|---|---|---|---|
| 墨消し / 文字マスキング | 不可 | 不可 | 一部（マスキング） | サポートログやUI出力からのPII削除 |
| CryptoHash（HMAC-SHA-256） | 不可 | 可能 | 不可 | IDを露出または復元せずにデータセットを結合 |
| CryptoDeterministic（AES-SIV） | 可（KMS鍵使用） | 可能 | 不可 | 認可された再識別を可能にしつつPIIをトークン化 |
| フォーマット保持暗号化（FPE） | 可（KMS鍵使用） | 可能 | 可能 | 厳格なレガシースキーマ内でのカード番号やSSNの保護 |

## 実際の仕組み

SDP、Cloud Storage/BigQuery制御、Secret Manager、およびVMメタデータ強化を使用して、4つの露出指摘事項をすべて修正します。

まず、クリーンなデータをBigQueryに書き込む前に、**Sensitive Data Protection**を使用してCloud Storageランディングバケットを検査し、匿名化ルール（フォーマット保持暗号化やマスキングなど）をテストします。決定論的トークン化またはFPE用のKMSラップ鍵を作成し、Cloud DLP API経由で検査ジョブまたは`deidentify`テンプレートを構成します。

```bash
# Inspect text via gcloud/curl against the DLP API using a wrapped KMS key or template
# First, enable Public Access Prevention and Uniform Bucket-Level Access on the buckets
gcloud storage buckets update gs://retail-customer-exports \
  --uniform-bucket-level-access \
  --public-access-prevention=enforced \
  --project=prod-analytics-01
```

2番目に、マーケティングアナリストが`ssn`や`salary`を読み取ることなく購入合計をクエリできるよう、**ポリシータグ**と**動的データマスキング**（Dataplex / Data Catalogタクソノミー経由）を使用してBigQueryの顧客テーブル列をロックダウンします。

```sql
-- Grant marketing analysts row-level access only to US region orders
CREATE ROW ACCESS POLICY us_region_filter
ON `prod-analytics-01.retail.customers`
GRANT TO ('group:marketing-analysts@retail.example')
FILTER USING (region = 'US');
```

Data Catalog / BigQueryで、`ssn`列と`salary`列に`Sensitive_PII`ポリシータグを割り当て、`payroll-compliance@retail.example`にのみ`roles/datacatalog.categoryFineGrainedReader`を付与しつつ、`marketing-analysts@retail.example`には**デフォルトのマスキング値**データポリシー（`roles/bigquerydatapolicy.maskedReader`）を割り当て、クエリを失敗させるのではなく`ssn`がマスクされたテキスト（`XXX-XX-XXXX`）を返すようにします。

3番目に、VMカスタムメタデータから**Secret Manager**へシークレットを移行し、その特定のシークレットに対してのみVMの専用サービスアカウントに`roles/secretmanager.secretAccessor`を付与して、メタデータ属性を削除します。

```bash
# Create the secret and add the database password version safely via stdin
printf '%s' "$DB_PASS" | gcloud secrets create billing-db-password \
  --replication-policy="automatic" \
  --data-file=- \
  --project=prod-analytics-01

# Grant access ONLY on the specific secret to the app service account
gcloud secrets add-iam-policy-binding billing-db-password \
  --member="serviceAccount:billing-api@prod-analytics-01.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor" \
  --project=prod-analytics-01

# Remove secrets from VM metadata and harden metadata & OS Login
gcloud compute instances remove-metadata app-vm-01 \
  --keys=db_password,api_token \
  --zone=us-central1-a

gcloud compute project-info add-metadata \
  --metadata=enable-oslogin=TRUE,disable-legacy-endpoints=TRUE \
  --project=prod-analytics-01
```

:::predict `contact_email`としてタグ付けされた列に顧客のメールアドレスを含むサポートエクスポートがあります。分析担当者は元のアドレスを復元できないようにしつつ、月次ファイル間で安定した結合を行う必要があります。両方の条件を満たす、根拠に基づいた非識別化の選択肢は何ですか。
HMAC鍵を使うCryptoHashなどの鍵付き暗号学的ハッシュ変換を使用します。一貫した鍵付き出力によりファイル間の結合が可能になり、このワークフローでは変換結果から元の値を復元できません。各バッチで同じ保護された鍵と構成を使用することを確認し、変換後のデータセットとソースの両方へのアクセスを制限します。
:::

:::warning よくある落とし穴
- **Compute EngineメタデータやCloud Runの平文環境変数にシークレットを保存すること。** どちらもdescribe呼び出し（`compute.instances.get`、`run.services.get`）やコンソールUIから閲覧可能です。認証情報は必ず**Secret Manager**に保存し、シークレットごとに`secretAccessor`を付与してください。
- **プロジェクトレベルで`roles/secretmanager.secretAccessor`を付与すること。** プロジェクト内の任意のワークロードがそのプロジェクト内のすべてのシークレットを読み取れるようになってしまいます。`secretAccessor`は個別のシークレットリソースにバインドしてください。
- **下流チームがレコードを結合したりトークン化を復元したりする必要がある場合に不可逆マスキングを使用すること。** 一方向の結合には`CryptoHashConfig`、可逆的な結合には`CryptoDeterministicConfig`、固定の列形式（16桁カード、9桁SSN）を有効に保つ必要がある場合は**FPE**（`CryptoReplaceFpeFfxConfig`）を使用してください。
- **Cloud Storageのパブリックアクセス防止と均一なバケットレベルのアクセスを混同すること。** 均一なバケットレベルのアクセスはIAMがバケットを管理するようレガシーACLを無効化するのに対し、**パブリックアクセス防止**は`allUsers`および`allAuthenticatedUsers`のIAMバインディングとパブリックACLを明示的にブロックします。両方を有効にしてください。
- **レガシーのCompute Engineメタデータエンドポイント（`v0.1`/`v1beta1`）を有効なままにすること。** レガシーメタデータエンドポイントは`Metadata-Flavor: Google` HTTPヘッダーを必要としないため、SSRF攻撃が容易になります。`disable-legacy-endpoints=true`および`enable-oslogin=TRUE`を強制してください。
:::

:::exam-lens 試験のポイント
- **Sensitive Data Protection（SDP）**の変換を正確に選択する: **墨消し/マスキング**（不可逆）、**HMAC / CryptoHash**（一貫した結合、不可逆）、**CryptoDeterministic**（可逆）、**フォーマット保持暗号化（FPE）**（長さ/形式を維持）、および**k-匿名性 / l-多様性**（再識別リスク分析）。
- データサービスアクセスを制限する: **均一なバケットレベルのアクセス + パブリックアクセス防止**（Cloud Storage）、**承認済みビュー / ポリシータグ / 動的データマスキング / 行レベルセキュリティ**（BigQuery）、**プライベートIP + SSL + Cloud SQL Auth Proxy + IAM DB認証**（Cloud SQL）。
- すべての認証情報に、シークレット単位のIAMバインディングとバージョン管理を備えた**Secret Manager**を使用し、VMメタデータや平文の環境変数は決して使わない。
- Compute Engineメタデータを**OS Login**（`enable-oslogin=TRUE`）と**`disable-legacy-endpoints=true`**（`Metadata-Flavor: Google`）で強化する。
:::

## まとめ

- Sensitive Data Protectionは、検査テンプレート、匿名化（マスキング、FPE、トークン化）、およびリスク分析を使用して機密データを検出、プロファイリング、変換します。
- Cloud Storageでは均一なバケットレベルのアクセスとパブリックアクセス防止を強制し、BigQueryでは列レベルのポリシータグ、動的データマスキング、行レベルポリシー、承認済みビューを強制します。
- Cloud SQLのセキュリティは、プライベートIP、TLS強制、Cloud SQL Auth Proxy、およびIAM認証に依存します。
- Secret Managerは、シークレットごとにスコープされ、バージョン管理・監査・CMEK暗号化された認証情報ストレージを提供します。
- Compute Engineメタデータではシークレットの保存を避け、レガシーのv0.1/v1beta1エンドポイントを無効化し、IAM管理のSSHアクセスにOS Loginを強制する必要があります。
