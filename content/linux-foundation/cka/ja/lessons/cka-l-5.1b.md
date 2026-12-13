---
id: cka-l-5.1b
exam: cka
lang: ja
title: "Node incidentの実践: pressure、eviction、回復"
summary: "memoryとdisk pressureによるevictionに対処し、nodeを回復してworkloadが正しく再配置されたことを確認します。"
---

## シナリオ

disk pressure下のnodeがincident中にpodをevictし、memory pressureはAPI tierを脅かしています。防げるlog rotation failureによってdiskがlogで埋まっています。管理者はimage cacheを解放し、log rotationを修正し、memory requestとpod priorityを確認して、workloadが正常なnodeに再配置される様子を監視します。node回復の操作により、cluster conditionを扱うtroubleshootingと対になります。

## 押さえておく知識

### Pressure conditionによってkubeletがevictする

memory pressureがあると、kubeletはusageがrequestを超えているか、pod Priority、requestに対するusageをもとに対象podの順序を決めます。QoS classは参考になりますが、すべての状況でBestEffortがすべてのBurstable podより先にevictされるとは限りません。DiskPressureは空き容量不足または空きinode不足を示します。disk容量の場合は、どのfilesystemがthresholdを超えたか確認します。各podに計上されるstorageはfilesystemの構成によって異なります。inodeやPIDが枯渇した場合は、podの相対priorityが順序を決めます。QoSだけからevict対象の順を推測する前に、node-pressure evictionのdocumentationを確認します。このシナリオでは、rotationされていないcontainer logと古いimageがnodefsを消費してdisk pressureを引き起こしました。eviction eventをpod statusで読めば、controllerを疑うよりもpodが消えた理由が分かります。

evictionの順序を予想する前に、どのresourceが不足しているかを特定します。pod statusにeviction理由が記録されます。

### 回復では期待ではなく実際のresourceを解放する

diskを回復するには、crictlなどruntimeのtoolで未使用imageを削除し、logをrotationまたは容量制限し、所有者を確認してから不要dataを削除します。memoryを回復するにはworkloadの適正化またはnode capacityの変更が必要です。imageとcontainerのkubelet garbage collection thresholdは自動で動作しますが、無制限に増えるlogは解決できません。管理者は増加を許していたlog rotation設定を修正してからcacheを削除します。thresholdを下回るとconditionが解除され、回復を客観的に確認できます。

nodeにpressureを起こしたresourceを解放します。conditionの解除が回復の証拠になります。

### 再配置先はdisruption budget内に収める

controller管理下のevicted podは別nodeに再作成されます。自発的な移動ではPodDisruptionBudgetが守られますが、availabilityがすでに損なわれるような強制evictionには適用されません。配置の速さは、残ったnodeのcapacityで決まります。回復中はcordonし、問題のあるnodeへの再配置を防ぎます。このシナリオではdisk回復後、API replicaがPDBの範囲内で正常なnodeへ再収束する様子を確認します。node conditionがReadyであることと、Deploymentのavailability目標を満たすことを合わせて検証します。

controllerがevicted podを再配置します。budgetが制限するのは自発的なdisruptionであり、障害ではありません。

### Incident後のhardeningで再発を防ぐ

containerごとのlog rotation上限、image garbage collection threshold、pressure conditionのnode alert、usageに基づくrequestの調整は、incident対応から得られる対策です。管理者は修正と同じ厳密さでhardening変更を起票します。CKA scenarioでは即時回復が採点されますが、実務では予防対応も記録します。node incident reviewからfleet全体のresilience改善につなげます。troubleshootingには組織的な再発防止まで含まれます。

incidentはdashboardが緑になるだけで終わりません。hardening ticketを作成します。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。disk pressureによるevictionが続く場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。disk pressureによるevictionを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

disk pressureのnodeを回復し、workloadが再収束したことを確認します。

1. pressure conditionとreason付きのevicted podを特定します。
2. nodeのimage cacheを解放し、無制限に増えるlogを修正します。
3. describe node出力でpressure conditionが解除される様子を確認します。
4. evicted workloadがavailability目標の範囲で再配置されたことを確認します。
5. rotation、threshold、alertのhardening対応を起票します。

```bash
kubectl describe node node3 | grep -A10 Conditions
kubectl get pods -A --field-selector=status.phase=Failed
ssh node3 df -h && ssh node3 crictl images | head
kubectl get nodes -w
```

conditionからevictionの引き金がdisk pressureだったと確認できます。Failed podの調査ではkubeletが記録したeviction理由が分かります。nodeのdiskとimage一覧で、node内のresource問題を数値で捉えます。回復中にnodeをwatchしてconditionの解除を確認し、全体の手順ではDeployment statusから別nodeでreplicaが再収束したことを確認します。

| Pressure | 対象の順序 | 回復策 |
|---|---|---|
| MemoryPressure | request超過、Priority、request比のusage | workloadを適正化またはcapacity追加 |
| DiskPressure | 監視filesystemの空き容量またはinode不足 | image、log、不要dataの整理 |
| PIDPressure | 利用可能なprocess IDが少ない | leakを起こすworkloadの特定 |

## よくある落とし穴

- **evicted podを問題のnode上でrestartする。** 再びpressureでevictされます。回復までcordonします。
- **rotationを直さずlogを削除する。** 数時間で増加が再発します。logを生成する仕組みに上限を設けます。
- **evictionをcontrollerのせいにする。** conditionに応じてkubeletが処理しています。pod statusのreasonを読みます。
- **eviction対象の判断でQoSを無視する。** QoSは順序決定の手掛かりの1つです。request値、Priority、usageを確認します。
- **hardeningせずincidentを終了する。** 防げたpressureが再発します。予防策を起票します。

## 試験のポイント

- pressure conditionとeviction理由を解釈する。
- nodeのresourceを実際に消費している原因を解消する。
- workloadの再配置とavailabilityの回復を確認する。
- incident後に再発を防ぐnodeのhardeningを行う。

## まとめ

- まずdisk pressureによるevictionが続いている状態を含め、変更前のcluster stateを読み取ります。
- **Pressure conditionによってkubeletがevictする。** memory pressureがあると、kubeletはusageがrequestを超えているか、pod Priority、requestに対するusageをもとに対象podの順序を決めます。QoS classは参考になりますが、すべての状況でBestEffortがすべてのBurstable podより先にevictされるとは限りません。
- **回復では期待ではなく実際のresourceを解放する。** diskを回復するには、crictlなどruntimeのtoolで未使用imageを削除し、logをrotationまたは容量制限し、所有者を確認してから不要dataを削除します。
- **再配置先はdisruption budget内に収める。** controller管理下のevicted podは別nodeに再作成されます。自発的な移動ではPodDisruptionBudgetが守られますが、availabilityがすでに損なわれるような強制evictionには適用されません。
- **Incident後のhardeningで再発を防ぐ。** containerごとのlog rotation上限、image garbage collection threshold、pressure conditionのnode alert、usageに基づくrequestの調整は、incident対応から得られる対策です。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
