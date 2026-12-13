---
id: cka-l-4.3
exam: cka
lang: ja
title: "PersistentVolumeとPersistentVolumeClaimの管理"
summary: "claimをvolumeにbindし、binding失敗を診断し、安全にPV lifecycleを管理します。"
---

## シナリオ

claimはPendingですが、一見ぴったり合うPVはAvailableのままです。labelは一致し、容量も十分なのにbindingされません。claimのstorage classが空欄でPVはgoldに属しており、両方にclassが指定されている場合は一致が必要です。PVとPVCのlifecycle管理は、class、mode、policyを結び付ける実践的なstorage competencyです。

## 押さえておく知識

### PVはcluster resource、PVCは要求

PersistentVolumeはcluster scopeのstorageで、capacity、access mode、reclaim policy、storage class、volume sourceを持ちます。namespace内のPersistentVolumeClaimは、容量、mode、selector、classなどのresourceを要求します。binderは要求に適したPVを探すか、動的provisioningを開始します。claim statusはPendingからBoundへ遷移します。PV statusはAvailableからBoundになり、claim削除後はreclaim policyに従ってReleasedまたはFailedになります。bindingは両方のobject間の契約なので、管理者は双方を一緒に確認します。

bindingは2つのobject間の契約です。両側を読みます。

### Matching ruleでbindingを決める

容量が足りており、access modeが適合し、空欄の場合の扱いも含めstorage classが一致し、selector labelも一致するとclaimがPVにbindします。候補が複数ある場合は、必要量を満たす最小のPVが選ばれます。動的provisioningではclass templateから必要条件に合ったvolumeを作るため、既存PVとのmatchingを迂回します。このシナリオのPending claimは、default classの扱いを誤解した後にgold PVへ要求したため、classが空欄でした。明示的にclassを合わせれば解決します。試験ではsize、mode、class、selectorのいずれか1つを不一致にしてbinding失敗を作ります。

fieldが1つ異なるだけでbindingは止まったままです。fieldごとに比較します。

### Lifecycle stateから運用状況を読み取る

Released PVはdataと古いclaim参照を保持します。reclaim処理で整理されるまで再利用できず、編集または再作成が必要な場合があります。Retain policyの場合、data所有者と確認しながら手動でPVをreclaimします。Failed PVはprovisioningまたはattachの問題を示し、driverの調査が必要です。claimが使用中なら、Bound PVの直接削除は拒否されます。管理者はReleased database volumeを処理する際、容量を再利用する前にdataを確認します。lifecycleを理解していれば、性急な削除によるdata lossと、放置されたReleased状態による容量漏れを防げます。

Releasedは、人がdataの扱いを判断するのを待つ状態です。削除ではなく確認を自動化します。

### Troubleshootingはeventと対になるobjectから始める

kubectl describe pvcにはbinderのeventとconditionが表示されます。PVとPVCを並べて一覧にすると、fieldの不一致を見つけやすくなります。StorageClassを確認してprovisionerが正常か調べます。binding後のpod mount失敗なら、診断対象はCSI node pluginやnode attach limitに移ります。このシナリオでは、まずbinderの不一致、次にprovisioning、最後にattachを調べます。storage試験ではclaimのBound statusとpod mountの成功で結果が採点され、層を追った診断が有効です。

最初にbinder event、次にprovisioner、最後にattachを調べます。この順序で何時間もの調査を避けられます。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。ほぼ一致しているvolumeの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。ほぼ一致するvolumeを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

class、mode、size、selectorを合わせてPending claimをbindします。

1. PVとPVCを一覧表示し、Pendingになった組み合わせの問題を特定します。
2. class、mode、capacity、selector fieldを並べて比較します。
3. claimのclassを修正し、Bound statusを確認します。
4. bind済みvolumeをpodにmountし、podを作り直してもwrite内容が保持されることを確認します。
5. stagingでRetain policyのReleased処理を試します。

```bash
kubectl get pv,pvc -n database
kubectl describe pvc db-data -n database
kubectl get sc
kubectl describe pod db-0 -n database | grep -A5 Volume
```

PVとPVCの一覧を並べるとclassの不一致を見つけやすくなります。修正前にPVCのdescribe eventでbinderの判断を確認します。StorageClass一覧から、意図したclassと正しいprovisionerがあることを確かめます。binding後のpod volumeをdescribeし、claim要求からcontainer内のfileまでの流れを完了させます。

| Stateの組み合わせ | 意味 | 対応 |
|---|---|---|
| PVC Pending、PV Available | matching失敗 | fieldを比較する |
| PVC Bound、pod pending | mountまたはattach障害 | CSI nodeとeventを調べる |
| PV Released | claim削除後、Retainで保持中 | 再利用前にdataの扱いを決める |
| PVC Pending、PVなし | provisioner経路の問題 | classとdriverのeventを調べる |

## よくある落とし穴

- **classの不一致をlabel修正で直そうとする。** bindingではすべてのfieldを比較します。順に差分を確認します。
- **Bound PVを直接削除する。** claimがあると削除できません。先にclaimを削除します。
- **Released volumeを無条件に再利用する。** data所有者の判断が済んでいません。内容を先に確認します。
- **すべてのclaimにstatic PVを用意する。** 動的provisioningが使えます。特殊なhardware向けにstaticを残します。
- **binding後のattach errorを無視する。** binding成功はmount成功を意味しません。podからwriteできることを確認します。

## 試験のポイント

- class、mode、size、labelでclaimとvolumeを照合する。
- StorageClassを使って動的provisioningを進める。
- ReleasedとFailedのPV lifecycle stateを処理する。
- binder eventからbinding失敗を診断する。

## まとめ

- まずほぼ一致しているvolumeを含め、変更前のcluster stateを読み取ります。
- **PVはcluster resource、PVCは要求。** PersistentVolumeはcluster scopeのstorageで、capacity、access mode、reclaim policy、storage class、volume sourceを持ちます。
- **Matching ruleでbindingを決める。** 容量が足りており、access modeが適合し、空欄の場合の扱いも含めstorage classが一致し、selector labelも一致するとclaimがPVにbindします。
- **Lifecycle stateから運用状況を読み取る。** Released PVはdataと古いclaim参照を保持します。reclaim処理で整理されるまで再利用できず、編集または再作成が必要な場合があります。
- **Troubleshootingはeventと対になるobjectから始める。** kubectl describe pvcにはbinderのeventとconditionが表示されます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
