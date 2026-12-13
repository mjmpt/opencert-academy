---
id: cka-l-3.4
exam: cka
lang: ja
title: "Gateway API: Ingressを超えるHTTP routing"
summary: "GatewayClass、Gateway、HTTPRoute resourceでdelegationや優先順位を含むingress trafficをモデル化します。"
---

## シナリオ

複数teamがひとつのingress入口を共有し、path routing、header matching、weighted traffic split、namespaceごとのroute委任を必要としています。従来のIngress annotationでは複雑になります。platformはGateway APIを採用し、infrastructure用Gatewayにlistenerを設定します。application teamは各namespaceのHTTPRouteからそのlistenerへ接続します。Gateway APIは最近CKA competencyに加わった明示的な試験範囲です。

## 押さえておく知識

### Gatewayでinfrastructureとrouteを分ける

GatewayClassはcontroller実装とparameterを指定します。Gateway instanceにはport、protocol、hostnameごとのlistenerを設定します。各実装に応じて背後のload balancerやproxyを用意します。application namespaceのRouteはparentRefsを使ってlistenerへ接続し、そのlistenerのallowedRoutes設定がRouteのnamespaceやkindを許可します。この役割分担によりplatform teamは入口を管理し、application teamは共有Ingress objectを書き換えずrouteを管理できます。listenerのTLS terminationはGateway側でcertificateとの関連付けを行います。事例ではteamに共有platform Gatewayの特定sectionへrouteをattachする範囲だけを許可します。

Gatewayはplatformが管理し、HTTPRouteはteamが管理します。型の境界で責任を分けます。

### HTTPRouteで柔軟なroutingを宣言する

HTTPRoute ruleではpath、host、header、query parameter、methodをmatchし、weight付きbackendRefsへforwardします。canary splitに使えます。Filterはheader操作、redirect、URL rewriteなどrequestを変更します。backendRefsはServiceなどを参照します。RouteのGateway attachmentはparentRefsとGateway listenerのallowedRoutesで制御し、別namespaceのServiceを参照するbackendには参照先namespaceのReferenceGrantが必要です。routeが競合する場合、まずmatchのspecificityで優先順位を決めます。同じ場合は作成時刻が古いRouteを優先し、それも同じならnamespace/nameのalphabetical順で決めます。事例ではannotationを調べず、weight 90対10でcanary trafficを分割します。routing機能がIngressに対するGateway APIの利点です。

Weight、header、filterはroutingを指定する第一級fieldです。

### ReferenceGrantでnamespace間のbackend参照を許可する

RouteのGateway attachmentはparentRefsとGateway listenerのallowedRoutesで制御し、ReferenceGrantは使いません。Routeが別namespaceのbackend Serviceを参照する場合は、参照先namespaceにReferenceGrantを作成し、許可するsource namespaceとkind、target kindを明示します。事例のshared GatewayではlistenerのallowedRoutesがteam namespaceのRouteを許可し、RouteのparentRefsが接続先を指定します。別namespaceのbackendを参照する際だけ、そのServiceがあるnamespaceのReferenceGrantで参照を許可します。Gateway APIはnamespaceを意識したsecurity modelを持ちます。試験では、cross-namespace backend referenceの拒否理由を診断するためReferenceGrantの目的を理解します。

Cross-namespace backend参照には、ServiceがあるnamespaceのReferenceGrantが必要です。Gateway attachmentはlistener側で許可します。

### Status fieldでattachmentとprogrammingを確認する

Gateway statusにはlistener conditionとprogrammed addressが表示されます。Route statusにはparentとAccepted TrueまたはFalse、そのreasonが記録されます。listenerとRouteのhostnameにintersectionがなければ、Accepted=FalseとNoMatchingListenerHostnameが示されます。cross-namespace backendにReferenceGrantがない場合は、ResolvedRefs=FalseとRefNotPermittedが示されます。AcceptedとResolvedRefsを別々に確認します。管理者はGatewayを変更する前にHTTPRouteのparent conditionを読み、canary設定をdebugします。status resourceによる可観測性もGateway APIの特徴です。Ingressでは通常addressだけが示され、同じ情報量はありません。

