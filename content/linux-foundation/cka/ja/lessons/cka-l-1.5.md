---
id: cka-l-1.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.5]
lang: ja
title: "拡張インターフェース: CNI、CSI、CRI"
summary: "クラスタアーキテクチャにおける CNI ネットワーク、CSI ストレージ、CRI コンテナランタイムの役割を理解します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief トリアージチケット: 新規クラスタで同時に起きた 3 種類の基盤障害
新しいラボクラスタを構築した直後、3 つのチームから同時に障害報告が届きました。1 台のノードが `NotReady` のままで、配置された Pod がサンドボックスネットワークエラーで `ContainerCreating` のまま停滞しています。データベースの StatefulSet は `PersistentVolumeClaim` が `Pending` のまま起動しません。3 台目のホストではスケジュール直後にコンテナが失敗し、`kubectl` にランタイムソケットエラーが出ています。それぞれの症状は異なる拡張インターフェース(CNI、CSI、CRI)を示しています。
:::

## Kubernetes が標準インターフェースで委譲する理由

Kubernetes はベンダー固有のネットワーク、ストレージ、コンテナエンジンコードをコアバイナリに組み込まず、3 つの安定した拡張コントラクトを定義しています。**Container Network Interface (CNI)**、**Container Storage Interface (CSI)**、そして **Container Runtime Interface (CRI)** です。

この分離により、`kube-apiserver` や `kubelet` を改造せずインフラに合った実装を選択できます。ベアメタルクラスタでは `containerd`(CRI)、Calico や Cilium(CNI)、Rook-Ceph(CSI)を組み合わせ、マネージドクラウドではプロバイダーの VPC CNI とブロックストレージ CSI ドライバーを使います。管理者が各インターフェースを理解していれば、曖昧な障害報告を短時間で具体的なコンポーネント確認へ切り分けられます。

| インターフェース | 接続対象 | 主な実装例 | 主な設定/確認先 | 代表的な障害症状 |
|---|---|---|---|---|
| **CNI** | コンテナランタイム/kubelet と Pod ネットワーク | Calico、Cilium、Flannel | `/etc/cni/net.d/`、`kube-system` の CNI DaemonSet | ノード `NotReady`(`NetworkReady=false`)、Pod が `ContainerCreating` で停滞 |
| **CSI** | ストレージコントローラー/kubelet と外部ストレージ | AWS EBS CSI、Azure Disk CSI、Ceph CSI | `StorageClass.provisioner`、CSI controller/node Pod | PVC が `Pending`、`FailedAttachVolume` または `FailedMount` |
| **CRI** | `kubelet` とコンテナランタイムエンジン | `containerd`、`CRI-O` | `/run/containerd/containerd.sock`、`crictl` | ノード `NotReady`(ランタイム応答なし)、Pod がランタイムエラーで失敗 |

## CNI: Pod IP 割り当てとクラスタネットワーク

**Container Network Interface (CNI)** は、新規作成される Pod のネットワーク名前空間に対して IP アドレスを割り当て、ルーティングやオーバーレイトンネルを構成し、終了時に後始末する仕組みを規定します。

Kubernetes はフラットなネットワークモデルを期待します。すべての Pod が一意の IP を持ち、NAT なしで他ノード上の全 Pod と通信でき、ノード上のエージェントもそのノード上の全 Pod と通信できます。CNI プラグインが導入されて健全になるまで、kubelet は `/etc/cni/net.d/` の有効な設定や `/opt/cni/bin/` のバイナリを確認できないため、ノードは `NotReady` のままです。

CNI が壊れると、Pod が `ContainerCreating` で停滞して `FailedCreatePodSandBox` やネットワーク設定エラーを記録し、CoreDNS Pod も起動に失敗します。原因はワークロード層の下にあるため、アプリ Deployment を再起動しても解決しません。`kube-system` 内の CNI DaemonSet Pod とログを確認し、設定された Pod CIDR がクラスタの `--pod-network-cidr` と一致しているかを点検してください。

## CSI: 動的ボリュームプロビジョニングとノードアタッチ

**Container Storage Interface (CSI)** は、クラウドブロックストレージ、SAN、分散ファイルシステムに対し、作成、削除、スナップショット、アタッチ、マウントを標準化します。

