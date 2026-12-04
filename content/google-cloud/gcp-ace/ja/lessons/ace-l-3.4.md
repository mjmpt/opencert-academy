---
id: ace-l-3.4
exam: gcp-ace
lang: ja
title: "Cloud Monitoring: メトリクス、ダッシュボード、Ops エージェント"
summary: "Google Cloud や VM からメトリクスを収集し、メトリクス スコープを使用してダッシュボードを構築し、Ops エージェントによって追加される機能を理解します。"
---

## シナリオ

運用リードは、金曜日にショップが遅かったのかどうかに答えられません。コンソールには CPU グラフがありますが、VM 上のメモリやディスク使用量は誰も見られず、アプリケーションのリクエスト数も欠けており、各チームのダッシュボードは別々のプロジェクトに存在しています。すべてのプロジェクトを 1 か所で表示し、不足しているデータを収集する監視構成を構築します。

## 押さえておくべきこと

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

## 実際の仕組み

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

## よくある落とし穴

- **エージェントなしでメモリ グラフを期待する。** インストールするまでデータは存在しません。
- **エージェントに権限がない。** VM のサービス アカウントにライター ロールがないとデータが届きません。
- **各チームのプロジェクトにダッシュボードを分散させる。** 中央のスコーピング プロジェクトを使用します。
- **平均値だけでアラートを設定する。** テール レイテンシが見逃されます。パーセンタイルを使用します。
- **上限のないラベルを持つカスタム メトリクスを作成する。** ユーザー ID をラベルにするとコストが爆発的に増加します。
- **メトリクスの保持制限を忘れる。** 長期分析には BigQuery へのエクスポートが必要になる場合があります。

## 試験のポイント

- 自動収集されるメトリクスと、Ops エージェントが必要なメトリクスを区別します。
- メトリクス スコープを使用して複数プロジェクトをまとめて監視します。
- フィルター、アライナー、リデューサーを使ってグラフを作成します。
- ログにしか現れないシグナルにはログベースのメトリクスを選択します。
- 外部からの可用性監視には稼働時間チェックを使用します。

## まとめ

- Google サービスはメトリクスを自動報告しますが、ゲストのメモリやディスクには Ops エージェントが必要です。
- スコーピング プロジェクトは複数の監視対象プロジェクトを 1 つのビューに集約します。
- ダッシュボードはフィルタリング・集計された時系列を使用し、JSON として保存できます。
- ログベースのメトリクスとカスタム メトリクスが不足分を補います。
- 稼働時間チェックは外部からのユーザー体験を測定します。
- エージェントに適切なサービス アカウント ロールを付与します。
