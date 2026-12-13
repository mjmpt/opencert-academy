---
id: cka-l-4.2
exam: cka
lang: ja
title: "Volume type、access mode、reclaim policy"
summary: "access mode、reclaim policy、data安全性への影響を考慮してvolume typeを正しく設定します。"
---

## シナリオ

databaseのclaimには単一nodeからのread-write mountが必要で、共有cacheには複数nodeからのread-writeが必要です。管理者はどちらのworkloadもdeployする前に、CSI driverの機能、access mode、reclaim policyを確認します。volume type、access mode、reclaim policyが一致しなければ、bindingまたはmount時にstorageが失敗します。この3属性はCKAの明示的なstorage objectiveであり、厳密な失敗条件があります。

## 押さえておく知識

### Volume sourceは根本的に異なる

PersistentVolumeはCSI storageやNFS shareを使用できます。ConfigMapやSecretを投影するpod volumeは、persistent claimを使わずに設定を提供します。block volumeは単一writerのattach方式を必要とするdatabaseに適しています。network filesystemの中には複数nodeからのaccessをサポートするものがあり、別のdriverでは異なる機能を提供します。共有accessを前提にする前にCSI driverとstorage backendのdocumentationを確認します。このシナリオではdatabaseにCSI block volume、共有cacheにfile storageが必要です。source typeの不一致は後続のすべての層に影響します。block storageを共有filesystemのように使おうとしても、access modeでは解決できません。

storage driverの機能を確認します。backendのlabelだけではaccess modeのサポートを証明できません。

### Access modeは共有機能を宣言する

ReadWriteOnceは、一度に1つのnodeからread-write mountできることを示します。driverとworkloadによっては、同じnode上の複数podがvolumeを使えます。ReadWriteOncePodは、対応するCSI volumeをcluster全体で単一podに限定します。ReadOnlyManyは複数readerを許可します。ReadWriteManyはstorage driverがその機能をサポートするときに限り、複数nodeからのread-write mountを許可します。blockまたはfileというlabelだけから機能を推測してはいけません。modeはPVが提供可能な機能として宣言し、PVCが要求します。bindingには互換性が必要です。ReadWriteManyを要求するclaimは、互換modeを宣言していないvolumeにはbindできません。正しいmodeを宣言すれば、後続のscheduleやmountの失敗を防げます。

access modeはdriverの機能とworkloadの共有要件に合わせます。

### Reclaim policyでdataの扱いを決める

PVCを削除すると、bind済みPVはreclaimPolicyに従います。Deleteはclaimとともにcloud volume上のdataを削除します。Retainはvolumeとdataを残して手動処理に委ね、状態をReleasedにします。RecycleはNFSの古い消去方式で、現在はほぼobsoleteです。Deleteは一時的なworkloadやコスト管理に適しています。Retainはforensic recoveryの期間が必要なdatabaseに適しています。このシナリオでは、誤ってclaimを削除して唯一のcopyを失いかけたため、database classにRetainを設定します。reclaim policyはStorageClassに記述するdata安全性のpolicyです。

Retainはdatabaseを保護します。Deleteはwalletを守ります。意図して選びます。

### 一時用途のvolume typeも異なる

emptyDirはpodの存続期間中使えるscratch領域で、pod内のcontainer間で共有します。configMapとsecret volumeは小規模なdataを投影します。downwardAPIはpod metadataを公開します。これらの一時volume typeにはPVが不要で、podとともに消えます。一時storageを永続dataに使うと、pod再作成時にdataが失われます。これは試験scenarioに仕込まれる設計上の誤りです。管理者はrestart後も残す必要があるcacheにemptyDirを使っていないか監査し、PVCへ移行します。volume typeの知識はpersistentとephemeralの両方に及びます。

ephemeral volumeはpodとともに消えます。永続dataにはPVCを使います。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。bindできない共有cacheの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。bindできない共有cacheを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

databaseと共有cacheを適切なvolume typeとmodeに対応させます。

1. databaseとcache workloadに使うblockまたはfile backendを特定します。
2. 1 nodeでのattachが適切なdatabase PVCではReadWriteOnceを要求します。
3. storage driverが複数nodeからのread-write mountをサポートする場合のみReadWriteManyを宣言します。
4. database classにはRetain、ephemeral classにはDeleteを設定します。
5. stagingで互換modeによるclaimのbindingとreclaim時の挙動を確認します。

```bash
kubectl get pv,pvc -A
kubectl describe pv pv-db-01 | grep -E "Access Modes|Reclaim|StorageClass"
kubectl get sc fast-ssd bulk-nfs -o yaml | grep -E "name:|reclaimPolicy|provisioner"
```

PVのdescribe出力にはbindingとvolumeの扱いを決めるaccess modeとreclaim policyが表示されます。StorageClassの一覧で、動的provisioningされたvolumeがclassから継承するreclaim policyを確認します。一覧にあるPVC statusから、podがmountする前のbinding段階でmodeの互換性を証明できます。

| Mode | 意味 | 適したbackend |
|---|---|---|
| ReadWriteOnce | 1 nodeからのread-write mount。同じnode上なら複数podが使える場合がある | 単一node用block volumeで一般的 |
| ReadOnlyMany | 複数reader | 共有read dataset |
| ReadWriteMany | 複数nodeからのread-write mount | このmodeを明示的にサポートするdriver |
| ReadWriteOncePod | 対応時にcluster全体で単一pod | 厳密に単一podで使うvolume |

## よくある落とし穴

- **backendが対応していないReadWriteManyを要求する。** claimがbindまたはmountできない場合があります。最初にdriverの機能を確認します。
- **代替できないdataにDelete reclaimを使う。** claimを誤って削除するとcopyが失われます。databaseにはRetainを使います。
- **消えてはいけないdataにemptyDirを使う。** pod終了時にdataを失います。永続化にはPVCを使います。
- **classから継承するreclaim policyを見落とす。** 動的PVの扱いはclassから継承されます。classを監査します。
- **access modeは希望どおりになると考える。** bindingには機能の一致が必要です。実態に即して宣言します。

## 試験のポイント

- workload要件に合わせてvolume sourceを選ぶ。
- backendと互換性のあるaccess modeを宣言する。
- data安全性の判断としてreclaim policyを設定する。
- ephemeral volume typeとPVCを使ったstorageを区別する。

## まとめ

- まずbindできない共有cacheを含め、変更前のcluster stateを読み取ります。
- **Volume sourceは根本的に異なる。** PersistentVolumeはCSI storageやNFS shareを使用できます。ConfigMapやSecretを投影するpod volumeは、persistent claimを使わずに設定を提供します。
- **Access modeは共有機能を宣言する。** ReadWriteOnceは、一度に1つのnodeからread-write mountできることを示します。driverとworkloadによっては、同じnode上の複数podがvolumeを使えます。ReadWriteOncePodは、対応するCSI volumeをcluster全体で単一podに限定します。
- **Reclaim policyでdataの扱いを決める。** PVCを削除すると、bind済みPVはreclaimPolicyに従います。Deleteはclaimとともにcloud volume上のdataを削除し、Retainはvolumeとdataを残して手動処理に委ね、状態をReleasedにします。RecycleはNFSの古い消去方式で、現在はほぼobsoleteです。
- **一時用途のvolume typeも異なる。** emptyDirはpodの存続期間中使えるscratch領域で、pod内のcontainer間で共有します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
