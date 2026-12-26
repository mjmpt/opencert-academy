---
id: pcd-l-1.2b
exam: gcp-pcd
exam_version: English exam guide PDF, no version number or date printed
objective_ids:
- gcp-pcd-1.2
lang: ja
title: シークレットと暗号鍵を管理する
summary: Secret ManagerとCloud KMSの役割を区別し、認証情報の更新や鍵へのアクセスを管理します。
origin: ai-draft
sources:
- url: https://cloud.google.com/secret-manager/docs/overview
  title: Secret Manager overview
  checked: 2026-12-19
  expect:
  - secret version
  - Manage access to secrets
- url: https://cloud.google.com/kms/docs/envelope-encryption
  title: Envelope encryption
  checked: 2026-12-19
  expect:
  - data encryption key
  - key encryption key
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
配送アプリケーションは外部住所サービスに接続し、エクスポートした顧客ファイルを暗号化しています。Code レビューで、長期間有効なAPI キーがコンテナビルド argumentに含まれていることが分かりました。チームはイメージをすべて再ビルドせずに認証情報をローテーションし、データ暗号化キーをGoogle管理にするか自社で制御するか決める必要があります。
:::

## 押さえておくべきこと

### Secret Managerはシークレット値をコードから分離して保管する

Secret ManagerはAPI キー、password、certificate、接続 stringなどの機密値を保存します。シークレットにはメタデータと、実際のペイロードを含むバージョンがあります。アプリケーションは実行環境 IDを使い、API経由でシークレットバージョンにアクセスします。これによりシークレット配布をソース controlやコンテナイメージの内容から分離できます。

特定シークレットを必要とするワークロード IDにアクセスを付与します。シークレット単位のIAMで目的のアクセスを表せる場合、プロジェクト全体に広い権限を付与しないでください。アプリケーションをデプロイできる開発者が本番環境認証情報を読む必要があるとは限りません。運用方式が許せば、本番環境シークレット管理と通常のコード変更を分離します。

認証情報ローテーションにはシークレットバージョンを使います。安全な手順では、新バージョンを作り、依存サービスを更新または検証し、動作を観察してから旧バージョンを無効化します。外部プロバイダーが認証情報の併用を許すなら、その期間を使って停止を減らします。ローテーション所有者と無効値からの復旧方法も記録します。

シークレット値をアプリケーション構成、ソースにコミットする環境 variable、ビルドログ、テストスナップショット、exception messageに含めないでください。アプリケーションは認証済みクライアントを通じて実行環境にシークレットを取得します。ワークロードに必要な期間だけキャッシュし、ローテーション時のキャッシュ失効やrestart動作を理解します。

### At-rest 暗号化にenvelope 暗号化を使う

Envelope 暗号化ではデータ暗号化キー（DEK）がデータを暗号化し、キー暗号化キー（KEK）がDEKを保護します。暗号化データとwrapped DEKを一緒に保存しながら、KEKへのアクセスをキー management サービスで制御できます。これにより、すべてのアプリケーションオブジェクトを単一master キーで直接暗号化せずに済みます。

Cloud キー Management サービス（Cloud KMS）はcryptographic キーと操作を管理します。アプリケーションがキーの選択やライフサイクルを制御する必要がなければ、Google管理の暗号化が適します。顧客-管理された暗号化キー（CMEK）では、対応リソースのキーライフサイクルとアクセスを顧客が制御します。CMEKには権限、キー可用性、ローテーション判断、復旧 procedureの責任が伴います。

キーローテーションで、以前のキーバージョンにより暗号化されたすべてのオブジェクトが再暗号化されるとは限りません。サービスやデータ formatによってローテーション動作が異なります。対象サービス固有の動作を読み、過去データも復号可能であることを確認します。キーバージョンをdisableまたはdestroyすると、データへアクセスできなくなる場合があります。破壊的なキー操作の前に承認と復旧期間を含む管理手順を定めます。

### 脅威と運用要件から制御を選ぶ

