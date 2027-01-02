---
id: cplus-l-3.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.1]
lang: ja
title: "ログ、メトリック、トレース: 質問に答える可観測性"
summary: "ログ、メトリック、トレースを、それぞれが答える質問で分けます。収集、集約、保持、アラートの経路が、インシデント中に運用担当者が何を証明できるかをどう決めるかを示します。"
origin: ai-draft
sources:
  - url: https://opentelemetry.io/docs/what-is-opentelemetry/
    title: "What is OpenTelemetry (OpenTelemetry)"
    checked: 2027-01-02
    expect:
      - "opentelemetry is: an observability framework and toolkit designed to facilitate the generation export collection of telemetry data such as traces , metrics , and logs ."
      - "that is, the code must emit traces , metrics , or logs ."
  - url: https://learn.microsoft.com/en-us/azure/azure-monitor/overview
    title: "Azure Monitor overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "log analytics workspaces collect log and trace data, which can be analyzed with kusto query language (kql)."
      - "use the azure monitor agent (ama) installed on your virtual machines and servers to collect logs and metrics according to your data collection rules."
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2027-01-02
    expect:
      - "you can set up alarms that continuously monitor cloudwatch metrics against user-defined thresholds."
      - "opentelemetry support amazon cloudwatch provides native otlp endpoints for ingesting metrics, logs, and traces using the opentelemetry standard."
  - url: https://prometheus.io/docs/introduction/overview/
    title: "Overview (Prometheus)"
    checked: 2027-01-02
    expect:
      - "prometheus collects and stores its metrics as time series data, i.e."
      - "the term time series refers to the recording of changes over time."
  - url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
    title: "What is AWS X-Ray (AWS)"
    checked: 2027-01-02
    expect:
      - "x-ray uses trace data from the aws resources that power your cloud applications to generate a detailed trace map ."
      - "instead of sending trace data directly to x-ray, each client sdk sends json segment documents to a daemon process listening for udp traffic."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Brightwell Ticketing のフラッシュ セール

金曜の 09:00、Brightwell Ticketing は夏祭りの座席 4,000 席を発売します。チェックアウトが遅くなり、サポートの待ち行列が埋まり、3 人のエンジニアがエラー率について食い違う 3 つのダッシュボードを開きます。1 つはメトリック、1 つはアプリケーション ログで、3 人の誰も、失敗した 1 件の購入を決済呼び出しとその戻りまで追えません。インシデントは 09:40 に終わります。レビューで問われたのは、その場の言い争いより狭い質問でした。1 件の購入に 9 秒かかったが、その 9 秒はどこへ行ったのか、そして顧客より先にそれを示せたシグナルはどれだったのか。

:::

## 3 つのシグナルは 3 つの別の質問に答える

可観測性とは、システムが出力するものから内部状態を割り出す能力です。OpenTelemetry プロジェクトも同じ考えを運用の言葉で述べています。分析が可能になる前に、システムは計装されている必要があり、つまりアプリケーション コードがテレメトリを出力していなければなりません。

3 つのシグナルは、それぞれ、他の 2 つがうまく答えられない質問に答えます。

メトリックは「どれだけ、いくつ、いつから」に答えます。メトリックは、タイムスタンプと少数のラベルを持つ数値です。Prometheus はデータを時系列として保存し、そのドキュメントは時系列という語を、時間の経過に沿った変化の記録と定義しています。メトリックは 1 データ ポイントあたりのコストが低く、細部は見えません。カウンターは 5 分間に 40 件のチェックアウトが失敗したことを示しますが、どの顧客やどのカードについては何も言いません。

ログは「ここで正確に何が起きたか」に答えます。ログ行はペイロードを運びます。スタック トレース、テナント ID、決済ゲートウェイからの応答本文です。ログは詳細で、量が膨らみます。取り込み時のバイト数と、保存する日数の分だけ費用がかかります。

トレースは「経路のどこで」に答えます。1 つのトレースはスパンの木で、呼び出しごとに 1 つのスパンがあり、それぞれに開始時刻と所要時間があります。X-Ray はそのデータをトレース マップに変え、クライアント、フロント エンド、その背後のバック エンド サービスを示します。トレース マップはレイテンシの質問に向くビューです。9 秒をサービス全体ではなく特定のホップに割り当てるからです。

