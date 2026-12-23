---
id: cka-l-4.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.3]
lang: ja
title: "PersistentVolumeとPersistentVolumeClaimの管理"
summary: "claimをvolumeにbindし、binding失敗を診断し、安全にPV lifecycleを管理します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["PersistentVolume"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["where to mount those volumes"]
---

:::brief 後継のレポートPodでエクスポートをマウントできない
データ担当チームが既存のデータセットをNFSでエクスポートしました。基盤チームは静的PVを用意し、アプリケーション担当者はreporting namespaceでPVCを作りました。PVはAvailableですが、PVCはPendingです。元のマニフェストではクラスが省略され、保存されたPVCには既定のStorageClassが割り当てられました。不一致を確認し、バインド後に対象のエクスポートを読めることを検証します。
:::

## PVCと指定のPVを比較する

PersistentVolumeはクラスター全体のリソースです。PersistentVolumeClaimはnamespaceに属し、Podは自身のnamespace内のPVCを参照します。アクセスモードによって複数Podからマウントできる場合でも、同時に1つのPVにバインドされるPVCは1つです。保存済みPVCのストレージクラス、容量要求、アクセスモード、ボリュームモードをPVと照合します。通常のマッチングでは、PVは要求以上の容量と、要求された全アクセスモードを提供する必要があります。クラスとボリュームモードも適合させます。PVCにselectorがあれば、マッチする静的PVに対応するラベルが必要です。空でないselectorを持つPVCでは動的provisioningを利用できません。

今回のPVにはクラスがありません。`storageClassName` を省略した場合はデフォルトが割り当てられることがあります。`storageClassName: ""` を明示して、クラスのないPVを要求します。修正する前に保存済みPVCを読んでください。初回デプロイのログに残るのは提出したマニフェストの場合があります。binderが見るクラスは保存されたオブジェクトにあります。

修正前にnamespaceと担当者を確認します。誤ったPVCがまだバインドされておらず、データもない場合、所有者と正しいPVCへの置き換えを計画できます。利用中のPVCを置き換える場合は可用性やデータに影響することがあるため、別の移行計画が必要です。PVCのテンプレートをコントローラーが管理する場合は、その定義も修正します。PVCだけを変えると同じ不一致が再発する可能性があります。

| 観測結果 | 集める証拠 | 調査対象 |
|---|---|---|
| PVCはPending、静的PVはAvailable | クラス、容量、アクセスモード、ボリュームモード、ラベルの比較 | バインド |
| 動的なクラスのPVCが利用Podを待機 | クラスのバインドモードと利用Podのイベント | スケジューリング |
| PVCはBound、Podのイベントにマウント失敗 | バインド済みPV、Podイベント、ノードの要件 | アタッチまたはマウント |
| PVはReleasedで以前のclaim referenceが残る | ポリシー、実際のストレージ、以前の所有者の確認 | 回収 |
| PVはFailed | PVのイベントとprovisionerまたは回収処理のログ | 自動回収 |

## 練習用namespaceに静的エクスポートを予約する

