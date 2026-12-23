---
id: cka-l-2.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: ja
title: "配置制御のためのaffinity、anti-affinity、taint"
summary: "nodeSelector、affinityルール、Pod anti-affinity、taintとtolerationでschedulingを制御します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
    title: "Assigning Pods to Nodes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["requiredDuringSchedulingIgnoredDuringExecution", "topologyKey"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/
    title: "Taints and Tolerations (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["NoSchedule", "NoExecute", "tolerationSeconds"]
---

:::brief スケジューリングチケット: バッチ処理用に高速ストレージノードを予約する
クラスタには 2 つのワーカープールがあります。片方には高負荷のレポート索引作成ジョブ向けに承認されたローカル SSD 層があります。汎用プールは他ワークロードを処理し続ける必要があります。チームは SSD ノードにラベルを付け、無関係な配置を避けるため taint を付けました。最初のジョブ Pod はラベル要件だけがあって一致する toleration がないため Pending のままです。変更チケットはノード選択を強制し、適格容量が尽きたときの挙動確認を求めています。
:::

## 適格性、優先度、反発を区別する

ノードラベルは属性を表します。`nodeSelector` は指定された全ラベルを持つノードを必須にします。必須の nodeAffinity は matchExpressions でより複雑なルールを表せます。優先 affinity は適格ノードのスコアに影響しますが、一致ノードへの配置を保証しません。特定ディスク層が必須なら必須条件を使い、最適化に過ぎないなら優先条件を使って不一致ノードへの配置も計画します。

ノードの taint は toleration を持たない Pod を反発させます。toleration は適格な Pod に対してその障壁を取り除くだけで、taint 付きノードへ引き寄せるわけではありません。専用プールを必ず使うワークロードには、そのプールを選ぶルールと taint に対する toleration の両方が必要です。toleration だけがあって配置ルールがないワークロードは、taint のないノードでも動けます。この違いは両プールに空きがあるときに明確に現れます。

| 要件 | 制御 | 対象が利用不能な場合の結果 |
|---|---|---|
| ノード上のラベルを必須にする | `nodeSelector` または必須 `nodeAffinity` | 条件を満たすノードが現れるまで Pod は未スケジュールのまま |
| より高速または近いノードを優先する | 優先 `nodeAffinity` | scheduler は別の適格ノードを選べる |
| 競合するワークロードを離す | 必要な topology を持つ Pod anti-affinity | 一致する全 topology が埋まると必須制約により配置できない |
| 無関係な配置を退ける | taint と狭い範囲の toleration | 一致する toleration がない Pod は `NoSchedule` ノードへ配置できない |

`IgnoredDuringExecution` は、ラベル変更によってスケジュール済みの稼働中 Pod が退避させられないことを意味しますが、他の退避機構まで無効化するわけではありません。`NoSchedule` taint は通常新規配置に影響します。`PreferNoSchedule` は緩やかな回避です。`NoExecute` は新規配置と配置済み Pod の両方に影響し得ます。一致する `NoExecute` toleration に `tolerationSeconds` を指定すると、taint が続く間どれだけ留まれるか決まります。共有ノードの taint を変える前に既存ワークロードへの影響を確認してください。

## 意図したプールで公式 affinity 例を再利用する

Kubernetes の [必須 node affinity サンプル](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#node-affinity)はラベルでノードを絞り込みます。[専用ノード例](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/#example-use-cases)は taint とラベルを組み合わせます。このサンドボックス応用例では、クラスタ所有者が適用済みの `storage-tier=fast-ssd` ラベルと `dedicated=reporting:NoSchedule` taint を使います。最初にノード設定を確認してください。この演習の一部として共有ノードにラベルや taint を付けず、承認済み `stage` namespace の使い捨て Pod で挙動をテストします。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-placement-check
  namespace: stage
  labels:
    app: report-placement-check
spec:
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: storage-tier
                operator: In
                values:
                  - fast-ssd
  tolerations:
    - key: dedicated
      operator: Equal
      value: reporting
      effect: NoSchedule
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "sleep 300"]
      resources:
        requests:
          cpu: "100m"
          memory: "64Mi"
