---
id: pca-l-6.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.2]
lang: ja
title: "Google Cloud Observability: モニタリング、ログ、プロファイリング、アラートの戦略"
summary: "本番環境でGoogle Cloud Observabilityを使う方法です。Cloud Monitoringのメトリクス、ダッシュボード、アップタイムチェック、ログのルーティングとLog Analyticsを使ったCloud Logging、Cloud TraceとCloud Profiler、OpenTelemetry、アラートの戦略を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview"
    checked: 2026-11-24
    expect: ["cloud monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview"
    checked: 2026-11-24
    expect: ["cloud logging"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler"
    checked: 2026-11-24
    expect: ["profiler"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Cloud Monitoring)"
    checked: 2026-11-24
    expect: ["alerting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview"
    checked: 2026-11-24
    expect: ["trace"]
  - url: https://cloud.google.com/sdk/gcloud/reference/logging/read
    title: "gcloud logging read reference"
    checked: 2026-11-24
    expect: ["read log entries"]
  - url: https://cloud.google.com/logging/docs/view/logging-query-language
    title: "Cloud Logging query language"
    checked: 2026-11-24
    expect: ["resource.type"]
  - url: https://cloud.google.com/sdk/gcloud/reference/projects/get-iam-policy
    title: "gcloud projects get-iam-policy reference"
    checked: 2026-11-24
    expect: ["gets the IAM policy for a project"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cloud TraceとLoggingで遅延回帰を迅速に特定する
あるフィンテック企業は、2つのリージョンにまたがって、GKEとCloud Runで40のサービスを動かしています。各チームが独自にモニタリングを設定しました。あるチームはデフォルトのメトリクスだけを使っています。あるチームは、高額な費用をかけてサードパーティのツールにログを出力しています。決済が失敗したとき、サービスをまたいで決済を追跡できる人は誰もいません。月次のログの請求額は2倍になりましたが、当番のエンジニアは相変わらず「何も見えない」と言っています。アーキテクトは、可視性を提供し、費用を管理し、良好なアラートを支える、一貫した可観測性のアプローチを設計しなければなりません。
:::

## Cloud Monitoring、Logging、Trace、Profiler、Error Reportingを使う

### Google Cloud Observabilityの構成要素

- **Cloud Monitoring**は、Google Cloudのサービスからメトリクスを自動的に収集します。アプリケーションからも収集します(カスタムメトリクス、Google Cloud Managed Service for Prometheusを通じたPrometheusのメトリクス、OpenTelemetry)。また、**Ops Agent**を通じてVMからも収集します。ダッシュボード、世界中の拠点からの**アップタイムチェック**、SLO、アラートを提供します。
- **Cloud Logging**は、サービス、アプリケーション、エージェントからのログを取り込みます。**Log Router**は、**シンク**を通じてログをログバケット、BigQuery、Pub/Sub、Cloud Storageへ送ります。**除外フィルタ**は、不要なログを捨てます。**Log Analytics**では、SQLでログを検索できます。**ログベースのメトリクス**は、ログのパターンをメトリクスに変えます。
- **Cloud Trace**は、分散トレースを収集し、サービスをまたいだスパンごとの遅延を示します。
- **Cloud Profiler**は、本番のコードのCPUとメモリの使用を、低いオーバーヘッドで継続的にサンプリングし、どの関数がリソースを消費しているかを示します。
- **Error Reporting**は、例外をグループ化し、新しいエラーを強調表示します。
- **OpenTelemetry**は、コードを計測するためのベンダー中立の標準です。Google Cloudは、OpenTelemetryのメトリクス、トレース、ログを受け付けます。

### プロファイリングとベンチマーク

**プロファイリング**は、本番でコードがCPUとメモリをどこで消費しているかを見つけます。**ベンチマーク**は、制御された負荷のもとで性能を測定し、バージョン、マシンタイプ、構成を比べます。ハードウェアを拡張する前には、両方を使ってください。多くの場合、問題はマシンのサイズではなく、負荷の高い関数にあります。

### ログの費用と保持期間

ログの費用は、取り込み量と保持期間に応じて増えます。次のように管理します。

- 除外フィルタで、ノイズが多く価値の低いログ(例えばヘルスチェックのアクセスログ)を除外します。
- 詳細なデバッグログはサンプリングします。
- 長期の監査ログは、適切な保持期間を持つバケットにルーティングします。分析用のコピーは、必要な場合にだけBigQueryへ送ります。
- すべてを最大期間保持するのではなく、バケットごとに保持期間を設定します。

### アラートの戦略

| 戦略 | 用途 |
|---|---|
| SLOのバーンレートに基づく、症状ベースのアラート | 利用者が影響を受けたときに、当番のエンジニアを呼び出す |
| 飽和(CPU、メモリ、接続、クォータの使用)に対するしきい値アラート | 上限に達する前に警告する |
| 欠落のアラート(データがない、ハートビートがない) | 停止したジョブや壊れたパイプラインを検知する |
| 複数の拠点からのアップタイムチェック | 可用性の外部からの見え方 |
| ログベースのアラート | 特定の重大なイベント(セキュリティ、決済の失敗) |

重大度に応じてアラートを振り分けます。利用者への影響はページ、遅い問題はチケット、情報はダッシュボードです。アラートの文書にはランブックのリンクを含めてください。ノイズの多いアラートは毎月見直してください。

### Observability as Code

ダッシュボード、アラートポリシー、アップタイムチェック、SLO、ログのシンクを、サービスと一緒にTerraformで定義します。そうすれば、すべての環境が同じ可観測性を持ち、変更がレビューされ、新しいサービスは空のダッシュボードではなく、動作するベースラインから始まります。アラートの文書(そのアラートの意味、最初のチェック、ランブックのリンク)は、アラートポリシー自体に保存し、通知に表示されるようにしてください。

決済サービスのオンコール チケットでは、`pay-prod` の `checkout-prod` クラスタにある `payments` 名前空間で 503 が報告されています。最初にプロジェクトに直接バインドされたロールを確認します。次に Kubernetes のラベルと構造化ログのステータスで、発生直後の 30 分に絞り込みます。重大度だけで絞ると他サービスの障害も混ざります。この演習では再現用のログを使います。

```oca-lab
{
  "id": "pca-l-6-2-obs-terminal",
  "type": "terminal",
  "title": "インシデントのアクセス権を確認し、Cloud Logging を絞り込む",
  "prompt": "GKE の決済 API で HTTP 503 が発生しました。プロジェクトの Logging Viewer の直接バインディングを確認し、対象のコンテナで最近発生したエラーを検索してください。",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, gcloud and Cloud Logging are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "cwd": "/home/architect",
  "tasks": [
    {
      "id": "iam",
      "prompt": "オンコール グループのプロジェクト IAM の直接バインディングを調べ、アクセス問題としてエスカレーションする前に roles/logging.viewer があるか確認してください。",
      "hint": "gcloud projects get-iam-policy pay-prod --flatten='bindings[]' --format=\"table(bindings.role,bindings.members)\"",
      "accept": [
        "^gcloud projects get-iam-policy pay-prod --flatten='bindings\\[\\]' --format=\\\"table\\(bindings\\.role,bindings\\.members\\)\\\"$"
      ],
      "success": "プロジェクトのポリシーには、sre-team@example.com の roles/logging.viewer が直接含まれています。この表示には組織やフォルダから継承されたバインディングは含まれません。",
      "output": "ROLE                     MEMBERS\nroles/logging.viewer     ['group:sre-team@example.com']\nroles/monitoring.viewer  ['group:sre-team@example.com']",
      "diagnostics": [
        {
          "match": "^gcloud projects get-iam-policy pay-prod --format=.*$",
          "why": "バインディング配列を展開してから表にしてください。ロールとメンバーがまとまったままでは対応関係を読み取りにくくなります。"
        },
        {
          "match": "^gcloud projects get-iam-policy prod-landing-01 .*$",
          "why": "インシデントのプロジェクトとログの検索先は pay-prod です。別プロジェクトのポリシーでこのプロジェクトの権限は確認できません。"
        }
      ]
    },
    {
      "id": "logs",
      "prompt": "checkout-prod の payments 名前空間について、過去 30 分の ERROR 以上で、アプリケーションが 503 を報告したログを検索してください。pay-prod の最大 10 件に絞ります。",
      "hint": "gcloud logging read 'resource.type=\"k8s_container\" AND resource.labels.cluster_name=\"checkout-prod\" AND resource.labels.namespace_name=\"payments\" AND severity>=ERROR AND jsonPayload.status=503' --project=pay-prod --freshness=30m --limit=10 --format=json",
      "accept": [
        "^gcloud logging read 'resource\\.type=\"k8s_container\" AND resource\\.labels\\.cluster_name=\"checkout-prod\" AND resource\\.labels\\.namespace_name=\"payments\" AND severity>=ERROR AND jsonPayload\\.status=503' --project=pay-prod --freshness=30m --limit=10 --format=json$"
      ],
      "success": "指定した期間に決済 API の失敗が見つかりました。時刻、Pod、trace フィールドを使って Cloud Trace で関連するトレースを調べてください。",
      "output": "[\n  {\n    \"insertId\": \"a91f4b2d\",\n    \"jsonPayload\": {\n      \"attempt\": 3,\n      \"message\": \"payment provider request failed\",\n      \"status\": 503\n    },\n    \"logName\": \"projects/pay-prod/logs/stderr\",\n    \"resource\": {\n      \"labels\": {\n        \"cluster_name\": \"checkout-prod\",\n        \"container_name\": \"payment-api\",\n        \"location\": \"us-central1\",\n        \"namespace_name\": \"payments\",\n        \"pod_name\": \"payment-api-7c9f8d6b7f-q2m4x\"\n      },\n      \"type\": \"k8s_container\"\n    },\n    \"severity\": \"ERROR\",\n    \"timestamp\": \"2026-11-24T14:07:18.420Z\",\n    \"trace\": \"projects/pay-prod/traces/5d18ac3e9b7342f1a3b6c09f8a7d1120\"\n  }\n]",
      "diagnostics": [
        {
          "match": "^gcloud logging read 'severity>=ERROR' .*$",
          "why": "重大度だけでは無関係なサービスが混在します。コンテナ リソースの型、クラスタ、名前空間、アプリケーションのステータスを条件に加えてください。"
        },
        {
          "match": "^gcloud logging read .+ --project=prod-landing-01 .*$",
          "why": "インシデントのスコープは pay-prod です。対象プロジェクトを明示すると、誤って別環境を検索するのを防げます。"
        },
        {
          "match": "^gcloud logging read .+ --project=pay-prod --freshness=1d .*$",
          "why": "チケットの対象期間は 30 分です。1 日分を走査する必要はありません。freshness を短くして件数を制限してください。"
        }
      ]
    }
  ],
  "promptText": "incident-ops$",
  "hostTitle": "gcloud での IAM と Cloud Logging のインシデント調査",
  "envBadge": "Google Cloud CLI simulation",
  "welcome": "Cloud Shell のシミュレーションです。演習中の時刻は 2026 年 11 月 24 日 14:25 UTC です。実際の IAM 設定やログには接続しません。",
  "helpText": "ヒントからこの演習で使えるコマンドを確認できます。プロジェクト名と出力はシミュレーションです。"
}
```

## Build golden-signal dashboards and burn-rate SLO alerts

The architect's observability standard:

1. **Instrumentation**: every service uses OpenTelemetry SDKs for traces and metrics, JSON structured logs with `trace` and `spanId` fields so logs link to traces, and a standard set of labels (service, version, region, team).
2. **Metrics**: Managed Service for Prometheus collects application metrics on GKE; Cloud Run services export OpenTelemetry metrics; the Ops Agent runs on the few VMs.
3. **Dashboards**: one per user flow (payment, onboarding) showing the four golden signals for every service in the path, plus SLO status.
4. **Logs**: a central log bucket per environment with 30-day retention for application logs; audit logs routed to a locked bucket with 400-day retention; exclusion filters for health check and load balancer success logs, which cut ingestion by 45 percent; the third-party export is replaced by Log Analytics.

```bash
gcloud logging sinks update _Default --project=pay-prod \
  --add-exclusion=name=healthchecks,filter='httpRequest.requestUrl:"/healthz" AND httpRequest.status=200'
```

5. **プロファイリング**: 決済サービスでCloud Profilerを有効にします。大きなオブジェクトのJSONシリアライズでCPUの30パーセントを使っていることがわかり、コードの変更によって半分に減らしました。
6. **アラート**: 各フローについてSLOのバーンレートのページ、データベース接続とPub/Subのバックログの経過時間についての飽和の警告、夜間の照合ジョブについてのハートビートのアラート、そして3つの大陸からのアップタイムチェックです。

当番のエンジニアは、今ではエラーのログの1行から失敗した決済のトレースを開き、どのサービスのどの呼び出しが失敗したかを確認できます。

### シグナルを相関させる

可観測性の価値は、シグナルの間をすばやく移動できることから生まれます。アラートから影響を受けたフローのダッシュボードへ、ダッシュボード上の急増からそのサービスとその時間帯のログへ、エラーのログの1行からそのトレースへ、そして遅いスパンからその背後にあるコードのプロファイルへ移動します。これらの移動が機能するように、一貫したラベルとトレースIDを使ってください。そして、演習によって、当番のエンジニアにその経路を訓練してください。

警告はメトリック、詳細はログ、サービス横断遅延はトレース、コード負荷はプロファイラで組み合わせてください。

:::predict ユーザー向けサービス監視におけるSREの4つのゴールデンシグナルは何ですか。
レイテンシ、トラフィック、エラー、飽和度（Latency, Traffic, Errors, Saturation）です。
:::

:::warning ユーザーSLOが健全なのにCPU使用率だけでページングしない
- **デフォルトのメトリクスだけ。** インフラストラクチャは見えますが、利用者の体験は見えません。アプリケーションとSLOのメトリクスを追加してください。
- **トレースIDのないログ。** サービスをまたいでリクエストを追えません。ログとトレースを相関させてください。
- **すべてのログを長期間保持する。** 価値がほとんどないのに、費用が増えていきます。ノイズを除外し、バケットごとに保持期間を設定してください。
- **原因ではなく、症状でページする。** 利用者が気づいていない問題でページが鳴ります。SLOのバーンでページしてください。
- **バッチジョブにハートビートのアラートがない。** 停止したジョブは静かです。完了しなかったことにアラートを出してください。
- **プロファイリングの前にハードウェアを拡張する。** ボトルネックはコードにあるかもしれません。まずプロファイルしてください。

- **誰も開かないダッシュボード。** 汎用的なダッシュボードが多すぎると、役立つものが隠れます。利用者のフローごとに数個だけ作り、使われないものは削除してください。
- **チームごとに異なるラベル名。** サービスをまたぐクエリが失敗します。サービス、バージョン、リージョン、チームについて標準のラベルに合意してください。
:::

:::exam-lens 症状ごとに最適なGoogle Cloud Observabilityツールを選ぶ
- Cloud Monitoring、Cloud Logging、Cloud Trace、Cloud Profiler、Error Reporting、OpenTelemetryを使えること。
- 可視性と費用のために、ログのルーティング、除外、保持期間、Log Analyticsを設計できること。
- プロファイリングとベンチマークを使って、性能の問題を見つけられること。
- SLOのバーンレート、飽和、欠落、アップタイム、ログベースのアラート戦略を選べること。

主なポイント:

- Google Cloud Observabilityは、メトリクス、ログ、トレース、プロファイル、エラーを扱います。
- OpenTelemetryで計測し、ログとトレースを相関させてください。
- 除外、ルーティング、保持期間によって、ログの費用を管理してください。
- リソースを追加する前に、プロファイルとベンチマークを行ってください。
- 利用者に見える症状でページし、それ以外はチケットとダッシュボードへ送ってください。
- ダッシュボード、アラート、アップタイムチェック、SLOをコードとして定義し、チームをまたいで標準のラベルを使い、すべてのサービスが同じベースラインから始まるようにしてください。
- アラートの文書は、アラートポリシー自体に保存してください。
:::
