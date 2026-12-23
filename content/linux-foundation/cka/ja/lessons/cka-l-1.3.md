---
id: cka-l-1.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.3]
lang: ja
title: "クラスタライフサイクルと高可用性コントロールプレーン"
summary: "バージョンアップグレードを含むクラスタライフサイクル管理と、高可用性コントロールプレーントポロジーを実装します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/high-availability/
    title: "High-availability kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["Highly Available topology"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["the command to bootstrap the cluster"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アーキテクチャおよび変更レビュー: HA トポロジーと v1.36 から v1.37 へのアップグレード
成長中の本番クラスタは単一コントロールプレーンホストで稼働しています。カーネルパッチや予期しない電源障害が起きるだけで、クラスタ全体のスケジューリングと API 要求が停止します。経営層はロードバランサー配下の 3 ノード高可用性コントロールプレーンへの拡張と、`v1.36` から `v1.37` への 1 マイナーバージョンアップグレードを承認しました。適切な HA トポロジーを選び、障害ドメインを分散し、サポートされる順序でアップグレードを実行してください。
:::

## Stacked HA と外部 etcd トポロジー

`kubeadm` は 2 種類の高可用性 (HA) コントロールプレーントポロジーをサポートします。stacked etcd と外部 etcd です。どちらも `kubelet`、`kubectl`、コントローラーが単一ホスト IP に依存しないよう、`kube-apiserver` インスタンスの前段に安定したロードバランサーエンドポイントを必要とします。

**stacked etcd** トポロジーでは、各コントロールプレーンノードがコントロールプレーン構成要素(`kube-apiserver`、`kube-scheduler`、`kube-controller-manager`)とともにローカルの `etcd` メンバーを稼働させます。必要な台数が少なく(最小 3 台)、構築と監視がシンプルです。トレードオフは障害の結合です。1 台が停止すると API サーバーインスタンスと etcd メンバーが同時に失われます。

**外部 etcd** トポロジーでは、etcd クラスタを API サーバーとは別の奇数台の専用ホスト上で稼働させます。コントロールプレーンノードが 1 台失われても etcd クォーラムメンバーは減らず、ストレージノードとは独立して拡張やパッチ適用を行えます。ただし最小 6 台(コントロールプレーン 3 台と etcd 3 台)が必要で、証明書とネットワーク管理が別途増えます。

| トポロジー | 最小 HA 台数 | 障害分離 | 運用複雑度 |
|---|---|---|---|
| 単一コントロールプレーン | 1 台 | なし(単一障害点) | 最小(ラボ向け) |
| Stacked etcd HA | コントロールプレーン 3 台 | ホストごとに API サーバーと etcd が結合 | 中程度(kubeadm HA の既定) |
| 外部 etcd HA | コントロールプレーン 3 台 + etcd 3 台 | API サーバーと etcd の障害ドメインを分離 | 高い(etcd ライフサイクルが別管理) |

## クォーラム計算と障害ドメイン

etcd は Raft 合意プロトコルを使い、書き込みを受け入れる前にメンバーの厳密な過半数の合意が必要です。N メンバーのクラスタではクォーラム維持に floor(N / 2) + 1 台以上の正常メンバーが必要です。この計算により、HA 構成で奇数台が必須である理由が分かります。

- **1 ノード**: クォーラムは 1。耐障害数は 0。
- **2 ノード**: クォーラムは 2。耐障害数は 0(どちらかが停止するとクォーラム喪失するため 1 ノードより悪化)。
- **3 ノード**: クォーラムは 2。耐障害数は 1。
- **5 ノード**: クォーラムは 3。耐障害数は 2。

クォーラム台数は必ず実際の物理的障害ドメイン分散と組み合わせてください。同一ハイパーバイザーや同一ラック上に 3 台のコントロールプレーン VM を並べても、机上のクォーラムに過ぎません。ラックのスイッチや電源障害 1 回で 3 メンバーすべてが停止します。各ノードを別のアベイラビリティゾーン、ラック、または物理ホストに配置してください。前段ロードバランサーには API サーバー(`/readyz`、ポート `6443`)への能動的 TCP/HTTPS ヘルスチェックを設定し、障害ノードを自動的に切り離します。

:::predict あるチームが「サーバーを 1 台節約しつつ冗長化する」目的で 2 ノードのコントロールプレーンを運用しています。メンテナンスで 1 台を再起動するとクラスタへの書き込みはどうなりますか。
クラスタへの書き込みは完全に停止します。etcd メンバーが 2 台の場合、Raft クォーラムは両方のオンライン状態を要求します。どちらか 1 台を失うと過半数が崩れ、単一ノードよりも耐障害性が低下します。
:::

## 追加のコントロールプレーンノードを参加させる

