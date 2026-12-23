---
id: cka-l-1.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: ja
title: "kubeadm クラスタのインストール: コントロールプレーンを先に構築する"
summary: "コンテナランタイムや kubelet の前提条件を含め、ノードを準備し kubeadm で Kubernetes クラスタを作成します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["failSwapOn"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/
    title: "Creating a cluster with kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["pod-network-cidr", "admin.conf"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/setup-tools/kubeadm/kubeadm-token/
    title: "kubeadm token (Kubernetes v1.37 reference)"
    checked: 2026-12-23
    expect: ["--print-join-command", "/etc/kubernetes/admin.conf"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/setup-tools/kubeadm/kubeadm-reset/
    title: "kubeadm reset (Kubernetes v1.37 reference)"
    checked: 2026-12-23
    expect: ["best effort revert"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更チケット: kubeadm による 3 ノードラボクラスタの構築
内部結合テストの前に、Linux ホスト上に新しい 3 ノード Kubernetes クラスタを立ち上げる必要があります。過去の手作業構築では、1 台の swap が有効なまま、別ホストで containerd と kubelet の cgroup ドライバーが不一致、さらに Pod CIDR と CNI プラグインの整合確認漏れにより途中で失敗しました。全 3 台の前提条件を揃え、`kubeadm init` でコントロールプレーンを初期化し、Pod ネットワークアドオンを導入して 2 台のワーカーをクリーンに参加させてください。
:::

## パッケージ導入前にホストの前提条件を整える

`kubeadm` ブートストラップの失敗の大半は、Kubernetes 自体ではなく OS 前提条件の見落としです。`kubeadm init` の前に、各ノードで 4 点を確認します。ID とネットワークの一意性、swap の扱い、カーネルのパケット転送設定、そしてコンテナランタイム構成です。

各ホストは一意のホスト名、MAC アドレス、`product_uuid` を持つ必要があります。Kubernetes は既定でホスト名を Node オブジェクト名として使い、識別子が重複するとネットワークプラグインやクラウドコントローラーで問題が起きます。コントロールプレーンおよび kubelet に必要なポート(特に API サーバー用の TCP `6443` と kubelet API 用の TCP `10250`)でノード間通信が可能であることを確認してください。ブートストラップ時に発行される TLS 証明書が全ノードで直ちに有効となるよう、時刻同期も保ちます。

swap については、標準の `kubeadm` 手順では `sudo swapoff -a` で無効化し、再起動後も維持するため `/etc/fstab` の swap エントリーをコメントアウトします。新しい Linux カーネル上で意図的に swap を有効にする場合は、既定値のまま放置せず `failSwapOn: false` や `memorySwap.swapBehavior` などの kubelet 設定を明示的に構成します。

Pod 間およびノード間でコンテナ通信をルーティングするため、カーネルのパケット転送を有効にします。`/etc/sysctl.d/` 配下に `net.ipv4.ip_forward = 1` を設定し、ランタイムや選択した CNI に必要なカーネルモジュール(ブリッジ netfilter が必要な場合は `overlay` や `br_netfilter`)を読み込みます。`sudo sysctl --system` で反映し、`sysctl net.ipv4.ip_forward` で有効値を確認してください。

## コンテナランタイムの構成と一致するパッケージの導入

Kubernetes はコンテナのライフサイクル操作を `containerd` や `CRI-O` などの Container Runtime Interface (CRI) 実装に委譲します。コンテナランタイムと kubelet は同じ cgroup ドライバーを使う必要があります。systemd ベースの Linux ディストリビューションでは、2 つの異なる cgroup マネージャーを混在させないよう `systemd` ドライバーが推奨されます。

`containerd` では `/etc/containerd/config.toml` で CRI プラグインが無効になっていないことと、systemd 使用時に runc オプションで `SystemdCgroup = true` が設定されていることを確認します。変更後は `containerd` を再起動します。次に対象マイナーバージョン(例: `v1.37`)の公式 Kubernetes パッケージリポジトリを追加し、`kubelet`、`kubeadm`、`kubectl` をインストールします。通常の OS 更新で Kubernetes コンポーネントが意図せず上がらないよう、パッケージを固定(`apt-mark hold kubelet kubeadm kubectl` など)します。

| 前提条件 | kubeadm が確認する理由 | 見落としたときの主な症状 |
|---|---|---|
| 一意のホスト名と MAC | 各 Node オブジェクトとインターフェースを識別 | ノードが上書きされるか登録に失敗 |
| swap 無効化(または明示設定) | kubelet のメモリ会計を安定化 | `kubelet` がプリフライトまたは起動に失敗 |
| `net.ipv4.ip_forward=1` | Pod/Service ネットワーク間で通信を転送 | ノード間 Pod 通信がハングまたはドロップ |
| 一致した cgroup ドライバー | CPU とメモリの制御を統一 | メモリ圧迫時に Pod が不安定化 |
| 固定されたパッケージバージョン | サポートされるバージョンスキューを順守 | プリフライト不一致や API 非互換 |

## kubeadm init でコントロールプレーンを初期化する

全ホストの準備が完了したら、コントロールプレーンノードで `kubeadm init` を実行します。`kubeadm` はプリフライトチェック、クラスタ CA および各コンポーネント証明書の生成、`/etc/kubernetes/` 配下への kubeconfig 作成、`/etc/kubernetes/manifests/` への静的 Pod マニフェスト(`kube-apiserver`、`kube-controller-manager`、`kube-scheduler`、`etcd`)配置、コントロールプレーン起動待機、`NoSchedule` taint の付与、ブートストラップトークン作成、CoreDNS や `kube-proxy` などの既定アドオン導入を順に実行します。

選択した CNI プラグインが特定の Pod ネットワーク CIDR を期待する場合は、`kubeadm init` に `--pod-network-cidr` を渡し、ホストサブネットや Service CIDR(既定 `10.96.0.0/12`)と重複しないことを確認します。これらの設定は `kubeadm init --config kubeadm-config.yaml` のように宣言的ファイルで管理でき、再構築の再現性と監査性が高まります。

```bash
# Run on the control plane node after prerequisites and packages are ready.
POD_CIDR="${POD_CIDR:?Set POD_CIDR from selected CNI documentation}"
sudo kubeadm init --pod-network-cidr="$POD_CIDR"

# Configure kubectl for your non-root operator account.
mkdir -p "$HOME/.kube"
sudo cp -i /etc/kubernetes/admin.conf "$HOME/.kube/config"
sudo chown "$(id -u):$(id -g)" "$HOME/.kube/config"
chmod 600 "$HOME/.kube/config"
```

`/etc/kubernetes/admin.conf` と `$HOME/.kube/config` は厳重に保護してください。これらのファイルにはクラスタ全体に対する `cluster-admin` 権限のクライアント証明書が含まれます。パーミッションを `0600` に制限し、Git リポジトリへのコミットやチャットチケットへの貼り付けは絶対に行わないでください。

:::warning プリフライトエラーを無条件に無視しない
`--ignore-preflight-errors=all` を付けると、有効な swap、`ip_forward` 未設定、ポート競合といった実際の問題が隠れてしまいます。報告されたホスト側の原因を修正してから初期化を進めてください。
:::

## CNI プラグインの導入とコントロールプレーンの Ready 確認

`kubeadm init` 完了直後に `kubectl get nodes` を実行すると、コントロールプレーンノードは `NotReady` と表示され、CoreDNS Pod は `Pending` のままです。これは正常な動作です。Kubernetes には標準の Pod ネットワーク実装が含まれないため、Calico、Cilium、Flannel などの Container Network Interface (CNI) アドオンを導入するまで kubelet はネットワーク未準備と報告します。

`kubeadm init` に渡した Pod CIDR と一致するよう確認した CNI マニフェストまたは Helm チャートを適用します。CNI DaemonSet の Pod が起動して `/etc/cni/net.d/` に設定を書き込むと、CoreDNS Pod が `Running` に遷移し、コントロールプレーンノードが `NotReady` から `Ready` に変わります。

:::predict `kubeadm init` がエラーなく終了し、`admin.conf` を `~/.kube/config` にコピーしました。`kubectl get nodes` では `control-plane-1` が `NotReady`、両方の CoreDNS Pod が `Pending` です。`kubeadm reset` でやり直すべきでしょうか。
いいえ。CNI Pod ネットワークアドオンを導入するまで、初期化直後のコントロールプレーンは `NotReady` で CoreDNS は `Pending` のままです。Pod CIDR に一致する CNI マニフェストを適用し、`Ready` への遷移を待ってください。
:::

## ブートストラップトークンと CA ピニングでワーカーを参加させる

`kubeadm init` の末尾には、`kubeadm join` コマンドが表示されます。ここには API サーバーエンドポイント、ブートストラップトークン、クラスタ CA 証明書の SHA-256 ハッシュ(`--discovery-token-ca-cert-hash`)が含まれます。CA ハッシュによりクラスタ ID が固定され、偽装された API サーバーへの誤参加を防ぎます。

`kubeadm init` が生成するブートストラップトークンは既定で 24 時間後に失効します。後からワーカーを追加する際にトークンが失効している場合は、コントロールプレーンノードで新しいトークンと参加コマンドを生成します。

```bash
sudo kubeadm token list
sudo kubeadm token create --print-join-command
```

同じ前提条件確認とパッケージ導入を済ませた各ワーカーノードで、出力された `kubeadm join` コマンドを `sudo` 付きで実行します。 再試行の前に参加エラーを診断します。途中まで参加した使い捨てのワーカーでは、まずノードとローカルの状態を調べます。参加の試行を取り消す必要がある場合は、そのワーカーに限って `sudo kubeadm reset` を使います。稼働中のノードをコマンドの再試行だけのためにリセットしないでください。

## 再現性の高い構築のための宣言的 kubeadm 設定

コマンドラインフラグは簡易ラボに便利ですが、再利用可能なクラスタではバージョン管理された設定ファイルが有効です。`kubeadm config print init-defaults` で既定構造を出力し、`localAPIEndpoint.advertiseAddress`、`networking.podSubnet`、`networking.serviceSubnet`、`nodeRegistration.criSocket` などを編集したうえで `sudo kubeadm init --config kubeadm-config.yaml` を実行します。

CNI マニフェストとパッケージバージョンを `kubeadm` 設定ファイルと一緒に記録しておくと、将来の監査、再構築、マイナーバージョンアップグレードが容易になります。調査時には稼働中の ConfigMap(`kubectl -n kube-system get cm kubeadm-config -o yaml`)と Git 上のファイルを比較できます。

:::exam-lens ブートストラップ順序と主要アーティファクトの場所を押さえる
前提条件(swap、sysctl、ランタイムと cgroup ドライバー)、一致した `kubeadm`/`kubelet`/`kubectl` パッケージ、`--pod-network-cidr` を合わせた `kubeadm init`、権限を絞った `/etc/kubernetes/admin.conf` のコピー、ノードを `Ready` にするための CNI 導入、`kubeadm token create --print-join-command` によるワーカー参加の順序を覚えてください。静的 Pod マニフェストは `/etc/kubernetes/manifests/` に置かれます。
:::
