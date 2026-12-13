---
id: cka-l-3.5
exam: cka
lang: ja
title: "Ingress controllerとIngress resource"
summary: "Ingress rule、TLS、controllerの挙動で外部HTTP trafficをroutingし、Gateway APIと区別します。"
---

## シナリオ

public trafficをひとつの入口から3つのweb applicationへhostname別に送り、TLS terminationする必要があります。clusterにはIngress controllerがすでにあるため、Ingress resourceではhostとpathからServiceへのruleを宣言します。管理者は将来Gateway APIへ移行するrouteも評価します。Gateway APIが後継ですが、Ingressは広く運用され試験範囲でもあります。

## 押さえておく知識

### Ingress controllerがIngress resourceを実装する

Ingress resourceではhost、path、backend Service、Secretを参照するTLS blockなどのruleを宣言します。Ingress objectだけではtrafficをroutingしません。ingress-nginx、Traefik、cloud controllerなどのcontrollerがIngressをwatchし、proxyを構成して初めて動作します。controller podがdata planeとconfig reloadを実装します。ひとつのcontrollerで複数namespaceのIngressを扱えます。事例ではruleを疑う前にcontroller podがReadyか確認します。controllerが停止中なのにYAMLを原因とする誤診を防ぎます。

controllerがなければIngress YAMLは動作せず、記述だけが残ります。

### RuleでhostとpathをServiceへ結び付ける

hostは受信Host headerに一致し、Exact、Prefix、ImplementationSpecificなどのpath typeで照合します。backendはService nameとportを参照します。設定していればdefault backendが一致しないhostを受け取ります。Prefix matchingは現行仕様ではpath segment単位ですが、過去の実装は異なる場合があります。管理者はapi.example.comのpathをAPI Service port 80へ向けます。rewriteやrate limitのようなannotation機能はcontrollerごとに異なり、portableなIngress標準ではありません。試験taskは標準fieldとcontrollerの役割を扱います。

PortableなIngress fieldはhost、path、backend、TLSまでです。

### TLS terminationでnameによるSecret参照を設定する

IngressのTLS blockは同じnamespaceのkubernetes.io/tls Secretを参照し、保護するhostを列挙します。controllerはingressでTLSを終端してHTTPを転送します。実装によってはTLS passthroughもできます。cert-managerを使うclusterではcertificateからSecretを自動作成できます。事例ではsecret lessonで作ったweb-tls Secretをshop Ingressに結び付けます。certificateとruleのhostnameが違うとbrowser警告が表示されます。

TLS SecretはIngressと同じnamespaceに置き、hostをcertificateと一致させます。

### 新しい設計ではGateway APIを検討する

Gateway APIはより豊富なmatching、weight、delegation、statusを持ち、新しいrouting要件ではIngressに代わる選択肢です。既存controllerやannotationに挙動が組み込まれていればIngressを継続できます。移行では一斉置換ではなくapplicationごとに必要なroute featureを評価します。curriculumではIngressとGateway APIの両方を扱います。両resource modelの違いを理解し、同じ仕組みとして扱わないことが試験で問われます。

Ingressは広く使われている安定方式です。Gateway APIは新設計に適したmodelです。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。3つのhostnameを公開する入口ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

3つのhostnameを公開する入口の作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

ひとつのIngress controllerから3つのhostnameを公開し、TLSを設定します。

1. Ingress controller podと利用可能なIngress classを確認します。
2. host、path、backend ruleを持つIngressを作ります。
3. shop hostname用TLS Secretを紐付けます。
4. 外部からhostname routingとcertificate提示を試験します。
5. Gateway APIへ移行するrouteを2つ選びます。

```bash
kubectl get pods -n ingress-nginx
kubectl get ingress -A
kubectl describe ingress shop -n production
curl -skI https://shop.example.com/ | head
kubectl get secret web-tls -n production
```

ruleを調べる前にcontroller podを確認します。Ingress一覧にはhost ruleとcontrollerが割り当てたaddressが表示されます。describeでrule変換とTLS参照を見ます。外部からのcurlでhost routingとcertificateをまとめて確認し、DNSからcontroller、backend Serviceまでのedge経路を検証します。

| Field | 意味 | 注意点 |
|---|---|---|
| host | 仮想hostの照合 | wildcardとdefault backendの混同 |
| pathType | Exact、Prefix、ImplementationSpecific | segmentの意味が異なる場合 |
| backend | Service nameとport | port nameとnumberの違い |
| tls.secretName | 同じnamespaceのTLS Secret | namespace間参照は不可 |

## よくある落とし穴

- **controllerが動いていない。** ruleは未適用のままです。最初にcontroller podを確認します。
- **path prefixの意味を誤解する。** 単純な文字列prefixとは限りません。実pathで確認します。
- **TLS Secretが別namespaceにある。** Ingress参照はnamespace内です。正しい場所に作ります。
- **annotationがportableだと思う。** 標準外featureはcontroller固有です。新規routingではGateway APIを検討します。
- **default backendへの転送を見落とす。** 未一致hostが予期しない先へ届きます。意図して設定します。

## 試験のポイント

- Ingress controllerとresourceを運用する。
- host、path、backendを標準fieldで設定する。
- hostnameと同じnamespaceのTLS Secretを使う。
- IngressとGateway APIのmodelを区別する。

## まとめ

- 3つのhostnameを公開する前に、現在のcluster状態を読み取ります。
- **Ingress controllerがIngress resourceを実装する。** Ingressはhost、path、backend Service、TLS Secretなどのruleを宣言します。
- **RuleでhostとpathをServiceへ結び付ける。** hostとpath typeで受信requestを照合し、Service nameとportへ送ります。
- **TLS terminationでnameによるSecret参照を設定する。** TLS blockは同じnamespaceのkubernetes.io/tls Secretを参照します。
- **新しい設計ではGateway APIを検討する。** Gateway APIはIngressより豊富なmatching、weight、delegation、statusを持ちます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
