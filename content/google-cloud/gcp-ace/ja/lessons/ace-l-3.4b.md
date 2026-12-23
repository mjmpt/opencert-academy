---
id: ace-l-3.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: ja
title: "Cloud Logging: ログ バケット、シンク、監査ログ、クエリ"
summary: "ログの検索とルーティングとして、Logging クエリ言語での検索、シンクによるルーティング、監査ログの種類、保持期間と除外設定を理解します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/routing/overview
    title: "Routing and storage overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["sink"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/logging/docs/analyze/query-and-view
    title: "Query and view logs (Google Cloud)"
    checked: 2026-11-23
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
セキュリティ チームは先週の火曜日に誰がバケットを削除したかを尋ねており、すべての監査ログを本番プロジェクトの外で 1 年間保管することを求めています。プラットフォーム チームは分析のためにアプリケーション ログを BigQuery へ送信することを望んでおり、財務部門はあるサービスのデバッグ ログがサービス本体より高くついていることに気づきました。Logging を使用して答えを見つけ、データのルーティングと削減を行います。
:::

## ログバケット、シンク、監査ログ、クエリ

### ログの流れ

アプリケーションと Google サービスは、**ログ エントリ**を Cloud Logging に書き込みます。すべてのプロジェクト、フォルダー、組織には **ログ ルーター**があります。ルーターはフィルターと宛先を持つ各**シンク**を評価してエントリを保存します。すべてのプロジェクトには 2 つのデフォルトの**ログ バケット**があります。`_Required` (管理アクティビティおよびシステム イベント監査ログ、400 日間保持、変更および無効化不可) と `_Default` (その他すべて、デフォルト 30 日間保持、設定変更可) です。`_Default` シンクは必須以外のログを `_Default` に送信し、編集または無効化できます。

### 監査ログ

**クラウド監査ログ**には、誰が、何を、どこで、いつ行ったかが記録されます。

| 種類 | 記録内容 | デフォルト |
|---|---|---|
| Admin Activity (管理アクティビティ) | 構成およびメタデータの変更 (作成、削除、IAM 変更) | 常時有効、無料 |
| Data Access (データ アクセス) | 構成の読み取り、およびユーザー データの読み取りまたは書き込み | ほとんどのサービスではオフ (BigQuery はオン)、課金対象 |
| System Event (システム イベント) | ライブ マイグレーションなど Google による変更 | 常時有効 |
| Policy Denied (ポリシー拒否) | VPC Service Controls などのセキュリティ ポリシーにより拒否されたリクエスト | 有効 |

「誰がバケットを削除したか」への答えは、`protoPayload.methodName="storage.buckets.delete"` を持つ Admin Activity エントリにあり、プリンシパルのメール アドレスは `protoPayload.authenticationInfo.principalEmail` に記録されています。

### シンクと宛先

シンクは一致するエントリを次のような宛先にエクスポートします。

| 宛先 | 用途 |
|---|---|
| ログ バケット (別プロジェクト) | 一元保管、Log Analytics クエリ |
| BigQuery データセット | SQL 分析および結合 |
| Cloud Storage バケット | 低コストな長期アーカイブ |
| Pub/Sub トピック | SIEM やその他のツールへのストリーミング |
| 別プロジェクトの `_Default` またはカスタム バケット | 中央ロギング プロジェクト |

シンクには**ライター ID** (サービス アカウント) があり、宛先への書き込み権限を付与する必要があります。フォルダーまたは組織レベルで `--include-children` を指定した**集約シンク**は、配下のすべてのプロジェクトからログをエクスポートでき、これが中央監査アーカイブを構築する方法です。

### 保持期間、除外、コスト

**保持期間**はバケット単位で設定します。保持期間を延ばすとコストが増加します。**除外フィルター**は保存前にエントリを破棄し、ノイズの多いデバッグ ログに有効です。コストを削減できますが、除外されたログは復元できないため慎重に設定します。シンクにルーティングされるログは、構成によっては宛先バケット側のシンクで除外される前に評価されます。

### クエリと Log Analytics

**ログ エクスプローラー**は、演算子付きフィールドを使う **Logging クエリ言語** (例: `resource.type="gce_instance" AND severity>=ERROR AND timestamp>="2026-11-18T00:00:00Z"`) を使用します。**Log Analytics** はバケットをアップグレードしてログに対して SQL を実行し、BigQuery にリンクできるようにします。誰がどのログを閲覧できるかは IAM で制御します (`roles/logging.viewer`、Data Access ログ用の `roles/logging.privateLogViewer`、`roles/logging.admin`)。**ログ ビュー**はバケットの一部へのアクセスを制限します。

## ログストリームを振り分け・抽出する

誰がバケットを削除したかを調べます。

```bash
gcloud logging read \
  'protoPayload.methodName="storage.buckets.delete" AND timestamp>="2026-11-17T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=5 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

組織全体をカバーする 1 年間保管の中央集約監査アーカイブを Cloud Storage に作成します。

```bash
gcloud storage buckets create gs://retail-audit-archive --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-audit-archive --retention-period=1y

gcloud logging sinks create org-audit-sink storage.googleapis.com/retail-audit-archive \
  --organization=ORG_ID --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'
```

このコマンドはシンクのライター ID を出力します。バケットに対する Object Creator ロールを付与します。

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-audit-archive \
  --member="serviceAccount:WRITER_IDENTITY" --role="roles/storage.objectCreator"
```

プロジェクトから BigQuery にアプリケーション ログを送信します。

