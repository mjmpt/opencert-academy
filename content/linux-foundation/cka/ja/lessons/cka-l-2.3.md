---
id: cka-l-2.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.3]
lang: ja
title: "HorizontalPodAutoscalerによるworkload autoscaling"
summary: "Deployment向けにHorizontalPodAutoscalerのターゲット、メトリクス、スケーリング挙動を設定します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/
    title: "Horizontal Pod Autoscaling (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["missing metrics", "stabilizationWindowSeconds"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/
    title: "HorizontalPodAutoscaler walkthrough (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["php-apache", "metrics-server"]
---

:::brief パフォーマンスチケット: レポート急増時に Web ワーカーをスケールする
社内レポートサイトが `stage` の Deployment として稼働しています。チームは CPU 使用率に基づき 2 から 6 レプリカでスケールしたいと考えています。新しいオートスケーラーは CPU ターゲットを unknown と表示しています。メトリクスパイプライン障害か、ワークロードの request 漏れかを特定し、負荷の上下に伴う挙動を検証します。変更チケットにはターゲット、実レプリカ数、Pending Pod の理由が必要です。
:::

## メトリクスからレプリカ数までの controller 動作を追う

HorizontalPodAutoscaler (HPA) は scale インターフェース経由でワークロードの期待レプリカ数を更新します。Deployment は引き続き ReplicaSet を所有し、scheduler が Pod を配置します。HPA は既存 Pod にメモリや CPU を追加しません。オートスケーラーがレプリカ増加を要求してもクラスタに空き容量がなければ、オートスケーラーが正常でも新しい Pod の一部が Pending のまま残り得ます。

CPU 使用率では、controller が CPU 使用量とコンテナの CPU request を比較します。`400m` を要求して `200m` 使用している Pod は使用率 50% です。ここで分母になるのは request であり、limit は別の制約です。関連コンテナに CPU request がないと、その Pod の使用率は未定義になります。サイドカーを含め、Pod CPU メトリクスに含まれる全コンテナを確認します。このリソース使用率の例には動作する Metrics API も必要で、カスタムや外部メトリクスには別の API とアダプターが必要です。

| 症状 | 最初に読むもの | 区別できること |
|---|---|---|
| 現在の CPU メトリクスが unknown | `kubectl describe hpa` と `kubectl top pods` | メトリクス収集障害か、リソース request の設定漏れか |
| 期待数が Ready 数より多い | Deployment と Pod のイベント | スケール推奨の成功か、スケジューリングまたは起動失敗か |
| レプリカ数が上限に張り付く | HPA 条件と実負荷 | レプリカ上限到達か、メトリクス取得不能か |
| 負荷低下後にすぐ縮小しない | HPA の behavior と直近の推奨値 | stabilization 期間か、スケール操作の失敗か |

## 別のスケール範囲で公式 HPA マニフェストを使う

