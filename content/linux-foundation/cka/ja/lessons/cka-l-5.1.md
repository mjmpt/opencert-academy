---
id: cka-l-5.1
exam: cka
lang: ja
title: "Clusterとnodeのtroubleshooting: conditionとevent"
summary: "describe出力とeventからnode NotReady condition、kubelet障害、cluster healthを診断します。"
---

## シナリオ

複数のpodがPendingになる一方で、あるnodeが断続的にNotReadyへ変わります。node routeの確認とkubelet restartが繰り返されます。管理者はworkloadに手を加える前に、node condition、kubelet journalのerror、cluster eventを読みます。関連taskを含めると、clusterとnodeのtroubleshootingはCKA domainの中で最も比重が大きく、合計30%です。

## 押さえておく知識

### Node conditionからhealthの状況を読み取る

kubectl describe nodeはReady、MemoryPressure、DiskPressure、PIDPressure、NetworkUnavailableなどのconditionと、reason、message、最終遷移時刻を表示します。kubeletがheartbeatを停止した後にReadyがUnknownまたはFalseになる場合、nodeまたはkubeletの障害が疑われます。DiskPressureはimage garbage collectionの圧迫やpod evictionの理由になります。このシナリオのnodeではNetworkUnavailableがTrueとなり、そのnode固有のCNIにpod network障害が関連付けられています。conditionは構造化されたhealth情報であり、workloadの症状から推測するより正確です。

reason付きconditionを読むと、podの症状だけを見るより速くnode障害の場所を絞り込めます。

### 調査対象はnode agentのkubelet

kubeletは各nodeでpod、probe、image pullを管理し、APIへstatusを報告します。journalctl -u kubeletでruntime、CNI、probeの障害を確認できます。kubeletの設定やcertificateはAPI接続に影響します。kubelet障害後のNode NotReadyは、kubeletをrestartしてReadyを報告できれば回復します。管理者は何かをrestartする前に、影響を受けたnode上のkubelet logを読みます。試験環境ではseed済みclusterでnode障害が再現され、conditionを読むこととlogを適切に調べることが期待されます。

kubelet logからnodeごとのCNI、runtime、probeの障害が分かります。

### Eventはclusterの動作を時系列で記録する

Eventにはschedulingの判断、pull失敗、probe failure、objectのbinding結果がtimestamp付きで記録されます。incident中にcluster全体のeventを一覧表示すると、原因と結果の順序を把握できます。このシナリオではnetwork plugin errorがpod failureより先に発生しており、調査順序の手掛かりになります。eventの保持期間は限られるため、incident時には早めに読みます。kubectl get events --sort-by=.metadata.creationTimestampはincidentの時系列を作るcommandです。component healthはevent、condition、logを合わせて判断します。

eventの時系列から原因が結果より先だと分かります。incidentの初期に確認します。

### Cordonでnode障害を安全に封じ込める

nodeの挙動がおかしい場合、診断中はcordonで新しいpodの配置を停止し、退避が必要と判断した場合はdrainでworkloadを移動します。nodeを修復する判断では、workloadへの影響と障害の拡大を比較します。このシナリオではCNIを修復する間、状態が不安定なnodeをcordonし、壊れたnetworkへ新しいpodが配置されるのを防ぎます。CKA troubleshooting taskでは診断と合わせて封じ込め操作も採点されます。導入で学ぶnode lifecycle操作をincident対応に使います。

nodeの挙動がおかしいときは、まずcordonします。新たな影響を防ぎながら診断できます。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。断続的にNotReadyとなるnodeの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。断続的にNotReadyとなるnodeを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

condition、kubelet log、eventからNotReady nodeを診断します。

1. node conditionを読み、失敗理由を特定します。
2. node上のkubelet journalでCNIまたはruntime errorを調べます。
3. 障害が起きた時間帯のeventを時系列で並べます。
4. 修復中に新しい配置が起きないようnodeをcordonします。
5. 障害原因を修復し、Ready conditionに戻ることを確認します。

```bash
kubectl describe node node3 | grep -A12 Conditions
kubectl get events -A --sort-by=.metadata.creationTimestamp | tail -30
ssh node3 journalctl -u kubelet -n 80 --no-pager
kubectl cordon node3
kubectl get nodes
```

hostに接続する前にnode conditionから障害の分類が分かります。eventの時系列でplugin failureとpodの症状の順を確認し、発生順を示します。node上のkubelet journalからconditionの背後にある仕組みを確認します。cordonで修復中のworkloadを保護し、node一覧から封じ込めと最終的な回復状態を確認できます。

| Signal | 情報源 | 示唆する内容 |
|---|---|---|
| Condition reason | describe node | pressureまたはnetwork障害 |
| Kubelet journal | node host log | runtime、CNI、probe error |
| Eventの時系列 | API object | schedulingとpull failure |
| Podの症状 | workload status | 原因ではなく影響 |

## よくある落とし穴

- **node障害のためにpodをrestartする。** 原因が残ります。まずconditionを読みます。
- **pressure conditionを無視する。** DiskPressureではreason付きでevictされます。意図的にdiskを空けます。
- **eventの確認が遅れる。** 保持期間が過ぎて証拠が消えます。早く時系列を確認します。
- **原因を直さずuncordonする。** 新しいpodも壊れたnodeに配置されます。conditionの回復を確認します。
- **remoteからhost障害を推測する。** kubelet logで原因を絞れます。nodeのjournalを読みます。

## 試験のポイント

- node conditionとpressure signalを読む。
- kubelet logからnode内の障害を解釈する。
- incident中にeventの時系列を作る。
- cordonとdrainを判断して障害nodeを封じ込める。

## まとめ

- まず状態が不安定なNotReady nodeを含め、変更前のcluster stateを読み取ります。
- **Node conditionからhealthの状況を読み取る。** kubectl describe nodeはReady、MemoryPressure、DiskPressure、PIDPressure、NetworkUnavailableなどのconditionと、reason、message、最終遷移時刻を表示します。
- **調査対象はnode agentのkubelet。** kubeletは各nodeでpod、probe、image pullを管理し、APIへstatusを報告します。
- **Eventはclusterの動作を時系列で記録する。** Eventにはschedulingの判断、pull失敗、probe failure、objectのbinding結果がtimestamp付きで記録されます。
- **Cordonでnode障害を安全に封じ込める。** nodeの挙動がおかしい場合、診断中はcordonで新しいpodの配置を停止し、退避が必要と判断した場合はdrainでworkloadを移動します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
