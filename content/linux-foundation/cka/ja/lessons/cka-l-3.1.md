---
id: cka-l-3.1
exam: cka
lang: ja
title: "pod間接続とcluster network model"
summary: "flat pod networking、pod IP、namespaceを説明し、Serviceでpodへの安定した接続を提供します。"
---

## シナリオ

developerが別nodeからpod IPへcurlすると、podがrestartして新しいIPを得るまで通信できます。teamはcluster network modelを学びます。各podには相互に到達可能なIPが割り当てられますが、IPは一時的な識別子です。Serviceが安定したendpointを提供します。pod接続の概念は、その後のService、ingress、policyに共通します。

## 押さえておく知識

### Modelでは全podにcluster内IPを割り当てる

Kubernetes networkingでは各podがIP addressを持ち、同じpod内のcontainer間通信はNATなしで行います。同じnode上のagentもnode上のpodへNATなしで通信します。CNI pluginはnode networkやoverlayを設定し、このflat modelを実現します。異なるnode上のpod同士もport mapping proxyを介さずIPで直接通信します。container portをhost portに公開するDocker型の仕組みを前提としないのは意図的です。applicationはhost portではなくDNSとServiceを通じてpeerを見つけます。

Flat networkでは各podにIPがあります。containerからhost portへの変換はありません。

### Pod IPは一時的でServiceは安定する

podを作り直すとIP addressが変わります。Serviceは固定ClusterIPとDNS nameを持ち、Ready podを示すendpointを維持します。cluster内からpod IPへ直接接続する方法はnetwork層の診断には使えますが、production trafficにはServiceを使います。管理者は障害時にpod IPへcurlしてCNIを確認し、本当の原因がService selectorならその設定を直します。試験taskではpod IP reachabilityとService discoveryを区別します。前者はCNI、後者はendpointやDNSなど異なる層の切り分けになります。

Pod IPは接続経路の診断に使います。production trafficはServiceへ送ります。

### Pod network namespace内でcontainerが通信する

各podは独自のnetwork namespaceを持ち、loopbackとinterfaceをpod内のcontainerで共有します。同じpodのcontainerはlocalhost経由で通信できます。host network podはnode agentやperformance用途でこのmodelを意図的に使いません。network namespaceはport conflictもpod単位にします。同じportを使う別pod同士は競合しません。namespaceの境界を理解するとlocalhostの挙動やhostNetwork例外のriskを説明できます。

localhostはnodeではなくpodを指します。hostNetworkを使う場合を除きます。

### Connectivityは層ごとに下から診断する

pod間IP接続の失敗ではCNI、route、NetworkPolicyを調べます。Service nameで接続できない場合はDNS、selector、endpointを調べます。外部通信の失敗ではさらにingressやgatewayの層を確認します。管理者はdebug podから各層を順に試し、全体の原因を推測しません。kubectl exec後にcurlまたはwget、DNSにはnslookup、node routeにはnode上の調査toolを使います。この層ごとのmodelはdomain 5のtroubleshootingでも使う方法で、ここではarchitecture理解として練習します。

まずIP接続、次にendpoint、DNS、最後にedge層を調べます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。pod IPを固定している設定ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

pod IPを固定している問題への対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

flat pod networkingを検証し、その上にあるService層を確認します。

1. nodeをまたぐpod IPを調べ、pod間で直接curlします。
2. podをrestartしてIPが変わり、Service IPは変わらないことを確認します。
3. pod内でexecを実行し、container間のlocalhost接続を確かめます。
4. Service DNS nameを解決し、endpointとpod IPを比較します。
5. 模擬障害がnetworkのどの層かを判定します。

```bash
kubectl get pods -o wide
kubectl exec deploy/client -- curl -s http://10.244.1.15:8080/health
kubectl get svc,endpoints
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
```

pod一覧でnode配置とflat network上のIPを確認します。pod IPへのcurlはServiceを介さずCNI routingを検証します。Serviceとendpointの一覧で一時的IPの上にある安定層を見ます。client podからDNSを引けば、名前解決も含めた接続を確認できます。

| 層 | 安定した識別子 | 障害の症状 |
|---|---|---|
| Pod IP | なし。一時的 | pod再作成後に接続できない |
| CNI routing | node network設定 | node間IPのtimeout |
| Service ClusterIP | 固定virtual IP | selectorまたはendpointの問題 |
| DNS name | 安定したservice discovery | NXDOMAINまたは誤った応答 |

## よくある落とし穴

- **clientにpod IPを固定する。** restartで参照が壊れます。Service DNS nameを使います。
- **host port公開を想定する。** podはnodeと別namespaceです。Serviceで公開します。
- **IP接続失敗をDNSのせいにする。** 層が異なります。先にpod IP接続を確認します。
- **hostNetwork例外を忘れる。** nodeのnetwork namespaceを共有し、port前提が変わります。用途を限定します。
- **層ごとの試験を省略する。** 全体を推測すると調査時間が増えます。順に確認します。

## 試験のポイント

- flat pod networking modelを説明する。
- pod IPとService identityの違いを区別する。
- pod network namespaceとlocalhostの範囲を理解する。
- 接続障害をnetwork層ごとに診断する。

## まとめ

- pod IPを設定へ固定する前に、現在のcluster状態を読み取ります。
- **Modelでは全podにcluster内IPを割り当てる。** podごとにIPを持ち、pod内containerと同一nodeのagentはNATなしで通信します。
- **Pod IPは一時的でServiceは安定する。** podを作り直すとIPが変わります。
- **Pod network namespace内でcontainerが通信する。** podはcontainerで共有するloopbackとinterfaceを持ちます。
- **Connectivityは層ごとに下から診断する。** pod IP障害ではCNI、route、NetworkPolicyを調べます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