09:00 の発売では、3 つのシグナルが 1 つの出来事の 3 つの部分を別々に伝えていたはずです。メトリックは 95 パーセンタイルのチェックアウト時間が 09:02 に上がったことを示します。ログは 09:03 の接続プールのタイムアウトを示します。トレースは遅い 1 件の購入を、エッジで 0.4 秒、認証で 0.2 秒、決済呼び出しで 8.2 秒、注文の書き込みで 0.2 秒に分け、合計は顧客が見た 9 秒になります。

## 一度計装してバックエンドへエクスポートする

OpenTelemetry は、テレメトリを生成し、収集し、エクスポートするためのフレームワークとツールキットだと説明しています。同時に、可観測性のバックエンドではないとも述べています。保存と可視化は他のツールに任されます。この分離が有用な点です。計装は、コード内かエージェント経由で一度だけ行う判断です。データを保存する場所は後から変えられる判断で、移行中はコレクターがデータを受け取り、処理し、比較のために同じストリームを 2 つのバックエンドへエクスポートできます。

プロジェクトが掲げる原則は、生成したデータは自分のものであること、1 組の API と規約がすべての言語を覆うことです。コンポーネントは、仕様とプロトコルから、セマンティック規約、言語 SDK、コード変更なしでデータを生む自動計装、コレクターまで広がります。

| シグナル | 答える質問 | コストを左右するもの | 典型的な保持期間 | 例 |
|---|---|---|---|---|
| メトリック | サービスは今健全か、先週と比べてどうか | 系列の数とラベルの組み合わせ | 数か月、多くの場合解像度を下げて | Prometheus、CloudWatch メトリック |
| ログ | この 1 件のリクエストやこの 1 台のホストで何が起きたか | 1 日あたりの取り込みバイト数と保存バイト数 | デバッグ行は数日、エラーはより長く | Log Analytics (LA) ワークスペース、CloudWatch のログ |
| トレース | 経路のどの呼び出しが時間を使ったか | リクエストあたりのスパン数とサンプリング率 | 数日、通常はサンプリング | AWS X-Ray、OpenTelemetry スパン |
| アラート イベント | 誰にいつ伝え、何をしたか | 通知先と通知の量 | 対応を振り返れるだけの期間 | Azure Monitor アラート、Grafana のアラート |

バックエンドはデータの持ち方が異なり、その違いは書けるクエリに現れます。Azure Monitor には 2 種類のワークスペースがあります。1 つは Log Analytics (LA) ワークスペースで、ログとトレースのデータを保持し、Kusto でクエリします。もう 1 つは Azure Monitor ワークスペースで、Prometheus と OpenTelemetry のメトリックを保持し、PromQL でクエリします。名前は似ていますが、ストアとクエリ言語は別です。CloudWatch はメトリック、ログ、トレースのネイティブ OTLP エンドポイントで OpenTelemetry データを受け取り、そのメトリックのクエリに PromQL をサポートします。Grafana はストアの上に立ち、メトリック、ログ、トレースを置かれている場所で問い合わせます。

## 保持と集約が、後で証明できることを決める

集約は、情報を意図的に失う場所です。40 台のインスタンスの CPU を平均するメトリックは、後から 1 台が張り付いていたことを教えてくれません。サンプリングで落とされたログ行は取り戻せません。エッジで破棄されたトレースは消えています。

保持は、値札の付いた同じ取引です。ほとんどのチームは 3 つのクラスのデータを保管します。大量のデバッグ出力は数日、アプリケーション エラーは数週間から数か月、監査やセキュリティの記録は規制や契約が求める期間です。これらのクラスは、最後にエージェント設定を編集した人の判断に任せず、収集ポリシーに書き込みます。

1 つのチェックアウト サービスの量は次のとおりです。リクエストごとに 600 バイトのログ行を書き、毎秒 50 リクエストを処理します。

```text
bytes_per_day = line_bytes x requests_per_second x seconds_per_day
              = 600 x 50 x 86,400
              = 2,592,000,000 bytes
              = 2.59 GB per day

30_day_retention = 2.59 GB x 30 = 77.8 GB

debug_lines_removed (90 percent of lines):
              2.59 GB x 0.10 = 0.259 GB per day
              0.259 GB x 30 = 7.8 GB over 30 days
```

そのブロックから 2 つの数字が出ます。すべてを 30 日保持すると、リクエストごとに 1 行出すサービスで 77.8 GB を保存します。デバッグ出力である 90 パーセントの行をフィルタすると 7.8 GB が残り、運用担当者が実際に読むエラー行は残ります。

