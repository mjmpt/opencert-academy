---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ja
title: "データ保護、ガバナンス、復旧: S3 コントロール、Object Lock、Backup、コンプライアンス"
summary: "コンプライアンスと復旧要件を満たすため、データアクセス、保持、分類、バックアップ、レプリケーションの制御を適用します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## シナリオ

ある地方銀行は、融資記録を 7 年間改ざんされずに保持し、管理者を含め誰も変更していないことを証明し、誤更新の後に過去 35 日間の任意時点へデータベースを復元し、さらに重要データのコピーを別リージョンに保持する必要があります。監査人向けに AWS 自身のコントロールに関するコンプライアンスレポートも必要です。保持ルール、アクセス制御、復旧を結び付けた設計が求められます。

## 知っておくべきこと

### データ分類とガバナンス

ガバナンスは保有データの把握から始まります。機密度（公開、社内、機密、規制対象）でデータを分類し、ポリシーがタグに追従できるようラベル付けします。Amazon Macie は S3 内の機密データを発見します。タグベースアクセス制御（ABAC）により IAM ポリシーはプリンシパルタグとリソースタグを比較できます。AWS Lake Formation はデータレイクに列・行レベル権限を追加します。AWS Organizations のタグポリシーはタグの一貫性を保ち、AWS Config と Security Hub はバケットやボリュームが暗号化され非公開であることを確認します。

### S3 データへのアクセス制御

S3 には一緒に評価される複数のレイヤーがあります。

- **Block Public Access**（アカウントおよびバケットレベル）は公開 ACL とポリシーを上書きします。公開が必須のバケットを除き全アカウントで有効化します。
- **バケットポリシー**によるクロスアカウントおよび条件付きアクセス（`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:SecureTransport`）。
- **Object Ownership** を「bucket owner enforced」に設定して ACL を無効化し、ポリシーのみをアクセス制御手段にする。
- **Access points** により共有バケット上でアプリごとに固有の名前とポリシーを与える。
- **署名付き URL** により 1 オブジェクトへの期限付きアクセスを与える。
- **MFA Delete**（バージョニング併用）によりバージョン削除やバージョニング変更に MFA を必須とする。

### 保持とイミュータビリティ

**S3 Versioning** はオブジェクトのすべてのバージョンを保持するため、上書きや削除を元に戻せます。削除はデータを消す代わりに削除マーカーを追加します。**S3 Object Lock** はバージョニング有効バケットで WORM（Write Once, Read Many）保護を提供し、2 つの保持モードがあります。

| モード | 終了前に保護を解除できる対象 | 代表的用途 |
|---|---|---|
| Governance | 特別権限（`s3:BypassGovernanceRetention`）を持つユーザー | 例外措置を許す社内保持ルール |
| Compliance | ルートユーザーを含む全員が不可。保持期間は短縮できない。 | イミュータビリティ必須の規制 |

**リーガルホールド（legal hold）**は保持期間とは独立しており、解除されるまで削除を防ぎ、有効期限はありません。**S3 Glacier Vault Lock** は S3 Glacier ボールトに同様のロックを提供します。S3 の **ライフサイクルルール** はオブジェクト移行や対象バージョンの期限切れを行えます。現行バージョンの期限切れは削除マーカーを作成する場合があります。保護バージョンは保持期間とリーガルホールドが削除を許可するまでバージョン ID で復旧可能です。

### バックアップとレプリケーション

**AWS Backup** は EC2/EBS、RDS/Aurora、DynamoDB、EFS、FSx、S3、DocumentDB、Neptune、Storage Gateway など多くのサービスを横断する中央バックアップポリシーサービスです。**バックアッププラン**でスケジュール、ウィンドウ、ライフサイクル（コールド移行と期限切れ）、コピールールを定義します。バックアップは **バックアップボールト** に入り、**Vault Lock**（WORM）でロックしたりクロスリージョン・クロスアカウントでコピーできます。**Backup Audit Manager** により組織全体のポリシーと監査フレームワークを支援します。

サービスネイティブのオプションも重要です。

- **RDS 自動バックアップ**は保持期間内（1〜35 日）のポイントインタイムリカバリを提供し、**手動スナップショット**は削除まで残ります。
- **EBS スナップショット**は増分で内部的に S3 に保存され、Amazon Data Lifecycle Manager で自動化できます。
- **DynamoDB** はオンデマンドバックアップと 1〜35 日の設定可能なポイントインタイムリカバリを備えます。
- **S3 レプリケーション**: CRR（Cross-Region Replication）と SRR（Same-Region Replication）は新規オブジェクトを非同期コピーし、両バケットでバージョニングが必要です。既存オブジェクトは Batch Replication でコピーします。Replication Time Control は大半のオブジェクトに 15 分目標を追加します。

