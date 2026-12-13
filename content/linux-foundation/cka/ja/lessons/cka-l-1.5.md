---
id: cka-l-1.5
exam: cka
lang: ja
title: "拡張interface: CNI、CSI、CRI"
summary: "cluster architectureにおけるCNI networking、CSI storage、CRI container runtimeの役割を理解します。"
---

## シナリオ

新しいclusterのinstallは成功しましたが、pod同士が通信できず、volumeをattachできず、nodeはcontainer runtimeがないと報告します。関係する拡張interfaceは3つです。管理者はnetworking、storage、runtimeの順に調べます。CKA curriculumではarchitectureの理解が問われ、plugin開発は対象ではありません。各interfaceの責務と障害時の症状を把握することが要点です。

## 押さえておく知識

### CNIはpodにnetworkを提供する

Container Network Interfaceは、kubeletがpodを作るときにIP addressと接続性を与える方法を定義します。Calico、Cilium、Flannel、cloud provider pluginなどのCNI pluginは、cluster全体でpod間通信ができるようnode networkを構成します。CNIをinstallするまではnodeがNotReadyのままで、pod networkingも失敗します。CNI設定は各nodeの/etc/cni/net.dにあり、plugin導入時に管理されます。CNI障害では、network setup errorのeventを伴ってpodがContainerCreatingで止まることがあります。workloadを編集するのではなくpluginをinstallまたは修復します。

NotReadyとContainerCreating中のnetwork errorがあれば、workloadより先にCNIを確認します。

### CSIはdriverを通じてstorageを接続する

Container Storage Interfaceはstorage driverの共通interfaceを定め、Kubernetesがcloud block store、SAN、NASなどを共通の方法で扱えるようにします。CSI driverは各nodeのnode plugin podと、volumeを管理するcontroller pluginを提供します。StorageClassのparameterでdriver provisionerを指定し、dynamic provisioningではdriverがvolumeを作成します。CSIがないとPVCはPendingのままになり、eventにはprovisioner不足が示されます。kube-systemのdriver podがReadyかどうかでCSIの状態を調べます。curriculumではdriver作成ではなく、CSIの役割と障害の症状を見分けます。

provisioner errorを伴うPending PVCなら、CSIかStorageClass parameterを確認します。

### CRIはkubeletとruntimeの契約である

Container Runtime Interfaceにより、kubeletはcontainerd、CRI-Oなどのruntimeを共通の方法で扱います。kubelet設定ではCRI socketを指定し、一般的なpathは/run/containerd/containerd.sockです。runtime障害では、runtime errorによるpod起動失敗、node内に限ったimage pull失敗、socket問題を示すkubelet logなどが現れます。crictlはruntimeが認識するimage、container、podを調べるdebug toolです。architectureの問題では、障害の担当を見分けます。CRIはruntime、CNIはnetwork、CSIはstorage、kubeletはそれらを連携させます。

kubeletの報告とpodの状態が食い違う場合は、crictlでruntimeの状態を確認します。

### InterfaceがKubernetesとvendorを分離する

標準interfaceにより、Kubernetes coreを変えずにCNI、CSI、CRIの実装を交換できます。managed clusterにはcloud provider pluginがあらかじめ組み込まれていることがあります。試験scenarioでは症状から担当interfaceまたはcomponentを選び、調査toolを判断します。事例の管理者は、CNIならnode readiness、CSIならPVC event、CRIならcrictlを順番に調べます。interfaceの理解があれば、曖昧なcluster障害を短時間でcomponentごとの確認に絞れます。

最初にinterfaceを特定します。network、storage、runtimeを調べ、それからworkload設計を確認します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。3つのinterface障害を調べるときは、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

3つのinterface障害の調査は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

interfaceごとに3種類の拡張障害を診断します。

1. NotReady nodeのconditionとpod eventからCNI症状を調べます。
2. Pending PVCのeventでCSI provisioner errorを確認します。
3. containerが起動しないnodeでcrictl imagesとcrictl podsを実行します。
4. 各症状をCNI、CSI、CRIの担当に対応付けます。
5. kubeletのCRI socket設定がinstall済みruntimeと一致することを確かめます。

```bash
kubectl get nodes
kubectl describe node node2 | grep -i -A3 Conditions
kubectl get pods -A | grep -i containercreating
kubectl describe pvc data-release | grep -i -A5 Events
sudo crictl images | head
sudo crictl pods
```

node conditionからnetwork readinessとruntime readinessを区別できます。PVC eventはstorage provisionerの経路を示します。crictlはkubeletの報告層を介さずruntimeの状態を読み取ります。3つの確認を組み合わせれば、workloadを片端から再起動せず、interfaceごとに障害を特定できます。

| Interface | 責務 | 主な障害症状 |
|---|---|---|
| CNI | pod networkingとIP | node NotReady、network設定event |
| CSI | volumeのprovisionとattach | PVC Pending、provisioner error |
| CRI | kubelet経由のcontainer lifecycle | 起動失敗、crictlとの状態差 |

## よくある落とし穴

- **platform障害に対してworkloadを再起動する。** CNIとCSIの障害はpodを再起動しても直りません。interfaceを修復します。
- **PVC Pendingをworkloadの問題とみなす。** provisioner errorはStorageClassやdriver podにあります。eventを調べます。
- **runtime状態をkubectlだけで判断する。** crictlでruntimeを直接確認し、両方の情報を比較します。
- **CNI障害の原因をkubeletに求める。** kubeletはconditionを報告しています。condition reasonを読みます。
- **回答で担当interfaceを示さない。** 試験ではcomponentを特定します。該当interfaceを明示します。

## 試験のポイント

- CNI、CSI、CRIの責務を説明する。
- eventやconditionからinterface障害を判別する。
- crictlでruntimeの状態を調べる。
- workloadを変更する前にinterfaceごとに障害を切り分ける。

## まとめ

- 3つのinterface障害を修正する前に、現在のcluster状態を読み取ります。
- **CNIはpodにnetworkを提供する。** Container Network Interfaceは、pod作成時のIP addressと接続性を定義します。
- **CSIはdriverを通じてstorageを接続する。** Container Storage Interfaceはstorage driverを共通化し、Kubernetesから各種storageを扱えるようにします。
- **CRIはkubeletとruntimeの契約である。** Container Runtime Interfaceにより、kubeletはcontainerdやCRI-Oなどを共通の方法で扱います。
- **InterfaceがKubernetesとvendorを分離する。** 標準interfaceならKubernetes coreを変更せず実装を交換できます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
