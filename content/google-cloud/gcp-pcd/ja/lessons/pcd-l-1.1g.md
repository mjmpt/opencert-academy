---
id: pcd-l-1.1g
exam: gcp-pcd
exam_version: English exam guide PDF, no version number or date printed
objective_ids:
- gcp-pcd-1.1
lang: ja
title: ジョブの実行時刻を決め、HTTP処理をキューに入れる
summary: 定期実行と個別の処理を区別し、Cloud Scheduler、Cloud Tasks、Cloud Runジョブを使い分けます。
origin: ai-draft
sources:
- url: https://cloud.google.com/scheduler/docs/overview
  title: Cloud Scheduler overview
  checked: 2026-12-19
  expect:
  - scheduled units of work
  - regular intervals
- url: https://cloud.google.com/tasks/docs/dual-overview
  title: Cloud Tasks overview
  checked: 2026-12-19
  expect:
  - Cloud Tasks
  - outside of your main application flow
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
写真マーケットプレイスでは、購入のたびに画像のサムネイル生成を依頼します。画像処理が遅く、同期的に処理する購入リクエストがタイムアウトすることがあります。経理チームは、毎晩決まった時刻に照合処理も実行する必要があります。プラットフォーム担当者は、リクエストごとの遅延処理と定期処理を分け、処理完了まで実行するコンピューティング方式を選ばなければなりません。
:::

## 押さえておくべきこと

### Cloud TasksでHTTPタスクを後から配信する

Cloud Tasksは、HTTPエンドポイントへのタスク配信を管理します。アプリケーションのメイン処理を待たせずに作業を後回しにし、配信速度を制御し、キューの設定に従って失敗したリクエストを再試行したい場合に便利です。送信側はタスクを作成したら利用者への応答を返せます。受信側のハンドラーは、再試行や重複配信に耐える必要があります。

個別のリクエストから遅延処理が発生し、特定のエンドポイントに届ける場合はCloud Tasksを使います。ハンドラーが重複を判定できるよう、一貫したタスクIDまたは業務IDを含めます。必要性と保護方法を確認せず、機密情報をペイロードに含めないでください。通常はレコードIDなど必要最小限の情報だけを渡し、ワーカーが許可されたIDで詳細を取得します。

Cloud TasksとPub/Subは用途が異なります。Cloud Tasksのキューでは、送信側が特定の宛先への配信時刻や配信速度を制御できます。Pub/Subはサブスクリプションへメッセージを配信し、イベントを複数のコンシューマーへ広げたり、独立したコンシューマーグループへ届けたりする用途に適しています。配信方式、順序要件、受信側の処理方法を基に選択します。

### Cloud Schedulerで定期的な処理を開始する

Cloud Schedulerは、設定したスケジュールに従って対象を起動します。定期メンテナンス、周期的な照合、決まった間隔でのワークフロー開始に使えます。設定に応じて起動リクエストが再試行されることがあるため、対象側は重複起動に安全でなければなりません。Schedulerは処理を始める役割を担い、重い処理そのものは実行しません。

SchedulerはHTTPエンドポイントや、サポートされているGoogle Cloudの対象を起動できます。非公開の対象には認証を設定し、Schedulerの呼び出し元IDに必要な起動権限を付与します。処理に時間がかかる場合は、すぐ応答するエンドポイントからジョブやワークフローへ引き渡します。短いタイムアウトのHTTPリクエストに長時間のバッチ処理を詰め込まないでください。

### Cloud Run jobsで有限の処理を完了させる

Cloud Run jobsは、開始して処理を行い、完了後に終了するタスク向けです。手動、スケジュール、またはワークフローから実行できます。データを分割できる場合、1回の実行で独立した複数タスクを並列に動かせます。タスク数、並列度、再試行回数、タイムアウトは、必要な処理量と依存先の容量に合わせて設定します。

タスクが再試行される可能性がある場合は、チェックポイントを使うか、処理を冪等にします。ワークロードが同時実行をサポートしていないなら、定期起動が前の実行と重ならないようにします。サービスやジョブが処理するまでキューで作業を保持する構成も可能です。短いHTTP処理にはリクエスト駆動型のCloud Runサービス、有限のバッチにはジョブ、継続的なバックグラウンド処理には要件に合うワーカープールやサブスクライバーを使います。

