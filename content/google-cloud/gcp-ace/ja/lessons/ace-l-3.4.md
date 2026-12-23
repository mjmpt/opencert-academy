---
id: ace-l-3.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: ja
title: "Cloud Monitoring: メトリクス、ダッシュボード、Ops エージェント"
summary: "Google Cloud や VM からメトリクスを収集し、メトリクス スコープを使用してダッシュボードを構築し、Ops エージェントによって追加される機能を理解します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/agent/ops-agent
    title: "Ops Agent overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ops agent"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
運用リードは、金曜日にショップが遅かったのかどうかに答えられません。コンソールには CPU グラフがありますが、VM 上のメモリやディスク使用量は誰も見られず、アプリケーションのリクエスト数も欠けており、各チームのダッシュボードは別々のプロジェクトに存在しています。すべてのプロジェクトを 1 か所で表示し、不足しているデータを収集する監視構成を構築します。
:::

## Cloud Monitoring メトリクスと Ops Agent

### Cloud Monitoring が収集するもの

**Cloud Monitoring** は、Google Cloud サービスから**メトリクス** (数値の時系列データ) を設定不要で自動的に収集します。Compute Engine は CPU 使用率、ディスク スループット、ネットワーク バイト数を報告します。Cloud Run はリクエスト数とレイテンシを報告します。Cloud SQL は接続数とストレージを報告します。メトリクスには**タイプ** (例: `compute.googleapis.com/instance/cpu/utilization`)、ラベル、監視対象リソースがあります。多くのシステム メトリクスは無料ですが、カスタム メトリクスや一部の外部メトリクスはデータ量に応じて課金されます。

ハイパーバイザーから見えるメトリクスには制限があり、Compute Engine はゲスト OS 内の**メモリ**や**ディスク空き容量**を把握できません。それらを取得するには **Ops エージェント**をインストールします。

### Ops エージェント

**Ops エージェント**は Compute Engine VM 用の Google エージェントです。ロギング エージェント (Fluent Bit ベース) とメトリクス エージェント (OpenTelemetry) を 1 つに統合したものです。設定可能なレシーバーを通じて、メモリ、ディスク使用量、プロセスなどのゲスト メトリクスに加え、システム ログや Nginx、MySQL、PostgreSQL などのサードパーティ アプリケーションのログも収集します。従来の Monitoring エージェントおよび Logging エージェントを置き換えるものです。VM のサービス アカウントには Logs Writer ロールと Monitoring Metric Writer ロールが必要です。

### メトリクス スコープ

**メトリクス スコープ**は、監視用プロジェクトがどのプロジェクトを閲覧できるかを定義します。**スコーピング プロジェクト**がダッシュボードとアラート ポリシーをホストし、他のプロジェクトが**監視対象プロジェクト**として追加されます。これにより、データは各監視対象プロジェクトに留まったまま、多数のプロジェクトを横断した単一の画面を得られます。環境ごとに専用のスコーピング プロジェクト (例: `monitoring-prod`) を使用します。

### ダッシュボードと Metrics Explorer

**ダッシュボード**はメトリクスのグラフを保持します。**Metrics Explorer** は、フィルター、グループ化、集計を使ってアドホックにグラフを作成するツールです。メトリクスはコンソール ビルダー、**PromQL**、または従来の Monitoring Query Language でクエリできます。**アライナー** (平均やレートなど、一定間隔内のポイントを結合する方法) と**リデューサー** (ゾーンごとの合計など、時系列を結合する方法) を選択します。Google はサービス向けの事前定義ダッシュボードを提供しており、ダッシュボードを JSON としてエクスポートしてバージョン管理できます。

### カスタム メトリクスとアプリケーション メトリクス

アプリケーション メトリクスは、Cloud Monitoring API や OpenTelemetry 経由、あるいは **Managed Service for Prometheus** が収集する Prometheus メトリクスを公開することで出力できます。**ログベースのメトリクス**はフィルターに一致するログ エントリ数をカウントし、特定のエラー メッセージのようにログ内にしか存在しないシグナルを扱う際に役立ちます。

### 稼働時間チェック