Conditionでacceptanceを確認します。まずstatusからrouteを調べます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。共有入口でtrafficを分割するときはkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

共有入口でtrafficを分割する作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

Gatewayにlistenerを設定し、team namespaceからweight付きHTTPRouteをattachします。

1. clusterで利用できるGatewayClassを調べます。
2. HTTP listener、hostname、namespaceを許可するallowedRoutesを持つGatewayを作ります。
3. team namespaceのRouteがlistenerの条件を満たすか確認します。
4. version間でtrafficを分割するHTTPRouteを作成します。
5. GatewayとRouteのstatus conditionでacceptanceを確認します。

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: api-canary, namespace: team-a}
spec:
  parentRefs:
  - {name: shared-gateway, namespace: platform}
  hostnames: ["api.example.com"]
  rules:
  - matches:
    - path: {type: PathPrefix, value: /api}
    backendRefs:
    - {name: api-v1, port: 80, weight: 90}
    - {name: api-v2, port: 80, weight: 10}
```

この例の2つのbackend ServiceはHTTPRouteと同じteam-a namespaceにあるため、ReferenceGrantは不要です。HTTPRouteはparentRefsを指定してplatform namespaceのshared Gatewayへ接続します。RouteがGatewayと異なるnamespaceにあることだけを理由にReferenceGrantを作る必要はありません。Gateway listenerのallowedRoutesがRoute attachmentを許可している必要があります。この例のbackend ServiceはRouteと同じnamespaceなのでReferenceGrantも不要です。別namespaceのbackend Serviceを参照する場合は、Serviceのあるnamespaceにその参照を許可するReferenceGrantを作ります。ruleはhostとpath prefixをmatchし、backend Serviceへweight 90対10でtrafficを分けます。親conditionでcontrollerからのacceptanceや拒否理由を確認します。

| Resource | 管理者 | 目的 |
|---|---|---|
| GatewayClass | platformまたはvendor | controller実装の選択 |
| Gateway | platform team | listener、address、TLS入口 |
| HTTPRoute | application team | routingとtraffic分割rule |
| ReferenceGrant | backendの参照先namespace | namespace間resource参照を許可 |

## よくある落とし穴

- **Ingress annotationをそのまま移植する。** Gateway APIはroutingをresourceとして表します。annotationではなく意図を組み直します。
- **Cross-namespace参照に必要なReferenceGrantを忘れる。** backend Serviceの参照先namespaceにGrantを作ります。
- **teamごとにGatewayを作り乱立させる。** shared Gatewayを使い、Routeだけを委任します。
- **parent condition reasonを読まない。** 拒否理由がstatusにあります。最初に確認します。
- **観測なしにweightを分割する。** canaryにはmetricが必要です。dashboardと併用します。

## 試験のポイント

- GatewayClassとGateway listenerで入口をモデル化する。
- HTTPRouteのmatch、filter、weightでtrafficをroutingする。
- listener allowedRoutesでRoute attachmentを制御する。
- backendのnamespaceにReferenceGrantを作りcross-namespace参照を許可する。
- status conditionからacceptanceをdebugする。

## まとめ

- shared entry pointでtrafficを分割する前に、現在のcluster状態を読み取ります。
- **Gatewayでinfrastructureとrouteを分ける。** GatewayClassはcontroller実装とparameterを定義します。
- **HTTPRouteで柔軟なroutingを宣言する。** path、host、header、query、methodをmatchし、weight付きbackendRefsへforwardします。
- **ReferenceGrantでnamespace間のbackend参照を許可する。** Grantで許可するsourceとtargetを指定します。Gateway attachmentはparentRefsとlistener allowedRoutesで制御します。
- **Status fieldでattachmentとprogrammingを確認する。** Gateway statusにはlistener conditionとprogrammed addressが示されます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
