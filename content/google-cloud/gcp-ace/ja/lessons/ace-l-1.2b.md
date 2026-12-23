---
id: ace-l-1.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: ja
title: "予算、アラート、請求のエクスポート"
summary: "アラートしきい値を含む予算を作成し、通知をルーティングし、分析のために請求データを BigQuery にエクスポートします。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Google Cloud)"
    checked: 2026-12-12
    expect: ["budget", "threshold"]
  - url: https://cloud.google.com/billing/docs/how-to/notify
    title: "Manage programmatic budget alert notifications (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub"]
  - url: https://cloud.google.com/billing/docs/how-to/export-data-bigquery
    title: "Set up Cloud Billing data export to BigQuery (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project"
    checked: 2026-12-23
    expect: ["24 hours"]
  - url: https://docs.cloud.google.com/run/docs/write-functions
    title: "Write Cloud Run functions"
    checked: 2026-12-23
    expect: ["cloud_event.data"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/budgets-programmatic-notifications
    title: "Set up programmatic budget notifications"
    checked: 2026-12-23
    expect: ["alertThresholdExceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
データ サイエンス チームは週末に長時間のトレーニング ジョブを実行しましたが、毎月の請求書が届くまで誰も気づきませんでした。財務部門は、月次金額の 50、90、100 パーセントでのアラート、チーム リーダーへの電子メール、ダッシュボードのラベルごとにサービスあたりのコストを確認する方法を求めています。3 つすべてを構築し、予算で実現できないものについても説明します。
:::

## 予算ルール、アラート、BigQuery エクスポート

### 予算

**予算**は、請求先アカウントに設定した金額に対する支出を追跡し、オプションでプロジェクト、サービス、ラベル、または期間でフィルタリングできます。金額は固定することも、**前期間の支出**に設定することもできます。予算には **しきい値ルール** (実際の支出または予測支出に基づいて評価される予算の割合) を設定します。しきい値を超えると、Cloud Billing が通知を送信します。

**アラートのみの予算**は費用を追跡して通知を送信しますが、使用量や課金を自動的に止めるものではありません。Google Cloud には、対応サービスで利用できる**支出上限予算**もあります。これは別に構成し、プロジェクト レベルで使用量を制限します。利用する前に対象サービスが現在対応しているか確認してください。

その他のコスト管理アクションでは、プログラム通知を Pub/Sub 経由で独自の自動化に送ります。たとえば Cloud Run 関数で非本番環境プロジェクトの請求を無効にしたり、ワークロードをゼロにスケールしたりできます。この処理は別の仕組みであり、実行に時間がかかることもあるため、確実な支出上限として扱わないでください。請求を無効にすると実行中のサービスも停止します。

請求先のリンクを解除すると、課金対象のサービスが停止します。請求を再開しても、リソースの復旧まで最大24時間かかることがあります。一部のサービスは手動で再起動します。本番環境の予算アラートは FinOps と当番の担当者に送り、自動停止は破棄できる検証用プロジェクトに限定します。

予算フィルターを使用すると、環境ごと、チーム ラベルごと、またはプロダクトごとに予算のスコープを設定できます。クレジットを予算計算に含めるか除外するかによってアラートの動作が変わるため、予算を作成する際は設定オプションを確認してください。

### 通知チャネル

- **メール** アラートはデフォルトで請求先アカウント管理者とユーザーに送信され、他の担当者に届けるために Cloud Monitoring 通知チャネルを追加することもできます。
- **Pub/Sub** 通知は、スケジュールに従って、またしきい値を超えるたびに JSON メッセージを送信します。これらは自動化の構成要素です。

### 請求のエクスポート

**BigQuery への Cloud Billing のエクスポート** は、選択したデータセットに詳細なコスト データを書き込みます。エクスポートには、標準使用コスト、詳細使用コスト (リソースレベルのデータを含む)、および価格データの複数の種類があります。エクスポートは有効にした時点から開始され、過去の期間分はバックフィルされないため、早期に有効にしておくことが運用上の習慣になります。BigQuery にデータがあれば、プロジェクト、SKU、ラベル、期間ごとにクエリを実行し、Looker Studio でグラフ化できます。

エクスポート先データセットは、選択したプロジェクトとロケーションに配置されます。データ ポリシーに一致するロケーションを選択してください。データにアクセスするには、請求ロールに加えて BigQuery ロールが必要です。

### 予算を超えたコスト管理

| ツール | 目的 |
|---|---|
| アラートのみの予算 | 実際または予測の支出がしきい値を超えたときに通知する |
| 支出上限予算（対応サービスのみ） | 上限に達したときにプロジェクトの使用量を制限する |
| クォータ | プロジェクトが使用できるリソース量に上限を設定する |
| 推奨事項 (Recommender) | アイドル状態の VM、適切なサイズ変更、未接続ディスクを提案する |
| 確約利用割引 | 利用コミットメントによる割引価格の適用 |
| スポット VM | 安価でプリエンプト可能なコンピューティング |

クォータは特定のリソースを制限し、支出上限予算は対応サービスの使用量を制限します。どちらも監視やコストレビューの代わりにはなりません。

## コスト可視化とアラートを構成する

データ プロジェクトのしきい値アラートを含む月次予算を作成します。

```bash
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="data-science-monthly" \
  --budget-amount=2000USD \
  --filter-projects=projects/ecom-data-dev-4823 \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0 \
  --notifications-rule-pubsub-topic=projects/billing-ops/topics/budget-alerts
```

`--notifications-rule-pubsub-topic` フラグは、アラートを Pub/Sub にパブリッシュします。請求先アカウントのメール通知も、無効にしない限り送信されます。

Cloud Run functions では、Pub/Sub の通知を CloudEvent として受信できます。以下の Python 例は Functions Framework を使い、実際の利用額が設定済みの90%以上のしきい値を超えた場合に構造化ログを出力します。この処理はログ出力だけを行います。

```python
import base64
import json

import functions_framework


@functions_framework.cloud_event
def on_budget(cloud_event):
    message = cloud_event.data["message"]
    budget = json.loads(base64.b64decode(message["data"], validate=True))
    threshold = budget.get("alertThresholdExceeded", 0)

    if threshold >= 0.9:
        print(json.dumps({
            "budgetDisplayName": budget["budgetDisplayName"],
            "costAmount": budget["costAmount"],
            "budgetAmount": budget["budgetAmount"],
            "currencyCode": budget["currencyCode"],
            "alertThresholdExceeded": threshold,
        }))
```

予測の通知では、`alertThresholdExceeded` を含まず `forecastThresholdExceeded` を含むことがあります。この関数は実績額のフィールドを確認します。Pub/Sub の再配信で同じログが出る場合があります。後から外部操作を加える場合は、再実行しても安全に処理できる設計にします。

コンソールでエクスポートを有効にします: [お支払い]、[課金データのエクスポート] を選択し、標準および詳細使用コスト用の BigQuery データセットを選択します。次に、クエリを実行します。

```sql
SELECT service.description AS service,
       (SELECT value FROM UNNEST(labels) WHERE key = 'team') AS team,
       ROUND(SUM(cost), 2) AS cost
FROM `billing-ops.billing_export.gcp_billing_export_v1_0X0X0X`
WHERE usage_start_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY)
GROUP BY service, team
ORDER BY cost DESC;
```

週末のトレーニング ジョブに対する予防策としては、データ プロジェクトの GPU クォータと、実際に費用が消費される前に警告する予測支出しきい値の設定が有効です。

### 予算通知を読む

Pub/Sub メッセージは JSON オブジェクトです。最もよく使用するフィールドは、`budgetDisplayName`、`costAmount`、`budgetAmount`、`alertThresholdExceeded` (0.9 などの割合)、および予算期間の開始を示す `costIntervalStart` です。`alertThresholdExceeded` が 1.0 以上の場合にのみ動作する関数は早期警告を無視するため、自動停止処理に適しており、一方でチャット通知はすべてのメッセージに対して実行できます。Pub/Sub は少なくとも 1 回の配信を行うため、関数を 2 回実行しても安全なように設計し、請求 API を再度呼び出す前にプロジェクトがすでにリンク解除されているかどうかを確認してください。

エクスポートへのアクセスも計画してください。コスト データを読み取るユーザーには、データセットに対する BigQuery データ閲覧者ロールが必要です。また、一部のユーザーにはコンソール レポートを表示するための請求先アカウント閲覧者ロールが必要になる場合があります。ワークロード プロジェクトの編集者を持つ開発者が財務記録を読み取ったり変更したりできないよう、データセットは専用のプロジェクト内に保持します。

月次のコスト レビュー習慣で全体像が完成します。月に 1 回、Recommender ページでアイドル状態のリソースを確認し、ラベルごとのコストと予算を比較して、クォータを下げる必要があるかどうかを判断します。これを実施するチームでは、アラート、クォータ、レビューのそれぞれが異なる種類のミスを捉えるため、想定外の請求書に遭遇することはほとんどありません。

## 運用上の注意点

- **予算を設定すれば課金が止まると思い込むこと。** 予算は支出を止めません。支出を制限できるのは、独自の自動化またはクォータだけです。
- **実際の支出のみを監視すること。** 予測しきい値により、急速に増加する請求額について早期に警告を得られます。
- **メールが誰にも届かないこと。** デフォルトの受信者は請求先アカウント管理者です。チームの通知チャネルを追加しないと、担当者にアラートが届きません。
- **エクスポートの有効化を後回しにすること。** データは有効にした日から開始されます。過去分のバックフィルはありません。
- **本番環境で課金のリンクを解除すること。** 自動停止スイッチはサンドボックス向けです。本番環境ではコストの問題がシステム障害に変わります。
- **リソースにラベルを設定しないこと。** エクスポートにはラベル列がありますが、チームがラベルを設定していなければ空になります。

:::warning Budget alertだけでは自動的に支出は止まらない
Cloud Billing budgetは、実支出または予測支出がthreshold (例: 50%、90%、100%) を超えるとemailまたはPub/Sub messageで関係者へ通知します。Pub/Sub subscriber (Cloud Run functionなど) を通知に連携して動作させない限り、budget自体がusageを制限したりVMを自動shutdownしたりすることはありません。
:::

billing linkを解除するとbillable serviceが停止します。billingを復旧してもresourceの再起動まで最大24時間かかることがあり、一部serviceは手動restartが必要です。本番budget anomalyはFinOpsとon-call engineerへ通知します。自動shutdownは破棄可能なtrainingまたはsandbox projectに限定します。

:::exam-lens 試験で問われるポイント
- アラートのみの予算と、対応サービスで利用可能な支出上限予算を区別します。
- 予算によって自動化をトリガーする必要がある場合は、Pub/Sub を選択します。
- 詳細でクエリ可能なコスト分析を行うには、BigQuery への課金データのエクスポートを選択します。
- コスト防止とクリーンアップには、クォータと Recommender を選択します。
- しきい値ルールでは実際の支出または予測支出を使用できることを把握します。
:::