**稼働時間チェック**は、世界中の拠点からパブリック URL、TCP ポート、またはクラウド リソースを一定間隔でプローブし、成功、レイテンシ、証明書の有効期限を記録します。チェック失敗時に発火するアラート ポリシーを作成できます。

## VM を計測しダッシュボードを作成する

VM に Ops エージェントをインストールし、動作していることを確認します。

```bash
curl -sSO https://dl.google.com/cloudagents/add-google-cloud-ops-agent-repo.sh
sudo bash add-google-cloud-ops-agent-repo.sh --also-install
sudo systemctl status "google-cloud-ops-agent*"
```

フリート全体に対しては、ラベルが付与された VM にエージェントを自動でインストールして維持するポリシーを使用します。

```bash
gcloud compute instances ops-agents policies create ops-agents-prod \
  --agent-rules="type=ops-agent,version=current-major,package-state=installed,enable-autoupgrade=true" \
  --os-types=short-name=debian,version=12 \
  --group-labels=env=prod \
  --zones=europe-west4-a,europe-west4-b
```

`/etc/google-cloud-ops-agent/config.yaml` のエージェント設定を拡張し、Nginx サーバーからログとメトリクスを収集します。

```yaml
logging:
  receivers:
    nginx_access:
      type: nginx_access
  service:
    pipelines:
      nginx:
        receivers: [nginx_access]
metrics:
  receivers:
    nginx:
      type: nginx
      stub_status_url: http://localhost/status
  service:
    pipelines:
      nginx:
        receivers: [nginx]
```

`sudo systemctl restart google-cloud-ops-agent` で再起動します。コンソール (Monitoring、設定、メトリクス スコープ) または API を使って本番プロジェクトを中央のスコーピング プロジェクトに追加します。次に、JSON ファイルからダッシュボードを作成します。

```bash
gcloud monitoring dashboards create --config-from-file=shop-dashboard.json
gcloud monitoring dashboards list --format="table(displayName,name)"
```

コマンド ラインから `curl` を使って Monitoring API でメトリクスを読み取りすばやく確認するか、Metrics Explorer でリビジョン別にグループ化したリクエスト レートのような PromQL クエリを実行します。

```
sum by (revision_name) (rate(run_googleapis_com:request_count[5m]))
```

ダッシュボードやアラートで利用できる数値を得るため、失敗した決済に対するログベースのメトリクスを作成します。

```bash
gcloud logging metrics create payment_failures \
  --description="Payment failures from checkout" \
  --log-filter='resource.type="cloud_run_revision" AND jsonPayload.event="payment_failed"'
```

### エージェントが追加するもの

| 項目 | Ops エージェントが必要か |
|---|---|
| VM の CPU 使用率 | いいえ (ハイパーバイザー メトリクス) |
| VM 内で使用されているメモリ | はい |
| ディスク使用量 | はい |
| Nginx のリクエスト レート | はい (レシーバー設定付き) |
| Cloud Run のリクエスト数 | いいえ (組み込み) |
| アプリケーション エラー カウンター | カスタム メトリクスまたはログベースのメトリクス |

### メトリクス、ログ、アラートを 1 つのシステムとして

3 つのツールは異なる問いに答えます。メトリクスは時系列の軽量な数値であり、グラフ化やアラートに適しています。ログは詳細なイベントであり、原因の解明に適しています。トレースはサービスをまたいでイベントを結び付けます。優れた運用構成では、メトリクスで問題を検知し、ログで原因を説明し、トレースで箇所を特定します。チェックアウト レイテンシのアラートが発火すると、ダッシュボードでどのリビジョンとリージョンが遅いかが分かり、ログにエラー テキストが現れ、トレースによって遅い処理がデータベース呼び出しであることが分かります。

保持期間も異なります。メトリクスは解像度を変えながら 24 か月間保持され、直近のデータほど高い解像度が保たれます。何年もパフォーマンス履歴を保持したり、ビジネス データとメトリクスを結合したりする必要がある場合は、エクスポートするか長期ストレージ付きの Managed Service for Prometheus を使用し、主要な集計データを BigQuery に送信します。Terraform でプロジェクトを再構築してもグラフを復元できるよう、ダッシュボードはリポジトリ内の JSON ファイルとしてコード管理し、`gcloud monitoring dashboards create` で適用します。

