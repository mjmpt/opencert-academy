---
id: ckad-l-1.2b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.2
lang: ja
title: 有限なバッチ実行とノード配置の選択
summary: 有限な処理とノードエージェントは、それぞれ異なる形態です。具体的な Kubernetes ワークロードにこのパターンを適用し、実行時の動作を確認します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A Deployment manages a set of Pods
- url: https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A DaemonSet ensures that all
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
あるオンライン小売業者には、毎晩の在庫照合作業と、ノード単位のセキュリティセンサーがあります。最初の処理は完了して結果を報告する必要があります。2つ目は、新たに追加された対象ノードにも配置される必要があります。以前の設計では、両方に Deployment を使っていたため、レポート用の Pod が稼働し続け、テイントされたインフラストラクチャノードにはセンサーが配置されませんでした。
:::

## 知っておくべきこと

### 有限な処理には完了条件がある

Job は、完了する必要のある処理を実行するために、1つ以上の Pod を作成します。ステータスには要求された完了数に対する進捗が記録され、再試行の設定によって Pod が失敗した場合の動作が決まります。Job はサービス用のコントローラーではありません。処理が完了すると、リクエストを受け取れるように成功した Pod を稼働させ続けることはありません。このライフサイクルは、範囲の定まった入力を読み、結果を書き込み、終了する照合作業に適しています。

CronJob は、ジョブテンプレートから Job を作成するスケジュールコントローラーです。作成された各 Job は、それぞれ独自の ID とステータスを持ちます。CronJob のテンプレートを編集すると、今後作成される Job に変更が反映されます。既存の Job は、すでに受け取った仕様で処理を続けます。この分離は、インシデント対応時に役立ちます。不適切なコマンドがすでに起動している場合、親リソースを修正すれば以後の不適切な実行は防げますが、実行中の子リソースには遡って変更が適用されません。

CronJob の同時実行ポリシーは、その CronJob が作成する Job 間の重複に対応します。`Allow` は並行実行を許可し、`Forbid` は前の実行がまだアクティブな間の新しい実行をスキップし、`Replace` はアクティブな Job を新しくスケジュールされた Job に置き換えます。これらの選択肢によって、アプリケーションレベルでの厳密に1回の実行が実現するわけではありません。手動で作成した Job、外部からの再試行、部分的な書き込みによって、副作用が重複する可能性は残ります。照合作業では、再実行しても安全になるよう、安定したレコードキー、トランザクション、またはチェックポイントを使用します。

Job の再試行ポリシーは、処理内容に合わせる必要があります。一時的なネットワーク障害なら再試行が有効な場合があります。安全に再開できる地点がないまま部分的な変更を確定するコマンドを再試行すると、被害が拡大する可能性があります。再試行回数を増やす前に、Pod の終了理由とアプリケーションの出力を確認してください。Job の成功条件は、Kubernetes が設定された完了基準を満たしたと認識したことを示します。下流のレコードが個別に監査されたことを意味するものではありません。

### ノードエージェントは対象ノードに追従する

DaemonSet は、スケジューリングルールに一致する各ノード上で Pod を維持します。ノード単位の監視が、新たに追加された対象ノードにも追従する必要があるため、小売業者のセキュリティセンサーには適しています。対象となるノードの集合に応じて、目標 Pod 数が変化します。Deployment のように固定レプリカ数を使用しません。

対象となるかどうかは、ラベル、アフィニティ、テイント、許容設定、リソース適合性によって決まります。node selector を使うと、センサーが特定のワーカークラスに対応していることを指定できます。toleration は一致するテイントがあってもスケジューリングを許可しますが、それだけで Pod をそのノードに引き寄せることはありません。テイントがあり、一致する toleration がないノードは、意図的に対象外のままにできます。後任の運用担当者が台数を合わせるためだけに配置範囲を広げないよう、対象外とする理由を記録してください。