収集は、その判断を強制する場所です。仮想マシンとサーバーに導入された Azure Monitor エージェントは、データ収集ルールに従ってログとメトリックを集めます。そのためカウンターとパスは、各ホストの習慣ではなくレビュー済みの設定になります。CloudWatch エージェントは EC2 フリートで同じ役割を果たし、エージェント設定は他のインフラストラクチャと一緒にバージョン管理されます。

## トレースはコンテキストの分しか良くならない

サービス境界で止まるトレースは、半端なトレース 2 つです。トレース ID はリクエスト ヘッダーで運ぶ必要があり、これがコンテキスト伝播の意味です。メッセージ キューで出る呼び出しでは、メッセージ属性にも ID が必要です。ID が欠けると、決済スパンは別のトレースに落ち、9 秒はマップから消えます。

X-Ray はローカル デーモンで転送を扱います。クライアント SDK は UDP で待ち受けるプロセスに JSON セグメント文書を送り、デーモンはセグメントをキューにためてからバッチでアップロードします。デーモンは Linux、Windows、macOS という 3 つの OS で動き、一部のマネージド プラットフォームに同梱されるため、そこでのトレースはコード変更ではなく設定変更で済みます。

サンプリングは問題の後半です。すべてのリクエストのすべてのスパンを記録するのは高価で、サンプリングの判断には結果が伴います。エッジのサンプラーはリクエストが失敗するかを知る前に決めるので、1 パーセントのサンプルは遅い購入をほぼすべて失います。リクエストが終わるまで待つサンプラーは、すべてのエラーと成功の一部を残せます。規則が文書化されていればどちらの設計も機能します。最悪の結果は、完全なトレースがあると信じるチームです。

## アラートには人、ルール、最初の一歩が要る

アラートは、誰かが行動するという約束です。その約束には 4 つの部分があります。条件、重大度、所有者、そして最初の診断手順です。CloudWatch アラームはメトリックを定義したしきい値と比較し、Azure Monitor アラートはアクション グループ経由でルーティングし、メトリックの通常のパターンに適応する動的なしきい値を使えます。Grafana のアラートは PagerDuty、Slack、メールなどの通知先へ通知を送ります。Prometheus はサーバーが評価するアラート ルールを加え、Alertmanager がグループ化と配信を担います。

トリアージは、アラートが発火してから最初の修正までの作業です。何を開き、何を比較し、いつエスカレーションするかです。

:::exam-lens まずシグナル、次にパイプラインの段階

ここでの区別は、シグナルと、それを扱うパイプラインの段階の間のものです。運用担当者が答える必要のある質問から決めます。時間に沿った件数はしきい値付きのメトリック、特定の 1 リクエストはログ、サービスをまたぐ経路はトレースです。次に要件を段階に置きます。収集、保存、あるいはルールとルートによるアラートです。よくある誤りは、計装ライブラリがデータを保存し可視化すると答えることです。OpenTelemetry はバックエンドではないと述べています。2 つ目の誤りは、指定した人が数分以内に通知を受け取るという要件に対して、保持期間の延長を提案することです。

:::

:::warning 誰も開いていなかったダッシュボード

Brightwell のレイテンシ グラフは午前中ずっと正しく、誰も見ていませんでした。ダッシュボードは、何が重要かについての意見を記録します。アラートは、人が行動するという約束を記録し、約束には名前が必要です。ルールを有効にする前に、しきい値、所有者、最初の診断手順を書き、所有者のないルールは削除します。日常的な値をすべてページングするチームはページを無視し始め、次の本当の 9 秒のチェックアウトはノイズに埋もれます。

:::

## 09:00 の発売に戻る

遅い購入のトレースは、9 秒のうち 8.2 秒を決済呼び出しの中に置きました。09:03 のログ行は接続プールのタイムアウトを名指しし、メトリックは 09:02 からプールが飽和していたことを示しました。3 つのシグナル、1 つのインシデント、そしてどのダッシュボードが正しいかを争わないレビューです。

続いた変更は小さなものでした。決済チームが所有するプール飽和のアラート、エージェントでのデバッグ行のフィルタ、90 日保持のエラー行、失敗したチェックアウトをすべて残すサンプリング規則です。どれも発売を速くしませんでした。すべてが、次の発売を答えのある質問に変えました。