### コンプライアンス要件への対応

AWS は責任共有モデルです。AWS がインフラを認証し、利用者がワークロードを設定します。**AWS Artifact** は AWS のコンプライアンスレポート（SOC、PCI、ISO）と契約書のポータルです。**AWS Audit Manager** は自社コントロールの証跡を集めます。**Config 適合パック**と Security Hub 標準が設定を検査します。リージョン選択とリージョン制限 SCP はデータレジデンシー要件に役立ちます。

## 実践での構成方法

銀行向け設計です。

1. 新しい汎用バケットでバージョニングと Object Lock を有効化するか、既存バケット向けの文書化手順を評価します。Compliance モードでデフォルト保持期間を 7 年に設定します。
2. Block Public Access、bucket-owner-enforced 所有権、カスタマーマネージドキーによる SSE-KMS を有効化します。
3. 第 2 リージョンのバケットへ CRR を設定し、そのリージョンにレプリカキーを用意します。
4. 90 日後のライフサイクル移行を設定し、非現行バージョンの期限切れを別途定義します。保持対象バージョンとリーガルホールドがライフサイクルポリシー後も維持されることを確認します。
5. 対応するソースデータベースに 35 日保持の継続バックアップを使用します。日次スナップショットバックアップルールを追加し、復旧リージョンのロック済みボールトへコピーします。コピーは個別の復旧ポイントとして扱います。
6. 監査人向けに AWS Artifact から AWS の SOC・PCI レポートをダウンロードし、Audit Manager で銀行自身のコントロールをマッピングします。

AWS CLI `get-object-lock-configuration` 例から適応しています。Object Lock がすでに有効化されたバージョニング付き汎用トレーニングバケットを使い、実際のアカウント ID を指定してください。このコマンドは保持期間変更や個別オブジェクトアクセスなしでバケットデフォルトを表示します。

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

銀行構成では `Enabled`、`COMPLIANCE`、`7` を期待します。デフォルト項目が欠けている場合はバケットルール調査が必要です。明示的なバージョンレベル設定が優先され得るため、個別オブジェクトバージョンも別途確認してください。適用変更を承認するのは、規制確認、短期データでのテスト、および全保持期間にわたるレプリカ暗号化キー管理者の確認が終わってからにしてください。

復旧リハーサルでは、選択タイムスタンプ、実際の完了時刻、最初に確認された正常トランザクションを記録します。コピー済みスナップショットが 01:00 で誤更新が 14:00 に起きた場合、ソースが利用可能であれば継続バックアップで 14:00 前の有効時刻へ復元します。ソースリージョンが使えない場合、01:00 のコピーは別の復旧ポイントになります。両経路をテストし両方の計測結果を記録してください。

## よくある落とし穴

- **規制がイミュータビリティを求めるのに Governance モードを選ぶ。** 誰もバイパスできないのは Compliance モードです。
- **計画なしに既存バケット作成後で Object Lock を有効化する。** バージョニングが必須であり、データ投入前に計画すべきです。
- **レプリケーションが削除や既存オブジェクトを自動コピーすると期待する。** 既存オブジェクトは Batch Replication が必要で、削除マーカーはデフォルトでレプリケートされません。
- **バックアップを同じアカウントとリージョンだけに置く。** アカウント侵害やリージョン障害でバックアップも失われます。クロスアカウント・クロスリージョンへコピーしてください。
- **Artifact と Audit Manager を混同する。** Artifact は AWS のレポート、Audit Manager は自社の証跡収集です。
- **ACL に依存する。** bucket owner enforced で無効化しポリシーを使います。

## 試験の焦点

- 保持要件に応じて Object Lock モード、リーガルホールド、Vault Lock を選ぶ。
- 削除対策としてバージョニング、MFA Delete、レプリケーションを組み合わせる。
- 中央ポリシーバックアップは AWS Backup、ポイントインタイムリカバリはネイティブ機能を選ぶ。
- AWS コンプライアンス文書には Artifact、ガバナンスには Macie、Config、Lake Formation を使う。
- 復旧向けにクロスリージョンおよびクロスアカウントコピーを設計する。

## まとめ

- データを分類・タグ付けし、ポリシー、Block Public Access、タグでアクセスを制御する。
- バージョニングは上書きや削除を防ぎ、Object Lock は Governance または Compliance モードで WORM 保持を提供する。
- AWS Backup はバックアッププラン、ボールト、クロスリージョンコピー、Vault Lock を一元管理する。
- S3 レプリケーションにはバージョニングが必要で、デフォルトでは新規オブジェクトのみを対象とする。
- RDS と DynamoDB は最大 35 日のポイントインタイムリカバリを提供する。
- Artifact は AWS コンプライアンスレポートを提供し、Audit Manager は自社コントロールの証跡を集める。
