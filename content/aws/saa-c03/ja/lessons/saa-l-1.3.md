---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ja
title: "保存データの暗号化: AWS KMS、キーポリシー、ストレージ暗号化"
summary: "AWS マネージド暗号化構成を選び、アプリケーションとキーの権限を検証し、データ復旧をリハーサルします。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief チームはバケットを見られるがトレーニングレポートを開けない
ある財務チームは、受け入れるレポートオブジェクトのデフォルト暗号化を承認済みのカスタマーマネージド KMS キーに変更します。読み取り専用の照合ジョブは引き続きオブジェクト名を一覧表示できますが、新しいレポートを開くとアクセスエラーになります。前週のオブジェクトは引き続き開けます。チケットでは、新旧オブジェクトで使用された暗号化の証跡、ジョブ権限、そして復旧アカウントでコピーを復元できることの確認が求められています。
:::

## チームが制御すべき内容を定義する

サーバー側暗号化では、通常のサービス操作の一部として AWS ストレージサービスがデータを暗号化および復号します。Amazon S3 は別の対応構成が適用されない限り、デフォルトで S3 マネージドキーによるサーバー側暗号化で新しいアップロードを暗号化します。特定の KMS キーを使用できる主体やログ記録の制御が必要な場合は、カスタマーマネージドキーを使った SSE-KMS 構成を検討してください。アップロード前にアプリケーション側で暗号化する必要がある場合は別のクライアント側設計となり、キー管理と復旧の責任をアプリ側が負います。ポリシー要件と運用フローに合わせて対応するストレージ構成を選んでください。

KMS キーポリシーは、誰が KMS キーを管理および使用できるかを決める主要な制御です。キーポリシーが使用を許可している場合、IAM ポリシーでアクセスを付与できます。AWS サービスは対応操作に KMS グラント（grants）を使用できます。キー管理者、ストレージ管理者、アプリケーションアイデンティティの責任を分離して設計してください。リーダーにはワークフローに必要なリソースとアクションだけを付与し、キーライフサイクルの広範な制御は不要です。承認済みキー ARN、リージョン、および使用可能にすべき復旧アカウントやロールを記録します。

| ストレージ操作 | 確認する構成 | 証跡 |
|---|---|---|
| SSE-KMS で新規 S3 レポートを受け入れる | バケットデフォルトとリクエスト上の暗号化設定 | 合成新規アップロードの実際の暗号化メタデータ |
| SSE-KMS オブジェクトを読み取る | S3 オブジェクトアクセスと使用キーに対する KMS 復号権限 | 認可クライアントがオブジェクトを正常に開けること |
| 暗号化 EBS スナップショットを作成しボリュームを復旧する | ボリュームとスナップショットのキー設定、想定復旧権限 | 承認済み環境でテストボリュームを復元してマウントできること |
| 暗号化 RDS バックアップを復旧する | スナップショット暗号化と対応する宛先アカウント・リージョン手順 | 合成レコードで検証された復元済みデータベース |

## ストレージ権限とキー権限を分けて調査する

S3 オブジェクトの一覧取得と取得は別のアクションです。名前を一覧表示する権限があってもオブジェクト読み取りに失敗することがあります。SSE-KMS オブジェクトでは正確なオブジェクト ARN とキー ARN を確認します。ダウンロードにはオブジェクト取得権限と該当キーの `kms:Decrypt` 権限が必要です。SSE-KMS でのアップロードには `kms:GenerateDataKey` が必要です。SSE-KMS のマルチパートアップロードではデータキーと復号の両方の要件があります。どのプリンシパルがリクエストを出しているか調べ、そのポリシーと対象 KMS キーポリシーを確認してください。実際のワークフローに必要な狭い権限から始めます。

