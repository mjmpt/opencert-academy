---
id: cka-l-3.6
exam: cka
lang: ja
title: "CoreDNS: cluster名前解決service"
summary: "CoreDNSを運用し、設定を確認してService DNSの名前解決障害を診断します。"
---

## シナリオ

podから突然すべてのServiceを名前解決できなくなりましたが、外部nameは引き続き解決します。設定変更後にCoreDNS podがCrashLoopingしています。管理者はCoreDNS ConfigMapを確認し、壊れたserver blockを修正して、cluster全体で名前解決が戻ることを見届けます。DNS障害はapplication停止のように見えるため、CoreDNS運用はCKAの明示的なcompetencyです。

## 押さえておく知識

### CoreDNSはcluster discovery recordを提供する

CoreDNSはkube-system namespace内のDeploymentとして動作し、kube-dns Serviceを通じて利用できます。Kubernetes API objectをwatchし、Service、endpoint、headless Serviceのpod単位name、cluster.local zoneのnamespaceについてrecordを応答します。外部nameは設定に従いupstreamへforwardします。podのresolv.confにはcluster DNS IPが設定され、ndotsとsearch domainで短縮nameの扱いが決まります。事例ではCorefileの編集箇所を見て障害の起点を特定します。DNSは壊れるまで目立たない、clusterの重要infrastructureです。

CoreDNSはdiscovery infrastructureです。設定をproduction codeとして扱います。

### Serviceとendpointのrecordは状態に追随する

Service DNS responseはServiceとendpoint objectから継続的に作られます。selectorやreadiness変更があれば、DNSをrestartせずに反映されます。NXDOMAINはnameまたはnamespaceが存在しないことを示します。NODATAや空responseはnameは存在しても該当recordやportがない場合に起きます。SERVFAILはupstream到達やresolver内部のerrorです。管理者は診断時にNXDOMAINとtimeoutを区別します。前者はService不足、後者はresolver障害など原因が異なります。

NXDOMAIN、空response、SERVFAILは別の障害です。結果を正確に区別します。

### Corefile ConfigMapに設定を保存する

coredns ConfigMapにはpluginを含むCorefile server blockが保存されています。kubernetes zone handling、upstream forward、cache、health、reload、metricsなどを設定します。ConfigMap更新後にreload pluginが取り込む場合や、versionに応じてpod rolloutが必要な場合があります。syntax errorがあるとCoreDNS podはCrashLoopし、logにparse errorが示されます。事例ではserver blockのbrace不足により障害が起き、1分以内にpod logへ表示されました。CoreDNSの変更も他のproduction設定と同じ手順で行います。

Corefile syntax errorでDNS podはCrashLoopします。logにparse errorが示されます。

### Clientからresolverへ順にdebugする

影響podからnslookupまたはdigでFQDNを調べ、次にCoreDNS Service IPへ直接digし、その後CoreDNS pod、log、Corefileを確認します。hostのresolv.conf問題はcluster DNS障害と異なる範囲の問題です。管理者はnode側の名前解決とpod側を比較してscopeを特定します。試験taskでも同じ手順でDNS outageを調べます。CoreDNS metricとhealth endpointは復旧時のreadiness確認にも役立ちます。

pod、Service IP、pod、log、Corefileの順に調べます。各層で原因を絞ります。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。cluster全体のDNS障害ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

cluster全体のDNS障害を直す作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

CoreDNS設定を修正し、podから名前解決できることを確認します。

1. application podからnslookupし障害を再現します。
2. CoreDNS pod、log、coredns ConfigMapのCorefileを確認します。
3. review済み変更でsyntax errorを修正します。
4. CoreDNSをreloadまたはrolloutし、podがReadyになるまで監視します。
5. podからService FQDNと外部nameの解決を確認します。

```bash
kubectl exec deploy/api -n production -- nslookup api.production.svc.cluster.local
kubectl get pods -n kube-system | grep coredns
kubectl logs -n kube-system -l k8s-app=kube-dns --tail=30
kubectl get configmap coredns -n kube-system -o yaml | head -60
```

clientのnslookupで利用者が見る障害を再現します。CoreDNS pod statusとlogから、設定parse errorによるCrashLoopを特定します。ConfigMapを調べ、修正前に壊れたCorefile server blockを見つけます。復旧後に同じclient lookupを再試験し、restartへの期待ではなく実際の結果を確認します。

| 症状 | 層 | 対応 |
|---|---|---|
| Service FQDNでNXDOMAIN | object不在 | Serviceとnamespace nameを確認 |
| 全nameがtimeout | resolver停止 | CoreDNS podとlogを確認 |
| 外部nameだけ失敗 | forward pluginまたはupstream | Corefileのforward blockを確認 |
| 短縮nameだけ失敗 | search domain | pod resolv.confを確認 |

## よくある落とし穴

- **backupせずCoreDNSを編集する。** server blockを壊すとDNS outageです。正常なCorefileを保存します。
- **理由なくCoreDNSをrestartする。** parse errorはrestart後も残ります。先にlogを読みます。
- **NXDOMAINをService障害と決めつける。** objectがない場合の応答です。先にnameを確認します。
- **ndotsとsearchの影響を見落とす。** 短縮nameは予想外に展開されます。FQDNで診断します。
- **CoreDNSを1 replicaで運用する。** rollout中にDNS冗長性がありません。複数replicaを保ちます。

## 試験のポイント

- kube-systemのCoreDNS DeploymentとServiceを運用する。
- Corefile設定を読み、安全に修正する。
- NXDOMAIN、空response、SERVFAILの違いを見分ける。
- podからresolverまで順に名前解決をdebugする。

## まとめ

- cluster全体のDNS障害を直す前に、現在のcluster状態を読み取ります。
- **CoreDNSはcluster discovery recordを提供する。** CoreDNSはkube-systemのDeploymentとして動き、kube-dns Serviceから利用します。
- **Serviceとendpointのrecordは状態に追随する。** Serviceとendpoint objectの変更はDNS responseへ反映されます。
- **Corefile ConfigMapに設定を保存する。** coredns ConfigMapにpluginを含むserver blockを保存します。
- **Clientからresolverへ順にdebugする。** podからFQDN、CoreDNS Service IP、pod、log、Corefileの順に調査します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
