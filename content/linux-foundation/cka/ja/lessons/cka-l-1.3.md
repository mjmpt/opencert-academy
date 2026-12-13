---
id: cka-l-1.3
exam: cka
lang: ja
title: "クラスターのライフサイクルと高可用性control plane"
summary: "version upgradeを含むcluster lifecycleを管理し、高可用性control planeの構成を実装します。"
---

## シナリオ

利用者が増え、単一control planeでは不安が出てきました。API server hostが1台しかないと、すべてのworkloadの判断が単一障害点に依存します。platform teamはcontrol plane nodeを3台にするstacked高可用性構成へ移行し、clusterを一度にminor versionひとつずつupgradeします。node upgradeも事前に練習します。高可用性構成とupgrade順序は、CKA curriculumに明記された上級管理知識です。

## 押さえておく知識

### Stacked HAではcontrol plane nodeを3台運用する

Stacked topologyでは、各control plane nodeがAPI server、scheduler、controller managerとともにetcd memberを実行します。3台なら1台の障害に耐え、quorumを維持できます。clientはload balanced endpoint、またはkubeconfigに列挙した複数endpointを通じてAPI serverへ接続します。control plane nodeをinitまたはjoinするとき、certificateとkeyを共有します。この方式はhardware costと引き換えに障害耐性を得ます。試験ではtopologyの種類、quorumの計算、control plane nodeが2台だと1台の喪失でquorumを失う理由も理解します。

奇数台なら過半数を保ちやすくなります。2台構成は片方を失うだけでquorumを維持できません。

### upgradeはminor versionを一段ずつ進める

Kubernetesは1回の手順でminor versionをひとつだけ上げる方法をサポートします。kubeadm upgrade planで現在versionから利用できる経路を確認します。まずkubeadm upgrade applyでcontrol plane nodeをupgradeし、その後すべてのnodeのkubeletとkubectlを更新します。workerではkubeadm upgrade nodeによりkubelet設定を反映します。version skew policyにより、kubeletはAPI serverより定められた範囲内で古いversionを使えます。CNIとCSI componentにも個別のversion互換性があります。事例では1.31から1.32へ一段ずつ計画してupgradeします。minor versionを飛ばすと未サポート経路になり、version間でAPIが変わることで問題が起きます。

minor versionを一段ずつ進め、control planeを先にupgradeします。versionを飛ばすのは近道ではなく未サポート経路です。

### lifecycleではaddonとcomponentも管理する

cluster lifecycleはversionだけではありません。CNIのupgrade、CSI driverの更新、kube-proxyの変更、長期運用clusterのcertificate rotationも含みます。worker upgrade時にはkubeadm upgrade nodeがkubelet設定を更新します。componentのhealthは、現在の環境で利用できるkubectl確認方法やetcd health endpointを使って確認します。curriculumでlifecycle管理が明示されたのは、試験がinstallだけでなくupgrade順序と高可用性構成の選択も扱うためです。運用手順書ではkubeadm binaryだけでなく、stack全体のversionを管理します。

lifecycleではversion、addon、certificateを管理します。運用手順書にはすべてを記録します。

### 障害領域を考慮して高可用性を実現する

3台のcontrol plane nodeが同じrackにあると、quorumを保ててもrack障害で同時に影響を受けます。実際の高可用性構成では障害領域を分け、単一のinfrastructure障害でquorumを失わないようにします。load balancerのhealth checkはAPI serverのreadinessを確認し、停止したendpointへclientが接続し続けないようにします。一般的なetcd運用ではbackupも重要ですが、現行のCKA curriculumはetcd backup手順を試験competencyに含めていません。試験範囲から外れた内容を練習し続けないよう、この変更も把握します。node数を数える前に、topology設計で障害領域を明示します。

障害領域を分けないquorumは、計算上の可用性にすぎません。nodeを複数の障害領域に配置します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。単一control planeの拡張後は、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

単一control planeの拡張は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

単一control planeからstacked HAへ移行し、minor versionを安全にひとつ上げます。

1. 障害領域に分けてcontrol plane nodeを3台配置し、load balanced endpointを設けます。
2. certificate keyを使ってcontrol plane nodeを追加し、etcd memberのhealthを確認します。
3. kubeadm upgrade planを実行し、minor versionをひとつ上げます。
4. workerのkubeletとkubectlをupgradeし、node versionがskewの範囲内で揃うことを確認します。
5. 1台のcontrol plane nodeへの接続を止め、別endpointからAPIが使えることを確認します。

```bash
kubectl get nodes -o wide
kubeadm upgrade plan
sudo kubeadm upgrade apply v1.32.0
kubectl get nodes
kubeadm upgrade node
kubectl version
curl -sk https://lb.example.com:6443/healthz
```

topologyを先に決めます。障害領域に分散した3台のstacked nodeと、正常なload balancerを用意します。upgrade planで適切な経路を確認してから適用し、skew ruleの範囲でcontrol planeを先に更新します。続いてworkerでkubeadm upgrade nodeを実行し、kubelet設定を更新します。load balancer経由のhealthz probeは、node一覧だけではなくclientの接続経路も確認します。

| Topology | 障害への耐性 | 構成の費用と複雑さ |
|---|---|---|
| 単一control plane | API障害を許容しない | 最小だが脆弱 |
| 3台のstacked HA | control plane 1台の喪失に耐える | 3台のhostとload balancer |
| 外部etcd HA | 独立したetcd clusterで障害に耐える | componentが増える |

## よくある落とし穴

- **minor versionを飛ばしてupgradeする。** 未サポート経路ではAPIに問題が起きます。ひとつずつupgradeします。
- **control planeを2台にする。** いずれか1台の喪失でquorumを失います。奇数台にするか単一構成にします。
- **control planeより先にworkerを更新する。** version skew違反の危険があります。control planeから進めます。
- **同じrackに高可用性nodeを置く。** 同じ障害で同時に停止します。障害領域を分けます。
- **health checkのないload balancerを使う。** clientが停止したAPI serverへ接続します。readinessを適切に検査します。

## 試験のポイント

- quorumと障害領域を考慮してHA topologyを選ぶ。
- clusterをひとつずつminor version upgradeし、順序を守る。
- versionだけでなくaddonとcertificateのlifecycleも管理する。
- load balanced endpointでAPIの可用性を確認する。

## まとめ

- control planeを拡張する前に、現在のcluster状態を読み取ります。
- **Stacked HAではcontrol plane nodeを3台運用する。** 各nodeでAPI server、scheduler、controller managerとetcd memberを実行します。
- **upgradeはminor versionを一段ずつ進める。** Kubernetesは1回にひとつのminor versionを上げる手順をサポートします。
- **lifecycleではaddonとcomponentも管理する。** CNI、CSI、kube-proxyの更新や長期運用clusterのcertificate rotationも対象です。
- **障害領域を考慮して高可用性を実現する。** 3台のnodeが同じrackにあれば、同じ障害の影響を受けます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