Secret ManagerとCloud KMSの用途は異なります。Secret ManagerはpasswordやAPI 認証情報などのシークレットペイロードを保存します。Cloud KMSはcryptographic キーと操作を管理します。データベースの代用としてアプリケーション password データベース全体を保存したり、Secret Managerが適切な場面でKMSを汎用シークレット storeとして使ったりしないでください。

Encryptionと同じくらいID制御が重要です。実行環境サービスアカウントには、対象シークレットへのアクセスまたは対象キー操作の実行に必要な権限だけを与えます。ログにはアクセスイベントを記録し、シークレット値は出力しません。対応信頼構成がある外部ワークロードでは、ワークロード ID Federationにより長期間有効なサービスアカウントキーを避けられます。

| 要件 | Suitable control | 運用 concern |
|---|---|---|
| データベースのパスワードを保存 | Secret Manager | 狭いアクセスを付与しバージョンをローテーション |
| キー制御を伴うアプリケーションデータの暗号化 | Cloud KMSとenvelope 暗号化 | キー可用性を保ち利用を監査 |
| キー値をソースから分離 | 実行環境 IDと管理シークレットアクセス | Build時の埋め込みとログを避ける |
| プロバイダー管理の暗号化 | サービス default 暗号化 | 顧客制御が必要か確認 |
| 外部ワークロードの認証 | 対応時はワークロード ID Federation | 信頼条件と属性マッピングを検証 |

## 実際の仕組み

配送サービスは専用サービスアカウントとして実行されます。セキュリティ administratorは住所サービスのシークレットにそのIDのアクセスを付与します。アプリケーションはアプリケーション Default 認証情報を使うGoogle Cloud クライアントライブラリでSecret Managerに接続します。API キーをコンテナイメージへコピーしません。Local 開発では承認済みの開発IDとnonproduction シークレットを使います。

```python
from google.cloud import secretmanager

client = secretmanager.SecretManagerServiceClient()
name = "projects/PROJECT_ID/secrets/address-api-key/versions/latest"
response = client.access_secret_version(request={"name": name})
api_key = response.payload.data.decode("UTF-8")
```

このsnippetはクライアントアクセスの例です。本番環境コードではローテーション設計に応じて特定バージョンまたは意図したaliasを使い、API エラーを処理し、返された値をログに出しません。実行環境 IDにはシークレットバージョンへアクセスする権限が必要です。Local テストが便利だからという理由で開発者に本番環境アクセスを付与しません。

Export ファイルでは、チームはストレージサービスが対応する暗号化optionを選びます。データ所有者がCMEKを求める場合、キー administratorはストレージサービスに必要なIDへキー使用権限を付与します。Nonproduction プロジェクトでアップロード、読み取り、ローテーション、復旧をテストします。キーロケーション、ローテーションポリシー、アクセスレビュー担当者、データ復旧手順を記録します。

ローテーション時に外部住所プロバイダーが置換認証情報を発行します。Administratorは新しいシークレットバージョンを追加します。サービスをそのバージョンで試験し、認証情報を見せずにcallが成功することをログで確認します。すべてのレプリカが新認証情報に移行してから、承認計画に従って旧バージョンをdisableします。アクセスログをレビューし、一時権限を削除します。

:::warning よくある落とし穴
- **認証情報をコンテナイメージに埋め込む。** 認証済みIDを通じて実行環境に取得します。
- **すべての開発者へ本番環境シークレットアクセスを与える。** デプロイ、開発、実行環境のアクセスを分離します。
- **Debug中にシークレットペイロードをログへ出す。** 値ではなくバージョン IDやエラー種別を記録します。
- **シークレットと暗号化キーを混同する。** 認証情報にはSecret Manager、キー操作にはCloud KMSを使います。
- **データ確認前に旧キーバージョンをdisableする。** 過去データが復号できることを先に確認します。
- **キーローテーションですべてのデータが再暗号化されると考える。** 利用サービスの動作を確認します。
:::

:::exam-lens 試験で問われる観点
- シークレット値にはSecret Manager、キー管理にはCloud KMSを選ぶ。
- 実行環境サービスアカウントがシークレットにアクセスする方法を説明する。
- プロバイダー管理暗号化とCMEKの責任を比較する。
- Envelope 暗号化におけるキーとデータの分離を説明する。
- 認証情報ライフサイクルにローテーション、logging、復旧を含める。
:::

