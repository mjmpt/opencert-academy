---
id: cka-l-1.2b
exam: cka
lang: ja
title: "worker nodeの管理: label、taint、nodeのライフサイクル"
summary: "clusterの構成変更に合わせ、worker nodeを参加させ、labelとtaintを設定し、drainして削除します。"
---

## シナリオ

hardware検査に失敗したworker nodeを、podを急に停止させずclusterから取り除く必要があります。管理者はnodeをcordonして新しい配置を止め、podを他のnodeへdrainし、clusterの構成からnodeを削除します。その後、交換したnodeにGPU workload pool用のlabelを付けます。nodeの参加と削除は日常的な作業ですが、自発的な中断への配慮やDaemonSetの扱いには注意が必要です。

## 押さえておく知識

### 参加ではnodeの識別情報も登録する

workerはcontrol planeから受け取ったendpoint、token、CA hashを含むkubeadm join commandで参加します。各nodeはhostname、kubelet version、capacity、allocatable resource、topology情報などのlabelを伴って登録されます。kubectl get nodesにはreadinessが整う前からNode objectが表示されます。resetしたnodeを再参加させる場合も同じ形式のcommandを使いますが、新しいtokenを発行します。Kubernetes内のnode識別情報はNode objectと、host上のkubelet credentialの両方です。Node objectだけを削除しても、誤って参加させたmachineの状態は消えません。hostでkubeadm resetを実行し、参加前の状態に戻して再利用します。

Node objectとhost上のkubelet状態を一致させます。片方だけを削除すると構成が食い違います。

### labelで配置に関係する情報を示す

topology.kubernetes.io/zone、node poolの役割、GPUの有無などのlabelは、nodeSelectorやaffinityによる配置判断に使われます。管理者はpool、環境、hardware種別をlabelで示します。kubectl label nodeではkeyとvalueを指定して更新できます。同じpoolのnodeでlabelを揃えると、affinity ruleが予測どおりに働きます。labelのないnodeには、適切でないhardwareを必要とするworkloadまで配置されかねません。試験taskではnodeにlabelを付け、そのlabelが配置に与える結果を確認します。labelの数よりkeyを正確に指定することが重要です。

pool内のlabelを統一します。affinityの精度はnode labelの精度で決まります。

### taintは許容されるまで新規配置を拒む

NoSchedule effectのtaintがあるnodeには、対応するtolerationを持たないpodを新たに配置できません。PreferNoScheduleは緩やかな指針です。NoExecuteは許容しない実行中のpodも退避します。kubectl cordonは保守時に使うNoSchedule taintをnodeへ付けます。taintは特殊hardware用poolへの一般workload配置を防ぎ、修理中nodeへの新規配置も防ぎます。事例ではdrain前に問題のあるworkerをcordonし、新しいpodを止めてから、既存podを計画的に終了または移動します。

cordonはNoSchedule taintを付け、新規配置を止めます。既存のworkloadはそのまま動きます。

### drainでpodを安全に自発退避させる

kubectl drainはnodeをcordonし、PodDisruptionBudgetを尊重しながらpodをevictします。DaemonSet管理下のpodを対象外にするflagや、policyが許す場合だけ使う強制flagがあります。controller管理下のworkloadは別nodeで再作成され、PDBの範囲で可用性が保たれます。controllerに管理されない単独podは自動で再作成されないため、drainは警告します。この挙動は意図的です。drain後にNode objectを削除してhostをresetすればnodeの削除は完了です。交換nodeを参加させ、labelを付け、podを配置できる状態にします。cordon、drain、検証、削除、交換の順序が試験taskの対象です。

drainはPDBを尊重し、単独podについて警告を出します。強制する前に警告を確認します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。故障したworkerの退役ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

故障nodeの退役は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

故障したworkerを退役させ、labelを設定した交換nodeを稼働させます。

1. 故障nodeをcordonし、新規配置が止まったことを確認します。
2. PodDisruptionBudgetを尊重してpodをdrainし、DaemonSet podをどう扱うか明示します。
3. node上のpodがなくなったことを確認し、Node objectを削除してhostでkubeadm resetを実行します。
4. 新しいtokenで交換nodeをclusterに参加させます。
5. pool用のlabelを付け、nodeがReadyになりcapacityが認識されたことを確認します。

```bash
kubectl get nodes
kubectl cordon node3
kubectl drain node3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=node3
kubectl delete node node3
kubectl label node node4 pool=gpu disktype=ssd
kubectl describe node node4 | head -30
```

cordonで新規配置を止めてからdrainし、PDBの範囲内で既存workloadを退避させます。単独podに関する警告は無視されず表示されます。空になってからNode objectを削除すればcluster構成からの退役が完了します。交換nodeには早い段階でlabelを付け、配置先を決められるようにします。describe出力でtaint、condition、capacityをまとめて確認します。

| 操作 | 配置への影響 | 実行中podへの影響 |
|---|---|---|
| cordon | NoSchedule taintを付ける | なし。podは実行を続ける |
| drain | PDBの範囲でevictする | podは他nodeへ移動する |
| node削除 | cluster構成から外す | drain済みならなし |
| node label | 配置先の指定が可能になる | 直ちには影響しない |

## よくある落とし穴

- **drain前にnodeを削除する。** podが再配置されず停止します。先にcordonとdrainを行います。
- **PDBを無視してdrainを強制する。** 可用性を守る設定を尊重し、eviction拒否の理由を確認します。
- **単独podの警告を無視する。** 再作成するcontrollerがありません。移行するか、失われることを明示して対応します。
- **交換poolにlabelを付けない。** workloadが避けるべきnodeを使うなど配置が乱れます。参加時にlabelを付けます。
- **objectを残したままhostだけresetする。** hostとclusterの構成が食い違います。両方を更新します。

## 試験のポイント

- tokenとcertificate pinningを使いworkerを参加させる。
- 配置poolに一貫したlabelを付ける。
- disruption budgetを尊重してnodeをcordon、drainする。
- hostとclusterの両方を更新してnodeを削除、交換する。

## まとめ

- 故障workerを退役させる前に、変更前のcluster状態を読み取ります。
- **参加ではnodeの識別情報も登録する。** workerはendpoint、token、control planeのCA hashを含むkubeadm join commandで参加します。
- **labelで配置に関係する情報を示す。** topology、pool、hardware種別をlabelで表し、配置判断に使います。
- **taintは許容されるまで新規配置を拒む。** NoSchedule effectのtaintは、tolerationのない新しいpod配置を防ぎます。
- **drainでpodを安全に自発退避させる。** kubectl drainはnodeをcordonし、PodDisruptionBudgetを守ってpodをevictします。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
