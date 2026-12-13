---
id: cka-l-4.1
exam: cka
lang: ja
title: "StorageClassと動的provisioning"
summary: "StorageClass、provisioner、parameter、binding modeを使ってstorageを動的にprovisionします。"
---

## シナリオ

developerがPVCを作成しても、claimごとのvolumeを事前作成する担当者がいないため、何時間もPendingのままです。platformはCSI driverを基盤とするStorageClassを導入し、classごとのperformance tierに応じてclaim作成時にvolumeをprovisionします。動的provisioningによりPVの手動管理が不要になり、CKAで問われる現代的なstorageの標準パターンになります。

## 押さえておく知識

### StorageClassはvolumeのclassを記述する

StorageClassはprovisioner driver名、driverに渡すparameter、reclaimPolicy、volumeBindingMode、許可するtopologyを関連付けます。developerはcloud diskの種類を知らなくても、PVCのspec.storageClassNameでclass名を指定できます。disk type、IOPS tier、filesystem typeなどのparameterにより、fast-ssdやbulk-hddのような名前付きclassとしてplatformの提供内容を表現します。default StorageClass annotationは、PVCでfieldを省略した場合に使用するclassを示します。このシナリオでは、production向けgold classをdefaultにし、stagingではコスト管理用のsilverを使います。

classは製品の提供単位です。PVCが利用するのはdiskそのものではなくclassです。

### CSI provisionerは要求に応じてvolumeを作成する

動的provisioningではCSI controller provisionerを呼び出し、PVCの要求サイズに合わせたvolumeを作成してからclaimをvolumeにbindします。provisioner podはkube-systemまたはdriver namespaceで動作します。provisioner eventを伴うPending PVCから、driverまたはparameterの失敗を特定できます。特殊な用途では手動PVによるstatic provisioningも引き続き利用できます。管理者はgold classの無効なparameterを示すeventからPending claimを診断し、parameterを修正してbindingの完了を確認します。provisionerの知識があれば、storage ticketをdriver parameterの確認として処理できます。

Pending claimのeventにはprovisionerの障害が記録されます。最初にeventを読みます。

### Binding modeでvolumeが作られる時点を決める

volumeBindingModeがImmediateの場合、PVCが作成されるとすぐにvolumeをprovisionします。WaitForFirstConsumerでは、そのclaimを使うpodがscheduleされるまでprovisioningを遅らせます。これによりworkloadの近くでtopologyを考慮してprovisionできます。遅延bindingは、zoneに固定されたdriverで誤ったzoneにvolumeが作られるのを防ぎます。このシナリオではzoneをまたぐattach失敗でvolumeが使えなくなったため、WaitForFirstConsumerを採用します。試験ではPVCの作成からprovisionまでのタイミングでbinding modeを見分けます。topologyに依存しないdriverなら、defaultのImmediateが適切です。

WaitForFirstConsumerは即時性と引き換えに正しい配置を実現します。

### Expansionはdriverの機能に依存する

allowVolumeExpansionがtrueのStorageClassでは、CSI driverがresizeをサポートする場合にPVCの拡張要求を許可します。多くのcloud diskでは通常onlineで拡張でき、node側の拡張処理が続く場合があります。拡張不可のclassでは容量拡大が拒否されるため、workloadの移行が必要です。このシナリオではdeveloperに拡張を約束する前に、拡張機能を確認します。parameterとpolicyを合わせてclassの機能を定義し、applicationが依存します。class属性を理解すれば、driverが提供しない機能を前提にclaimを設計せずに済みます。

拡張はclassの機能であり、常に許可される権利ではありません。allowVolumeExpansionを確認します。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。Pending claimが続く場合はkubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。Pending claimが延々と続く場合、単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

高速tierと大容量tierのStorageClassを用意し、動的provisioningを確認します。

1. fast tierとbulk tier用にCSI provisioner名を指定したStorageClassを作成します。
2. annotationでproduction classをdefaultにします。
3. topologyを考慮するclassにWaitForFirstConsumerを設定します。
4. 各classでPVCを作り、動的bindingを確認します。
5. 意図的に無効なparameterを指定してprovisioner eventを調べ、修正します。

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-ssd
  annotations: {storageclass.kubernetes.io/is-default-class: "true"}
provisioner: ebs.csi.aws.com
parameters: {type: gp3, encrypted: "true"}
reclaimPolicy: Delete
volumeBindingMode: WaitForFirstConsumer
allowVolumeExpansion: true
```

このStorageClassはCSI provisionerを指定し、typeと暗号化のparameterを渡します。reclaim policyに従ってclaim削除時にvolumeを削除し、最初のconsumerの配置を待ち、拡張を許可します。default annotationにより、storageClassNameを省略したPVCはこのclassを使います。各fieldはPVCの挙動に対応し、試験ではbindingのタイミングやeventから確認します。

| Field | 制御する内容 | 誤りがある場合の症状 |
|---|---|---|
| provisioner | volumeを作成するdriver | PVCがPendingになりprovisioner eventが出る |
| parameters | driver固有のoption | parameterを示すprovision errorが出る |
| volumeBindingMode | provisioningを行う時点 | 誤ったzoneのvolumeが使えなくなる |
| reclaimPolicy | claim削除時のvolumeの扱い | data lossまたはdiskの残存 |

## よくある落とし穴

- **すべてのPVCに手動PVが必要だと思い込む。** 動的provisioningを使います。classを優先します。
- **provisioner名のtypo。** claimがPendingのままになります。eventに失敗が記録されます。
- **zonal driverにImmediate bindingを使う。** 別zoneにvolumeが作られて使えません。WaitForFirstConsumerを使います。
- **default classを不用意に設定する。** fieldを省略したPVCが意図しないclassを使います。defaultを明示的に指定します。
- **機能を確認せず拡張を約束する。** claimの拡張が拒否されます。allowVolumeExpansionを確認します。

## 試験のポイント

- provisionerとparameterを指定してStorageClassを定義する。
- PVCの要求からvolumeを動的にprovisionする。
- topology要件に応じてvolumeBindingModeを選ぶ。
- provisioner eventとbinding結果を検証する。

## まとめ

- まず長時間Pendingになっているclaimを含め、変更前のcluster stateを読み取ります。
- **StorageClassはvolumeのclassを記述する。** StorageClassはprovisioner driver名、driverに渡すparameter、reclaimPolicy、volumeBindingMode、許可するtopologyを関連付けます。
- **CSI provisionerは要求に応じてvolumeを作成する。** 動的provisioningではCSI controller provisionerを呼び出し、PVCの要求サイズに合わせたvolumeを作成してからclaimをvolumeにbindします。
- **Binding modeでvolumeが作られる時点を決める。** volumeBindingModeがImmediateの場合、PVCが作成されるとすぐにvolumeをprovisionします。
- **Expansionはdriverの機能に依存する。** allowVolumeExpansionがtrueのStorageClassでは、CSI driverがresizeをサポートする場合にPVCの拡張要求を許可します。多くのcloud diskでは通常onlineで拡張でき、node側の拡張処理が続く場合があります。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