| サービス | 起動条件 | 処理方式 | 主な注意点 |
|---|---|---|---|
| Cloud Scheduler | 定期スケジュール | 対象を起動 | 重複起動と対象側の認証 |
| Cloud Tasks | アプリケーションがタスクを登録 | 遅延HTTPリクエスト | 再試行、重複排除、配信速度 |
| Cloud Run jobs | 手動、スケジュール、ワークフロー | 完了後に終了する有限のタスク | 分割方法、タイムアウト、タスクの再試行 |
| Pub/Sub | パブリッシャーがイベントを送信 | 複数配信先またはサブスクリプションで処理 | 再配信、確認応答、冪等性 |

## 実際の仕組み

購入処理の後、アプリケーションは注文記録を保存し、注文IDを含むCloud Tasksのタスクを作成します。認証されたタスクの宛先は注文を読み込み、サムネイルを生成して結果を記録します。宛先がタイムアウトした場合、Cloud Tasksが再試行することがあります。ワーカーは再度書き込む前に、サムネイル生成が完了済みかを確認します。

夜間の照合では、Cloud Schedulerがワークフローを起動し、そのワークフローがCloud Run ジョブを開始します。ジョブは日付ごとにレコードを分け、各結果を冪等に書き込みます。運用手順書では、ジョブの重複実行を防ぐか、同時実行時に各実行が処理対象の期間を確保する方法を定めます。日付の処理を完了とする前に、処理件数と失敗件数を報告します。

```text
Checkout API
  -> persist order
  -> enqueue task(order_id)
  -> return response

Cloud Tasks
  -> authenticated HTTP call to thumbnail service
  -> retry transient failures with bounded policy

Cloud Scheduler at night
  -> start reconciliation workflow
  -> execute Cloud Run job
  -> record checkpoint and result counts
```

タスクの重複配信とSchedulerの重複起動をテストします。対象の呼び出し元IDに必要な起動権限だけがあること、ワーカーの実行IDには必要なバケットとデータベースの権限だけがあることを確認します。キュー内の最古のタスクの経過時間、再試行回数、ジョブの実行時間、未完了の処理期間を監視します。

タスクの配信速度は、対象の実測処理能力を基に決めます。データベースが処理できる速度より速くキューからタスクを出すと、再試行やタイムアウトが増え、滞留が悪化することがあります。最大配信速度で依存先を保護できますが、処理完了までの時間は長くなります。処理の有効期間に合わせて再試行回数や保持期間を定めます。元の画像が削除された後の古いサムネイル生成タスクは破棄できても、財務照合のタスクには明示的な修復が必要な場合があります。

定期処理では、タイムゾーンと夏時間の扱いを運用手順書に明記します。現地の営業日ごとのスケジュールと、UTCで一定間隔のスケジュールは同じではありません。対象側はどの期間を処理したか記録し、他の期間に影響せず安全に再実行できるようにします。Schedulerの起動が業務処理の完了を意味すると考えず、起動漏れや重複実行を監視します。

:::warning よくある落とし穴
- **遅いバックグラウンド処理を利用者のリクエスト内で実行する。** キューに登録するかスケジュールし、応答を早く返します。
- **利用者の操作ごとに必要な永続キューとしてSchedulerを使う。** 遅延する個別タスクにはCloud Tasksを使います。
- **スケジュール対象は必ず一度だけ起動すると考える。** 起動が重複しても安全にします。
- **有限のバッチ処理に常にサービスを使う。** Cloud Run jobsを検討します。
- **容量が限られたデータベースにタスクを並列投入しすぎる。** 下流の処理能力に合わせて並列度を制限します。
- **キューの滞留や再試行を無視する。** 遅延と繰り返す失敗を監視します。
:::

:::exam-lens 試験で問われる観点
- Cloud Scheduler、Cloud Tasks、Pub/Sub、Cloud Run jobsの役割を区別する。
- 定期処理、遅延タスク、イベント配信、有限処理に合うサービスを選ぶ。
- 呼び出し元IDと実行時IDを分け、認証が必要な対象を構成する。
- 再試行される起動に対して冪等なハンドラーを設計する。
- 並列度を制限し、完了状況と滞留を監視する。
:::

