---
id: cka-l-4.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.1]
lang: ja
title: "StorageClassと動的provisioning"
summary: "StorageClass、provisioner、parameter、binding modeを使ってstorageを動的にprovisionします。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["PersistentVolume"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/dynamic-provisioning/
    title: "Dynamic Volume Provisioning (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Dynamic volume provisioning"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/ebs-csi.html
    title: "Use Kubernetes volume storage with Amazon EBS (Amazon EKS)"
    checked: 2026-12-23
    expect: ["ebs.csi.aws.com"]
---

:::brief レポート用のPVCにボリュームが割り当てられない
レポート担当チームが `report-cache` というPVCを作りました。状態はPendingのままで、管理者も対応するPersistentVolumeを手動で用意していません。基盤ではゾーン単位のストレージを提供しており、このキャッシュは再作成できます。どのStorageClassが選ばれたかを確認し、ボリュームが現れるタイミングを説明して、正常な遅延バインドとドライバー障害を見分けます。
:::

## APIに保存されたPVCを読む

`StorageClass` は、クラスターがどのようにストレージを提供するかを記述するリソースです。アプリケーションはPersistentVolumeClaim（PVC）の `spec.storageClassName` にクラス名を指定します。StorageClassはprovisionerを選び、必要に応じてドライバー固有のパラメーターを渡します。PVCには容量やアクセスモードなど、アプリケーション側の要件を記述します。動的provisioningでは、ドライバーが対応する環境で背後のストレージが作られ、KubernetesがPersistentVolume（PV）として記録します。静的PVは既存のストレージを表します。コントロールプレーンは、どちらの場合も条件に合うPVをPVCへバインドできます。

アプリケーションがクラスを省略した場合は、保存後のPVCを確認します。コントロールプレーンがデフォルトのクラスを設定することがあります。複数のクラスが同時にデフォルトに指定されていると、Kubernetesはそのうち最も新しく作成されたクラスを使います。この状態が移行中のものか確認します。`storageClassName: ""` を明示したPVCはクラスのないPVを要求します。この場合はデフォルトが割り当てられません。ほかの条件も満たせばクラスのない静的PVがバインドされます。クラス名を指定したPVCには、そのクラスに適合するボリュームが必要です。

クラスの名前が同じでも、クラスター間で提供される機能は異なります。`fast-ssd` という名前から容量、複製方式、耐久性を判断せず、実際の定義を読み取ります。チケットにはprovisionerの完全な名前も残します。基盤チームが対応するコントローラーとパラメーターの資料を特定するためです。PVCのnamespace、名前、クラスを併記します。異なるnamespaceにある同名のPVCが別のクラスを選ぶこともあります。

| フィールドまたは状態 | 読み取れること | 次に確認する項目 |
|---|---|---|
| PVCにクラス名がある | そのクラスを要求している | クラスのprovisionerとバインドモード |
| PVCのクラスが明示的に空 | クラスのないPVを要求している | 候補PVの容量、アクセスモード、selector |
| クラスが `Immediate` | PVC作成後にバインドまたはprovisioningを開始できる | ボリュームの配置が後のスケジューリングを制約するか |
| クラスが `WaitForFirstConsumer` | 利用するPodのスケジューリングがストレージ選択に関与する | PodのPVC参照とschedulerを通ること |
| クラスが拡張を許可する | 対応ドライバーでPVCの拡張要求を処理できる | ドライバーの対応状況とPVCの拡張条件 |

## EBSドライバーのクラスと上流のローカルストレージ例を比べる

