---
id: cka-l-1.2
exam: cka
lang: ja
title: "kubeadm clusterの構築: control planeから始める"
summary: "nodeを準備し、container runtimeやkubeletの前提条件を満たして、kubeadmでKubernetes clusterを構築します。"
---

## シナリオ

小規模なplatform teamが、新しいUbuntu lab nodeからclusterを構築します。package repositoryとruntimeの前提条件を確認し、kubelet向けにswapを無効化してkernel moduleを読み込み、kubeadm initでcontrol planeを起動します。初回起動の失敗は、swapが有効なまま、runtime socketの指定違い、または選択したCNIと競合するfirewall ruleなど、前提条件を飛ばしたことが原因になりがちです。管理者は順序を守って作業します。

## 押さえておく知識

### kubeadm initより先にnodeを準備する

各nodeにはkubeletが認識するcontainer runtimeと、対応するkubeadm、kubelet packageが必要です。通常のkubeadm設定ではkubeletはswapを拒否するため、swapを無効にするか、意図して使う場合はkubeletにswap toleranceを明示設定します。CNIが必要とするnetworkingとforwardingのためにkernel moduleとsysctlも設定します。hostnameは重複させず、名前解決できるようにします。certificateの有効期間に影響するため、時刻同期も必要です。これらは形式的な準備ではありません。kubeadm preflightは各問題を具体的に報告します。管理者はその指摘を無視して先へ進まず、initの前に修正します。強行すると後から原因の分かりにくい障害になります。

preflightの確認を省略しません。swapやruntimeのerrorを無視すると、失敗が後に残ります。

### kubeadm initでcontrol planeを初期化する

kubeadm initはcontrol plane imageを取得し、certificateを生成し、cluster管理用kubeconfigを書き込みます。またAPI server、scheduler、controller manager、etcdのstatic pod manifestを配置します。出力にはtokenとdiscovery情報を含むkubeadm join commandが表示されます。worker nodeがclusterに参加するときに使います。管理者用kubeconfigの~/.kube/configはcluster管理権限を持つため、適切に保護します。次にCalico、Cilium、FlannelなどのCNIを導入します。pod networkingがないnodeはNotReadyのままです。CNIを導入し、kubectl get nodesでcontrol planeがReadyになれば、初期化が一連の手順を通過した最初の確認になります。

CNI導入前のNotReadyは想定どおりです。CNI導入後にnodeがReadyになれば、bootstrapの連鎖が正常に進んだと分かります。

### tokenとjoin commandでworkerを安全に登録する

initが表示するtokenは既定では一定時間後に失効します。後からnodeを追加するときはkubeadm token createで新しいtokenを作ります。join commandにはAPI server endpoint、token、cluster identityを固定するCA certificate hashが含まれます。workerでは同じversionのpackageを用意してから、sudoでjoin commandを実行します。nodeとして登録されても、CNIの準備が終わるまではReadyにならないことがあります。join commandを間違えた場合、kubeadm resetでnode上の状態を整理できます。試験taskは構築済みclusterを使いますが、commandの形とtokenの扱いは問われます。workerにはinitではなくjoinを実行します。

tokenは意図的に期限切れになります。古いtokenを保管せず、新しいjoin commandを作ります。

### 設定fileでclusterの意図を宣言する

kubeadm config fileを使うと、API server endpoint、podとserviceのCIDR、feature gate、image repositoryなどclusterの構成をversion管理できます。kubeadm init --configで適用すれば、対話式の既定値よりも再現性のある構築になります。初期化時に決めたnetwork CIDRは後からの拡張を制約するため、podとserviceの範囲は設計時に決めます。事例のteamはconfig fileをgitに記録し、再構築できるようにします。実際の設定と、それを作ったfileを比較できるため、宣言的な設定はtroubleshootingにも役立ちます。

kubeconfigとcluster configを一緒にversion管理します。記憶に頼る手順より再現できるinitを優先します。

検証では、実行したapplyを覚えておくのではなく、別のcommandでclusterの状態を読み返します。3台のbare metal nodeを初期化した後は、kubectl getとkubectl describeを使い、採点対象のfieldを確認します。たとえばimage、replica数、ready数、endpoint、binding、conditionです。controllerは非同期にreconcileするため、APIが要求を受け付けた時点で完了と判断せず、rolloutとreadinessが落ち着くまで確認します。隣接するobjectも調べます。selectorの誤ったService、誤ったPVにboundされたPVC、意図と異なるpodを選択するNetworkPolicyは、applyに成功しても機能しません。performance examではcontrollerから見える状態が採点の証拠になります。修正後に採点側が確認するのも実際の挙動です。timestamp付きのkubectl出力をticketに記録します。

