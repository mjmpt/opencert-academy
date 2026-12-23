---
id: dva3-l-2.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: ja
title: 'AWS KMS: キー、エンベロープ暗号化、キーポリシー'
summary: KMS キーの種類、キーポリシーとグラント、Encrypt と GenerateDataKey の呼び出し、エンベロープ暗号化、暗号化コンテキスト、ローテーションを説明します。
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
  title: AWS Key Management Service concepts
  checked: 2026-12-13
  expect:
  - kms key
  - data key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
  title: Cryptographic details of AWS KMS
  checked: 2026-12-13
  expect:
  - envelope encryption
- url: https://docs.aws.amazon.com/kms/latest/APIReference/API_Encrypt.html
  title: Encrypt (AWS KMS API reference)
  checked: 2026-12-13
  expect:
  - 4,096 bytes
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: 2026-12-13
  expect:
  - key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/encrypt_context.html
  title: Encryption context (AWS KMS)
  checked: 2026-12-13
  expect:
  - encryption context
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotating AWS KMS keys
  checked: 2026-12-13
  expect:
  - rotation period
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager?
  checked: 2026-12-13
  expect:
  - creating, storing, and renewing
  - regional resources
- url: https://docs.aws.amazon.com/privateca/latest/userguide/PcaWelcome.html
  title: What is AWS Private CA?
  checked: 2026-12-13
  expect:
  - private certificate authority
  - private CAs
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-key-pairs.html
  title: Amazon EC2 key pairs and Amazon EC2 instances
  checked: 2026-12-13
  expect:
  - private key
  - no way to recover a private key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/infrastructure-security.html
  title: Infrastructure security in AWS Key Management Service
  checked: 2026-12-13
  expect:
  - requires TLS 1.2
  - recommends TLS 1.3
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingClientSideEncryption.html
  title: Protecting data by using client-side encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - encrypting your data locally
  - Amazon S3 receives your objects already encrypted
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryption.html
  title: Protecting data with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - Server-side encryption
  - encrypts your objects before saving them
---

:::brief キーポリシーからアプリロールが漏れて復号に失敗した
ヘルステック系のアプリケーションが、患者の文書を S3 に、少量のトークンを DynamoDB に保存しています。監査人は 3 つの質問をしています。このデータを誰が復号できるのか。各復号が認可されたサービスによって行われたことを証明できるのか。キーがローテーションされたとき何が起きるのか。ある開発者は、KMS の `Encrypt` API を直接呼び出して 2 MB のファイルを暗号化しようとしましたが、エラーになりました。このレッスンでは、KMS キーの仕組み、大きなデータにエンベロープ暗号化が必要な理由、そしてキーポリシーがアクセスをどう決定するかを学びます。
:::

## AWS KMS キー、エンベロープ暗号化、キーポリシーを使う

### KMS キー

AWS Key Management Service（KMS）は、暗号キーを作成して管理します。中心となるリソースは **KMS キー**（以前は カスタマーマスターキー、CMK と呼ばれていました）です。キーマテリアルが暗号化されない状態で KMS の外に出ることはありません。データを暗号化または復号するためには、データを KMS に送信します。KMS は権限を確認し、その呼び出しを CloudTrail に記録します。

| 種類 | 管理者 | 補足 |
|---|---|---|
| **AWS 所有キー** | AWS。複数のアカウントで共有 | あなたからは見えず、無料で、監査の制御もできない |
| **AWS 管理キー**（`aws/s3`、`aws/dynamodb`） | AWS。あなたのアカウント内 | 初めて暗号化を使ったときにサービスが作成し、AWS が決まったスケジュールでローテーションする。キーポリシーは編集できない |
| **カスタマー管理キー** | あなた | キーポリシー、ローテーション、有効化と無効化、エイリアス、削除を制御できる。月額の少額料金とリクエストの料金がかかる |

キーの種類は次のとおりです。**対称キー**（AES-256-GCM。既定で、ほとんどのサービスが使用し、暗号化と復号に同じキーを使う）と、**非対称キー**（署名と検証、または AWS の外での暗号化に使う RSA または楕円曲線の鍵ペア。公開鍵はダウンロードできる）です。**HMAC** キーもあります。キーは ARN、キー ID、または **エイリアス**（`alias/app-data`）で参照できます。エイリアスを使うと、コードを変更せずに基になるキーを差し替えられます。

### 直接の暗号化と 4 KB の上限

