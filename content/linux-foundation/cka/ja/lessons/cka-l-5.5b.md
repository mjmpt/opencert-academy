---
id: cka-l-5.5b
exam: cka
lang: ja
title: "Network debugのまとめ: DNS、policy、pathの総合診断"
summary: "DNS、NetworkPolicy、endpoint、routingの証拠を組み合わせ、複数原因が絡むnetwork incidentを解決します。"
---

## シナリオ

change windowの後に3つの症状が同時に発生します。一部のpodでDNSが失敗し、あるServiceに到達できず、以前は許可されていた通信がtimeoutします。単一原因だという仮説はどれも当たりません。管理者はDNS、policy、endpoint、node配置の証拠をmatrixに整理し、同じ時間帯の独立した障害2つに加えて、以前からあったselector errorを見つけます。このまとめではnetworking curriculumを統合してdebugします。

## 押さえておく知識

### 複数原因のincidentには証拠matrixが必要

change windowでは独立した障害が一緒に起きることがあります。管理者は各症状について、DNS応答、sliceの内容、両方向のpolicy許可、clientのnode配置を表にします。証拠matrixを使えば、原因を1つに決めつけず、症状ごとに仮説を除外できます。このシナリオのmatrixでは、namespace AはDNS egressが拒否され、namespace Bはselector driftでsliceが空になり、namespace Cではpolicyによる正しい拒否を障害と誤解していました。matrixで整理すれば、1つの問題を直しただけで残り2つがあるのに解決と宣言することを避けられます。

症状を各層に対応付けます。複数の障害がまとめて発生したwindowに独立した原因が隠れています。

### Policyの方向性を確認するとmatrixの半分を解釈できる

送信元のegress許可と宛先のingress許可が両方揃うと通信できます。DNS egress、database ingress、応答経路の影響もmatrixで確認します。このシナリオでtimeoutした通信はegressが許可されていたものの、宛先namespaceのpolicyが古いlabelを使い、podを正しく選択していませんでした。deploymentでpod名が変わった後にlabelがずれ、policyの対象が気付かれず外れていました。定期的にlive pod labelとselectorを比較してpolicyを監査します。DNSとpolicyを合わせて調べることは、domain fiveで問われるnetworking総合能力です。

両方向のpolicyとlive labelを確認します。policyが選択するのは意図ではなく実際のobjectです。

### Node配置で多くのnetwork症状の範囲が決まる

client podが配置されたnodeによって、kube-proxyの挙動、CNI plugin state、anti-affinityの結果が変わります。別nodeのpodからprobeを繰り返せば、cluster全体の障害かnode内だけの障害か区別できます。このシナリオの到達できないServiceは2つのnodeからは使えましたが、proxy stateが古いnodeからだけ失敗しました。配置を考慮して5分間probeすれば、何時間もcluster全体を推測する必要がなくなります。debug用podは、必要ならnode selectorを設定して、試験ごとに意図したnodeへ配置します。

nodeを変えてprobeします。配置を確認するとcluster全体の謎をnode内の障害に絞り込めます。

### 回復の確認でmatrix全体を再実行する

各障害に対し、DNS egressの許可、selectorの修正、kube-proxyのrestartなど個別の修正を行います。各修正後は失敗していたprobeと、以前は通っていた通信のregression probeを再実行します。管理者は意図した通信matrix全体が回復し、意図的に拒否する通信も拒否され続けるまで完了にしません。試験のまとめtaskでは、単一症状の解消より完全なconnectivity matrixが採点されます。network troubleshootingは雰囲気ではなく、証拠をそろえた表で終了します。

incidentは期待どおりの拒否も含め、matrix全体が確認できてから終了します。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。3つの障害が発生したchange windowの場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。3つの障害が発生したchange windowを単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

3つの症状があるnetwork incidentを証拠matrixで解決します。

1. 初期probeから症状と層のmatrixを作ります。
2. 影響を受けた通信ごとにDNS、slice、pod IP、ClusterIPを試します。
3. NetworkPolicy selectorをlive pod labelとnamespace labelに照らして監査します。
4. 別node上のpodから主要なprobeを繰り返します。
5. 原因ごとに修正し、拒否を含むmatrix全体を再確認します。

```bash
kubectl exec deploy/probe-a -- nslookup postgres.database.svc.cluster.local
kubectl get networkpolicy -A
kubectl get endpointslices -n database
kubectl get pods -A -o wide | head -20
kubectl exec deploy/probe-a -- curl -s --max-time 5 http://api.production.svc.cluster.local/health
```

影響を受けたnamespaceからのDNS、全namespaceのpolicy一覧、到達できないServiceのslice内容からmatrixを埋め始めます。pod配置の一覧でnode内だけの原因かを検討します。異なるclientからServiceをcurlし、対象を絞った修正後も各症状が残っているか確認します。拒否すべき通信も含めてすべて再実行し、宣言ではなく証拠でincidentを終了します。

| 証拠 | 特定できる障害 | 修正の方向 |
|---|---|---|
| 1つのnamespaceだけDNS失敗 | Egress policyがDNSを拒否 | CoreDNSへのegressを許可 |
| podはReadyだがsliceが空 | Selector labelのずれ | Service selector labelを合わせる |
| 1 nodeだけ失敗 | kube-proxy stateの陳腐化 | そのnodeのproxyをrestart |
| policyが正しくてもtimeout | Label driftによりpolicy対象が外れた | selectorをlive stateと照合 |

## よくある落とし穴

- **原因は1つだと思い込む。** change windowには複数の障害がまとまって起きます。症状ごとにmatrixを作ります。
- **live labelを監査せずpolicy YAMLだけを見る。** driftで意図した対象から外れる場合があります。現状と比較します。
- **1つの配置からしかprobeしない。** node障害が全体の障害に見えます。別nodeから繰り返します。
- **1つの障害を直して終了する。** 残りの障害が隠れています。matrix全体を再実行します。
- **期待する拒否を確認しない。** 許可範囲を広げすぎてもapplyは成功します。拒否すべき通信は引き続き拒否されることを確認します。

## 試験のポイント

- 複数原因のincidentに証拠matrixを作る。
- policy selectorをlive labelに照らして監査する。
- client podのnode配置で障害範囲を特定する。
- connectivity matrix全体で回復を検証する。

## まとめ

- まず3つの障害が発生したchange windowについて、変更前のcluster stateを読み取ります。
- **複数原因のincidentには証拠matrixが必要。** change windowでは独立した障害が一緒に起きることがあります。
- **Policyの方向性を確認するとmatrixの半分を解釈できる。** 送信元のegress許可と宛先のingress許可が両方揃うと通信できます。
- **Node配置で多くのnetwork症状の範囲が決まる。** client podが配置されたnodeによって、kube-proxyの挙動、CNI plugin state、anti-affinityの結果が変わります。
- **回復の確認でmatrix全体を再実行する。** 各障害に対し、DNS egressの許可、selectorの修正、kube-proxyのrestartなど個別の修正を行います。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