:::predict address serviceのcredential rotation後、配送アプリケーションが失敗します。新しいinstanceは認証エラーを報告しますが、古いinstanceは動作します。別のexportチームは同じAPI keyでarchive fileを暗号化すべきか尋ねています。リスクを抑えて原因を区別する証拠と次の管理作業は何ですか？
oldとnewのinstanceが使ったsecret version、providerの認証結果、期待するruntime identityのaccess logを比較し、secret値は表示しません。承認済みのversion手順で復旧し、archive encryptionはAPI credentialと分けて判断します。CMEKが必要なら、先にpermissionと復旧を検証します。
:::

```oca-lab
{
  "id": "gcppcd-secret-branch", "type": "branch", "title": "管理上の対応を選ぶ: secret",
  "prompt": "secret rotation後、新しいアプリケーションinstanceは失敗し、古いinstanceは動作します。providerは一部の呼び出しを拒否し、secret値をログへ出せません。",
  "start": "triage",
  "nodes": {
    "triage": {"prompt": "古いversionの利用とIAMアクセス不足を区別する証拠は何ですか？", "choices": [
      {"label": "参照したversion IDとSecret Manager認可エラーを調べ、provider応答と照合する。", "next": "action", "verdict": "best", "outcome": "version IDと認可記録を確認すると、providerへの呼び出し前に新instanceが意図したsecretを取得できたか分かります。", "explain": "version metadataとエラー境界から取得失敗と下流credential拒否を区別します。"},
      {"label": "各instanceのsecret payloadをdebug logへ出力する。", "verdict": "avoid", "outcome": "secret値がログに漏れる一方で、取得時とprovider呼び出し時のどちらで失敗したかは不明なままです。", "explain": "credentialを露出し、永続的な証拠としても不適切です。"}]},
    "action": {"prompt": "新credentialが有効でアクセス可能と確認できました。安全にrotationを完了するには？", "choices": [
      {"label": "全consumerが新versionを使うことと成功呼び出しを確認後、rotation計画に従い旧versionを無効化する。", "verdict": "best", "outcome": "consumerで新versionの利用成功を確認してから旧versionを無効化すれば、rotationの影響を管理できます。", "explain": "consumerの証拠で影響を抑え、制御されたrollback期間を維持できます。"},
      {"label": "残りのinstanceを再起動する前に旧versionをすべて削除する。", "verdict": "avoid", "outcome": "移行を確認する前に旧versionを削除すると、それを使い続けているinstanceがcredentialを失います。", "explain": "未確認consumerが旧versionに依存していると、回避可能な停止を招きます。"}]}
  }
}
```

## ケースの証拠と解決

観測結果はversionの適用状況またはcredentialの有効性を示唆し、Cloud KMS障害とは限りません。各instanceが取得したsecret version、providerが新credentialを受理したか、access logに想定runtime identityがあるかを確認します。Secret Managerはsecret payloadのversionを管理し、Cloud KMSは暗号鍵と操作を管理します。用途は異なります。

新instanceにsecretアクセス権がない可能性もあります。secret値を出力せず、IAMとaccess errorを第三者の認証応答とは別に確認します。rollout時刻とcache期間を調べ、承認済みversion手順で復旧します。アプリケーションkeyをarchive fileの暗号鍵に転用しません。顧客が鍵のライフサイクルを制御すべきかに基づき暗号化方式を選びます。CMEKを選ぶ場合はservice identity権限、rotation動作、復旧を展開前に試験します。consumer確認まで旧versionを保持し、payloadをログへ出しません。

## まとめ

- Secret Managerはバージョン付き認証情報をソースやイメージから分離して保存します。
- 実行環境 IDには必要なシークレットへの限定アクセスを付与します。
- Cloud KMSはキーを管理し、Secret Managerとは別のサービスです。
- Envelope 暗号化はDEKとKEKを分離します。
- ローテーションとキー破棄には検証済み復旧手順が必要です。
