---
id: cka-l-5.5
exam: cka
lang: ja
title: "Serviceとnetwork pathのtroubleshooting"
summary: "DNS、endpoint、selector、port、kube-proxyの各層を順に調べてService障害を診断します。"
---

## シナリオ

正常に見えるAPI Serviceにclientが接続しようとすると失敗します。podはReadyでDNSも名前を解決しますが、trafficは届きません。管理者はDNS応答、EndpointSlice、selector label、port mapping、node上のkube-proxy stateの順に調査します。Serviceのtroubleshooting手法は各lessonをつなぐnetworking competencyのまとめです。

## 押さえておく知識

### Debugの順番はtrafficの層に沿う

最初にDNS解決を試し、次にEndpointSlice、pod IPへの直接接続、client podからのService IP、最後に外部への経路を確認します。各層が正常なら、その下にある原因候補を除外できます。このシナリオではDNS解決とendpoint一覧、pod IPへの接続が正常ですがClusterIPだけ失敗したため、kube-proxyの設定またはService port mappingに絞り込めます。層を順番に調べれば、原因不明のservice障害を二分探索のように切り分けられます。試験simulationでは各層に障害が仕込まれ、順序だった除外が求められます。

DNS、endpoint、pod IP、ClusterIP、edgeの順に調べます。層を1つずつ除外します。

### Selectorとsliceがよくある見えにくい障害原因

Service selectorとpod template labelが一致しないと、Deploymentが正常でもEndpointSliceは空になります。readiness failureでも一時的にsliceが空になり、似た症状が出ます。port名の不一致でも同様にtargetPortの解決ができません。管理者はnetwork pluginを調べる前に、selector labelとpod label、sliceの内容を比較します。健康そうなobjectで起きる見えにくい障害は、反証されるまではselectorの問題と考えます。training scenarioで最もよくあるService停止patternです。

podがReadyなのにsliceが空なら、selectorまたはport名の不一致を疑います。

### kube-proxyがforwarding stateを設定する

kube-proxyはServiceとsliceを監視し、clusterの設定に応じたiptables、IPVS、nftables modeでnodeのnetworking ruleを設定します。あるnodeでproxy stateが古くなると、他nodeでは正常でも、そのnode内のClusterIP経路が壊れることがあります。node内だけで発生するService障害は、そのnodeのproxyまたはCNIを示します。API上のstateを修正した後、kube-proxy podをrestartすると古い設定が解消する場合があります。このシナリオでは複数node上でclient podを配置して試験し、node内に限られる障害と判明しました。

node内だけのClusterIP障害は、そのnodeのkube-proxy stateを疑います。

### 外部経路ではNodePortとload balancer層も加わる

NodePortの障害ではnode firewallやport rangeの確認が加わります。LoadBalancer障害ではcloud provisioningが加わり、external IPがpendingであることが表示されます。Ingress障害では、edgeのlessonで扱うcontrollerとTLSの層が加わります。管理者は調査を始める際、どの範囲の到達性に問題があるかを特定します。内部ClusterIPは正常で外部だけ失敗するなら、edge層に絞れます。Service typeによって調査対象となる層が異なるため、incidentの初期に範囲を決めます。

まず範囲を決めます。internal、NodePort、load balancerでは調べる層もprobeも異なります。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。正常に見えるのにtrafficを受け付けないServiceの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。正常に見えるのにtrafficを受け付けないServiceを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

層ごとの試験を順に行い、node内に限られるService障害を特定します。

1. client podからService FQDNを名前解決します。
2. EndpointSliceを一覧表示し、Ready addressとportを確認します。
3. pod IPに直接curlし、backendが正常か確認します。
4. 別node上のpodからClusterIPにcurlし、障害範囲を絞ります。
5. 影響nodeのkube-proxyをrestartし、ClusterIPを再試験します。

```bash
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
kubectl get endpointslices -l kubernetes.io/service-name=api -n production
kubectl exec deploy/client -- curl -s http://10.244.2.11:8080/health
kubectl exec deploy/client -- curl -s http://10.96.0.20/health
kubectl get pods -n kube-system -l k8s-app=kube-proxy -o wide
```

DNS lookupで名前解決の層を確認します。EndpointSlice一覧からforwarding先とportを確かめます。pod IPへの直接curlでServiceの仕組みから切り離してbackendを検証します。異なるnodeに配置したclientからClusterIPへcurlし、障害がnode単位か特定します。kube-proxy podの配置情報から、対象を絞ったrestart後の検証を計画します。

| 層の試験 | 成功時に除外できる対象 | 失敗時に疑う対象 |
|---|---|---|
| DNS nslookup | 名前解決とCoreDNS | DNSまたはobject名 |
| EndpointSlice | selectorとreadiness | labelまたはprobe |
| Pod IPへのcurl | CNIとapplication | backendまたはnetwork path |
| ClusterIPへのcurl | kube-proxy設定 | node proxy state |

## よくある落とし穴

- **理由なくServiceをrestartする。** 層を調べれば障害を絞れます。順に確認します。
- **sliceが空なのを無視する。** Ready podがいてもendpointがないことがあります。最初にsliceを一覧表示します。
- **client pod 1つだけで結論を出す。** node内の障害を見落とします。複数nodeから試します。
- **internal障害に外部経路を試す。** 調査対象は障害の範囲で決まります。internalから始めます。
- **port名の不一致を見落とす。** 名前付きportは解決が必要です。targetPortの参照を比較します。

## 試験のポイント

- Service障害を層ごとに切り分ける。
- DNS、slice、pod IP、ClusterIPの順に確認する。
- node内の障害をkube-proxy stateに絞る。
- internal障害の層とexternal edge層を区別する。

## まとめ

- まず正常に見えるのにtrafficを受け付けないServiceについて、変更前のcluster stateを読み取ります。
- **Debugの順番はtrafficの層に沿う。** 最初にDNS解決を試し、次にEndpointSlice、pod IPへの直接接続、client podからのService IP、最後に外部への経路を確認します。
- **Selectorとsliceがよくある見えにくい障害原因。** Service selectorとpod template labelが一致しないと、Deploymentが正常でもEndpointSliceは空になります。
- **kube-proxyがforwarding stateを設定する。** kube-proxyはServiceとsliceを監視し、clusterの設定に応じたiptables、IPVS、nftables modeでnodeのnetworking ruleを設定します。
- **外部経路ではNodePortとload balancer層も加わる。** NodePortの障害ではnode firewallやport rangeの確認が加わります。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
