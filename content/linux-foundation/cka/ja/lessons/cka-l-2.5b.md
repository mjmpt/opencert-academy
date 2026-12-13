---
id: cka-l-2.5b
exam: cka
lang: ja
title: "配置制御のためのaffinity、anti-affinity、taint"
summary: "node selector、affinity、pod anti-affinity、taintとtolerationでschedulingを制御します。"
---

## シナリオ

APIのreplicaが3つとも同じnodeに配置され、そのnodeが故障するとserviceが停止します。同じnodeではGPU jobと一般workloadも競合しています。管理者はpreferred anti-affinityでreplicaを分散し、GPU nodeにはtaintを設定します。GPU podだけが対応tolerationを持ち、そこへ配置できます。配置制御を学ぶことでresource limitと合わせてscheduling competencyを扱います。

## 押さえておく知識

### Node selectorとaffinityで配置nodeを選ぶ

nodeSelectorは指定したlabel valueと完全一致するnodeにpodを固定します。node affinityはより柔軟で、requiredDuringScheduling ruleは必須条件、preferredDuringScheduling ruleは重み付きの希望条件です。In、NotIn、Exists、Gt operatorをpoolやtopology指定に使います。zoneなどのtopology keyを使うと障害領域に分散できます。事例ではzone affinityをpreferredにし、topologyに余裕があればreplicaを分散しますが、node不足時も配置を妨げません。必須ruleはhardware poolを厳密に保護し、preferred ruleは不足時に柔軟に配置します。

Required affinityは条件を強制します。Preferred affinityは配置を誘導します。強さを意図して選びます。

### Pod anti-affinityでreplicaを分散する

Pod anti-affinityは一致するlabelのpodを同じnodeやtopology domainに配置しないよう誘導、または禁止します。required anti-affinityは可能な範囲で確実に分散しますが、配置先がなければPendingになります。preferred anti-affinityはweightを使い、可能な場合に分散します。管理者はAPI replicaにhostnameをまたぐpreferred anti-affinityを使い、負荷が高い場合は同じnodeへの配置も許します。より強い障害耐性にはzoneをtopologyKeyにします。試験taskではaffinity適用後にnode間のreplica分布を確認します。結果を観察しやすく採点もしやすいtaskです。

必要な障害耐性に合わせ、hostnameまたはzone単位でreplicaを分散します。

### Taintはtolerationのないpodを遠ざける

NoScheduleのtaintがあるnodeは、対応tolerationを持たないpodを拒否します。gpu=true:NoScheduleを付けたGPU nodeには、そのtaintを許容するGPU jobだけが配置されます。control plane nodeのtaintは既定で一般workloadをmasterから遠ざけます。PreferNoScheduleは弱い拒否です。NoExecuteは許容しない実行中podも退避します。taintとtolerationはnode poolとworkload間の契約です。事例ではGPU poolにtaintを設定し、GPU jobだけにtolerationを付け、貴重なacceleratorを一般workloadが占有しないようにします。

Taintは参加条件です。workloadはtolerationを付けて条件を満たします。

### 配置のtroubleshootingではeventとreasonを読む

Unschedulable podのFailedScheduling eventには、nodeごとにaffinity、taint、resourceに関する拒否理由が記録されます。kubectl describe podで各理由の集約を確認できます。required ruleが厳しすぎると、node障害時にpodが大量にPendingになります。事例ではzone数が減ったとき、Deploymentを消すのではなくpreferred ruleを調整します。単にpodがPendingかを見るのではなく、なぜ配置できないかを確認します。CKAでは配置結果を構成し、制約を診断するためeventの読解が直接問われます。

FailedScheduling eventには違反したruleが表示されます。緩和する前に内容を読みます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。同じnodeへのreplica集中を直すにはkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

同じnodeへのreplica集中を直す作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

affinityとtaintを使ってreplicaを分散し、GPU nodeを専用化します。

1. nodeにpoolとzoneのlabelを付けます。
2. Deploymentにhostnameをまたぐpreferred anti-affinityを追加します。
3. GPU nodeにNoSchedule taintを付け、GPU jobだけにtolerationを加えます。
4. replicaが分散し、GPU podだけが専用nodeに配置されることを確認します。
5. poolからnodeを外し、preferred ruleの挙動を観察します。

```yaml
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
    - weight: 100
      podAffinityTerm:
        labelSelector: {matchLabels: {app: api}}
        topologyKey: kubernetes.io/hostname
tolerations:
- {key: gpu, operator: Equal, value: "true", effect: NoSchedule}
```

weight最大のpreferred anti-affinityは、hard blockせずcapacityがあるときAPI replicaを別hostnameへ分散します。tolerationはGPU taintを許容し、GPU jobだけがaccelerator nodeへ配置できます。両側のlabel selectorが一致しないとruleは適用されません。配置演習でよくある失敗です。

| 仕組み | 強制力 | podへの影響 |
|---|---|---|
| nodeSelector | label完全一致を必須にする | 一致nodeだけに配置 |
| required affinity | 必須条件 | 満たせないとPending |
| preferred affinity | weight付き希望 | 不足時は希望を緩める |
| taintとtoleration | nodeが既定で拒否 | 許容するpodだけ配置 |

## よくある落とし穴

- **すべてのruleをrequiredにする。** node障害時にPendingが増えます。分散には柔軟な条件を使います。
- **selector labelが一致しない。** ruleが一致せず静かに無視されます。両側のlabelを確認します。
- **toleration計画なしにtaintを付ける。** workloadがpoolへ入れません。必要なtolerationを設計します。
- **単一node clusterにanti-affinityを設定する。** 分散先がありません。topologyに合わせて設定します。
- **FailedScheduling reasonを無視する。** 推測で設定変更してしまいます。eventを読みます。

## 試験のポイント

- node selectorとaffinityで配置先を指定する。
- pod anti-affinityでreplicaを分散する。
- taintとtolerationでnode poolを専用化する。
- FailedScheduling eventを読んで原因を特定する。

## まとめ

- 同じnodeへのreplica集中を修正する前に、現在のcluster状態を読み取ります。
- **Node selectorとaffinityで配置nodeを選ぶ。** nodeSelectorは指定labelと一致するnodeにpodを配置します。
- **Pod anti-affinityでreplicaを分散する。** 一致labelのpodを同じnodeやtopology domainへ置かないよう誘導します。
- **Taintはtolerationのないpodを遠ざける。** NoSchedule taintは対応tolerationのないpod配置を拒否します。
- **配置のtroubleshootingではeventとreasonを読む。** FailedScheduling eventにはaffinity、taint、resourceによる拒否が記録されます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