**対称 KMS キー**の場合、`Encrypt` オペレーションが受け付ける平文は最大 **4,096 バイト**です。非対称キーの上限はキー種別とアルゴリズムによって異なります。大きなデータには適切なクライアント側またはサービス側の暗号化方式を選びます。`GenerateDataKey` を使うエンベロープ暗号化は一般的な方法の一つで、S3 などの AWS サービスによるサーバー側暗号化も選択肢です。

### エンベロープ暗号化

**エンベロープ暗号化** は、**データキー** でデータを暗号化し、そのデータキーを KMS キーで暗号化します。手順は次のとおりです。

1. KMS キー ID を指定して `GenerateDataKey` を呼び出します。KMS はデータキーを **2 回** 返します。**平文** のコピーと、**KMS キーで暗号化された** コピーです。
2. 平文のデータキー（たとえば AES-256）で、データをローカルで暗号化します。
3. メモリから平文のキーを **破棄** します。**暗号化されたデータキー** を暗号文の隣に保存します。
4. 復号するには、暗号化されたデータキーを `Decrypt` に送信し、平文のキーを受け取り、データをローカルで復号します。

重要な理由は、大きなデータが KMS へ送信されることがないため、性能が良く、オブジェクトごとに独自のキーを持てることです。KMS によって保護されるのは小さなキーだけです。AWS のサービスは、これを代わりに行っています（S3 の SSE-KMS、EBS、RDS、DynamoDB）。**AWS Encryption SDK** と AWS Database Encryption SDK は、アプリケーション内でこれを実装します。`GenerateDataKeyWithoutPlaintext` は、後で必要になるキーのために、暗号化されたコピーだけを返します。

### キーポリシーとアクセス制御

すべての KMS キーには、リソースベースのポリシーである **キーポリシー** が 1 つだけあります。KMS キーへのアクセスは、**主にキーポリシーによって** 制御されます。IAM ポリシーは、**キーポリシーが許可している場合にだけ** KMS の権限を付与できます。通常は、アカウントのルートプリンシパルにアクセスを与えるステートメントを使います（これにより、IAM ポリシーが有効になります）。特定のプリンシパルを指定するステートメントは、より厳格な方法です。そのため、IAM ポリシーに `kms:Decrypt` を持つロールであっても、キーポリシーがアカウントやロールに IAM ポリシーの使用を許可していない場合、またはそのロールを指定していない場合は、`AccessDeniedException` で失敗します。一般的な職務の分離では、キー管理者（作成、ローテーション、無効化）は、キーユーザー（`Encrypt`、`Decrypt`、`GenerateDataKey`）とは別の人が担当します。

**グラント** は、キーの使用をプリンシパルに委任するための、プログラムから行う一時的で範囲の狭い方法です（AWS のサービスはグラントを使います。たとえば EBS が暗号化されたボリュームを接続するときです）。グラントは、リタイアさせることも取り消すこともできます。

`kms:ViaService`（キーを、特定のサービス（たとえば、あるリージョンの S3）経由でのみ使えるようにする）や `kms:EncryptionContext:*` などの **条件キー** は、使用を制限します。

### 暗号化コンテキスト

**暗号化コンテキスト** は、`Encrypt` と `Decrypt` で渡す、秘密ではないキーと値のペアの集まりです。暗号文に暗号学的に結び付けられ（追加の認証済みデータとして）、**同じ** コンテキストが与えられなければ復号は失敗します。コンテキストは CloudTrail のログに表示され、ポリシーの条件でも使えます。暗号文を用途に結び付けるために使います。たとえば `{"tenant":"acme","table":"patients"}` のように設定すると、ある記録やテナントからコピーされた暗号文を、別のテナント向けに復号することはできません。

### ローテーション、無効化、削除

- カスタマー管理の対称キーの **自動ローテーション** は、決まったスケジュール（ローテーション期間。既定は 1 年で、設定可能）で新しいキーマテリアルを作成しますが、キー ID と ARN は同じままです。古いマテリアルは古いデータを復号するために保持されるため、再暗号化は **不要** です。**オンデマンドのローテーション** も使えます。AWS 管理キーは、AWS のスケジュールで自動的にローテーションされます。
- 非対称キー、HMAC キー、インポートしたマテリアルを持つキーは、自動ローテーションに対応していません。
- キーを **無効化** すると、すぐに使用がブロックされ、この操作は元に戻せます。**削除** は 7 日から 30 日の待機期間を置いてスケジュールされ、その後は取り消せません。そのキーの下にあるすべてのデータは読めなくなります。まず無効化を使ってください。