DaemonSet の Pod にも、通常のコンテナヘルス要件とリソース要件があります。ノードの容量が不足していれば、必要な Pod が Pending のままになることがあります。実行中のコンテナでも、readiness チェックに失敗する可能性があります。そのため、desired、current、ready の各数を比較し、Pod とイベントを確認してください。クラスターの総ノード数は、対象ノード数の代わりにはなりません。

### 変更範囲と確認

CronJob の変更は、今後のスケジュール実行に影響します。DaemonSet のテンプレート変更は多くのノードに影響する可能性があるため、イメージ、設定、権限、リソース要求を変更する前に、ロールアウトの範囲を評価してください。センサーについては、対象ラベルを持つノードと、そのラベルが表す運用上の役割を確認します。オートスケーリングやプロビジョニングでノードが追加される場合、ラベルは一貫した方法で管理する必要があります。

小売業者のレポートとセンサーには、それぞれの役割に合った別個の ID、service account、権限、リソース宣言が必要です。バッチ処理には、在庫レコードの読み取りと書き込みが必要な場合があります。ノードセンサーには、データ収集のためのホストアクセスが必要な場合があります。広い権限を持つ単一の ID を共有すると、両方のワークロードの監査が難しくなり、どちらかのイメージが侵害された場合の影響も大きくなります。

業務上重要な効果を監視してください。照合作業では、入力数と出力数、または完了マーカーを比較します。センサーでは、対象ノードごとに最近のイベントが宛先へ送信されていることを確認します。オブジェクトの正常性は必要ですが、データ品質を証明するものではありません。ログでは、正常に処理対象がなかった場合と、たまたま終了コード 0 で終了した失敗を区別できるようにしてください。

次のスケジュール時刻を待たずに修正した CronJob を検証する必要がある場合は、手動実行が役立ちます。CronJob から別名の Job を作成する前に、自動実行がアクティブかどうか、処理を安全に再実行できるかを確認してください。CronJob の同時実行ポリシーは、独立して作成された Job を直列化しない場合があります。データベースロック、または冪等な処理が必要になることがあります。

## 実際の動作

承認済みのワーカーに `sensor=enabled` ラベルが付いており、一部のインフラストラクチャノードには、セキュリティチームがこのエージェントに許可していないテイントが付いているとします。以下の抜粋は、配置の意図を示しています。toleration は意図的に省略しています。そのため、変更責任者が具体的に承認済みの toleration を追加しない限り、センサーはテイントされたノードから除外されます。

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: host-sensor
  namespace: security
spec:
  selector:
    matchLabels:
      app: host-sensor
  template:
    metadata:
      labels:
        app: host-sensor
    spec:
      nodeSelector:
        sensor: enabled
      containers:
        - name: sensor
          image: registry.example.invalid/security/host-sensor:1.8
          resources:
            requests:
              cpu: 100m
              memory: 96Mi
```

レジストリのホスト名は例示用です。承認済みのイメージの場所に置き換える必要があります。オートスケールされたノードにも一貫してラベルが付くよう、プロビジョニングのワークフローを通じてラベルを適用してください。対象ノードと配置結果を確認します。

```bash
kubectl get nodes -l sensor=enabled
kubectl apply -f host-sensor.yaml
kubectl rollout status daemonset/host-sensor -n security
kubectl get daemonset host-sensor -n security
kubectl get pods -l app=host-sensor -n security -o wide
kubectl get events -n security --sort-by=.lastTimestamp
```

スケジュールされた照合作業では、範囲の定まったコマンドと、データ処理に合った同時実行ポリシーを持つ CronJob を作成します。この例ではプレースホルダーのイメージとコマンドを使っています。使用前に、保守されているイメージと実際のアプリケーション引数に置き換えてください。

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: inventory-reconcile
  namespace: batch
spec:
  schedule: "15 2 * * *"
  concurrencyPolicy: Forbid
  successfulJobsHistoryLimit: 3
  failedJobsHistoryLimit: 2
  jobTemplate:
    spec:
      backoffLimit: 2
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: reconcile
              image: registry.example.invalid/retail/reconcile:3.1
              command: ["/app/reconcile", "--mode", "nightly"]
```