```oca-walkthrough
{
  "id": "ace-l-3-4-monitoring-ops",
  "mode": "flow",
  "platform": "Google Cloud Observability",
  "title": "Ops Agent からダッシュボード・アラートへのテレメトリパイプライン",
  "caption": "Compute Engine VM から OS メトリクスとアプリログを Cloud Monitoring / Cloud Logging へ集約する流れ。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "nodes": [
    {
      "id": "vm",
      "label": "Compute Engine VM",
      "sub": "Ops Agent 導入済み"
    },
    {
      "id": "mon",
      "label": "Cloud Monitoring",
      "sub": "メモリ/ディスク/独自指標"
    },
    {
      "id": "log",
      "label": "Cloud Logging",
      "sub": "システム/アプリログ"
    },
    {
      "id": "alert",
      "label": "アラートポリシー",
      "sub": "Slack / PagerDuty / Email"
    }
  ],
  "steps": [
    {
      "label": "1. Ops Agent",
      "note": "ハイパーバイザ指標にはメモリやディスクが含まれないため Ops Agent で OS テレメトリを取得します。",
      "activeNodes": [
        "vm"
      ]
    },
    {
      "label": "2. メトリクス取込",
      "note": "Cloud Monitoring が時系列指標を保持し監視対象プロジェクト横断のダッシュボードを支えます。",
      "activeNodes": [
        "mon"
      ]
    },
    {
      "label": "3. ログ取込",
      "note": "Cloud Logging が構造化ログを集約し、バケット、BigQuery、Pub/Sub、Cloud Storage へ転送します。",
      "activeNodes": [
        "log"
      ]
    },
    {
      "label": "4. インシデント通知",
      "note": "アラートポリシーがしきい値超過やログ指標を検知しオンコール経路へ通知します。",
      "activeNodes": [
        "alert"
      ]
    }
  ]
}
```

## 運用上の注意点

- **エージェントなしでメモリ グラフを期待する。** インストールするまでデータは存在しません。
- **エージェントに権限がない。** VM のサービス アカウントにライター ロールがないとデータが届きません。
- **各チームのプロジェクトにダッシュボードを分散させる。** 中央のスコーピング プロジェクトを使用します。
- **平均値だけでアラートを設定する。** テール レイテンシが見逃されます。パーセンタイルを使用します。
- **上限のないラベルを持つカスタム メトリクスを作成する。** ユーザー ID をラベルにするとコストが爆発的に増加します。
- **メトリクスの保持制限を忘れる。** 長期分析には BigQuery へのエクスポートが必要になる場合があります。

:::warning 既定のhypervisor metricではVMのmemoryとdisk利用率は分からない
Google Cloud MonitoringはhypervisorからCPUとnetwork統計を自動収集します。しかしVMへ**Ops Agent**をinstallしない限り、guest OS内のRAM利用、swap、filesystem空き容量は確認できません。
:::

:::predict 12個のproduction projectにまたがるCPUとerror rateを、projectごとに別dashboardを付与せず中央のCloud Monitoring dashboardで表示したい運用teamがいます。どのCloud Monitoring機能を使いますか。
専用の中央observability projectに**Monitoring metrics scope**を設定し、12個のproduction projectを**monitored project**として追加します。
:::

dashboardとchartでlabelを一貫して使います。incident中にon-call engineerが`env`、`region`、`service`ごとにlatencyやerror spikeをすぐ絞り込めます。

VM dashboardには通常の日中trafficを示すthreshold annotationを付けます。実際のanomalyと毎週のbatch spikeを区別できます。

custom VM imageで再起動後にOps Agentが自動起動することを確認します。定期OS patch後にtelemetryが途切れても見逃さないようにします。

高cardinality custom metricの性能とCloud Monitoring budgetを維持するため、dashboard widget query costとretention設定を四半期ごとに確認します。

:::exam-lens 試験で問われるポイント
- 自動収集されるメトリクスと、Ops エージェントが必要なメトリクスを区別します。
- メトリクス スコープを使用して複数プロジェクトをまとめて監視します。
- フィルター、アライナー、リデューサーを使ってグラフを作成します。
- ログにしか現れないシグナルにはログベースのメトリクスを選択します。
- 外部からの可用性監視には稼働時間チェックを使用します。
:::
