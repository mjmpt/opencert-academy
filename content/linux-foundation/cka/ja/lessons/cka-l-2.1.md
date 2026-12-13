---
id: cka-l-2.1
exam: cka
lang: ja
title: "Deploymentとrolling update"
summary: "Deploymentを作成し、ReplicaSet管理を理解して、可用性を制御しながらrolling updateを実行します。"
---

## シナリオ

release pipelineでAPI imageを更新したところ、podがreadyになる前に次々とrestartし、serviceが4分停止しました。管理者はworkloadをrolling update strategy付きのDeploymentに変更します。新しいReplicaSetがpodを段階的に作成し、replacementがReadyになった後に古いpodを終了します。Deploymentは標準的なworkload controllerであり、rolling updateはCKAの基本用語です。

## 押さえておく知識

### Deploymentは望ましい状態へReplicaSetを管理する

Deploymentではreplica数、pod template、selectorを宣言します。Deployment controllerはtemplateに一致するpodを管理するReplicaSetを作成し、故障したpodを自動で置き換えます。ReplicaSetは正確なpod数を維持します。statusには更新済みreplica、利用可能replica、進捗conditionが記録されます。Deployment templateを編集するとrolloutが始まり、新しいtemplateのReplicaSetが作成される一方で古いReplicaSetが縮小します。履歴には各rollout revisionが残ります。templateを変更するとcontrollerが実際の状態を収束させるため、操作は宣言的です。

DeploymentからReplicaSet、さらにpodが管理されます。templateを変更してcontrollerに収束させます。

### Rolling update strategyで可用性と速度を調整する

rolling update strategyはmaxSurgeとmaxUnavailableを守り、新ReplicaSetを増やし旧ReplicaSetを減らします。どちらも割合または整数で指定できます。既定のmaxSurgeは25%、maxUnavailableも25%で、端数は定められた方向へ丸めます。maxUnavailableを0にするとrolloutが遅くなる代わりに可用性を保てます。Recreate strategyでは旧podをすべて停止してから新podを作ります。旧版と新版を同時に動かせないworkloadに適します。事例のAPIでは営業時間中の停止を避けるためmaxUnavailableを0、maxSurgeを1にします。

割合の丸め方は対称ではありません。maxSurgeとmaxUnavailableの既定値を把握します。

### Readinessで新podへの切り替えを判定する

readiness probeを通過してendpointが更新された後に、新podがavailableとして数えられます。新podがReadyになるごとにReplicaSetのscaleを調整してrolloutが進みます。kubectl rollout statusは進捗を監視し、収束が止まるとtimeoutします。progressDeadlineSecondsは進捗がないrolloutをfailedにしてpipelineへ知らせます。停止したrolloutはDeploymentのconditionとpodのprobe errorをdescribeで調べます。事例では新podのreadinessより前に旧podを終了して停止が起きました。strategy fieldを正しく設定すれば、この順序を制御できます。

rollout停止の原因はprobe failureの場合があります。deadlineを無理に延ばす前にconditionを読みます。

### Scaleとtemplate変更は別の操作

kubectl scaleはtemplateを変えずにreplica数を更新します。kubectl set imageはtemplateを変更してrolloutを始めます。Deployment YAMLを編集すれば両方を一括管理できます。試験taskではreplicaを3に増やし、imageを更新し、strategy fieldを設定してReady replica数を確認する場合があります。fieldの場所を知っておくとapply errorを防げます。strategyはspec.strategy、templateはspec.templateにあります。管理者はcontrollerが非同期に収束するため、applyだけで完了とせず、操作ごとにrollout historyとstatusを確認します。

scale、image、strategyは別の効果を持ちます。それぞれ確認します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。停止なしAPI releaseでは、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

停止なしAPI releaseは、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

素のpod workloadを、停止なしrolling updateを行うDeploymentに置き換えます。

1. replica数、selector、template、rolling strategy fieldを持つDeploymentを作ります。
2. applyし、ReplicaSetとpodがReadyになるまで監視します。
3. imageを更新し、rollout statusでsurgeの動作を確認します。
4. Deploymentをscaleし、pod数が追随することを確かめます。
5. release audit用にrollout historyを記録します。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  labels: {app: api}
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate: {maxSurge: 1, maxUnavailable: 0}
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      containers:
      - name: api
        image: registry.example.com/api:v2
        ports: [{containerPort: 8080}]
```

Deploymentはreplicaを3つ指定し、最大1つを追加して更新中も利用可能数を減らさないstrategyを使います。controllerが必要とするselectorとtemplate labelは一致します。templateのimageを変えるとrolloutが始まり、新podのreadinessを確認してから旧podを終了します。rollout statusとhistoryで収束状況とrevisionを確かめます。

| Field | 制御する内容 | 既定の動作 |
|---|---|---|
| maxSurge | rollout中に増やすpod数 | 目標の25%を追加 |
| maxUnavailable | 停止を許容するpod数 | 目標の25%まで停止 |
| replicas | 目標pod数 | controllerが継続的に維持 |
| strategy.type | RollingUpdateまたはRecreate | 既定はRollingUpdate |

## よくある落とし穴

- **maxUnavailableを考えずに設定する。** rollout中に停止時間が生じます。可用性を明示して設定します。
- **selectorとtemplate labelを一致させない。** Deploymentが拒否されたりpodが管理外になります。両方を揃えます。
- **applyで収束したと考える。** rolloutは非同期です。statusを確認します。
- **podを直接編集する。** controllerがtemplateの状態に戻します。Deployment templateを変更します。
- **progress deadlineを無視する。** pipelineが停止したrolloutに気付けません。conditionを早めに確認します。

## 試験のポイント

- ReplicaSet管理を理解してDeploymentを作成する。
- rolling update strategy fieldを意図して設定する。
- Deploymentをscaleし、template経由でimageを更新する。
- 変更後にrollout statusとhistoryを確認する。

## まとめ

- API releaseの停止を避ける変更前に、現在のcluster状態を読み取ります。
- **Deploymentは望ましい状態へReplicaSetを管理する。** Deploymentではreplica数、pod template、selectorを宣言します。
- **Rolling update strategyで可用性と速度を調整する。** strategyはmaxSurgeとmaxUnavailableを守り、新旧ReplicaSetを更新します。
- **Readinessで新podへの切り替えを判定する。** readiness probe通過後に新podをavailableとして扱います。
- **Scaleとtemplate変更は別の操作。** kubectl scaleはtemplateを変えずreplica数を更新します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
