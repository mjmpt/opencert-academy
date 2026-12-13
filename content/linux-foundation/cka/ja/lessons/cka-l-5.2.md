---
id: cka-l-5.2
exam: cka
lang: ja
title: "Cluster componentのtroubleshooting: control plane health"
summary: "API server、scheduler、controller manager、etcdのhealthを確認し、component障害を特定します。"
---

## シナリオ

kubectl commandが断続的にhangし、新しいpodはscheduleされませんが、既存podは稼働し続けています。API serverの応答は遅く、scheduler logにはleader electionの頻発が記録され、etcdのlatencyも高くなっています。管理者はすべてをrestartするのではなく、順序立ててcomponent healthを確認します。Cluster componentのtroubleshootingはnode障害とは別に定義されたCKA competencyです。

## 押さえておく知識

### Component healthは直接probeできる

API serverの/healthz、/readyz、/livez endpointは、load balancerやkubeletに対してlivenessとreadinessを区別して示します。kubectl cluster-infoはdiscoveryを確認し、kubectl get --raw=/healthzはendpointへ直接問い合わせます。schedulerとcontroller managerにもsecure port上に同様のhealth endpointがあります。control plane node上のstatic pod logから、kubeletが管理するcomponentのerrorを確認できます。このシナリオではhealthzの遅延からAPIの処理集中を特定でき、schedulerの症状に惑わされずに済みます。component checkを使えば、思い込みではなくendpointの証拠に基づいて判断できます。

health、ready、live endpointは異なる問いに答えます。意図を持ってprobeします。

### Static podでcontrol plane binaryを実行する

kubeadmのcontrol plane componentは、各control plane node上でkubeletが管理するstatic podとして動作し、/etc/kubernetes/manifestsのmanifestで定義されます。kubectl get pods -n kube-systemではmirror podとして表示されます。manifest fileを直接編集するとcomponentを再設定できますが、HA clusterでは調整せずに行うのは危険です。管理者はmanifestに手を加える前にetcd pod logを読み、quorum warningがないか確認します。static podを理解すると、なぜcontrol plane podにDeploymentがなく、upgrade時も通常とは異なる挙動をするか分かります。

control plane podはkubelet管理下のstatic podです。manifestがそのspecです。

### Schedulerとcontrollerの障害症状は異なる

schedulerが停止すると、APIは正常でもbinding eventのないPending podが残ります。controller managerが停止すると、scheduleは続いてもReplicaSetによる回復、rolling update、endpoint更新が止まります。API障害ではkubectl readを含むすべての操作が止まります。症状の組み合わせからcomponentを絞ってからlogで確認します。このシナリオではAPI遅延とscheduler待ちが同時に見られましたが、cluster全体でwatchが遅くなるetcdのdisk latencyが原因でした。症状とcomponentの対応付けが、logを調べる対象の選択に役立ちます。

APIが正常なのにpodがPendingならschedulerが疑われます。controllerの処理が止まっていればcontroller managerが疑われます。

### etcd healthは全体の基盤

etcdはcluster stateを保存します。latency上昇やquorum lossが起きると、API write、watch、leader electionがまとめて劣化します。member health、database sizeの増加、disk fsync latencyは運用上のsignalです。現行のcurriculumではCKA objectiveからetcd backup作業が外れているため、ここではbackup手順ではなくhealthの診断に重点を置きます。管理者はincident中にetcd member healthとdisk性能を確認します。etcdが疑われれば、component podにも影響し、APIも利用不能になるquorum lossの症状を見分けられます。

etcdの遅延はcontrol plane全体を遅くします。API incidentでは早めにmember healthを調べます。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。hangしているcontrol planeの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。hangしているcontrol planeを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

API、scheduler、etcdのhealthを調べ、control planeの劣化箇所を特定します。

1. API health endpointをprobeし、応答を測定します。
2. schedulerによるPending podとbinding eventを確認します。
3. controllerとscheduler componentのstatic pod logを調べます。
4. etcd member healthとnodeのdisk latency signalを確認します。
5. 劣化したcomponentを特定し、health endpointで回復を確認します。

```bash
kubectl cluster-info
kubectl get --raw=/healthz
kubectl get pods -n kube-system -o wide
kubectl logs -n kube-system etcd-node1 --tail=40
kubectl get componentstatuses 2>/dev/null || kubectl top nodes
```

cluster-infoとraw healthzを使い、APIに到達できるかと応答するかを切り分けます。system namespaceのpodからstatic control plane componentと配置nodeが分かります。etcd logからAPI症状の背後にあるquorumやlatencyのwarningを確認します。全体の手順ではscheduler podに関するeventからbinding停止を確かめます。複数の確認を組み合わせ、すべてをrestartするのではなく劣化したcomponentを割り当てます。

| Component | 障害時の症状 | 最初のprobe |
|---|---|---|
| API server | kubectlがhangまたはerror | /healthzと/readyz |
| Scheduler | bindされないPending pod | pod eventとscheduler log |
| Controller manager | replicaとendpointの更新停止 | controller logとcondition |
| etcd | すべてが遅い、または利用不可 | member healthとlog |

## よくある落とし穴

- **証拠なしにcomponentをrestartする。** 先に証拠を集め、その後で対処します。endpointをprobeします。
- **static manifestを安易に編集する。** HA clusterでは変更を調整します。編集前にlogを読みます。
- **control planeの停止をworkloadのせいにする。** componentがworkloadを支えています。platform healthを調べます。
- **etcd latencyを無視する。** disk同期の遅延が全体に波及します。member healthを確認します。
- **healthzとreadyzを混同する。** livenessとreadinessは異なります。両方を意図してprobeします。

## 試験のポイント

- APIとcomponentのhealth endpointをprobeする。
- static control plane podとmanifestを見分ける。
- scheduler、controller、APIの障害を症状から特定する。
- control plane劣化時にetcd member healthを調べる。

## まとめ

- まずhangしているcontrol planeを含め、変更前のcluster stateを読み取ります。
- **Component healthは直接probeできる。** API serverの/healthz、/readyz、/livez endpointは、load balancerやkubeletに対してlivenessとreadinessを区別して示します。
- **Static podでcontrol plane binaryを実行する。** kubeadmのcontrol plane componentは、各control plane node上でkubeletが管理するstatic podとして動作し、/etc/kubernetes/manifestsのmanifestで定義されます。
- **Schedulerとcontrollerの障害症状は異なる。** schedulerが停止すると、APIは正常でもbinding eventのないPending podが残ります。
- **etcd healthは全体の基盤。** etcdはcluster stateを保存します。latency上昇やquorum lossが起きると、API write、watch、leader electionがまとめて劣化します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