cron 式は、クラスターの CronJob コントローラーによって、設定されているタイムゾーンの動作に従って解釈されます。意図した現地時刻で実行されるかどうかは、Kubernetes のバージョンとクラスター設定に照らして確認してください。`Forbid` は、この CronJob が作成した Job の重複を防ぎますが、アプリケーション側でも再試行を安全に処理する必要があります。履歴の上限は、診断用に保持する完了済みの子オブジェクト数を制限します。

適用後、親リソースと子リソースを別々に確認します。

```bash
kubectl get cronjob inventory-reconcile -n batch
kubectl get jobs -n batch --sort-by=.metadata.creationTimestamp
kubectl describe job -n batch
kubectl logs job/inventory-reconcile-<suffix> -n batch
```

一覧に表示された実際の Job 名を使用してください。完了条件を確認し、ログを調べ、アプリケーションデータ内の照合結果を検証します。次の実行時刻になっても Job がアクティブな場合は、同時実行ポリシーを変更する前に、その処理時間が想定内かどうかを判断してください。センサーが見つからない場合は、ワークロードの kind を変更するのではなく、ノードラベルと Pod イベントからスケジューリング理由を調べてください。

| 処理パターン | 適切なオブジェクト | 主な運用確認項目 |
|---|---|---|
| 今すぐ実行する、範囲の定まった処理 | Job | 完了条件、再試行、結果の検証 |
| 繰り返し実行する、範囲の定まった処理 | CronJob | スケジュール、重複ポリシー、子 Job の履歴 |
| 指定数で稼働する常時サービス | Deployment | ready レプリカ、ロールアウト、Service エンドポイント |
| ノード単位のエージェントを配置 | DaemonSet | 対象ノード集合、ready 数、配置イベント |

Deployment はバッチスケジューラーではありません。コマンドが終了すると、コントローラーは通常、Pod 数を目標値に戻そうとするため、スケジュールなしに処理が繰り返されることがあります。DaemonSet もバッチ実行には使いません。対象ノードごとに1つずつ配置するため、レポートが何度も実行される可能性があります。意図する動作を、適切な親リソースで表現してください。

```oca-lab
{
  "id": "ckad-1-2b-retail-reconcile-branch",
  "type": "branch",
  "title": "夜間の在庫照合をトリアージする",
  "prompt": "コントローラーの状態とノードの証拠を使って、安全な次の診断手順を選んでください。",
  "start": "job-review",
  "nodes": {
    "job-review": {
      "prompt": "`inventory-reconcile` CronJobは02:15にJobを作成しました。Podは `batch=enabled` ラベルと `maintenance=reserved:NoSchedule` テイントがあるノードでPendingです。tolerationは設定されていません。ワークロードを編集する前に、オペレーターは何を確認すべきですか？",
      "choices": [
        {
          "label": "すべての `NoSchedule` テイントにtolerationを追加し、利用可能な任意のノードでJobを実行できるようにする。",
          "verdict": "avoid",
          "outcome": "承認なしに配置範囲を広げる",
          "explain": "広範なtolerationを設定すると、メンテナンス用または別のワークロード用に意図的に予約されたノードへバッチ処理が配置される可能性があります。Pending状態は調査の根拠ですが、Jobのノードアクセスを広げる権限にはなりません。"
        },
        {
          "label": "Podのスケジューリングイベントを読み、変更前にノードのラベルとテイントをJobの承認済み配置要件と照合する。",
          "next": "job-result",
          "verdict": "best",
          "outcome": "スケジューリング制約を意図されたノードポリシーと関連付ける",
          "explain": "イベントは直近のスケジューリング理由を示し、ラベルとテイントは設定された境界を示します。対象とすべきノード群を確認すれば、実際の設定不備か、メンテナンスノードが意図的に除外されているのかを判別できます。"
        }
      ]
    },
    "job-result": {
      "prompt": "プラットフォーム所有者は、別の適格なバッチノードでJobを実行すべきだと確認しました。Jobは完了しましたが、在庫数は変わっていません。チケットを閉じる前に何をすべきですか？",
      "choices": [
        {
          "label": "Jobの条件とログを確認し、実行識別子を使って在庫システム内の照合結果を検証する。",
          "verdict": "best",
          "outcome": "コントローラーの完了と業務上の効果を別々に確認する",
          "explain": "JobのComplete条件は、Kubernetes上でコンテナが正常終了したことを示します。期待したレコードが変更されたことまでは証明しません。実行をアプリケーション出力および在庫データと照合してください。"
        },
        {
          "label": "ステータスがCompleteなので完了Jobを削除し、在庫照合が済んだと報告する。",
          "verdict": "avoid",
          "outcome": "アプリケーションの結果を未確認のままにし、有用な証拠を破棄する",
          "explain": "完了は意図した業務結果の証明ではありません。クリーンアップ前にログを調べて在庫状態を確認できるよう、子Jobを保持してください。"
        }
      ]
    }
  },
  "trademark": "Kubernetesの管理演習例です。KubernetesはThe Linux Foundationの商標です。OpenCert AcademyはThe Linux Foundationと提携または承認関係にありません。"
}
```

