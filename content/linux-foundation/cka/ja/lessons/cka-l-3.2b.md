---
id: cka-l-3.2b
exam: cka
lang: ja
title: "実通信でNetworkPolicyを適用し、debugする"
summary: "実際のprobeでpolicy適用を検証し、通信遮断を調べ、複数policyの相互作用を考慮します。"
---

## シナリオ

policyのapplyは成功しましたが、APIからdatabaseへ接続できず、同じ変更時間帯にDNSも壊れました。管理者は許可podと拒否podの両方からcurlを実行します。default deny egressがCoreDNSへのDNS通信まで遮断していたため、DNS許可を追加します。NetworkPolicy competencyの後半は実通信で適用を検証することです。

## 押さえておく知識

### 実probeでenforcementを証明する

CNIがpolicyの意図どおり通信を制御することを証明できるのはtraffic試験です。許可sourceは接続でき、拒否sourceはpluginのdrop動作に応じてtimeoutまたは拒否になります。関連namespaceとlabelを持つdebug podから試します。管理者はAPIからdatabaseは成功、stagingからdatabaseは失敗、APIからinternetはegress設計に応じた結果となるprobe matrixを作ります。試験scenarioも同様のmatrixを扱います。apply errorがなかったことは、pluginがobjectを処理した証拠がなければenforcementの証明になりません。

Probe matrixでpolicyを証明します。apply出力だけでは不十分です。

### DNS egressの遮断はよくある副作用

default deny egressはCoreDNSへのUDP、TCP通信も遮断し、application portが正しくてもすべての名前解決を壊すことがあります。kube-systemのDNS宛てport 53へのegressを許可します。事例ではpod IPへの接続はできましたが、applicationへ接続できず、DNS egress遮断の症状でした。CNIに応じ、cluster DNS CIDRへのIPBlock peerまたはkube-systemへのnamespace selectorを使います。default deny egressを導入する際は、初期段階からDNS allow ruleを追加します。

DNS許可なしにegressをdenyすると、cluster全体の名前解決を壊します。

### 加算型policyの相互作用を理解する

複数policyが同じpodを選択すると、それぞれのallowが合成されます。明示denyはなく、許可範囲が広がります。上書きされると考える管理者には意外な動作です。sourceのegressとdestinationのingressは別々に制御され、通信には両方の許可が必要です。管理者はdatabaseへのflowを変更する前に、両方向を追跡します。policyの相互作用を理解すれば、incident時に場当たりの修正を繰り返さずに済みます。

flowを成立させるにはegressとingressの両方が許可される必要があります。policyの合成は許可を広げます。

### 接続層を下からdebugする

policyが正しいのにtimeoutする場合、policyより下位のIP reachability、CNI、route、host firewallを調べます。即時拒否ならlistener portかreject actionを疑います。pod IPは通るがService nameが失敗する場合はDNS egressまたはendpointを確認します。管理者は症状に沿って試験順を決め、やみくもにpolicyを編集しません。Calico policy tierのようなCNI固有status toolもありますが、実probeはどのCNIでも使える検証方法です。domain 5のtroubleshootingをnetworkingへ適用する方法です。

timeoutと即時拒否は異なる層を示します。症状に従って確認します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。policy適用後のDNS障害ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

policy適用後のDNS障害への対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

default deny適用後に壊れたdatabase flowを診断します。

1. APIからdatabaseへService nameとpod IPの両方でprobeします。
2. 影響を受けたpodからnslookupでDNSを確認します。
3. namespace policyでCoreDNSへのegressが許可されるか調べます。
4. DNS egress allowを追加して名前解決を再試験します。
5. 修正後もstagingからの禁止flowが失敗することを確認します。

```bash
kubectl exec deploy/api -n production -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
kubectl exec deploy/api -n production -- nslookup postgres.database.svc.cluster.local
kubectl get networkpolicy -n production
kubectl exec deploy/debug -n staging -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
```

Service nameでのcurlとnslookupが失敗し、IPでの接続が成功するならDNS egressが原因です。policy一覧でDNS allowのないdefault deny egressを確認します。kube-systemのport 53へのegress allowを加えると名前解決が復旧します。staging podからのprobeが引き続き失敗すれば、必要な修正だけを加えてdefault denyを維持できたと分かります。

| 症状 | 推定される層 | 最初の確認 |
|---|---|---|
| name失敗、IP成功 | DNS egress遮断 | nslookupとegress policy |
| 両方timeout | ingress遮断またはCNI障害 | probe matrixとpod IP試験 |
| 即時拒否 | listenerなしまたはreject action | portとendpoint |
| 許可podも失敗 | egress側allow不足 | 両方向のpolicy |

## よくある落とし穴

- **probeせずにpolicyを編集する。** 他のflowも壊します。各変更でmatrixを試します。
- **deny ruleにDNS egressを含めない。** 名前解決がcluster全体で止まります。最初にCoreDNSを許可します。
- **deny overrideがあると思う。** policyはallowを合成します。不要な許可ruleを削除します。
- **片方向だけ確認する。** flowには両側が必要です。egressとingressを追跡します。
- **CNI障害をpolicyのせいにする。** policyより下位のtimeoutかを早期にpod IPで確認します。

## 試験のポイント

- 各peerから実probeを行いpolicy適用を確かめる。
- default denyにDNS egress許可を加える。
- 加算型policyの相互作用を説明する。
- 症状から接続層を下りてdebugする。

## まとめ

- policy適用後のDNS障害を直す前に、現在のcluster状態を読み取ります。
- **実probeでenforcementを証明する。** CNIがpolicyの意図どおりtrafficを制御することを実際の試験で確認します。
- **DNS egressの遮断はよくある副作用。** default deny egressはCoreDNSへのresolver trafficを止め、name lookupを壊します。
- **加算型policyの相互作用を理解する。** 同じpodを選ぶ複数policyのallowは合成されます。
- **接続層を下からdebugする。** policyが正しくてもtimeoutする場合はCNI、route、host firewallを調べます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