```bash
bq mk --dataset ecom-data-dev-4823:app_logs
gcloud logging sinks create app-to-bq bigquery.googleapis.com/projects/ecom-data-dev-4823/datasets/app_logs \
  --project=ecom-web-prod-4821 --use-partitioned-tables \
  --log-filter='resource.type="cloud_run_revision" AND severity>=INFO'
```

デフォルト シンクでノイズの多い 1 つのサービスの DEBUG ログを除外してコストを削減し、必要な箇所のみ保持期間を延ばします。

```bash
gcloud logging sinks update _Default --project=ecom-web-prod-4821 \
  --add-exclusion=name=drop-debug,filter='resource.type="cloud_run_revision" AND resource.labels.service_name="catalog" AND severity<=DEBUG'
gcloud logging buckets update _Default --location=global --retention-days=60 --project=ecom-web-prod-4821
```

プロジェクトの IAM 監査設定を編集して Cloud Storage の Data Access 監査ログを有効化し、対象サービスの `DATA_READ` と `DATA_WRITE` ログ タイプを追加します。次のように適用します。

```bash
gcloud projects get-iam-policy ecom-web-prod-4821 --format=json > policy.json
# add an auditConfigs entry for storage.googleapis.com with DATA_READ and DATA_WRITE, then:
gcloud projects set-iam-policy ecom-web-prod-4821 policy.json
```

これらをコードで管理するには、Terraform の `google_logging_project_sink` または `google_logging_organization_sink` リソースを使用します。

### 宛先の選択

| 要件 | 宛先 |
|---|---|
| コンソールでの検索 (30 ～ 400 日) | ログ バケット |
| ビジネス データとの結合、SQL | BigQuery または Log Analytics |
| 最も安価な長期コンプライアンス アーカイブ | 保持ポリシー付き Cloud Storage |
| 外部 SIEM への送信 | Pub/Sub |

### ロギング構成の運用

ロギングを運用対象の 1 つのサービスとして扱います。中央監査シンクを Terraform で管理し、宛先バケットはセキュリティ チームのみが管理できる専用のロギング プロジェクトに配置します。シンク作成後にフィルターに一致する操作を実行し、数分以内にオブジェクトまたは行が現れることを確認してログの到達をテストします。失敗したエクスポートを数える Logging メトリクス `logging.googleapis.com/exports/error_count` にアラートを設定すれば、監査時に発覚するのではなく即座にシンクの故障を検知できます。

コスト要因を把握します。取り込みはログ バケットへのデータ量に応じて課金され (月間の無料枠あり)、デフォルト保持期間を超える保存にも課金されます。Cloud Storage や BigQuery へのルーティングではそれぞれのストレージ コストが発生します。一般的な削減策は、デバッグ ログの除外、非本番環境での保持期間短縮、重複ルートの回避 (同じエントリを 2 つの有料バケットへ送らない)、長期アーカイブでの Cloud Storage の選択です。コンプライアンス要件で不変ログが求められる場合は、レッスン 3.2 のようにロックされた保持ポリシーを持つバケットへ送信します。

最後にプライバシーを保護します。ログには不注意なコードによって書き込まれた個人データ、トークン、パスワードが含まれることがあります。Sensitive Data Protection でログを検査および匿名化でき、ログ ビューで機密フィールドを閲覧できるユーザーを制限できます。開発者は決済や医療などのフローでリクエスト ボディ全体をログに出力しないようにします。

## 運用上の注意点

- **ライター ID への権限付与を忘れる。** シンクは存在してもログが一切届きません。
- **デフォルトで Data Access ログが記録されていると思い込む。** ほとんどのサービスではオフであり、有効化すると課金されます。
- **監査に必要なログまで除外する。** 除外設定による破棄は取り消せません。
- **プロジェクト レベルにしかシンクを作らない。** 集約シンクであれば新しいプロジェクトも自動的に対象になります。
- **`_Required` の保持期間を短縮できると思い込む。** 400 日で固定されています。
- **全員に `logging.admin` を付与する。** 閲覧用ロールとログ ビューを使用します。

:::warning Cloud Audit Logsはcategoryごとに保持と費用が異なる
**Admin Activity** audit logは常に有効で追加料金がかかりません。IAMやresourceを誰が作成、削除、変更したかを記録します。**Data Access** audit logは既定では無効です (BigQueryを除く)。読み取りlogは大量になりingestion費用が大きくなるため、機密bucketやsecretに絞って有効にします。
:::

:::predict Security teamはproduction IAM変更とadmin activity logをすべて、security teamが所有する別のimmutable archive projectへ5年間exportするよう求めています。logを自動転送するにはどうしますか。
対象audit logに一致するinclude filterを持つ**log sink**を作り、destinationを中央security project内の**Cloud Storage bucket** (Retention Lock付き) または**BigQuery dataset**にします。sinkのwriter identityにdestinationへのpermissionを付与します。
:::

`_Default` sink内のdebug logのような大量logには**exclusion filter**を慎重に適用します。incident再構成に必要なAdmin ActivityとSystem Event audit logは除外しません。

projectをまたぐdestinationへのsink作成時はwriter identityのpermissionを確認します。write access不足でaudit logが気付かれずに落ちるのを防ぎます。

:::exam-lens 試験で問われるポイント
- Admin Activity 監査ログを使用して「誰が何をしたか」を特定します。
- 適切なフィルターと宛先でシンクを作成し、そのライター ID に権限を付与します。
- デフォルト バケット、保持期間、およびデフォルトで有効な監査ログの種類を把握します。
- 除外設定と保持期間の短縮でコストを削減します。
- 目的に応じて適切なログ宛先を選択します。
:::