現代的な CSI ドライバーの多くは 2 つのコンポーネントで動作します。`PersistentVolumeClaim` を監視してストレージ API でボリュームを作成・アタッチする **controller plugin**(通常は Deployment)と、各ワーカー上で kubelet ソケット登録を通じてフォーマット・マウントを行う **node plugin**(DaemonSet)です。`StorageClass` の `provisioner:` フィールドがユーザー要求とドライバーを結び付けます。

PVC が `Pending` のままのときは、まず `kubectl describe pvc <name>` を実行します。プロビジョナーが見つからない、あるいは作成待ちというエラーは CSI controller plugin や `StorageClass` パラメーターに原因があります(`WaitForFirstConsumer` は Pod スケジュールまで意図的に `Pending` になる点に注意)。バインド後の `FailedAttachVolume` や `FailedMount` は CSI node plugin、ホストのファイルシステムツール、またはクラウドのアタッチ上限を示唆します。

## CRI: kubelet とランタイム間のコントラクト

**Container Runtime Interface (CRI)** は、`kubelet` がコンテナランタイムに対してイメージ取得、Pod サンドボックス作成、コンテナ起動、状態収集、プローブ実行を指示するための gRPC コントラクトです。

代表的な CRI ランタイムには `containerd`(通常ソケット `/run/containerd/containerd.sock`)と `CRI-O`(通常ソケット `/var/run/crio/crio.sock`)があります。ランタイムデーモンが停止したり、ディスク不足に陥ったり、cgroup ドライバーやソケットパスが不一致だったりすると、`kubelet` はそのノードでコンテナを作成・確認できません。

ノードローカルのコンテナ問題を診断する際は、CRI 互換 CLI の `crictl` を使ってランタイムの実態を直接確認します。

```bash
sudo crictl info | head -25
sudo crictl pods
sudo crictl ps -a
sudo crictl images
```

`crictl` は `/etc/crictl.yaml`(または `--runtime-endpoint`)のソケットに直接通信します。`kubectl` が古い Pod 状態を返したり起動エラーを詳細に表示しなかったりする場合、`crictl ps -a` や `crictl logs <container-id>` を `kubelet` ジャーナルログと比較すればランタイム側の健全性が明確になります。

:::warning ランタイム障害とワークロードの不具合を混同しない
他のワーカーでは同じ Pod が正常稼働しているのに、1 台のワーカー上の全 Pod が起動に失敗する場合は、Deployment マニフェストを変更する前にそのノードの CRI サービス状態(`systemctl status containerd`)、ディスク圧迫、CNI エージェントを確認してください。
:::

## 症状を適切なインターフェースへ切り分ける

以下の決定木を使い、ワークロード YAML に触れる前に冒頭の 3 つの症状を担当インターフェースへ直接振り分けましょう。