このマニフェストは [KubernetesのPV資料](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/)の2つの例を応用しています。[予約の例](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#reserving-a-persistentvolume)ではPVCの `volumeName` とPVの `claimRef` を組み合わせます。[NFSの例](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#persistent-volumes)で示されているサーバーとエクスポート先の指定方法も使います。リソース名、容量、アクセスモード、回収ポリシーはレポートのチケット用です。サーバーアドレスは文書用の仮の値です。許可されたクラスターで実際にマウントする場合は、`reporting` namespaceを作り、自分が管理するNFSサーバーと読み取り専用エクスポートに置き換え、ワーカーノードに必要なNFSクライアントがあることを確認します。

```yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: report-export
spec:
  capacity:
    storage: 5Gi
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  persistentVolumeReclaimPolicy: Retain
  storageClassName: ""
  claimRef:
    name: report-input
    namespace: reporting
  nfs:
    server: 192.0.2.10
    path: /exports/reports
    readOnly: true
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-input
  namespace: reporting
spec:
  volumeName: report-export
  storageClassName: ""
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  resources:
    requests:
      storage: 2Gi
```

PVCは特定のPVを要求します。PVはPVCのnamespaceと名前でそのPVCのために予約されるので、条件の合う別のPVCが先にバインドするのを防げます。Kubernetesはクラス、容量、アクセスモードを引き続き確認します。事前バインドではnode affinityなど一部のマッチング条件が省略されることがあります。ローカルまたはゾーン単位のPVでは、それを使うPodがボリュームにアクセスできる場所へスケジュール可能か確認します。PVとPVCの対応は1対1です。アクセスモードはマウント時の利用方法を表します。2 GiBを要求して5 GiBのPV全体にバインドできます。この宣言だけでNFSエクスポートのクォータが適用されるわけではありません。

## 今の段階を止めている原因を調べる

```oca-lab
{
  "id": "cka-l-4-3-pv-binding",
  "type": "branch",
  "title": "PVCのバインドからマウントまでを追跡する",
  "prompt": "レポート処理からデータセットへまだアクセスできません。各段階で確認する項目を選びます。",
  "trademark": "Kubernetesの文書に基づくブラウザーシミュレーションです。KubernetesはThe Linux Foundationの商標です。OpenCert AcademyはThe Linux Foundationと提携していません。",
  "start": "pending",
  "nodes": {
    "pending": {
      "prompt": "PVCはPending、対象のPVはAvailableです。容量は足り、アクセスモードも合っています。変更前に何を調べますか？",
      "choices": [
        {"label":"保存済みのクラスを比較し、PVCのイベントを読む","next":"mount","verdict":"best","outcome":"保存済みのPVCがデフォルトのクラスを使っている","explain":"PVにクラスはありません。このシミュレーションの未バインドPVCにはデータがありません。所有者がクラスを明示的に空にした交換用PVCを検証すると、バインドされます。"},
        {"label":"PVの容量を増やす","verdict":"avoid","outcome":"クラスの不一致は続く","explain":"容量が足りても、クラスを照合する条件は変わりません。"}
      ]
    },
    "mount": {
      "prompt":"修正後のPVCはBoundです。PodはNFSのマウント失敗を報告しています。次に何を調べますか？",
      "choices": [
        {"label":"Podイベントを見てワーカーからのNFSアクセスを確認する","verdict":"best","outcome":"マウント段階の証拠を得られる","explain":"ストレージオブジェクトを編集する前に、エクスポート、ネットワーク到達性、ノードのクライアント要件を確かめます。"},
        {"label":"PVのclaim referenceを消す","verdict":"avoid","outcome":"マウントの問題は解決しない","explain":"すでにバインドされています。関連付けの変更はPVCに影響し、マウントの問題も解決できません。"}
      ]
    }
  }
}
```

## 対応関係とアプリケーションのパスを検証する

最初の2コマンドはバインドの両側を読み取り、3番目はPodイベントを確認します。最後のコマンドは、`report-reader` PodがPVCを `/reports` へマウント済みで、コンテナに `test` があり、読み取り確認用の `validation.txt` がエクスポートに含まれることを前提にします。ファイルの内容は読み取りません。

```bash
kubectl get pvc report-input -n reporting -o jsonpath='{.status.phase}{" "}{.spec.volumeName}{"\n"}'
kubectl get pv report-export -o jsonpath='{.spec.claimRef.namespace}{"/"}{.spec.claimRef.name}{"\n"}'
kubectl describe pod report-reader -n reporting
kubectl exec -n reporting report-reader -- test -r /reports/validation.txt
```

バインドが完了すると、最初の2つはそれぞれ `Bound report-export` と `reporting/report-input` を返すはずです。Podのvolumesでは `persistentVolumeClaim.claimName: report-input` を参照し、コンテナのマウントを読み取り専用にします。BoundはKubernetesがPVCとPVを組にした証拠です。ワークロードでの確認により、読み取り側が対象パスへアクセスできるか分かります。Podに複数コンテナがある場合は `kubectl exec -c` で対象のコンテナを指定します。試験用ファイルの結果を採用する前に、Podのspecでマウント元のPVCを確認します。

発生時点に沿って調べます。PVCがPendingだと、Podが未スケジュールのままになり、両方のリソースにイベントが現れる場合があります。reconciliationに必要な時間が経過したか、イベントが以前の構成ではなく現在のリソースを示すかを確認します。バインド後のマウント失敗では、到達性、エクスポートの権限、ネットワーク、ノードのNFSクライアントが調査対象です。マウント後もプロセスがアクセスを拒否されるなら、コンテナの実行ユーザーとファイル権限を確認します。それぞれ、処理がどこまで進んだかを示す観測結果です。

Podが入れ替わってもアクセスできることが必要なら、使い捨ての環境で通常のワークロードコントローラーを使います。読み取り専用エクスポートへは書き込まず、後継Podが同じPVC経由で用意済みのテストファイルを読めることを確認します。前後のPod名、変わらないPVC名、解決したPV名を記録します。ストレージを継続して使えることと、1つのPodで成功したことを区別できます。複数ノードへ配置されるワークロードなら、予定する配置ごとに確認します。1ノードだけの確認では、別ノードのエクスポート権限やファイアウォールの違いを見落とすことがあります。同名ファイルがイメージに入っている可能性があるため、テストファイルが実際のエクスポート上のマウントパスにあることも確かめます。

動的に作成されたPVもBound後は同じ関連を調べられます。この場合はprovisionerとStorageClassが新しいボリュームを提供するので、管理者がPVを事前作成する必要はありません。要求が動的な作成であれば、静的予約を試す前にStorageClassとコントローラーのイベントを確認します。特定のPVは、タスクが既存ストレージを指定している場合や、明確な復旧計画が対象を定めている場合に予約します。

:::exam-lens PVCからワークロードまで識別子を追う
`spec.volumeName`、PVの `claimRef`、PodのPVC参照を照合します。バインドとマウントのイベントを区別し、保持中のPVが以前の回復作業の対象か確認します。
:::
