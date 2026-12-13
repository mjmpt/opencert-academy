---
id: cka-l-3.3
exam: cka
lang: ja
title: "Service: ClusterIP、NodePort、LoadBalancer"
summary: "ClusterIP、NodePort、LoadBalancer Serviceでworkloadを公開し、各到達範囲を理解します。"
---

## シナリオ

内部clientにはAPI用の安定addressが必要です。移行中のpartner systemはnode portを使い、public trafficにはcloud load balancerが必要です。3種類のServiceで到達範囲を分けます。typeを誤るとserviceが隠れたり、監査されないまま外部公開されたりします。Service typeごとのfieldの違いは、実際に確認できるCKA networking taskです。

## 押さえておく知識

### ClusterIPは既定の内部address

ClusterIP Serviceはcluster内だけで到達できるvirtual IPと、service.namespace.svc.cluster.local形式のDNS nameを割り当てます。kube-proxy ruleがClusterIP宛てtrafficをendpoint podへload balanceします。同じnamespace内では短いDNS nameを使えます。事例ではAPI利用者がcluster clientだけなのでClusterIPとして公開します。typeを指定しないとClusterIPが既定です。Headless ServiceはClusterIPを持たず、次のlessonで扱うendpointの直接発見に使います。内部だけであることは制限ではなくsecurity上の特徴です。

ClusterIPは既定で内部用です。DNS nameでcluster内のserviceへ接続します。

### NodePortは全nodeでportを公開する

NodePortはServiceに30000から32767のportを割り当て、すべてのnodeで受け付けてClusterIP経路へ転送します。外部clientは任意のnode IPとnodePortへ接続できます。load balancerのない初期公開、debug、cloud外環境に向いています。事例ではpartner移行の試験だけに一時利用します。NodePortはingress制御を迂回するため、production利用にはfirewall reviewが必要です。NodePortを使うServiceも内部のClusterIPを持ち、ひとつのService objectで両方のaddressを提示できます。

NodePortはedge機能なしの外部公開です。公開portと同じように監査します。

### LoadBalancerはcloud integrationを要求する

LoadBalancer Serviceはcloud providerへload balancerの作成を要求し、外部hostnameまたはIPを公開します。cloud clusterではcloud controller managerがprovisionします。bare metalではMetalLBなどを利用できます。LoadBalancer typeも内部ではNodePort allocationを含みます。事例では費用とattack surfaceを抑えるため、内部APIにLoadBalancerを使いません。provision中はEXTERNAL-IPがpendingのままです。cluster構築直後によくある状態です。

LoadBalancerはcloud integrationです。NodePortを大きくしただけではありません。

### Selectorとportで転送の契約を決める

Service selectorのlabelがpod labelと一致するとendpointが作られます。port fieldではservice portとpod targetPort、TCPまたはUDP protocolを指定し、HTTP semantics用にappProtocolを設定する場合もあります。named target portはcontainer port nameから解決されます。selectorが一致しないとService objectは正常に見えてもendpointが空です。次のlessonではendpoint確認を詳しく扱います。試験taskでは各typeのServiceを作成し、内部DNS、外部nodePort、load balancer IPなどの到達経路を確認します。

Selectorが一致して初めて転送されます。空endpointなら最初にselectorを調べます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。3つの公開範囲を設定するときはkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

3つの公開範囲の設定は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

ひとつのworkloadを3種類の到達範囲で公開し、それぞれの経路を試します。

1. 内部用ClusterIP Serviceを作りDNS nameを解決します。
2. partner移行試験用にnodeへNodePortを公開します。
3. LoadBalancer Serviceを作りprovision状態を確認します。
4. どのtypeでもselectorがendpointを作ることを確認します。
5. 移行試験後に一時NodePortを削除します。

```yaml
apiVersion: v1
kind: Service
metadata: {name: api, namespace: production}
spec:
  type: ClusterIP
  selector: {app: api}
  ports:
  - {name: http, port: 80, targetPort: 8080, protocol: TCP}
```

ClusterIP Serviceはapi.productionのDNS nameをvirtual port 80へ解決し、selectorに一致するpodのport 8080へ転送します。type省略時はClusterIPになり、内部clientだけの利用に適します。named portは上位ingress層でappProtocol対応routingに利用できます。endpoint controllerがendpointを作ることで、Service作成成功とは別にselectorの正しさを証明できます。

| Type | 到達範囲 | 代表的な用途 |
|---|---|---|
| ClusterIP | cluster内部 | service間traffic |
| NodePort | 各node portへの外部接続 | 移行試験、bare metal |
| LoadBalancer | provisionされた外部address | public cloud入口 |
| ExternalName | 外部nameへのDNS alias | hybrid環境の内部参照 |

## よくある落とし穴

- **内部APIにLoadBalancerを使う。** 不要な費用と公開を招きます。ClusterIPで足ります。
- **一時NodePortを残す。** 監査されず公開され続けます。移行後に削除します。
- **selector labelを誤記する。** Serviceは正常でもendpointが空です。endpoint一覧を確認します。
- **nodePortを任意に決められると思う。** 利用範囲は制限されています。割当値を確認します。
- **DNS確認を省略する。** Service objectの存在だけでは名前解決できる証拠になりません。FQDNをcurlします。

## 試験のポイント

- ClusterIP、NodePort、LoadBalancer Serviceを作成する。
- typeごとの到達範囲を説明する。
- portとtargetPortを正しく対応させる。
- selectorからendpointが作られたことを確認する。

## まとめ

- 3つの公開範囲を設定する前に、現在のcluster状態を読み取ります。
- **ClusterIPは既定の内部address。** ClusterIP Serviceは内部用virtual IPとDNS nameを割り当てます。
- **NodePortは全nodeでportを公開する。** Serviceに30000から32767のportを割り当て、各nodeで転送します。
- **LoadBalancerはcloud integrationを要求する。** cloud providerにload balancer作成を依頼し、外部addressを公開します。
- **Selectorとportで転送の契約を決める。** Service selector labelがpod labelに一致するとendpointが作られます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
