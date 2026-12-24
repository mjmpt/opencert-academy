---
id: cka-l-4.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.2]
lang: ja
title: "Volume type、access mode、reclaim policy"
summary: "access mode、reclaim policy、data安全性への影響を考慮してvolume typeを正しく設定します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["ReadWriteOncePod", "single node"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["ephemeral volumes", "secret"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/
    title: "Change the Reclaim Policy of a PersistentVolume (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubectl patch pv", "Released phase"]
---

:::brief メンテナンスで3種類のストレージを扱う
レポートサービスは処理途中のファイルを保存します。別のワークロードは複数ノードのレプリカから完成した参照データセットを読みます。さらに管理者はデータベースの移行時に既存のボリュームを保持する必要があります。Podの入れ替え後も必要なデータ、同時アクセスが必要なワークロード、PVCの削除後まで必要なストレージをそれぞれ整理します。
:::

## 保持したい期間からボリュームを選ぶ

Pod内の複数コンテナで `emptyDir` を共有して中間ファイルを保存できます。KubernetesはPodの割り当て先のノードにディレクトリを作ります。同じPod内でコンテナが再起動しても、ファイルは読み取れます。Podがそのノードから取り除かれると、`emptyDir` のデータは削除されます。レポート用のPodは結果を再生成できるため、この作業領域を利用できます。一方、ロールアウトやevictionでPodが入れ替わることがあるので、参照データの唯一のコピーには適しません。

PVCはPodと独立したライフサイクルを持つストレージを参照します。データセットとデータベースはそれぞれ、ワークロードの条件を満たすストレージのPVをPVCで利用できます。PVCはPodの入れ替えへの対策になります。PVC自体が削除された際の扱いは、回収ポリシーが決めます。いずれの設定であっても、バックアップの記録とストレージ障害時の回復確認は別に必要です。

ボリュームモードはPodに提供されるインターフェースを指定します。既定の `Filesystem` では、コンテナ内のパスにファイルシステムをマウントできます。`Block` は、ソフトウェアが直接操作するraw blockデバイスを提供できます。Podでは、それぞれ `volumeMounts` と `volumeDevices` で参照します。実際のアプリケーションの構成とドライバーの対応を確認します。FilesystemかBlockかを選んでも、ほかのノードから同時に使えるかは決まりません。

## クライアントの使い方とドライバーの機能を対応させる

