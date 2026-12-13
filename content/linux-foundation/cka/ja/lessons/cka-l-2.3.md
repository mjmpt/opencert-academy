---
id: cka-l-2.3
exam: cka
lang: ja
title: "HorizontalPodAutoscalerによるworkloadの自動scale"
summary: "DeploymentのHorizontalPodAutoscaler target、metric、scale動作を構成します。"
---

## シナリオ

campaign中にtrafficが3倍になり、API podが飽和する一方、他nodeには余裕があります。手動でreplicaを増やす対応はpeak後に届きます。管理者はCPU utilisationをtargetとするHorizontalPodAutoscalerを作り、loadに応じてreplica数を自動調整します。autoscaling設定は最近のcurriculum改訂で加わったCKAの明示的なcompetencyです。

## 押さえておく知識

### HPAはmetricに応じてDeploymentをscaleする

HorizontalPodAutoscalerはscale対象、通常はDeploymentと、metric specificationを参照します。podのCPU requestに対するCPU utilisationがよく使われるmetricです。Prometheus adapterを通じたmemoryやcustom metricも利用できます。HPA controllerはmetrics APIから値を取得し、minReplicasとmaxReplicasの範囲でtarget replica数を調整します。Deploymentのscale subresourceにHPAがreplica数を書き込みます。HPAが接続されると、手動scaleではなくHPAがreplica数を管理します。事例では最低3、最大12に制限して費用とcapacityの両方を管理します。

接続後のreplica数はHPAが上下限内で管理します。手動scaleと競合させません。

### Metricはrequestとmetrics serverに依存する

CPU utilisationはpod CPU requestに対する使用率を計算するため、requestがないとHPAの計算が成立しません。metrics serverはkubectl topとHPAが使うresource metricを提供します。metrics serverがないとHPA targetはunknownとなり、scaleも進みません。scale behaviour fieldのstabilisation windowで頻繁な増減を抑えられます。管理者はHPA tuningを疑う前に、containerにrequestがあるかを確認します。試験環境にはmetrics server相当が用意される場合があり、kubectl get hpaでtarget percentageとcurrent、desired replica数を調べます。

requestがなければ意味のあるutilisation計算はできません。先にmetrics serverを確認し、その後tuningします。

### Scale behaviourで安定性を保つ

scale-down stabilisationはload低下後もしばらく縮小を遅らせ、振動を防ぎます。scale-up policyはreplicaを増やす速度を制御します。behavior specificationは従来の全体的なstabilisation defaultを、scale方向別のruleで置き換えます。HPAの振動はcapacityを浪費しpodを頻繁に入れ替えます。事例ではcampaign終了時にfleetが不安定にならないよう、scale-down stabilisationを分単位で設定します。試験ではpolicy名の暗記より、負荷を与えたときに見えるscale結果を理解します。

stabilisation windowで急な動きを抑えます。振動はHPA自体の障害ではなくtuningの問題です。

### Autoscalingの上下限でclusterと費用を守る

maxReplicasはmetricが暴走した際の影響上限を設けます。minReplicasは最低限の可用性を確保します。HPAとcluster autoscalerを連携すると、pod需要に応じてnodeも追加できます。Vertical Pod Autoscalerはrequestを適正化する補助toolですが、HPAとは別の仕組みです。curriculum competencyはHPAの作成と検証を含むworkload autoscaling設定です。管理者は負荷を生成し、replica数が上限内で増えることを確認し、安定化後に縮小することも検証します。

上下限は安全設計の一部です。loadを増減して両方向の動作を確認します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。campaign traffic surgeではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

campaign traffic surgeへの対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

CPU loadに応じてAPI Deploymentをreplica 3から12の間でscaleします。

1. utilisation metricを正しく計算できるようcontainer CPU requestを設定します。
2. kubectl topでmetrics serverが動作することを確かめます。
3. CPU utilisation 60%をtargetとするHPAを作ります。
4. loadを生成し、replicaが上限内で増える様子を監視します。
5. loadを除き、安定化後に縮小することを確認します。

```bash
kubectl top pods -n production | head
kubectl autoscale deployment api --cpu-percent=60 --min=3 --max=12 -n production
kubectl get hpa -n production -w
kubectl describe hpa api -n production
```

container requestがあることでutilisationが意味のある値になります。kubectl autoscaleは試験taskでもよく使う形式でHPA、上下限、targetを設定します。load中にHPA eventとreplica数の変化を見れば、metrics server、controller、Deployment scaleをつなぐ処理を確認できます。describe出力にはcurrent metricとscale判断の理由が表示されます。

| Field | 意味 | 未設定時の問題 |
|---|---|---|
| scaleTargetRef | scale対象のDeployment | HPAの接続先がない |
| minReplicas | 可用性の下限 | maxReplicasだけでは下限なし |
| maxReplicas | 費用とcapacityの上限 | 過剰scaleの危険 |
| metrics target | utilisation割合 | metricがなければunknown |

## よくある落とし穴

- **CPU requestを設定しない。** utilisation計算ができません。最初にrequestを設定します。
- **metrics serverがない。** HPA targetがunknownになります。metric供給を用意します。
- **HPAと手動scaleを競合させる。** replica数が戻されます。scaleはHPAに任せます。
- **maxReplicasを無制限にする。** 異常metricで過剰scaleします。上限を意図して設定します。
- **stabilisationを調整しない。** podの頻繁な入れ替えを招きます。scale-down windowを設定します。

## 試験のポイント

- metric targetを指定してDeployment用HPAを作成する。
- requestとmetrics serverが利用率を提供することを確認する。
- minとmax replica数でscaleを制限する。
- load時のscale upとscale downを検証する。

## まとめ

- campaign traffic surgeへの対応前に、現在のcluster状態を読み取ります。
- **HPAはmetricに応じてDeploymentをscaleする。** HorizontalPodAutoscalerは通常Deploymentを参照し、metric specificationに従います。
- **Metricはrequestとmetrics serverに依存する。** CPU utilisationはpod CPU requestに対する使用率を計算するため、requestが必要です。
- **Scale behaviourで安定性を保つ。** scale-down stabilisationはload低下後の縮小を遅らせ、振動を抑えます。
- **Autoscalingの上下限でclusterと費用を守る。** maxReplicasがmetric暴走時の規模を制限します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
