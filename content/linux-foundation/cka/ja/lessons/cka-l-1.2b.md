---
id: cka-l-1.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: ja
title: "ワーカーノードの管理: Label、Taint、ノードライフサイクル"
summary: "クラスタ構成の変化に応じて、ワーカーノードの参加、ラベル付け、taint、drain、削除を行います。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["the command to bootstrap the cluster"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief メンテナンスチケット: サービスを止めずに障害ワーカーを退役させる
ハードウェア監視が `worker-3` のメモリエラーを検知しました。現在このノード上では複数のステートレス API レプリカ、DaemonSet のログエージェント 1 つ、および単体のメンテナンス用 Pod が動いています。代替ノード `worker-4` はラックに収容済みで、専用 GPU ワークロードプールに参加させる準備ができています。PodDisruptionBudget を守りながら `worker-3` を安全に退役させ、Node オブジェクトとホスト状態の両方を整理し、`worker-4` を参加させて承認済み GPU ワークロードだけが配置されるようラベルと taint を設定してください。
:::

## ワーカー参加はホスト ID と API オブジェクトを結び付ける

`kubeadm` クラスタにワーカーノードを追加すると、2 つの側面が強く紐付きます。etcd に保存される `Node` オブジェクトと、Linux ホスト上の `/etc/kubernetes/` および `/var/lib/kubelet/` に保存される kubelet 設定およびクライアント証明書です。`kubeadm join` を実行すると、kubelet はブートストラップトークンで API サーバーに接続し、CA ハッシュを検証し、自身のクライアント証明書を生成したうえで、容量、割り当て可能リソース、ランタイムバージョン、トポロジーラベルを付けて Node オブジェクトを登録します。

メンバーシップは両側に存在するため、Node オブジェクトを削除しただけではホストは初期化されません。そのマシンの kubelet は古い証明書を保持しており、再接続や将来の再参加と競合することがあります。ホストを再利用または再参加させる際は、コントロールプレーンでの `kubectl delete node <name>` と、対象ホストでの `sudo kubeadm reset` を必ずセットで実施してください。

## Label で対応するハードウェアプールへ配置を誘導する

Label は Node オブジェクトに付与するキーと値のペアであり、`topology.kubernetes.io/zone`、環境ティア、ストレージ速度、GPU ハードウェアといった配置条件を示します。ワークロードは `nodeSelector` や `nodeAffinity` ルールでこれらのラベルを参照します。プール内の全ノードでラベルを統一するとスケジューリングが予測可能になり、特殊ハードウェアを必要とするジョブのために確保できます。

ラベルの追加、上書き、削除には `kubectl label nodes` を使います。

```bash
kubectl label nodes worker-4 pool=gpu accelerator=nvidia-a100
kubectl label nodes worker-4 pool=gpu-prod --overwrite
kubectl label nodes worker-4 accelerator-
```

末尾にハイフンを付けるとラベルキーを削除できます。ノードラベルの変更は既にそのノードで稼働している Pod を退避させず、以降の `kube-scheduler` による配置判断にのみ影響します。プール準備完了とする前に、ワークロードの `nodeSelector` が期待するキーと値の綴りを必ず確認してください。

## Taint と cordon で配置対象を制御する

Label が適合するワークロードを引き寄せるのに対し、Taint は適合しないワークロードを遠ざけます。Taint はキー、任意の値、effect の 3 要素で構成されます。Kubernetes は 3 種類の effect をサポートします。

| Taint effect | 一致する toleration がない新規 Pod への影響 | 稼働中の Pod への影響 |
|---|---|---|
| `NoSchedule` | ノードへのスケジューリングを拒否 | 影響なし(稼働継続) |
| `PreferNoSchedule` | スケジューラが回避を試みる | 影響なし(稼働継続) |
| `NoExecute` | ノードへのスケジューリングを拒否 | 退避(即時または `tolerationSeconds` 後) |

`worker-4` を GPU ワークロード専用にするには、`kubectl taint nodes worker-4 dedicated=gpu:NoSchedule` のような taint を設定します。一致する toleration を持つ Pod だけがスケジュール可能です。taint と label(`pool=gpu`)を組み合わせることで、taint が一般 Pod の混入を防ぎ、label と `nodeSelector` または `nodeAffinity` が GPU Pod を誘導します。taint の削除も末尾ハイフン表記(`kubectl taint nodes worker-4 dedicated=gpu:NoSchedule-`)で行います。