### マルチリージョンキー

マルチリージョンキーは、複数のリージョンで同じキー ID とマテリアルを持つため、あるリージョンで暗号化されたデータを別のリージョンで復号できます（グローバルテーブルや災害復旧）。プライマリキーとレプリカキーとして管理されます。

### アプリケーションエンドポイントの証明書

AWS Certificate Manager (ACM) は、統合された AWS サービス向けにパブリックまたはプライベート証明書のリクエスト、保存、更新を行います。ACM のパブリック証明書はリージョン単位です。CloudFront では、米国東部 (バージニア北部) リージョンでリクエストまたはインポートします。社内サービスやデバイス ID などにプライベート X.509 証明書が必要な場合は AWS Private CA を使います。申請前に対象エンドポイントのサービスとリージョンを確認し、証明書の名前がエンドポイント名と一致することを確かめます。

- 公開エンドポイント -> ACM パブリック証明書 -> 統合 AWS サービス
- 内部サービスまたはデバイス -> AWS Private CA -> プライベート X.509 証明書

- **大量の直接の KMS 呼び出しでスロットリングが起きること。** データキーをキャッシュするか、SSE-KMS で S3 バケットキーを使って、リクエストの量を減らしてください。

### 開発用 SSH キーの生成と保護

開発用接続では、キーペアをローカルで生成し、公開キーだけを共有します。秘密キーは認証情報として扱います。リポジトリ、チケット、アプリケーションコードに入れないでください。EC2 は起動時に Linux インスタンスへ公開キーを保存します。AWS は秘密キーを保持しないため、紛失しても復元できません。管理されたアクセス方法として、SSH キーペアと Systems Manager Session Manager を比較します。

```bash
ssh-keygen -t ed25519 -f ./dev-test-key
```

### クライアント側暗号化とサーバー側暗号化の選択

サーバー側暗号化では、Amazon S3 がオブジェクトを受信し、保存先でディスクに書き込む前に暗号化します。認可された読み取りではサービスが復号します。SSE-S3 は新しいオブジェクトのデフォルトです。SSE-KMS では KMS キーポリシーと IAM の制御を追加できます。S3 のオブジェクト処理とアクセス制御がデータポリシーに合う場合に選びます。クライアント側暗号化では、アプリケーションが S3 への送信前にデータを暗号化します。S3 が受け取るのは暗号文で、暗号化や復号を行いません。アップロード前の暗号化をアプリケーションで管理し、クライアントキーを保護できる場合に選びます。S3 Encryption Client は PutObject と GetObject の処理時にオブジェクトを暗号化、復号できます。両方式の併用も可能です。

### 転送中のデータを暗号化する

保存時の暗号化だけでは、暗号化されていない接続で送信されるリクエストを保護できません。AWS KMS は TLS 1.2 を必須とし、TLS 1.3 を推奨します。S3 では TLS を使って接続を保護する HTTPS でデータを送信します。バケットポリシーは `aws:SecureTransport` 条件が false のリクエストを拒否できます。アップロードとダウンロードの両方に HTTPS/TLS を使用し、SSE-KMS やクライアント側暗号化とは別の制御として扱います。

```oca-lab
{
  "id": "dva3-l-2-2-kms-policy",
  "type": "policy",
  "title": "AWS KMS キーアクセスとエンベロープ暗号化チェック",
  "prompt": "app_role がデータキー生成と復号だけでき、キー削除のスケジュールは拒否されるよう設定してください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "rules": [
    {
      "id": "allow-app-gen-datakey",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": true
    },
    {
      "id": "allow-app-decrypt",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    },
    {
      "id": "deny-app-schedule-delete",
      "effect": "DENY",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_role が kms:GenerateDataKey を呼ぶ",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "データキー生成によりローカルのエンベロープ暗号化が可能になります。"
    },
    {
      "label": "app_role が kms:Decrypt を呼ぶ",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "暗号化済みデータキーを開くため allow-app-decrypt を有効にしてください。"
    },
    {
      "label": "app_role が kms:ScheduleKeyDeletion を試みる",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "DENY",
      "explain": "アプリロールに暗号化キーの削除予約を許可してはいけません。"
    }
  ]
}
```

## データキー生成権限とマスターキー管理権限を分ける

