---
id: pca-l-3.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: ja
title: "データのセキュリティ: Cloud KMS、CMEK、Secret Manager、Sensitive Data Protection"
summary: "Google Cloudでデータを保護する方法です。デフォルトの暗号化、Cloud KMSとCloud HSMによる顧客管理の暗号鍵、外部鍵、鍵のローテーションと分離、認証情報のためのSecret Manager、検出・マスキング・トークン化のためのSensitive Data Protectionを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/kms/docs/cmek
    title: "Customer-managed encryption keys (CMEK)"
    checked: 2026-11-24
    expect: ["customer-managed encryption keys"]
  - url: https://cloud.google.com/secret-manager/docs/overview
    title: "Secret Manager overview"
    checked: 2026-11-24
    expect: ["secret manager"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview"
    checked: 2026-11-24
    expect: ["sensitive data protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 規制ワークロードがCMEK、Secret Manager、DLP検査を導入
ある医療分析企業は、患者の記録をCloud SQLに、画像ファイルをCloud Storageに、分析用のテーブルをBigQueryに保存しています。病院の顧客は今、同社が暗号鍵を管理し、鍵を無効にすることでデータへのアクセスを取り消せることを求めています。データベースのパスワードはコードに一切含めてはいけません。分析チームにデータが届く前に、患者の識別子を削除する必要があります。アーキテクトは、ストレージ、シークレット、分析にまたがるデータセキュリティを設計しなければなりません。
:::

## Cloud KMS、CMEK、Secret Manager、SDPで機密データを守る

### デフォルトの暗号化

Google Cloudは、顧客データを保存時にGoogleが管理する鍵で暗号化し、Googleの施設間の転送時にも暗号化します。多くのワークロードでは、これで十分です。規制の厳しい顧客は、鍵の管理をより強く制御することをしばしば求めます。

### 顧客管理の暗号鍵

**CMEK**を使うと、対応するサービス(Cloud Storage、BigQuery、Cloud SQL、Persistent Disk、Spanner、GKEなど)は、**Cloud KMS**で自分が作成して管理する鍵によってデータを暗号化します。

- **ローテーション期間**を設定し、鍵のバージョンを有効化または無効化し、鍵のバージョンを**破棄**できます。
- 鍵を無効化または破棄すると、データは読めなくなります。これは「暗号的な消去(crypto-shredding)」と、顧客の契約終了時の対応を支えます。
- **鍵に対するIAM**により、鍵を使える人(データサービスのサービスエージェント。`cloudkms.cryptoKeyEncrypterDecrypter` を通じて)と、鍵を管理する人(セキュリティチーム)を分けられます。
- **保護レベル**: ソフトウェアの鍵、FIPS 140-2 レベル3で検証されたハードウェアの**Cloud HSM**の鍵、Googleの外にある外部の鍵管理システムで保持される**Cloud External Key Manager(EKM)**の鍵です。
- **Autokey**は、新しいリソースに対してCMEKの鍵を自動で作成して割り当てることができます。
- 組織のポリシーで、特定のサービスにCMEKを必須にしたり、使用できる鍵のプロジェクトを制限したりできます。

鍵は、セキュリティチームが所有する独立した**鍵のプロジェクト**に、データと同じロケーションで保管してください。

### Secret Manager

**Secret Manager**は、APIキー、パスワード、証明書をバージョン付きのシークレットとして保存します。シークレットごとのIAM、監査ログ、必要に応じたCMEK、リージョンのレプリケーションポリシー、ローテーションの通知を備えています。アプリケーションは、サービスアカウントを使って実行時にシークレットを読みます。Cloud RunとGKEは、シークレットを環境変数またはファイルとしてマウントできます。シークレットを、コード、イメージ、ソース管理にあるプレーンな環境変数に保存してはいけません。

### Sensitive Data Protection

**Sensitive Data Protection**(以前はCloud DLPと呼ばれていた機能を含みます)は、次のことに役立ちます。

- **検出**: データプロファイルを使って、BigQuery、Cloud Storage、その他のソースにある機密データを見つけ、個人データがどこにあるかを把握します。
- **検査**: 氏名、マイナンバーなどの国民IDの番号、電話番号、カード番号などのinfoTypeを、カスタムの検出器を含めて、コンテンツの中から調べます。
- **非識別化**: マスキング、編集、バケット化、日付のシフト、そして**トークン化**(形式を保つ暗号化、またはKMSでラップされた鍵による決定的な暗号化)でデータを変換します。これによって、分析担当者は個人を特定せずにレコードを結合でき、認可された処理は必要なときに再識別できます。

### まとめると

| 要件 | 管理策 |
|---|---|
| 顧客が鍵を管理し、アクセスを取り消せること | Cloud KMSのCMEK(外部で保管する場合はEKM) |
| ハードウェアに裏付けられた鍵 | Cloud HSMの保護レベル |
| コードにパスワードを置かないこと | シークレットごとのIAMを備えたSecret Manager |
| 分析のために識別子を取り除くこと | Sensitive Data Protectionの非識別化またはトークン化 |
| 機密データがどこにあるかを把握すること | Sensitive Data Protectionの検出プロファイル |
| 承認されたプロジェクトの外へのデータコピーを防ぐこと | VPC Service Controls(境界の講義を参照) |

### 鍵の管理業務

鍵には運用モデルが必要です。誰が鍵リングと鍵を作成できるか(セキュリティチーム)、誰がそれを使えるか(データサービスのサービスエージェント)、誰がバージョンを無効化または破棄できるか(承認を経る少人数のグループ)を定義してください。Cloud KMSの監査ログを有効にし、無効化と破棄の操作にアラートを設定します。**ローテーション**を計画してください。新しい鍵のバージョンは新しいデータを暗号化し、古いバージョンは、データが書き直されるまで既存のデータを復号するために残ります。鍵を無効化したときの影響を、各サービスごとに文書化してください。サービスによっては、すぐに動かなくなるものがあります。解約のために頼る前に、非本番環境でテストしてください。

## 鍵ローテーション、アクセス監査、自動マスキングを運用する

アーキテクトの設計は次のとおりです。

1. **鍵のプロジェクト** `sec-keys-ew4` を作り、`europe-west4` に病院ごとの鍵リングを置きます。患者データにはCloud HSMの鍵を使い、90日ごとにローテーションします。
2. **CMEK**を、病院ごとのCloud SQLインスタンス、画像のバケット、BigQueryのデータセットに適用し、それぞれその病院の鍵を使います。ある病院との契約を終了するときは、その鍵のバージョンを無効化し、契約上の保持期間が過ぎた後に破棄します。
3. **シークレット**: データベースのパスワードと提携先のAPIキーをSecret Managerに保存します。Cloud Runのサービスがそれらをマウントします。60日ごとにローテーションし、Pub/Subでプラットフォームチームに通知します。
4. **非識別化**: Dataflowのパイプラインが、分析テーブルを読み込む前に、Sensitive Data Protectionを呼び出して患者IDを決定的なトークンに置き換え、氏名と電話番号をマスクします。
5. **検出**: データプロファイルが、毎月すべてのBigQueryデータセットをスキャンします。承認されたデータセットの外にある、機密性の高いデータを含む新しいテーブルが見つかると、アラートを出します。

HSMの鍵を作り、Cloud Storageのサービスエージェントにその利用権限を与える手順は次のとおりです。

```bash
gcloud kms keys create hosp-017-data --keyring=hospital-017 --location=europe-west4 \
  --purpose=encryption --protection-level=hsm --rotation-period=90d \
  --next-rotation-time=2027-02-22T00:00:00Z
gcloud kms keys add-iam-policy-binding hosp-017-data --keyring=hospital-017 \
  --location=europe-west4 \
  --member="serviceAccount:service-123456789@gs-project-accounts.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

病院には、鍵、シークレット、データのそれぞれについて、誰がどのロールを持つかを示す設計文書を渡します。

鍵管理者ロールとデータアクセスロールを分離し、ローテーションと破棄手順をランブック化してください。

:::predict 既定の暗号化ではなくCMEK（顧客管理暗号鍵）が必要になるのはどのような場合ですか。
規制要件により鍵ライフサイクル、ローテーション周期、即時失効を顧客側で制御する必要がある場合です。
:::

:::warning APIキーやDBパスワードをソースコードや環境変数ファイルへコミットしない
- **データと同じプロジェクトで、同じ管理者によるCMEKの鍵。** 分離が失われます。セキュリティチームが所有する鍵のプロジェクトを使ってください。
- **データと異なるロケーションの鍵。** 多くのサービスは、互換性のあるロケーションに鍵があることを求めます。ロケーションを揃えてください。
- **誤って鍵を破棄してしまう。** データは永久に読めなくなります。IAM、予約された破棄までの猶予期間、アラートを使ってください。
- **リポジトリ内の環境設定ファイルにあるシークレット。** 履歴を通じて漏えいします。Secret Managerを使ってください。
- **生の識別子を使った分析。** 不必要な露出です。先に非識別化またはトークン化をしてください。
- **機密データがどこにあるかを知らない。** 管理策は新しいテーブルを見逃します。検出を継続的に実行してください。

- **すべての顧客に同じ鍵を使う。** 1人の顧客のアクセスを取り消すと、全員に影響します。取り消しを個別に行う必要がある場合は、顧客ごとまたはデータの領域ごとに鍵を分けてください。
- **バックアップとレプリカを忘れる。** データのコピーにもCMEKを使わなければ、取り消しの約束が守られなくなります。
:::

:::exam-lens 鍵所有形態、シークレット管理、PIIマスキング制御を選ぶ
- 鍵の管理に関する要件から、デフォルトの暗号化、Cloud KMSのCMEK、Cloud HSM、Cloud EKMを選べること。
- 鍵のプロジェクト、IAMによる分離、ローテーション、取り消しを設計できること。
- シークレットごとのIAMとローテーションを備えたSecret Managerで、認証情報を管理できること。
- Sensitive Data Protectionを、検出、検査、マスキング、トークン化に使えること。

主なポイント:

- Googleはデフォルトで暗号化します。CMEKは、顧客に制御と取り消しの手段を与えます。
- Cloud HSMとEKMは、鍵の信頼性と保管の水準を高めます。
- 鍵は、管理者を分けた独立したプロジェクトに保管してください。
- Secret Managerは、認証情報をコードの外に置きます。
- Sensitive Data Protectionは、個人データを見つけて非識別化します。
- 鍵の運用を計画してください。誰が鍵を作成、使用、無効化、破棄するかを定め、無効化と破棄のすべての操作に監査アラートを設定し、テスト済みの解約手順を持ちます。
:::
