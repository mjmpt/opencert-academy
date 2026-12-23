---
id: cka-l-5.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: ja
title: "Clusterとnodeのtroubleshooting: conditionとevent"
summary: "describe出力とeventからnode NotReady condition、kubelet障害、cluster healthを診断します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl describe node kube-worker-1"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/
    title: "Node Status (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["SchedulingDisabled", "node.kubernetes.io/unreachable"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/
    title: "Leases (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-node-lease", "spec.renewTime"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/overview/working-with-objects/field-selectors/
    title: "Field Selectors (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["spec.nodeName", "involvedObject.name"]
---

:::brief ロールアウト中にワーカーからの報告が止まった
報告用アプリケーションの新しいレプリカが起動しません。監視では `worker-east-2` が NotReady ですが、ほかのノードは稼働し、`kubectl` は Node を取得できます。再起動を行う前に、最後のハートビート、ワークロードへの影響と、調査すべき箇所を示す証拠を集めます。
:::

## 報告が途絶えた場合と、異常を報告している場合を区別する

最初に接続中の context と Node 名を確認します。同じ環境の正常なノードを比較対象として選びます。API 全体が応答しない場合は接続先やコントロールプレーンを先に確認します。止まったノードが一台だけか、同じ条件のノードに広がっているかも観察します。

[Node の状態](https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/)を参考に、概要の STATUS より詳細な `Ready` 条件を読みます。`True` はノードが正常に Pod を受け入れられる状態を示し、`False` はノードが異常を報告した状態です。`Unknown` は、コントロールプレーンへ適時にハートビートが届かない場合に現れます。理由、メッセージ、遷移時刻を比較します。kubelet が動かない場合と、ノードから API サーバーへの経路が切れている場合は、どちらもハートビートが止まる可能性があります。

[`kube-node-lease` 名前空間の Lease](https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/#node-heartbeats)は kubelet が `spec.renewTime` にハートビートを記録するオブジェクトです。正常なワーカーの更新時刻と比べ、間隔を空けて再度確認します。更新されていても、ランタイムが正常に Pod を起動できるとは限りません。Lease が更新されていて `Ready=False` の場合は、理由とメッセージに出る障害を追います。

`SchedulingDisabled` は `spec.unschedulable` を表す表示です。`Ready=True` と同時に表示されることがあります。taint は別に確認します。コントロールプレーンが `Ready=Unknown` で `node.kubernetes.io/unreachable`、`Ready=False` で `node.kubernetes.io/not-ready` を付ける場合があります。配置や退避への影響は taint の effect と Pod の toleration によります。`DiskPressure` などがあれば該当リソースも測定します。

## ワーカーを指定して障害の範囲を確認する

[Kubernetes のワーカー診断例](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/#example-debugging-a-downunreachable-node)では Node 一覧と詳細を確認します。このチケットでは Lease と配置された Pod の一覧も読み取ります。

```bash
kubectl config current-context
kubectl get nodes -o wide
kubectl describe node worker-east-2
kubectl -n kube-node-lease get lease worker-east-2 -o jsonpath='{.spec.renewTime}{"\n"}'
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

Node の `describe` から条件、taint、割り当て可能量とイベントが分かります。フィールドセレクターの結果は指定ノードに割り当て済みの Pod です。まだノードが決まっていない Pending Pod は、Pod のイベントから配置できない理由を確認します。要求量、ノードセレクターやアフィニティ、toleration、ボリュームの制約も比較します。置き換えられた Pod は所有者と Ready 状態から識別します。

到達不能なノードでは API に保存された状態と実際の稼働状況が食い違うことがあります。永続ストレージや同時に一つの書き手だけを許すワークロードへの強制処置は、古いインスタンスの状況を確認してから検討します。Node 条件の遷移、Lease の最終更新、監視の通知は異なる時刻です。それぞれを残すと障害が観測された順序を復元できます。

:::warning 再起動前に証拠を保存する
承認済みのノードで kubelet を再起動する場合、先に条件、ハートビート、関連時刻のログを記録します。systemd 管理下ではノードの journal と unit 設定を確認します。
:::

## ノードとワークロードの復旧を確認する

Lease が再び更新され、元の異常メッセージが消えて `Ready=True` が続くことを確かめます。メンテナンスで cordon した場合は、作業計画に従い解除します。元のノードと比較対象を再確認し、範囲が広がっていないか調べます。次にコントローラーが代替 Pod を配置して Ready にできるか確認します。Service を利用する場合は対象のエンドポイントとクライアントからの応答を検証します。Lease だけが復旧して Pod が依然起動しない場合は、Pod イベントに沿ってランタイムや CNI を確認します。

:::exam-lens 症状が現れた箇所の証拠を追う
Node 条件と Lease を比較し、報告が途絶えたノードと異常を報告するノードを区別します。Pod の配置、Ready 状態と元の要求で、ワークロードへの影響と復旧を確認します。
:::
