---
id: cka-l-3.2
exam: cka
lang: ja
title: "NetworkPolicyでpodを選択しtrafficを許可する"
summary: "podとnamespace selector、ingressとegress rule、port指定を含むNetworkPolicyを定義します。"
---

## シナリオ

現在、すべてのpodからcluster内のすべてのdatabaseへ接続できます。development toolからproduction dataにも到達できます。security reviewでは最小限の接続だけを許可するよう求められました。database portへ到達できるのはAPI namespaceだけで、他からのegressも許可しません。NetworkPolicyに意図を宣言し、管理者はdefault denyの後に明示的なallow ruleを適用します。policy定義はCKAの明示的なcompetencyです。

## 押さえておく知識

### Policyはnamespace内のpodを選択する

NetworkPolicyは、policyと同じnamespaceでpodSelectorが選ぶpodに適用されます。空のpodSelectorはnamespace内のすべてのpodを選びます。policyは許可を加算する仕組みです。複数policyのruleは合成され、deny ruleを記述する構文はありません。Calico、Cilium、kube-routerなどCNI pluginがNetworkPolicyに対応している必要があります。対応pluginがなければYAMLを適用しても通信は制御されません。管理者はruleを書く前にCNIが実際にenforceすることを確認します。試験環境ではenforcement可能なclusterを前提としますが、検証がないと無効なpolicyを成功と誤認します。

許可は加算されます。CNIがpolicyを実際に適用するか確認します。

### Ingressとegress ruleで通信方向を制御する

ingress ruleでは許可するsourceを指定します。pod label、namespace label、podとnamespaceの組み合わせ、IP block、portなどがあります。egressはpodから外向きの通信を同じ方法で制御します。namespaceSelectorとpodSelectorの両方を持つpeerは、namespace selectorに一致するnamespace内でpod selectorにも一致するpodを選びます。portでprotocolと番号を制限できます。事例ではproduction namespace内のAPI podからdatabaseへTCP 5432で接続するingressだけを許可します。ruleが空のdefault deny policyを先に適用し、必要な通信だけを別policyで開きます。

peer内の複数selectorはすべて一致する必要があります。さらにportで対象を絞ります。

### Namespace selectorでteam全体を対象にする

namespace selector peerはlabelに一致するnamespace内のpodをすべて選びます。pod selectorと組み合わせると、namespaceをまたぐapplication flowを明確に定義できます。name listではなく安定した分類labelを使えるよう、namespace作成時にlabelを付けます。管理者はproduction namespaceにapp=productionを設定し、database policyからそのlabelを選びます。先にlabelを統一しておけば、policy作成が分かりやすくなります。peer semanticsは誤解されやすく、試験taskでもselectorの組み合わせが正確か確認されます。

namespaceには目的を示すlabelを付けます。Policyは伝聞ではなくlabelを参照します。

### Default denyは意図して適用する

NetworkPolicyがないclusterではpod間trafficは既定ですべて許可されます。事例のような過剰許可を変えるには、まずdefault denyを適用し、その後必要なapplication allow ruleを追加します。denyを先に導入するとallowの追加前に通信障害が起きるため、適用順が重要です。管理者はnamespaceごとに段階導入し、各stepの後に接続試験を行います。policy simulation toolはCNIにより異なりますが、podから実際にcurlする方法は共通です。CKAではYAMLの正しさと実trafficの確認の両方が求められます。

Default denyを入れると通信は止まります。stepごとに接続確認しながら適用します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。databaseへの過剰な接続を制限するときはkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

databaseへの過剰な接続を制限する作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

databaseへの接続をproduction内のAPI namespaceからTCP 5432に制限します。

1. CNIがNetworkPolicy enforcementをサポートすることを確認します。
2. database namespaceにingressとegressのdefault denyを適用します。
3. production内のAPI podからport 5432へのallow policyを追加します。
4. API podからの許可通信とstaging podからの拒否を試します。
5. selectorと試験結果をchange ticketに記録します。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: db-allow-api, namespace: database}
spec:
  podSelector: {matchLabels: {app: postgres}}
  policyTypes: [Ingress]
  ingress:
  - from:
    - namespaceSelector: {matchLabels: {team: production}}
      podSelector: {matchLabels: {app: api}}
    ports: [{protocol: TCP, port: 5432}]
```

このpolicyはpostgres podを選び、production labelのnamespace内にあるapi podからTCP 5432へのingressだけを許可します。組み合わせselectorではnamespace labelとpod labelの両方が一致します。事前にdefault denyを適用すれば、他のすべてのsourceは閉じます。許可されるpodと拒否されるpodの両方から試し、YAMLの意図ではなく実際のenforcementを確認します。

| Peer形式 | 対象 | 注意点 |
|---|---|---|
| podSelectorのみ | policy namespace内のpod | 同一namespaceのみ |
| namespaceSelectorのみ | label一致namespaceの全pod | 意図より広い場合がある |
| 両selector | 2つの条件の積集合 | 誤読されやすい |
| ipBlock | 外部CIDR | nodeとpod rangeに注意 |

## よくある落とし穴

- **CNI対応を確認せずpolicyが適用されると思う。** 無効なYAMLでも通信制御は起きません。enforcement pluginを確認します。
- **一斉にすべてdefault denyにする。** allow前に障害が広がります。namespaceごとに導入します。
- **selectorの組み合わせを誤解する。** 両方の条件が必要です。それぞれのpeerから試験します。
- **egress方向を忘れる。** 応答やDNSにegress allowが必要な場合があります。両方向を設計します。
- **namespaceにlabelを付けない。** selectorが何も選びません。先にlabelを統一します。

## 試験のポイント

- policyを適用するpodを正しく選択する。
- peerとportを使ってingress、egress ruleを書く。
- namespace selectorとpod selectorの意味を正確に組み合わせる。
- default denyの後に明示allowを段階導入する。

## まとめ

- databaseへの接続を制限する前に、現在のcluster状態を読み取ります。
- **Policyはnamespace内のpodを選択する。** NetworkPolicyはpolicy namespaceでpodSelectorに一致したpodを対象にします。
- **Ingressとegress ruleで通信方向を制御する。** pod、namespace、IP block、portをpeerとして指定できます。
- **Namespace selectorでteam全体を対象にする。** labelに一致するnamespace内のpodを選択します。
- **Default denyは意図して適用する。** policyがないclusterではpod trafficは既定で許可されます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