カスタマー管理キーとエイリアスを作成し、CLI v2 で使います。

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# small secret, direct encrypt (max 4,096 bytes)
aws kms encrypt --key-id alias/patient-docs \
  --plaintext fileb://token.txt \
  --encryption-context tenant=acme \
  --query CiphertextBlob --output text | base64 --decode > token.enc
```

大きなファイルのエンベロープ暗号化を Python で行います。ローカルの AES の処理には `cryptography` を使います。

```python
import os, boto3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

kms = boto3.client("kms")
ctx = {"tenant": "acme", "doc": "contract-7"}

# encrypt
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # drop the plaintext key

# decrypt
key = kms.decrypt(CiphertextBlob=blob["edk"], EncryptionContext=ctx)["Plaintext"]
plain = AESGCM(key).decrypt(blob["nonce"], blob["data"], None)
```

2 回目の `decrypt` の呼び出しで別の `EncryptionContext` を使うと、KMS は `InvalidCiphertextException` で拒否します。アプリケーションのロールのキーポリシーのステートメントは、S3 での使用に限定されています。

```json
{
  "Sid": "AllowAppUse",
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:role/patient-api"},
  "Action": ["kms:Decrypt", "kms:GenerateDataKey"],
  "Resource": "*",
  "Condition": {"StringEquals": {"kms:ViaService": "s3.eu-west-1.amazonaws.com"}}
}
```

監査人への回答は次のとおりです。誰が復号できるかは、キーポリシーと IAM を合わせて確認できます。各呼び出しは、プリンシパルと暗号化コンテキストとともに CloudTrail に記録されます。ローテーションが変えるのはキーマテリアルだけなので、何も再暗号化されません。

:::predict AWS KMS のエンベロープ暗号化で 50 MB のファイルをどう暗号化しますか。
KMS がデータキーを生成し、アプリが平文データキーでローカル暗号化して暗号化済みデータキーを保存し、平文キーを破棄します。
:::

:::warning 4 KB 超のペイロードを KMS Encrypt へ直接渡さない
- **4,096 バイトの上限をすべてのキーに当てはめること。** この上限は対称 KMS キーに適用されます。非対称キーとアルゴリズムの上限は個別に確認してください。大きなオブジェクトにはサービス側暗号化またはアプリケーションの暗号化ライブラリを選びます。`GenerateDataKey` によるエンベロープ暗号化も一つの方法です。
- **平文のデータキーを保持すること。** 使ったら破棄してください。保存するのは暗号化されたキーだけです。
- **IAM は許可しているが、キーポリシーが許可していないこと。** KMS はまずキーポリシーを評価します。プリンシパルまたはルートのステートメントを追加してください。
- **まだデータを保護しているキーを削除すること。** データは回復できなくなります。まず無効化し、待ち、そのあとで削除してください。
- **復号時に異なる暗号化コンテキストを使うこと。** 設計どおりに失敗します。同じコンテキストを保存するか、再構成してください。
- **ローテーションがデータを再暗号化すると想定すること。** 再暗号化はしません。古いマテリアルは復号のために利用可能なままです。
:::

:::exam-lens KMS キーポリシーと IAM ポリシーを組み合わせて評価する
- 制御と監査の必要性に応じて、AWS 所有キー、AWS 管理キー、カスタマー管理キーを選べるようにしてください。
- エンベロープ暗号化を説明し、アプリケーション管理のデータキーに `GenerateDataKey` が適する場面を特定できるようにしてください。
- IAM ポリシーとキーポリシーの間で起きる `AccessDeniedException` を診断できるようにしてください。
- 暗号化コンテキストを使って暗号文を用途に結び付け、ローテーション、無効化、予定された削除を正しく使えるようにしてください。
- `kms:ViaService` とグラントを使って、キーの使用を制限してください。

重要なポイント:

- KMS はキーマテリアルをサービスの内部に保持します。カスタマー管理キーが最も高い制御を与えます。
- 対称 KMS キーの `Encrypt` は最大 4,096 バイトを受け付けます。大きなオブジェクトには、サービス側暗号化やアプリケーション管理のエンベロープ暗号化など、適切な設計を選びます。
- キーポリシーが主要なアクセス制御であり、IAM ベースのアクセスを使う場合はそれを許可しておく必要があります。
- 暗号化コンテキストは、認証済みでログに記録されるメタデータを追加します。復号時に一致しなければなりません。
- ローテーションはキー ID と古いマテリアルを保持します。削除には 7 日から 30 日の待機期間があります。
:::