先に、そのボリュームを同時に使用するノードの数と、各クライアントが書き込むかどうかを確認します。Podの数だけでは判断を誤ることがあります。ドライバーとストレージ基盤が対応するアクセスモードを調べます。[KubernetesのPV資料](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#access-modes)は各モードを説明し、モード名だけでは判断できないマウント時の挙動も示しています。

| PVCのアクセスモード | 想定するマウント | 確認する項目 |
|---|---|---|
| `ReadWriteOnce` | 1ノードから読み書き | そのノードで2つのPodが動作する可能性 |
| `ReadOnlyMany` | 複数ノードから読み取り | 基盤が共有と読み取り専用制御に対応するか |
| `ReadWriteMany` | 複数ノードから読み書き | 基盤とアプリケーションが同時書き込みに対応するか |
| `ReadWriteOncePod` | クラスター内の1つのPodだけがマウント | CSIの配置構成が単一Podモードに対応するか |

`ReadWriteOnce` が扱う単位はノードです。同じノードの複数Podからそのボリュームを使える場合があります。単一のPodに制限するには、対応するCSIボリュームで `ReadWriteOncePod` を使い、CSIコンポーネントが公式資料の要件を満たすことを確認します。更新時に、終了中のPodと後継Podが同時に存在する場合にこの違いが関係します。アクセスモードはデータベースが必要とする調停や整合性の仕組みの代わりにはなりません。

アクセスモードはPVCとPVの照合に使われます。`ReadOnlyMany` を指定しただけで、マウント後の書き込みが必ず禁止されるわけではありません。読み取りだけのコンテナではマウントに `readOnly: true` を設定します。個々のコンテナに依存せず書き込みを防ぐ要件がある場合は、基盤側の権限や読み取り専用のエクスポートも使います。利用予定の場所と実際の利用者権限でアクセスを検証します。1ノードでのアタッチ成功から分かるのは、その回の結果です。

:::predict ReadWriteOnceのデータベースに対して、更新中の2つのPodが同じノードに配置されました。互換性のあるストレージで単一Podに制限する設定はどれですか？
対応する CSI ボリュームで `ReadWriteOncePod` を指定します。`ReadWriteOnce` は読み書きできるノードを 1 台に制限するため、同じノードの 2 つの Pod は同じボリュームを使えます。`ReadWriteOncePod` はクラスター全体で 1 つの Pod に制限します。
:::

## 移行前に回収ポリシーを読み取り、必要なら変更する

動的に作成されるPVはStorageClassの回収ポリシーを引き継ぎます。クラスでポリシーを指定しなければ既定値は `Delete` です。対応するストレージでDeleteが使われる場合、回収処理によりPVと背後のストレージが削除されます。`Retain` はストレージを管理者の処理に委ねます。PVCが削除されると、PVは前のデータを保持したままReleasedになることがあります。Releasedは新規PVCを受け付けられるAvailableとは異なります。

既存のボリュームではPV自身の設定を確認します。今後作られるボリューム用にStorageClassの設定を変えても、すでに作成されたPVの設定は変わりません。[Kubernetesの回収ポリシー変更手順](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/)ではPVに直接patchを適用します。ここではチケットのPVC名とnamespaceからPVを特定し、公式のpatchを実行します。変更操作は、自分が管理し、バインド済みで保持する予定の練習用ボリュームでだけ行います。

3件の要件をそれぞれ確認します。レポートは元の入力から再実行できるので、一時的な書き込みはPodとともに失われても構いません。基盤担当が提供する読み取り専用データセットは、アプリケーション側がエクスポートを変更できない場合もPodの入れ替え後に残せます。データベースの場合はバインド情報から既存ストレージを特定し、PVCを変更する前に所有者と保存方針を確認します。回復に使えるコピーと、そのコピーがどのトランザクションや回復時点を示すかもアプリケーション担当者に確認します。どちらのデータもPodの入れ替え後に残り得ますが、移行時に必要な検証は異なります。

```bash
pv_name="$(kubectl get pvc database-data -n reporting -o jsonpath='{.spec.volumeName}')"
if [ -n "$pv_name" ]; then
  kubectl get pv "$pv_name"
  kubectl patch pv "$pv_name" -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
  kubectl get pv "$pv_name" -o jsonpath='{.spec.persistentVolumeReclaimPolicy}{"\n"}'
fi
```

業務用クラスターで変更する前には、PV名とclaim referenceを記録します。patchに成功すれば、最後のコマンドは `Retain` を表示します。該当のPVが意図したPVCを参照したままであることも確認します。この例が変えるのはポリシーだけです。設定を調べるためにPVCを削除する必要はありません。実際の業務用PVCを削除すると、書き込みが停止したり、既存のポリシーに従ってデータが失われたりする可能性があります。実際の解放と回復の練習は、許可された環境で既知のテストデータを使います。

保持したPVが後でReleasedになった場合、ほかの用途に割り当てる前に、ストレージと所有者を確認します。回復用コピーは別途検証し、複製、消去、廃止には基盤の手順を使います。追加のストレージオブジェクトや費用が発生するドライバーもあるので、チケット上で保管と最終的な後処理の担当者を定めます。回収ポリシーで保持されたボリュームでも基盤が故障する可能性があるため、回復用コピーの検証が必要です。

:::exam-lens ライフサイクル、接続方式、アクセス、回収の要件を整理する
作業データはPodの寿命を考慮し、アクセスモードはドライバーの機能で選びます。PVC削除後の動作はバインド先PVの回収ポリシーが決めます。対象PVからその設定を確認します。
:::