```oca-lab
{
  "id": "cka-l-1-5-interface-triage",
  "type": "branch",
  "title": "クラスタ症状を CNI、CSI、CRI に切り分ける",
  "prompt": "障害のある拡張インターフェースを特定する診断アクションを選んでください。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "symptom1",
  "nodes": {
    "symptom1": {
      "prompt": "新規参加ノードが NotReady のままで、配置された Pod が network plugin not ready という FailedCreatePodSandBox エラーで ContainerCreating のまま停滞しています。原因はどのインターフェースですか。",
      "choices": [
        {
          "label": "CNI: /etc/cni/net.d/ と kube-system の CNI DaemonSet を確認する",
          "next": "symptom2",
          "verdict": "best",
          "outcome": "CNI への切り分けに成功",
          "explain": "Pod IP 割り当てとサンドボックスネットワークはワークロードやストレージではなく CNI プラグインが担当します。"
        },
        {
          "label": "CSI: StorageClass パラメーターと CSI node plugin ログを確認する",
          "verdict": "avoid",
          "outcome": "インターフェース層が異なります",
          "explain": "CSI は PersistentVolume とマウントを管理し、Pod サンドボックスネットワークや NetworkReady 状態は担当しません。"
        }
      ]
    },
    "symptom2": {
      "prompt": "StatefulSet Pod が Pending で、PersistentVolumeClaim が no persistent volumes available および provisioner csi.example.org not found を報告しています。どのコンポーネントを確認すべきですか。",
      "choices": [
        {
          "label": "CSI: StorageClass の provisioner 名と CSI controller Pod を確認する",
          "next": "symptom3",
          "verdict": "best",
          "outcome": "CSI への切り分けに成功",
          "explain": "プロビジョナーが見つからないという動的プロビジョニングエラーは CSI ドライバーまたは StorageClass が原因です。"
        },
        {
          "label": "CRI: containerd を再起動しワーカーで crictl images を確認する",
          "verdict": "avoid",
          "outcome": "インターフェース層が異なります",
          "explain": "Pod はまだストレージをバインドできておらず、ワーカーでのコンテナ作成段階にも到達していません。"
        }
      ]
    },
    "symptom3": {
      "prompt": "worker-2 でのみ、kubelet ログに /run/containerd/containerd.sock への RPC 接続エラーが出ています。最も迅速で直接的な診断手順はどれですか。",
      "choices": [
        {
          "label": "CRI: containerd サービス状態を確認し crictl でソケットをテストする",
          "verdict": "best",
          "outcome": "CRI への切り分けに成功",
          "explain": "kubelet は CRI gRPC ソケット経由で containerd と通信します。デーモン状態と crictl の確認でランタイム健全性が即座に分かります。"
        },
        {
          "label": "CNI: Calico DaemonSet マニフェストを削除して再適用する",
          "verdict": "avoid",
          "outcome": "ネットワークへの不要な影響",
          "explain": "containerd ソケットの応答なしはそのホストの CRI ランタイム障害であり、CNI 障害ではありません。"
        }
      ]
    }
  }
}
```

:::predict ワーカーノードで `sudo crictl ps` を実行するとランタイムエンドポイントに接続できないというエラーが出ましたが、ハートビートが一時的に生きていたため `kubectl get nodes` はまだ `Ready` と表示されています。次にどこを確認すべきですか。
稼働中のランタイムデーモン(例: `systemctl status containerd`)、`kubelet` が使用しているソケットパス、および `crictl` が同じ CRI ソケットパスを指しているか `/etc/crictl.yaml` を確認してください。
:::

## Pod 起動時に 3 つのインターフェースが連携する流れ

1 つのステートフル Pod が作成から `Running` になるまでを追うと、CNI、CSI、CRI の連携順序が明確になります。最初に `kube-scheduler` がワーカーノードへ Pod を割り当てます。次に `kubelet` が割り当てを検知し、**CSI** ボリュームのアタッチとマウントを調整してホスト上に永続ディレクトリを準備します。続いて `kubelet` が **CRI** ランタイム(`containerd` や `CRI-O`)を呼び出して Pod サンドボックスを作成します。その際、ランタイムは `/etc/cni/net.d/` に設定された **CNI** プラグインを呼び出して Pod IP を割り当て仮想ネットワークインターフェースを接続します。最後に `kubelet` が CRI ランタイム経由でイメージを取得し、マウント済み CSI ボリュームとともにコンテナを起動してプローブを開始します。

この順序を覚えておくと、イベント履歴が一目で読めます。

- ボリュームイベントとともに `Pending` で止まっている Pod は、**CSI** 段階を越えていません。
- `FailedCreatePodSandBox` ネットワークメッセージとともに `ContainerCreating` で止まっている Pod は、**CNI** 段階で止まっています。
- デーモンからの RPC エラー、イメージ取得失敗、コンテナ作成エラーで `ContainerCreating` または `CrashLoopBackOff` の Pod は、**CRI** またはイメージレジストリ段階で止まっています。

まず `kubectl describe pod` で停止した段階を特定し、該当インターフェースのツール(`kubectl logs` で CNI DaemonSet、`kubectl describe pvc` と CSI ログ、または `crictl` と `systemctl status containerd`)に切り替えれば、健全なワークロードを再起動せず根本原因へ到達できます。

:::exam-lens インターフェース名と対応ツールを結び付ける
CKA 試験では CNI、CSI、CRI プラグインの実装は求められません。障害症状を担当インターフェースへ結び付け、ネットワークなら CNI DaemonSet と `/etc/cni/net.d/`、ストレージなら `StorageClass` と PVC イベント、ランタイムなら `crictl` とランタイムサービスログを確認できることが重要です。
:::