:::predict スケジュール済みレポートが遅れることがあり、緊急の顧客refreshが重複することもあります。Schedulerログはdispatch成功を示し、対象endpointは断続的な503を返します。リスクを抑えて原因を区別する証拠と次の管理作業は何ですか？
dispatchログが示すのはSchedulerが対象リクエストを開始したことだけです。refresh業務IDをCloud Tasksの配信試行とworker完了記録に照合し、reconciliation jobの所要時間と重複実行を確認します。503の間はrefreshを冪等にし再試行を制限します。夜間scheduleは有限のreconciliation開始に使い、期間ごとの完了記録を持つCloud Run jobで処理します。
:::

```oca-lab
{
  "id": "gcppcd-scheduled-work-branch",
  "type": "branch",
  "title": "遅延処理とスケジュール処理を切り分ける",
  "prompt": "夜間レポートが遅れ、顧客refreshが重複します。Schedulerはdispatch成功を報告し、対象は断続的な503を返しています。",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "管理者が最初に調べるべきことは何ですか？",
      "choices": [
        {
          "label": "直ちに再試行数を増やし、レポートworkerを増やす。",
          "verdict": "avoid",
          "outcome": "対象が失敗中に負荷を増やす可能性があります。",
          "explain": "断続的な503だけでは過負荷、重複配信、job時間のどれが原因か分かりません。"
        },
        {
          "label": "refresh業務IDをtask配信試行とworker完了に照合し、レポートjobの所要時間と重複を調べる。",
          "next": "mitigation",
          "verdict": "best",
          "outcome": "配信、重複処理、バッチ遅延を記録で区別できます。",
          "explain": "Schedulerのdispatch成功は作業完了を示しません。再試行や同時実行設定を変える前に相関を取り、障害境界を特定します。"
        }
      ]
    },
    "mitigation": {
      "prompt": "503後にtaskが再配信され、夜間reconciliationは有限処理と分かりました。安全なサービス設計は何ですか？",
      "choices": [
        {
          "label": "refreshを冪等にして再試行を制限し、scheduleからCloud Run jobを開始して期間ごとの完了を記録する。",
          "verdict": "best",
          "outcome": "再配信を安全に収束させ、レポート完了を観測できます。",
          "explain": "Cloud Tasksは遅延HTTP処理に、Cloud Run jobは定期scheduleで開始する有限処理に適します。"
        },
        {
          "label": "短いScheduler HTTPリクエスト内で全reconciliationを行い、dispatch成功を完了として扱う。",
          "verdict": "avoid",
          "outcome": "長い処理はtimeoutし、dispatch成功でも追跡不能になり得ます。",
          "explain": "対象は実際の完了を報告する必要があり、有限バッチを短いリクエストの継続に依存させるべきではありません。"
        }
      ]
    }
  }
}
```

## ケースの証拠と解決

定期起動、遅延task配信、有限実行を分けます。Cloud Schedulerはscheduleでtargetを呼び出し、Cloud Tasksは再試行制御付きで後からHTTP taskを配信します。Cloud Run jobsは完了まで実行する有限処理に適します。dispatch成功ログはレポート完了を示しません。workerには観測可能な完了記録と再試行安全性が必要です。

重複refreshは呼び出し元の再試行、task再配信、scheduleの二重実行で起きた可能性があります。安定した業務リクエストIDをtask名と実行記録に照合します。refreshを冪等にし、再試行を制限して、尽きた試行を監視します。503中に再試行を増やすと過負荷を悪化させるため避けます。定期レポートではtimezoneと実行時間の重なりを確認します。時間要件に合わせてtriggerを選び、観測された障害に合わせて処理と冪等性を設計します。

## まとめ

- Cloud Schedulerは定期処理を開始し、長時間のバッチ自体は実行しません。
- Cloud Tasksはキューの制御を使って、遅延HTTPタスクを配信します。
- Cloud Run jobsは有限の処理を完了まで実行します。
- Pub/Subはイベント配信と独立したサブスクリプションに適しています。
- 再試行や重複した起動に耐える冪等な処理が必要です。