3台のnodeのbootstrapは単一commandではなく、clusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても、作業は終わりません。controller、kubelet、cloud integrationがそれぞれ状態を調整し、望ましい設定が実際の挙動になる必要があります。objectごとに異なる情報源を確認します。DeploymentはReplicaSet数とrollout statusを見ます。ServiceはYAMLだけでなくDNS応答とEndpointSliceで確かめます。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の問題がないかを確認します。情報が食い違えば、設定fileの意図ではなくcontrollerが示す実行時状態を採用し、誤りを供給している設定層を修正します。timestamp付きの出力を残し、同僚が説明なしで手順を再現できるか確認してから完了を宣言します。そうすれば偶然の成功ではなく、根拠を示せる運用になります。時間制限のある試験でも、前のtaskが収束していないのに次へ進む失点を防げます。時間が足りない場合は、まず短時間でできる読み取り専用の確認を行い、証拠を残します。その後、可能な範囲で収束状況を監視します。

## 実践手順

kubeadmを使ってcontrol plane nodeを初期化します。

1. 全nodeでruntime、package、swap、kernel設定、hostname解決を準備します。
2. 選択したpod CIDRを指定してcontrol plane nodeでkubeadm initを実行します。
3. 管理者kubeconfigを配置し、file permissionを制限します。
4. CNI pluginを導入し、control plane nodeがReadyになるまで待ちます。
5. 新しいjoin tokenを作成してworkerを参加させ、Ready状態を確認します。

```bash
# Use a fresh lab node with the reviewed calico.yaml manifest and a matching POD_CIDR.
sudo swapoff -a
sudoedit /etc/fstab  # remove or comment only the active swap entry
sudo apt-get update
sudo apt-get install -y kubelet kubeadm kubectl  # after configuring the versioned Kubernetes repository
POD_CIDR="${POD_CIDR:?Set POD_CIDR from selected CNI documentation}"
sudo kubeadm init --pod-network-cidr="$POD_CIDR"
mkdir -p ~/.kube && sudo cp /etc/kubernetes/admin.conf ~/.kube/config && sudo chown $(id -u):$(id -g) ~/.kube/config
kubectl apply -f calico.yaml
kubectl get nodes
```

initの前に準備を整え、kubeletを止める典型的な要因を取り除きます。pod networkのCIDRは初期化時に設定します。後から変更するのは困難です。admin.confには直ちにcluster管理権限が記録されるため、保護が必要です。CNIを導入すると、想定されたNotReadyからReadyへ移行します。packageの準備からnetworkingまで一連の流れが成立した証拠です。

| 手順 | commandの例 | 確認方法 |
|---|---|---|
| nodeを準備 | swapoff、module、sysctl、package | kubeadm preflightに問題がない |
| control planeを初期化 | kubeadm init --pod-network-cidr | admin.confが作成され、join commandが表示される |
| CNIを導入 | kubectl apply -f cni.yaml | nodeがReadyになる |
| workerを参加 | sudo kubeadm join ... | get nodesでworkerがReadyになる |

## よくある落とし穴

- **swapの既定動作を無視する。** 既定設定のkubeletはswapを拒否します。このlabではswapを無効にするか、swap toleranceを明示設定します。
- **join tokenを失くす。** 失効したtokenではnodeを登録できません。kubeadm token createで作り直します。
- **admin.confを公開する。** fileひとつでcluster root相当の権限を与えます。直ちにpermissionを制限します。
- **CNI前にReadyを期待する。** pod networkingができるまでnodeはNotReadyです。次にCNIを導入します。
- **versionの不一致を場当たりで扱う。** kubeadm、kubelet、kubectlのversionを合わせ、細かな不具合を避けます。

## 試験のポイント

- runtime、swap、kernelの前提条件を満たしてnodeをkubeadm用に準備する。
- control planeを初期化し、管理者kubeconfigを保護する。
- CNI networkingを導入し、nodeがReadyになるまで確認する。
- 新しいtokenとcertificate pinningを使ってworkerを参加させる。

## まとめ

- 3台のbare metal nodeをbootstrapするときは、変更前に現在のclusterの状態を確認します。
- **kubeadm initより先にnodeを準備する。** kubeletが認識するcontainer runtime、versionを合わせたpackage、無効化したswap、CNIに必要なkernel moduleとsysctlを準備します。
- **kubeadm initでcontrol planeを初期化する。** imageを取得し、certificateと管理者kubeconfigを生成して、API server、scheduler、controller manager、etcdのstatic pod manifestを置きます。
- **tokenとjoin commandでworkerを安全に登録する。** initのtokenは既定で失効するため、後から参加させるnode用に新しいtokenを作ります。
- **設定fileでclusterの意図を宣言する。** API server endpoint、podとserviceのCIDR、feature gate、image repositoryなどの構成をversion管理します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