Kubernetes の [HPA ウォークスルー](https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/#autoscaling-on-multiple-metrics-and-custom-metrics)には `php-apache` 向けの `autoscaling/v2` 例があります。下の応用例は `report-web` というサンドボックス Deployment、目標 60%、2 から 6 レプリカを使います。先に `stage` に同名 Deployment を用意し、Pod テンプレートへ CPU request を設定し、Resource Metrics API の動作を確認してください。このマニフェストは HPA だけを作成し、ターゲット Deployment は作成しません。

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: report-web
  namespace: stage
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: report-web
  minReplicas: 2
  maxReplicas: 6
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 180
```

このチケットでは安定化ウィンドウを明示しています。スケールダウン時、controller は最新の低い推奨値を即採用するのではなく直近の推奨値を考慮します。これにより不要な Pod 入れ替えを起こさず次のバーストを吸収できます。レプリカ範囲と安定化ウィンドウは別リスクに対処しており、範囲は総数を制限し、ウィンドウは短いメトリクス低下の影響を抑えます。

基本の推定式は現在の数に現在値と目標値の比を掛けて切り上げます。3 つの Ready レプリカが平均 90% 使用で目標 60% なら、理想的な推奨値は `ceil(3 × 90 / 60)` で 5 です。この計算では全 Pod の有効メトリクスがあり他制約がない前提です。実際の controller は許容誤差、Pod readiness、欠損メトリクス、レプリカ境界、スケーリングポリシーに応じて結果を調整します。複数メトリクスでは個別に評価して通常は最大の推奨値を採用し、あるメトリクスが失敗して残りも縮小推奨のみなら縮小をスキップすることがあります。

## オートスケーラーを変更する前に証拠を選ぶ

```oca-lab
{
  "id": "cka-l-2-3-hpa-evidence",
  "type": "branch",
  "title": "unknown になった CPU 使用率ターゲットを診断する",
  "prompt": "レポートサイトの HPA が CPU 使用率を unknown と表示しています。次の確認を選び結果を辿ってください。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "HPA が現在の CPU 使用率を計算できません。データ収集障害とワークロード設定誤りを分ける証拠はどれですか。",
      "choices": [
        {"label": "Pod メトリクスを確認し HPA を describe する", "next": "request", "verdict": "best", "outcome": "Pod の CPU 計測値は取得できています", "explain": "HPA イベントがプロキシサイドカーの CPU request 漏れを報告しています。"},
        {"label": "最大レプリカ数を引き上げる", "verdict": "avoid", "outcome": "CPU 使用率は unknown のままです", "explain": "上限を変えても不足している CPU request やメトリクスは補えません。"}
      ]
    },
    "request": {
      "prompt": "チケットに示された適用済み Pod ではサイドカーに CPU request がありません。チームはどの変更を検証すべきですか。",
      "choices": [
        {"label": "テンプレートに計測済みの CPU request を設定し新 Pod を確認する", "verdict": "best", "outcome": "オートスケーラーが CPU 使用率を評価できるようになりました", "explain": "代替 Pod が Ready になりメトリクスが届いたら、HPA の計測率と期待レプリカ数を確認します。"},
        {"label": "テンプレートは変えず Deployment の可用性だけを監視する", "verdict": "avoid", "outcome": "Ready Pod があっても分母が未定義のままです", "explain": "可用性だけでは要求した使用率メトリクスが定義されていることになりません。"}
      ]
    }
  }
}
```

## スケール判断を検証し容量を確認する

サンドボックスでマニフェストを `report-hpa.yaml` として保存し、適用して HPA のスケール対象を確認し、Deployment のセレクターで Pod を確認します。`kubectl top` には metrics API が必要です。計測値が見えることは API が Pod CPU データを返せる証拠になりますが、HPA が request 値から使用率ターゲットを計算できることまでは示しません。

```bash
kubectl apply -f report-hpa.yaml
kubectl -n stage get hpa report-web
kubectl -n stage describe hpa report-web
kubectl -n stage top pods
kubectl -n stage get deployment report-web
```

Deployment の現在レプリカ数が増えても期待 Pod が Ready にならない場合は、ReplicaSet と Pod 条件を見ます。CPU やメモリの request、taint、配置要件がすべてスケジューリングに影響し得ます。オートスケーリング閾値を変える前にスケジューリングイベントを確認します。負荷が下がったら設定済み安定化ウィンドウを考慮します。単一スナップショットは変化途中かもしれないため、負荷、使用率、期待レプリカ数、Ready レプリカ数の時系列を残します。

デプロイツールが Deployment マニフェストを管理している場合は `replicas` フィールドの変更を調整します。固定の `replicas` を再適用すると自動スケーリングと競合します。Kubernetes ウォークスルーでは HPA 併用時にそのフィールドを削除する方法を説明しています。適用方式を評価し結果の容量を確認してください。レプリカ数を増やすためだけにリソース request を削ってはいけません。request はスケジューラ配置と使用率計算の両方に必要です。

## 2 つの観測ウィンドウで HPA イベントを追跡する

負荷テスト前に開始レプリカ数、実 Pod のリソース request、HPA ターゲットを記録します。承認済みサンドボックスで制御された負荷テストだけを実行し、トラフィック量と HPA 計測使用率を記録します。公式式で推奨値を推定して controller の期待レプリカ数と比較し、制限がかかっていればどの条件や behavior ルールが制約したか確認します。生の推奨値は有用ですが実際の controller 判断に取って代わるものではありません。

負荷低下時は 2 つ目の観測ウィンドウを見ます。ピーク直後の短い休止では新推奨値が 2 でも、3 分の安定化ウィンドウ中は直近の高い推奨値が残ります。期間経過後に再確認します。負荷が戻れば縮小を見られない場合もありますが、これは次のバースト時の頻繁な入れ替えを防ぐ挙動です。

scale ターゲットが報告する数と実際に応答可能な Pod 数を分けて記録します。現在数が 3 から 5 に増えたのに可用 Pod が 3 つだけなら、残り 2 Pod のイベントから次の確認を決めます。クォータ超過なら Pod 作成が止まり、スケジューリング失敗なら Pending に残り、起動遅延なら unready のままです。それぞれ別層のため、HPA ターゲット変更だけでは 3 つすべてを解決できません。

CPU データがないときに推測でメモリメトリクスを追加しないでください。まず目的のサービス指標を確認し、選択シグナルのメトリクス取得と分母となる request を確かめます。メトリクスを変更したら別の負荷パターンと比べるのではなく、同じ計画観測を繰り返します。

:::exam-lens スケーリング判断と実際のサービス容量を切り分ける
`scaleTargetRef`、メトリクス種別、ターゲット、上限、イベントを確認します。期待通りに期待数が変わることを確認し、その後 Pod が Ready になりテストトラフィックを処理できることを確認します。
:::