Amazon S3 はバケットと同じリージョンの KMS キーを使用します。デフォルトキーを指定する設定は、すでに古いオブジェクトを暗号化したキーを変更しません。一部のみをコピーまたは再暗号化した場合、同じバケット内の 2 つの文書でキーや暗号化メタデータが異なることがあります。変更前の既知オブジェクトと新しい合成アップロードを比較してください。復旧チームが古いオブジェクトも必要とする場合は、それらの暗号化設定とキーもアクセスレビューに含めます。

## ベンダー例で暗号化設定を調べる

[AWS CLI の get-bucket-encryption 例](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples)はバケットのサーバー側暗号化構成を読み取ります。この適応版では暗号化設定とバケットキーフラグだけを出力します。例示のバケットとリージョンはサンドボックスの値に置き換えてください。テスト呼び出し元は暗号化構成を読む権限を持っている必要があります。

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

下のシミュレーション出力は SSE-KMS バケットデフォルトを示します。ARN は例示の KMS キーを指し、秘密鍵マテリアルは含みません。S3 オブジェクトメタデータは別の確認です。テストオブジェクトでは、認可された S3 オブジェクトメタデータ操作またはプロパティ画面を使って、その保存済みオブジェクトが実際に使った暗号化とキーを確認してください。

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

転送プロセスで既存データの再暗号化が必要な場合は、対応するコピーまたは再暗号化ワークフローを使用し、変更前にオブジェクトバージョン、サイズ、メタデータ、保持期間を評価します。新バージョンを確認し、復旧や保持ポリシーが要求するバージョンを保持してください。合成オブジェクトと想定リーダーロールでテストを繰り返します。保存済みテストデータを誰が読めるかの検証と、暗号化設定の検証は分けて行います。

## 復旧とローテーションの経路を証明する

キーローテーションは論理キーを保ったまま対応 KMS キーのキーマテリアルを変更します。AWS KMS は以前のバージョンで暗号化されたデータを復号するために必要なキーマテリアルを保持します。エイリアスを別のキーへ切り替える操作はこれとは別です。以前のキーにすでに紐付いている古いオブジェクトは引き続きそのキーを必要とします。削除やポリシー変更の前に、保持中オブジェクトやスナップショットがまだ必要とするキー ID を記録してください。古いキーが使えなくなると、バックアップが存在していても承認済み復旧ロールで読めない場合があります。

クロスアカウント復元では、ストレージサービスがソースのスナップショットまたはオブジェクトを共有、コピー、または宛先キーで再暗号化する必要があるか、そして受信側が両方のキーに何を必要とするか確認してください。特定のストレージサービスとキータイプに応じたベンダー手順を使用します。復旧チームは、意図した短期セッションで分離された合成サンプルを復元してアクセスを証明すべきです。別ロールが許可外のまま、テストボリュームのマウントや期待行のクエリが成功することを確認します。アプリのタイムアウトと復旧タイムスタンプも結果と一緒に残してください。

:::exam-lens ストレージとキーの両ポリシーに沿って必要データを追跡する
各保存オブジェクトに適用されるキー、使用できる主体、適用可能な復旧手順を確認します。バケットデフォルトはドキュメント化された規則のもとで新規操作に適用されます。ローテーションと選択キーの変更は既存暗号文に対して異なる影響を与えます。
:::

## 宛先コピーの暗号化を確認する

復旧リハーサルでは、プライマリキーで暗号化されたトレーニングオブジェクトを 1 つ選び、宛先バケットまで追跡します。承認済み復旧ロール、想定キー ARN、オブジェクトバージョンを記録してください。バケットレベル設定は受け入れた新規アップロードがデフォルトでどう暗号化されるかを示します。選択したオブジェクトのメタデータを別途調べてそのバージョンがどう暗号化されたか特定し、続いて復旧用ロールで読み取ります。

データアクセスを持たない 2 つ目のロールもテストします。デプロイ管理者による読み取り成功は、復旧ロールに必要な権限がすべて揃っている証拠になりません。無関係なロールの読み取り拒否は職務分離を裏付けます。これらの結果をテスト環境および時刻とともに保存すれば、次のキーまたはバケットポリシー変更を同じ復旧証跡と比較できます。