最初のマニフェストは [AWS EBS CSIドライバーの公式例](https://github.com/kubernetes-sigs/aws-ebs-csi-driver/blob/master/examples/kubernetes/dynamic-provisioning/manifests/storageclass.yaml)のバインドモードを使い、クラス名をレポート用に変更しています。標準のAmazon EBS CSIドライバーがインストール済みで、作成権限を持つ環境が必要です。[Amazon EKSのドライバーガイド](https://docs.aws.amazon.com/eks/latest/userguide/ebs-csi.html)は標準版とEKS Auto Modeのprovisionerを区別しています。2番目は [Kubernetes StorageClassの公式資料](https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/#local)にあるローカル用の構成で、クラス名を変更しています。構成の比較や、自分が管理する練習環境で使えます。試験環境で提供されるクラスは異なる場合があります。

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: report-ebs
provisioner: ebs.csi.aws.com
volumeBindingMode: WaitForFirstConsumer
reclaimPolicy: Delete
---
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: report-local
provisioner: kubernetes.io/no-provisioner
volumeBindingMode: WaitForFirstConsumer
```

1番目は、スケジューリングで適切な配置先が判明すると、ドライバーがボリュームを作成できます。2番目は、管理者がローカルPVを用意します。schedulerは静的PV候補のnode affinityを考慮します。同じバインドモードでも、ストレージ基盤とprovisioningの仕組みは異なります。どちらの例にもデフォルトのannotationはありません。EBSの例では、再作成できるキャッシュ用にDeleteを明示しています。PVC削除後も回復が必要なデータに同じクラスを使う場合は、回収ポリシーを確認します。

パラメーターは指定されたドライバーが解釈します。Kubernetes APIがStorageClassを受理しても、ドライバーがパラメーターを拒否することがあります。消費Podの作成後にprovisioningのイベントからエラーが見つかる場合があります。ドライバーの公式資料を参照し、実際に配置されたnamespaceでコントローラーを確認します。パラメーターを修正するなら、新しいクラス名で先に動作を確認してから今後のPVCを切り替えられます。データが入った既存PVCを変更する場合は、別途移行計画が必要です。

:::predict クラスがWaitForFirstConsumerの新規PVCがPendingです。まだ参照するPodはありません。イベントから何を確認できますか？
イベントで、PVC が最初に使用する Pod を待っていることを確認します。`WaitForFirstConsumer` では、Pod の配置先に合うボリュームを選べるようにバインドやプロビジョニングを遅らせます。Pod が PVC を参照し、スケジューラーが配置先を選ぶ段階で状態を再確認します。
:::

## スケジューリングからマウントまで追跡する

読み取り専用の各コマンドはチケットで使う名前を参照します。[Kubernetesの動的provisioningガイド](https://v1-37.docs.kubernetes.io/docs/concepts/storage/dynamic-provisioning/)と [PVのバインド手順](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#binding)に沿った確認です。

```bash
kubectl get pvc report-cache -n reporting -o yaml
kubectl get storageclass report-ebs -o yaml
kubectl describe pvc report-cache -n reporting
kubectl describe pod report-worker -n reporting
kubectl get pv
```

Podがまだないときは、最初の利用者を待つのが正常な場合があります。Podが存在するなら、そのPVC名とスケジューリングのイベントを読みます。schedulerはnode selection、リソース、ストレージのトポロジーなどを評価します。条件に合うゾーンがないと、ボリュームを別に作ってもPodで使えないことがあります。ワークロードとStorageClassのトポロジー制約を比べます。遅延バインドでは、schedulerが扱える配置条件を使います。Podに `nodeName` を設定するとschedulerを迂回するため、PVCがPendingのままになり得ます。

適切な配置が決まると、正常なprovisionerは動的な要求に対してPVを作成します。PVCがBoundになり、`spec.volumeName` が該当のPVを示すことを確認します。PVではクラス、claim reference、トポロジー制約を読みます。その後、Podのイベントで、必要なアタッチとマウントが完了したか確認します。Boundになってからマウントエラーが出る場合、調査対象はマッチングからPod、ノード、ストレージ基盤へ移ります。マウント後はPodのReady状態とコンテナ内の対象パスを調べます。

2つのタイミングをチケットに分けて記録します。ImmediateではPodより先にPVCがバインドされ、ゾーン固定のボリュームが後のPodの配置を制約することがあります。WaitForFirstConsumerでは、許可された検証namespaceで一時的なPVCとレポート用Podと同じ制約のPodを用意し、ゾーンとクラスの組み合わせでマウントを試せます。検証namespaceの適用ポリシーが本番と異なる場合は、実際のレポート用ワークロードでも読み取り確認をしてからチケットを閉じます。

拡張の依頼がある場合は、PVCの要求容量を増やす前に、クラスの `allowVolumeExpansion` とドライバーの対応を確認します。PVCのconditionと確定容量を監視し、必要ならコンテナでファイルシステム容量も確認します。PVに記録された容量を直接変更すると、通常の拡張処理が妨げられることがあります。

:::exam-lens Pendingの根拠を示す
保存されたクラスとイベントを読み、未作成の利用Pod、配置制約、provisionerの障害を見分けます。解決後はバインドとマウントをそれぞれ確認します。
:::
