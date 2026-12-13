---
id: cka-l-3.3b
exam: cka
lang: ja
title: "Endpoint、headless Service、Service DNS discovery"
summary: "Endpoint object、headless Service discovery、EndpointSlice、ServiceのDNS命名を理解します。"
---

## シナリオ

StatefulSet clientはleaderへ接続するため、どのpodがあるか発見できません。別のServiceではready podが一覧に出るのにconnection refusedとなります。Endpointの仕組みでどちらも説明できます。headless ServiceはpodごとのDNS recordを公開し、EndpointSliceはすべてのService背後にあるready addressを記録します。Service discoveryの知識があれば、推測ではなく状態を調査できます。

## 押さえておく知識

### Endpointにはready podのaddressが登録される

endpoints controllerはService selectorに一致しreadinessを通過したpodのIPとportをEndpoint objectへ登録します。現行clusterではEndpointSliceが利用されます。kube-proxyはsliceを使ってtraffic転送を構成します。Service YAMLが正しくてもendpointが空ならtraffic経路はありません。readiness、terminating状態、port nameはいずれもslice内容に影響します。事例のconnection refusedはselectorではなく、readiness probe failureによりendpointが空になったことが原因でした。Service incidentではDNSの次にendpointを一覧します。

Endpointが空なら経路はありません。endpointを作るのはreadinessで、Deploymentではありません。

### Headless Serviceはpod単位のDNSを公開する

clusterIPをNoneにしたServiceはheadlessです。virtual IPはなく、DNSはすべてのendpoint A recordを返します。StatefulSetではpodにpodname.service.namespace.svc.cluster.local形式の安定hostnameを割り当て、peer discoveryにheadless Serviceを使います。clientはDNS queryで全pod addressを取得し、自分で接続先を選びます。事例のdatabase peerはheadless recordとapplication election logicでleaderを見つけます。headless discoveryはstateful coordinationやclient側load balancingに適します。

Headless ServiceのDNS responseはpod一覧です。stateful peerの発見に使います。

### Service DNS名を正確に使う

完全修飾名はservice.namespace.svc.cluster.local形式です。同じnamespaceのclientはsearch domainにより短縮名を使えます。named portにはSRV recordが使われます。DNS TTLやcacheによってendpoint更新時に古い応答が数秒残る場合があります。CoreDNSはcluster stateのwatch結果からrecordを提供します。短縮名はnamespaceが違うと失敗し、FQDNなら動くことがあります。障害時、管理者はまずFQDNを試し、search domainに関する推測を避けます。

まず完全修飾名を試します。search domainによる曖昧さを除けます。

### EndpointSliceで大規模fleetのdiscoveryを分割する

EndpointSliceはひとつのServiceのendpoint addressを複数objectに分割します。大規模fleetで単一Endpoints objectが大きくなり、etcdへ負荷を与える問題を抑えます。sliceごとのtopology情報はtopology-aware routing hintにも使われます。kube-proxyはsliceを直接読みます。試験範囲ではsliceはEndpointの実装詳細ですが、kubectl get endpointslicesで確認できます。事例ではnode drain中にzoneごとのready addressを調べます。規模が大きくなればdiscovery内部も確認対象になります。

EndpointSliceは大きなEndpoints objectを置き換えます。必要時はEndpointsと同様に調べます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。database peerが見つからない場合はkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

database peerが見つからない問題への対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

headless stateful serviceと壊れたClusterIP Serviceのdiscoveryを診断します。

1. API ServiceのEndpointSliceを一覧し、ready podと照合します。
2. readinessを壊し、sliceが空になる様子を確認します。
3. database peer用headless Serviceを作り、DNSをqueryします。
4. StatefulSet memberごとのhostnameを解決します。
5. readinessを戻し、sliceにaddressが戻ることを確認します。

```bash
kubectl get endpointslices -n production
kubectl get endpoints api -n production
kubectl exec deploy/api -n production -- nslookup db-headless.database.svc.cluster.local
kubectl exec deploy/api -n production -- nslookup db-0.db-headless.database.svc.cluster.local
```

slice一覧はService背後のready addressを示し、kube-proxyはそこから転送を構成します。headless DNSはvirtual IPではなくpod IPを返します。pod単位hostnameをqueryすればStatefulSetの安定命名を検証できます。故障時と復旧後を比べると、Service objectではなくdiscovery objectが転送の実態を示すと分かります。

| Object | 状態の情報源 | 診断での用途 |
|---|---|---|
| Service | 宣言されたportとselector | 作成すべき構成 |
| EndpointSlice | ready pod address | trafficが到達する先 |
| Headless DNS | podごとのA record | Stateful peer discovery |
| Pod readiness | probe結果 | sliceの変化理由 |

## よくある落とし穴

- **routingの実態をService YAMLだけで判断する。** traffic転送はsliceを参照します。sliceを一覧します。
- **短縮DNS nameを推測する。** namespaceでsearch結果が変わります。FQDNを試します。
- **単一IPを期待するclientにheadless Serviceを使う。** DNSは複数podを返します。client側で選ばせます。
- **空endpointをDNSのせいにする。** readinessが先にsliceを空にしています。probeを確認します。
- **terminating endpointを見落とす。** drain中は一時的に残る場合があります。過渡状態を考慮します。

## 試験のポイント

- Service背後のEndpointSliceを確認する。
- pod単位DNS discoveryにheadless Serviceを使う。
- Service DNS naming ruleを正確に適用する。
- readinessからsliceまでdiscovery障害を追跡する。

## まとめ

- database peerが見つからない問題を調べる前に、現在のcluster状態を読み取ります。
- **Endpointにはready podのaddressが登録される。** endpoint controllerはselectorとreadinessに一致するpodを登録します。
- **Headless Serviceはpod単位のDNSを公開する。** clusterIPをNoneにするとvirtual IPを持たず、DNSがendpoint addressを返します。
- **Service DNS名を正確に使う。** 完全修飾名はservice.namespace.svc.cluster.localです。
- **EndpointSliceで大規模fleetのdiscoveryを分割する。** Serviceのendpoint addressを複数objectへ分けます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