```

この Pod にも十分な割り当て可能容量と、他に不一致 taint がないノードが必要です。必須 node affinity の `nodeSelectorTerms` は OR 条件（いずれか 1 項一致でよい）、1 つの term 内の式は AND 条件です。`nodeSelector` も併用している場合、ノードは両方満たす必要があります。ポリシーやコントローラーが元の断片にない既定値を足す場合があるため、不一致を調べるときは適用済み Pod を確認します。

マニフェストを `report-placement-check.yaml` として保存します。サンドボックスで必要ラベルを持つノードを調べ、割り当てノードまたはスケジューライベントを確認します。ラベル照会は候補ノードを示すだけで、スケジュール可能であることやリソース空きがあることまでは保証しません。

```bash
kubectl get nodes -l storage-tier=fast-ssd
kubectl apply -f report-placement-check.yaml
kubectl -n stage get pod report-placement-check -o wide
kubectl -n stage describe pod report-placement-check
```

選択ノードの正確な taint キー、値、effect を確認します。例中の `operator: Equal` はこの toleration を `dedicated=reporting` に限定します。同じキーでより広い `Exists` を使うと意図しない値まで許容し得ます。Pod が Pending のときは広い toleration を足す前にスケジューリングイベントを読みます。未許容 taint、ラベル不一致、リソース不足のいずれかが記録されている場合があります。複数条件が同時に満たされないこともあるため、最初の修正後に全要件を再確認します。

## 重要な topology レベルでワークロードを分散する

node affinity はノードラベルを評価します。Pod affinity と anti-affinity は他 Pod のラベルと `topologyKey` を見ます。たとえば `kubernetes.io/hostname` を使えば、同じホストに一致レプリカを 2 つ置かないよう誘導できます。適切に構成されたクラスタではゾーン topology でより強い障害ドメイン要件を表せます。ユーザー向けワークロードでは、必須可用性要件か容量不足時に許容できる優先要件かを決めます。必須の anti-affinity は既存の配置で該当 topology が埋まると新レプリカをブロックし得ます。

本番ワークロードを更新する前に、対象ノードの topology ラベルを確認します。ホスト分散を意図したのに新 Pod が別レプリカの隣に配置された場合は、Pod ラベルセレクター、`topologyKey`、必須か優先かを確認します。正しい toleration を足した後も Pending が続く場合は、残りの affinity とキャパシティ要件を調べます。証拠を読まずに許容範囲の広い配置条件を足すと、専用プールを作った意味が失われます。

:::predict Pod は専用プールの taint を tolerate していますが、nodeSelector も affinity もありません。scheduler は SSD ノードに配置しなければなりませんか。
いいえ。toleration は一致 taint を持つノードへの配置を許可するだけで、SSD ラベルを必須にしません。別プールで動かしてはいけない場合は配置要件を追加します。
:::

## 成功ケースだけでなく否定ケースも検証する

専用サンドボックスで、同等のリソース request と同じ SSD ラベル必須要件を持つ 2 つの Pod テンプレートを比較します。1 つ目だけに一致する toleration を付け、2 つ目からは省きます。他の一致ノードがなく SSD ノードに空きがあれば、1 つ目だけがスケジュールされます。2 つ目のイベントを確認し、taint が実際の理由であることを確かめます。1 つ目の配置成功だけでは、プールが無関係な Pod を反発できている証拠になりません。

taint を tolerate するが必須ノード要件がない Pod で逆方向もテストします。taint のないノードに配置され得ますが、たとえテスト時に SSD ノードへ落ちても許可された配置です。特定のスコア結果の再現より、ルール構文とスケジューライベントの方が強い証拠です。テストはサンドボックスに限定し、結果記録後に使い捨て Pod を削除します。

:::exam-lens 適格性と退避を別の要件として読む
ラベルで意図したノードを選び、toleration で一致 taint を通過させ、topology ルールで他 Pod との相対配置を制御します。タスクを閉じる前に割り当てノードまたは正確なスケジューリングイベントを検証します。
:::
