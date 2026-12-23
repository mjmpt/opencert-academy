---
id: cka-l-5.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.3]
lang: ja
title: "metricsとtopによるresource使用量の監視"
summary: "metrics server、kubectl top、describeの割り当て済みresource情報でnodeとpodの使用量を監視します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
    title: "Resource metrics pipeline (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["working set", "average core usage"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/
    title: "kubectl top pod (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--containers", "--sort-by"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource Management for Pods and Containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["resource request", "kube-scheduler"]
---

:::brief レポートの待ち行列が増えているのに、ノードの平均使用量は低い
月次締めの処理中にレポートの完了件数が減り、Pod が一つ再起動しました。チケットに添付されたクラスタ全体の平均値は数時間前のものです。影響を受けた Pod の現在の使用量と各コンテナの要求量、上限を確認し、次に調べるべき箇所を見極めます。
:::

## Metrics API が返す値を読む

Metrics Server は kubelet からリソース使用量を収集し、Metrics API を公開します。`kubectl top` はその API を参照します。リソース指標を用いるよう設定した HorizontalPodAutoscaler もこの経路を使います。Kubernetes API が Pod を返していても、Metrics API が利用できない場合があります。[リソースメトリクスの収集経路](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/)で収集元と経路を確認します。

CPU は計測期間の平均使用量です。350m は 0.35 コア分を意味し、要求量が 1 コアの場合にだけ要求量の 35% に相当します。短時間だけ集中して処理する Pod は、ピーク後に見ると使用量が低く見えます。時刻と計測期間を確認し、症状が出た時間帯と対応づけます。

メモリは収集時点におけるワーキングセットの推定値です。一部のキャッシュを含むことがあり、アプリケーションのヒープ使用量やホスト側のプロセス一覧の値とは一致しない場合があります。再起動後の値から直前のプロセスの使用量を再現することはできません。前回の終了理由と監視履歴を確認します。待ち行列や応答時間、スロットリング履歴の確認には別の指標が必要です。

## 稼働中のレポート Pod の要求量と上限を照合する

[Kubernetes の `kubectl top pod` の例](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/#examples)をチケットの名前空間と Pod 名に合わせます。LimitRange などの admission 処理で設定が補われることがあるため、実際に作成された Pod の仕様も記録します。

```bash
kubectl top node
kubectl -n reports top pod --sort-by=cpu
kubectl -n reports top pod report-worker-6f7d --containers
kubectl -n reports get pod report-worker-6f7d -o yaml
kubectl -n reports describe pod report-worker-6f7d
```

コンテナの CPU 使用量が 600m、要求量が 200m なら、その測定値は要求量の 3 倍です。ノードの余剰 CPU を使っている可能性があります。上限が 800m のとき、600m という一回の観測だけではスロットリングの有無を判定できません。負荷が高い時間帯のスロットリング指標と応答時間を調べます。スケジューラは Pod の要求量とノードの割り当て可能量、配置制約を使います。

ワーキングセットが 450 MiB、メモリ上限が 512 MiB でも、再起動時点の消費量は分かりません。直前の終了理由が `OOMKilled` だったかを確認し、ノードのメモリ状態と照合します。アプリケーションの異常終了や liveness プローブの失敗も再起動につながります。原因を絞ってから設定を直します。要求量を増やす場合は、置き換えられた Pod を配置できるノードがあるかも確認します。

## Metrics API が応答しない場合を調べる

すべてのノードと名前空間で取得に失敗する場合と、起動直後の Pod 一つだけが返らない場合を区別します。複数の長時間稼働中の Pod に値がないとき、集約 API を使うクラスタでは `APIService` の状態を確認します。コンポーネント名や名前空間はクラスタの構成から確かめます。

```bash
kubectl get apiservice v1beta1.metrics.k8s.io
kubectl describe apiservice v1beta1.metrics.k8s.io
kubectl get --raw='/apis/metrics.k8s.io/v1beta1/namespaces/reports/pods'
```

APIService が見つからなければ、Metrics Server が未導入の可能性があります。登録済みで利用不可なら、背後の Service と Pod の到達性、Ready 状態、設定を確認します。特定ノードだけ計測できない場合は Metrics Server の収集エラーを読み、正常なノードと kubelet の接続先や認証設定を比較します。raw 応答に含まれる時刻と計測期間も照合します。応答に Pod がない場合と、その Pod が低い値を報告した場合は区別します。権限エラーなら、調査に使ったアカウントから API を参照できるかを確認します。

## 実際に問題が起きた負荷で再確認する

承認されたステージング負荷を再現するか、本番で同じ種類の処理をした時間帯の記録を確認します。処理件数、応答時間、待ち時間、CPU、メモリ、終了理由を同じ時刻範囲で比較します。修復後の CPU 増加は、処理できる件数が増えた結果かもしれません。サイドカーも必要に応じて測定し、エラー率や処理件数に照らします。要求量を変えた場合は再配置を、上限を変えた場合は再起動と処理完了を確認して結果を記録します。

:::exam-lens 使用量、要求量、上限を照合する
必要な粒度で使用量を読みます。値が取れない場合は Metrics API の到達性を確認します。Pod の状態とワークロードの結果を使って、数字が何を示すか判断します。
:::