stacked HA クラスタを `kubeadm init` で初期化する際は、ロードバランサーの DNS 名または VIP を指す `--control-plane-endpoint` と、共有証明書を 2 時間限定で暗号化アップロードする `--upload-certs` を指定します。2 台目以降のコントロールプレーンノードは、`kubeadm join --control-plane` にブートストラップトークン、CA 証明書ハッシュ、`--certificate-key` を指定して参加させます。

証明書キーは 2 時間で失効するため、後から追加する場合は既存コントロールプレーンノードで `sudo kubeadm init phase upload-certs --upload-certs` を実行して新しいキーを生成します。`kubeadm join --control-plane` 完了後、`kubectl get nodes` で `control-plane` ロールが付いて表示されることを確認してください。

## マイナーバージョンアップグレードは厳密な順序に従う

Kubernetes は**1 回に 1 マイナーバージョンずつ**のアップグレードのみをサポートします(例: `v1.36` から `v1.37`。`v1.35` から `v1.37` へスキップはできません)。スキップすると API 非推奨警告やストレージ移行処理が飛ばされ非サポートとなります。開始前に CNI プラグイン、CSI ドライバー、Ingress/Gateway コントローラーと対象リリースとの互換性を確認してください。

各ノードでの `kubeadm` アップグレードは次の順序で実行します。

1. **1 台目のコントロールプレーンノードをアップグレードする。** `kubeadm` の hold を外して対象パッチバージョン(`v1.37.0`)に更新し、`sudo kubeadm upgrade plan` で利用可能なパスと手動手順を確認してから、`sudo kubeadm upgrade apply v1.37.0` を実行します。
2. **1 台目のコントロールプレーンノードを drain する。** `kubectl drain <node> --ignore-daemonsets` を実行し、`kubelet` と `kubectl` の hold を外して更新し、`sudo systemctl daemon-reload && sudo systemctl restart kubelet` で再起動後、uncordon します。
3. **残りのコントロールプレーンノードを 1 台ずつ更新する。** 2 台目以降では `kubeadm` 更新後に `upgrade apply` ではなく `sudo kubeadm upgrade node` を実行し、drain、`kubelet` と `kubectl` 更新、`kubelet` 再起動、uncordon を行います。
4. **ワーカーノードを 1 台ずつ(または少数ずつ)更新する。** 各ワーカーで `kubeadm` 更新、`sudo kubeadm upgrade node`、管理端末からの drain、`kubelet` と `kubectl` 更新、`kubelet` 再起動、uncordon を行います。

```bash
# On the first control plane node (example stepping from v1.36.x to v1.37.0).
sudo kubeadm upgrade plan
sudo kubeadm upgrade apply v1.37.0

# After draining the node from your admin workstation:
sudo systemctl daemon-reload
sudo systemctl restart kubelet

# On secondary control plane nodes and worker nodes:
sudo kubeadm upgrade node
```

全工程でバージョンスキューポリシーを意識してください。`kubelet` は `kube-apiserver` より最大 3 マイナーバージョン遅れられますが、`kube-apiserver` より新しくしてはいけません。ワーカーより先にコントロールプレーンを更新すれば、この境界に違反することはありません。

:::warning CKA v1.37 の出題範囲に注意
CKA Curriculum v1.37 の注記の通り、v1.32 改定以降、etcd のバックアップとリストアは単独の出題コンピテンシーに含まれていません。ただし実運用の本番クラスタでは、すべてのコントロールプレーンアップグレード前に etcd スナップショットを取得・検証し、変更チケットの切り戻し計画に含めてください。
:::

## ライフサイクルは証明書と API 可用性も含む

クラスタライフサイクルはマイナーバージョン更新だけでは終わりません。`kubeadm` 管理のクライアント/サーバー証明書の有効期限は既定で 1 年です。`sudo kubeadm certs check-expiration` で定期的に期限を確認してください。`kubeadm upgrade apply` はアップグレードの一環としてコントロールプレーン証明書を自動更新します。同じマイナーバージョンのまま期限に近づく場合は、`sudo kubeadm certs renew all` で明示的に更新し、静的 Pod を再起動します。

全ノードの更新後は 3 つの独立した確認を行います。`kubectl get nodes` ですべてのノードが対象 `kubelet` バージョンで `Ready` であること、`kubectl get pods -n kube-system` でコントロールプレーン、CoreDNS、CNI の Pod が健全であること、そしてコントロールプレーン 1 台を cordon または一時切断した状態でもロードバランサーエンドポイント(`https://<lb-endpoint>:6443/readyz`)への HTTPS リクエストが成功することです。

:::exam-lens upgrade apply と upgrade node を使い分ける
試験で問われる定番の区別は明確です。`kubeadm upgrade apply vX.Y.Z` は**最初の**コントロールプレーンノードだけで実行し、**2 台目以降の**コントロールプレーンノードと**すべてのワーカー**ノードでは `kubeadm upgrade node` を実行します。`kubelet` 再起動前に必ず drain し、完了後に uncordon とパッケージの再 hold を忘れずに行ってください。
:::