:::predict スケジュール済みの`inventory-reconcile` JobがPendingです。Podイベントには、一致するノードがないとあります。`batch=enabled`ラベルを持つ唯一のノードには`maintenance=reserved:NoSchedule`テイントがあり、Jobにはtolerationがありません。tolerationを変更する前に、何を確認すべきですか？
Podイベント、ノードラベル、メンテナンスポリシーを証拠として、予約済みノードがこのバッチワークロードの承認済み配置先かをプラットフォーム担当者に確認します。意図的に対象外なら、その境界を維持し、想定された対象ノード容量を探します。担当者がそのノードへの配置を承認した場合に限り、必要最小限のtoleration変更を行い、スケジューリングを確認します。Pending状態だけを根拠に広範なtolerationを追加すると、承認範囲外のノードでJobが実行されるおそれがあります。
:::

:::warning よくある落とし穴
- **終了するコマンドを Deployment のままにする。** Deployment は終了後にレプリカを復元しようとします。範囲の定まった処理は Job または CronJob に移してください。
- **`Forbid` が厳密に1回の実行を保証すると考える。** このポリシーが対象にするのは、その CronJob が作成した Job の重複だけです。書き込みを冪等にし、手動実行も考慮してください。
- **CronJob を変更すればアクティブな Job にも反映されると考える。** 既存の子リソースはそれぞれの仕様を保持します。運用上の判断を明示したうえで、子リソースを調査するか停止してください。
- **クラスター内のすべてのノードが DaemonSet の対象だと考える。** selector とテイントによって、配置対象が決まります。その対象ノードの集合を基準に数を比較してください。
- **レビューせずに toleration を追加して Pending 状態を解消する。** toleration によって、セキュリティセンサーの到達範囲が広がる可能性があります。そのノードクラスが承認済みか確認してください。
- **オブジェクトのステータスだけを確認し、業務データを確認しない。** Job が完了していても、照合結果が不完全な場合があります。出力を独立して検証してください。
:::

:::exam-lens 試験のポイント
- 1回限りか、定期的な有限実行かに基づいて Job と CronJob を選ぶ。
- アプリケーションレベルの厳密に1回の実行を前提とせず、同時実行ポリシーを解釈する。
- 対象ノードごとに1つの Pod を追従させる場合は DaemonSet を選ぶ。
- ラベル、テイント、toleration、容量、イベントを使って、DaemonSet の Pod が配置されない原因を調べる。
- 今後の CronJob テンプレートの変更と、すでに作成された Job を区別する。
:::

## まとめ

- Job は有限な処理を実行し、Job のステータスで完了を報告します。
- CronJob はスケジュールとテンプレートから Job を作成します。
- 同時実行ポリシーは、スケジュールされた子 Job の重複を制御しますが、あらゆる重複を防ぐものではありません。
- DaemonSet は固定レプリカ数ではなく、対象ノードに追従します。
- スケジューリングとコントローラーの状態を確認した後、ワークロードの実際の結果を検証してください。
