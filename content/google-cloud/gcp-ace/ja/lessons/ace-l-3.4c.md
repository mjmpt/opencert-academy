---
id: ace-l-3.4c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: ja
title: "アラート、インシデント、稼働時間チェック、アプリケーション診断"
summary: "アラート ポリシーと通知チャンネルを作成し、稼働時間チェック、SLO の考え方、エラー・トレース・プロファイリング ツールを使って障害を特定します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
  - url: https://cloud.google.com/error-reporting/docs
    title: "Error Reporting (Google Cloud)"
    checked: 2026-11-23
    expect: ["error reporting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["trace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
先月、チェックアウト サービスが 2 時間にわたり低速になっていましたが誰も気づきませんでした。既存のアラートは CPU を監視しており、その間ずっと正常値だったためです。ユーザーが体感する事象に基づいてアラートを発し、オンコール エンジニアに通知し、瞬間的なスパイクで人を起こさないようにし、さらに開発者が遅いコードを特定できるツールを提供することが求められています。
:::

## アラートポリシー、稼働時間チェック、診断

### アラート ポリシー

**アラート ポリシー**は条件を監視し、条件が成立すると**インシデント**をオープンします。ポリシーには 1 つ以上の**条件**、**通知チャンネル**、および対応者が行うべき手順を示す任意のドキュメントが含まれます。条件の種類は次のとおりです。

| 種類 | トリガー条件 |
|---|---|
| メトリックしきい値 | メトリクスが一定期間、指定値を超えるまたは下回る |
| メトリクス欠落 | 一定期間データが到着しない |
| 予測 (Forecast) | メトリクスがしきい値を超えると予測される |
| ログ一致 | 一致するログ エントリが出力される |
| 稼働時間チェックの失敗 | 複数の拠点からのプローブが失敗する |
| PromQL | PromQL 式が true になる |

**期間 (Duration)** (条件が継続しなければならない時間) により、一時的なスパイクによるノイズを防ぎます。レイテンシには、5 分間におけるリクエスト レイテンシの 95 パーセンタイルが 1.5 秒超といったローリング ウィンドウとパーセンタイルを使用します。**通知チャンネル**には、メール、SMS、モバイル プッシュ、Slack、Pub/Sub、Webhook、PagerDuty があります。ポリシーでは条件を AND や OR で組み合わせることができ、計画メンテナンス中は**スヌーズ**で通知を一時停止できます。

### アラート設計

あらゆる原因ごとではなく、ユーザーが直面するエラーやレイテンシといった**症状**に対してアラートを設定します。CPU 使用率が 90% でも問題ない場合がありますが、高いエラー率や遅いレスポンスは決して許容されません。**サービス レベル目標 (SLO)** は、「30 日間でリクエストの 99.9% が成功する」などの目標を定めます。Cloud Monitoring は、エラー バジェットの消費が速すぎるときに発火する**バーン レート** アラートによる SLO モニタリングをサポートしています。対応者がすぐに行動できるよう、各ポリシーのドキュメントにダッシュボードへのリンクと初期診断手順を記載します。

### 稼働時間チェック

**稼働時間チェック**は、一定間隔で複数のリージョンからパブリック エンドポイントへリクエストを送信します。ステータス コード、レスポンス内容、TLS 証明書の有効期限を検証できます。**プライベート稼働時間チェック**は、Service Directory と VPC を使用して内部リソースに到達します。複数の拠点からチェックが失敗した場合は、単なるプローブ側の問題ではなく実際の障害を示唆しています。

### アプリケーション診断

| ツール | わかること |
|---|---|
| **Error Reporting** | 例外とスタック トレースをグループ化し、発生回数や初回・最終検出時刻を記録して新しいエラーを通知します |
| **Cloud Trace** | 1 つのリクエスト内でサービスをまたいでどこに時間がかかっているか (スパンとレイテンシ) |
| **Cloud Profiler** | 本番環境でどの関数が CPU とメモリを消費しているか (低オーバーヘッド) |
| **ログと Cloud Code** | Cloud Debugger は終了したため、ログと IDE ツールを通じて実行中のコードを調査します |
| **Gemini Cloud Assist** | 問題の調査やログ・エラーの説明を支援する自然言語ヘルプ |

Trace は OpenTelemetry 計装と連携して動作します。適切なライブラリを組み込んだ Cloud Run、App Engine、GKE はトレースを出力します。サンプリングによってコストを抑えられます。

## 通知を対応可能なインシデントに変える

チェックアウトのレイテンシ用に通知チャンネルとアラート ポリシーを作成します。まずチャンネルを作成します。

```bash
gcloud beta monitoring channels create --display-name="On-call email" \
  --type=email --channel-labels=email_address=oncall@retail.example
gcloud beta monitoring channels list --format="table(displayName,name)"
```

次にファイルからポリシーを作成します。これは、Cloud Run リクエスト レイテンシの 95 パーセンタイルが 5 分間 1500 ms を超えた場合にアラートを発します。

```yaml
displayName: "checkout p95 latency high"
combiner: OR
conditions:
- displayName: "p95 latency over 1.5 s"
  conditionThreshold:
    filter: 'resource.type="cloud_run_revision" AND resource.labels.service_name="checkout" AND metric.type="run.googleapis.com/request_latencies"'
    aggregations:
    - alignmentPeriod: 60s
      perSeriesAligner: ALIGN_PERCENTILE_95
    comparison: COMPARISON_GT
    thresholdValue: 1500
    duration: 300s
notificationChannels:
- projects/ecom-web-prod-4821/notificationChannels/1234567890
documentation:
  content: "Open the checkout dashboard. Compare revisions. Roll back with gcloud run services update-traffic."
  mimeType: text/markdown
```

```bash
gcloud alpha monitoring policies create --policy-from-file=checkout-latency.yaml
```

パブリック サイトの稼働時間チェックと、2 か所の拠点から失敗したときに発火するアラートを作成します。

```bash
gcloud monitoring uptime create shop-homepage --resource-type=uptime-url \
  --resource-labels=host=shop.retail.example,project_id=ecom-web-prod-4821 \
  --protocol=https --path=/healthz --period=1 --regions=europe,usa-oregon,asia-pacific
```

リリース後の新しい例外グループを確認するには Error Reporting を使用します。サポート対象言語のスタック トレースを含むログから自動的に検出されます。Cloud Trace ではトレース リストを開き、1 秒以上のレイテンシでフィルタリングし、1 つのトレースを開いてスパンのウォーターフォールを確認します。他のスパンが数ミリ秒であるのに対し `GET /inventory` スパンに 1.4 秒かかっているなら、インベントリ呼び出しが原因です。サービスでプロファイラーを有効にしてフレーム グラフを確認します。

```bash
pip install google-cloud-profiler
# in application start-up code: googlecloudprofiler.start(service="checkout", service_version="1.5.0")
```

### アラートから解決まで

1. アラートが発火し、対応者がリンクされたダッシュボードを開きます。
2. リビジョンやバージョンを比較し、変更がリリースと関連しているかを確認します。
3. 関連している場合はロールバックし (レッスン 3.1c)、トレースとログで調査します。
4. 問題を解決し、原因と再発防止策を記録します。
5. ノイズが多かったり検知が遅かったりした場合はポリシーを調整します。

### ノイズ、所有権、レビュー

アラート ポリシーは、誰かが対応するという約束です。すべてのポリシーに担当者、重大度、Runbook リンクを設定し、四半期ごとに一覧を見直します。有益な発火が一度もないポリシーは削除し、発火しても自動回復するポリシーは期間を延ばし、アラートなしで発生したインシデントには新しいポリシーを追加します。オンコール シフトあたりの呼び出し回数を集計し、同じ原因で 1 シフトに数回以上呼び出されている場合は、アラートではなく設計の問題と見なします。

誤検知を減らすには**複数条件**を使用します。たとえば、エラー率が 2% を超え、かつリクエスト数が一定の下限を超えている場合にのみ通知するようにすれば、夜間にリクエスト 3 件中エラー 1 件といった静かな時間帯に人が起こされずに済みます。メッセージの嵐を防ぐには**通知レート制限**を使用し、関連インシデントを 1 つのスレッドにまとめるには**アラート グループ化**を使用します。計画作業中は、対象のポリシーを無効化するのではなくスヌーズを作成し、作業後に自動で復帰するようにします。

パブリック URL を持たない内部サービスには、プライベート稼働時間チェックや Cloud Run ジョブから実行する外形監視 (synthetic monitor) を使ってログインやチェックアウトを含むユーザー経路をテストできます。外形監視は、決済リダイレクトの破損などコンポーネント単位のメトリクスが見逃す障害を検知します。チェックは小規模に保ち、テスト アカウントを使用し、異なる 2 拠点から連続して 2 回失敗した場合にのみアラートを発するようにします。

## 運用上の注意点

- **インフラ メトリクスだけでアラートを設定する。** ユーザーは CPU を直接体感しません。エラーとレイテンシに対してアラートを設定します。
- **継続期間 (Duration) を設定しない。** たった 1 回の遅いリクエストで夜中に呼び出しが発生します。
- **ポリシーにドキュメントがない。** 対応者がゼロから調査を始めることになります。
- **レイテンシに平均値を使う。** 遅いテールを示すのはパーセンタイルです。
- **1 人だけの通知チャンネル 1 つで運用する。** ローテーションと予備のチャンネルを用意します。
- **あらゆるものにアラートを設定する。** ノイズが多すぎると担当者がアラートを無視するようになります。

:::warning 一時的なノイズではなく症状にalertする
alerting policyに意味のある**duration window**を設定します。たとえばerror rateが2%超で5分間続く条件にすれば、03:00にhealth probeが1回失敗しただけでon-call engineerを起こさずに済みます。runbookと関連dashboardへ直接つながる簡潔な**documentation block**も付けます。
:::

:::predict Europeの利用者に外部marketing siteがHTTP `503`を返していますが、内部VMのCPU metricは5%でほぼ変わりません。Cloud Monitoringで外からすぐ検出するには何を使いますか。
複数のglobal regionからpublic HTTPS endpointをprobeする**Cloud Monitoring Uptime Check**を設定し、uptime check失敗へalert policyを直接関連付けます。
:::

月ごとにalert fatigueを確認します。人の対応が不要だったalert policyを特定し、threshold、duration window、notification channelを調整します。

setup ticketを閉じる前に、新しいnotification channelを制御されたsynthetic alertでend-to-end試験します。critical pagingが現在のon-call engineerへすぐ届くことを確認します。

:::exam-lens 試験で問われるポイント
- 適切な条件、継続期間、チャンネルを備えたアラート ポリシーを作成します。
- 症状に応じて稼働時間チェック、ログ一致アラート、またはメトリクス アラートを選択します。
- 診断の問いに応じて Error Reporting、Trace、Profiler を使い分けます。
- SLO とエラー バジェット消費 (バーン) アラートを基本レベルで説明します。
- スヌーズを使って計画メンテナンス中の通知を停止します。
:::