`kubectl cordon worker-3` でノードを cordon すると、`spec.unschedulable: true` が設定され、`node.kubernetes.io/unschedulable:NoSchedule` taint が付与されます。稼働中の Pod は維持され、新規 Pod の到着だけが止まります。メンテナンス、ハードウェア交換、OS パッチ適用の最初の非破壊ステップとして使います。ノードを退役させずに作業を終えた場合は、`kubectl uncordon worker-3` で `spec.unschedulable` を解除し通常のスケジューリングへ戻します。

## Drain は PodDisruptionBudget を尊重し、単独 Pod を警告する

`worker-3` を cordon した後、`kubectl drain` でワークロードを安全に退避させます。`drain` はノードを cordon したうえで各 Pod に Eviction API を呼び出すため、該当する `PodDisruptionBudget` (PDB) の自発的中断ルールが守られます。`Deployment`、`StatefulSet`、`ReplicaSet` に管理される Pod は、正常な他ノード上で自動的に再作成されます。

ほぼすべての drain コマンドでよく使われる 2 つのフラグは次の通りです。

- `--ignore-daemonsets` は `DaemonSet` 管理の Pod(CNI エージェント、`kube-proxy`、ログ収集エージェントなど)をスキップします。これらは各ノードに固定されるため別ワーカーへ移動できません。
- `--delete-emptydir-data` はローカル `emptyDir` ボリュームをマウントした Pod の退避を許可し、Pod 終了時に一時データが失われることを警告します。

:::warning force を指定する前に単独 Pod の警告を読む
どのコントローラーにも属さない単独 Pod が稼働している場合、削除後に誰も再作成しないため `kubectl drain` は既定で退避を拒否します。`--force` を指定するとその Pod は完全に削除されます。続行前に必要性を確認するか手動で移行してください。
:::

```bash
kubectl cordon worker-3
kubectl drain worker-3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=worker-3
kubectl delete node worker-3
```

`--field-selector spec.nodeName=worker-3` で退避後の残存 Pod を必ず確認します。通常は DaemonSet Pod(コントロールプレーンノードの場合は静的 Pod も含む)だけが残ります。退役ホストを停止する前に、退避された Deployment や StatefulSet の代替 Pod が他ノードで `Ready` に到達したことを確認してください。

:::predict `kubectl drain worker-3 --ignore-daemonsets` を実行すると、`Cannot evict pod as it would violate the pod's disruption budget` というエラーが出ました。すぐに `kubectl delete pod --force --grace-period=0` で削除すべきでしょうか。
いいえ。PodDisruptionBudget が、代替レプリカの準備が整っていない間に最低限の可用性を守っています。バジェットを上書きする前に、代替レプリカの起動を待つか、利用可能レプリカが PDB しきい値を下回っている原因を調査してください。
:::

## 代替ノードをエンドツーエンドで検証する

`worker-3` を空にして API から削除したら、該当ホストで `sudo kubeadm reset` を実行し、再利用する場合は CNI ドキュメントに従って残留 CNI や `iptables` 状態を整理します。`worker-4` ではコントロールプレーンで生成した新しい `kubeadm join` コマンドを実行し、`kubectl get nodes` で `Ready` になった後にプール用ラベルと専用 taint を付与し、`kubectl describe node worker-4` で確認します。

describe 出力では 4 点を確認します。`Conditions` がメモリ、ディスク、PID の圧迫なく `Ready=True` であること、`Labels` に正確なキーと値があること、`Taints` に正確なキー、値、effect があること、そして `Allocatable` が想定する CPU、メモリ、GPU 拡張リソースと一致していることです。`Ready` でもラベルや taint が欠けたノードは次の配置時に誤ったワークロードを受け入れてしまいます。

最終確認として、GPU ノードの `nodeSelector` と toleration に一致する軽量テスト Pod が `worker-4` に配置され、toleration を持たない一般 Pod が配置されないことを確認します。確認後にテスト Pod を削除すればクラスタはクリーンなまま、引き寄せと拒否の両方を証明できます。退避した Pod 一覧、`kubectl get nodes --show-labels`、および `kubectl describe node worker-4` の時刻記録を残して変更チケットを閉じます。

:::exam-lens cordon、uncordon、drain、taint の違いを区別する
試験では、ノードをスケジュール不可にする、DaemonSet を削除せずにワークロードを退避させる、Pod が健全ノードへ再配置されることを確認する、特定の taint や label を付与・削除する、といった実技課題が出ます。`NoSchedule` は今後の配置にのみ影響し、`NoExecute` は非 toleration の稼働中 Pod を退避させ、`kubectl drain` は PDB を尊重し単独 Pod では `--force` を求めることを覚えてください。
:::
