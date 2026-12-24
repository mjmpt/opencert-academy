---
id: cka-l-4.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.1]
lang: zh-hans
title: "StorageClass 与动态配置"
summary: "通过 StorageClass、provisioner、参数和绑定模式动态配置存储。"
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

:::brief 报表缓存的 PVC 一直没有绑定卷
报表团队新建了名为 `report-cache` 的 PVC。它一直处于 Pending，也没有管理员手动准备可匹配的 PersistentVolume。平台提供分可用区的存储，团队确认这份缓存可以重建。工单要求确认 PVC 采用了哪个 StorageClass，说明卷何时应当出现，并区分正常的延迟绑定和驱动故障。
:::

## 读取 API 实际保存的 PVC

`StorageClass` 描述集群怎样提供一类存储。应用在 PersistentVolumeClaim（PVC）的 `spec.storageClassName` 中填写类名。StorageClass 选择 provisioner，还可以传入该驱动专用的参数。PVC 另外提出应用需要的容量和访问模式等要求。动态 provisioner 根据请求在驱动支持的环境中创建后端存储，Kubernetes 用 PersistentVolume（PV）记录该存储。静态 PV 对应已经存在的存储资源。控制平面可以将符合条件的静态或动态 PV 绑定给 PVC。

如果应用没有填写类名，先读取服务器保存的 PVC。控制平面可以为它分配默认 StorageClass。多个类同时标记为默认时，Kubernetes 选用其中最近创建的类。看到重复默认设置时，要确认它是不是迁移的一部分。显式填写 `storageClassName: ""` 则要求使用无类 PV，系统不会为这个 PVC 分配默认类。满足容量等条件的无类静态 PV 可以绑定它。PVC 指定了类名时，绑定的卷也要有匹配的类。

不同集群可以给相同类名赋予不同的存储特性。遇到叫 `fast-ssd` 的类时，先查实际定义，再判断容量、复制或持久性。把 provisioner 全名记进工单，平台管理员才能找到对应 controller 和参数文档。同时记录命名空间、PVC 名和类名。两个命名空间中同名的 PVC 仍然可能选择不同的 StorageClass。

| 字段或现象 | 能说明什么 | 接下来确认什么 |
|---|---|---|
| PVC 有类名 | 请求选择了这个类 | 该类的 provisioner 和绑定模式 |
| PVC 的类名显式为空 | 请求无类 PV | 候选卷的容量、访问模式和 selector |
| 类使用 `Immediate` | 创建 PVC 后就可以开始绑定或配置卷 | 卷的位置是否会约束后续调度 |
| 类使用 `WaitForFirstConsumer` | 消费 Pod 的调度参与存储选择 | Pod 是否引用此 PVC 并经过 scheduler |
| 类允许扩容 | 支持扩容的驱动可以处理 PVC 扩容请求 | 驱动支持情况和 PVC 的 resize conditions |

## 对照 EBS 驱动示例与上游本地存储示例

第一份资源沿用 [AWS EBS CSI 驱动上游示例](https://github.com/kubernetes-sigs/aws-ebs-csi-driver/blob/master/examples/kubernetes/dynamic-provisioning/manifests/storageclass.yaml)的绑定模式，类名改为报表场景的名称。它依赖已经安装且具备建卷权限的标准 Amazon EBS CSI 驱动。[Amazon EKS 驱动指南](https://docs.aws.amazon.com/eks/latest/userguide/ebs-csi.html)区分了标准驱动和 EKS Auto Mode 的 provisioner。第二份资源来自 [Kubernetes StorageClass 文档](https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/#local)中的本地存储模式，类名同样做了改动。可以用它们做配置对比，或在你管理的练习环境中试验。考试集群提供的类可能不同。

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

第一种类可以由驱动在调度找到合适位置后创建卷。第二种类依赖管理员预先提供的本地 PV，scheduler 比较各静态候选卷的 node affinity。相同的绑定模式没有规定两者使用相同的后端或配置流程。这两个例子都没有设置默认类注解。EBS 示例显式选择 Delete，因为缓存可以重建。如果其他数据在 PVC 删除后仍需恢复，应先核对回收策略。

类中的参数由指定驱动解释。Kubernetes API 接受 StorageClass，并不能证明驱动也接受这些参数。消费 Pod 出现后，配置事件才可能给出参数错误。遇到驱动错误时，对照驱动文档，找到它实际部署的命名空间，检查 controller。修订配置时可以先用新类名单独验证，再让未来的 PVC 采用它。如果已有 PVC 承载数据，另行制定存储迁移计划。

:::predict PVC 采用 WaitForFirstConsumer，状态为 Pending，目前没有 Pod 使用它。事件记录能帮助确认什么？
事件应显示此 PVC 正在等待第一个使用它的 Pod。`WaitForFirstConsumer` 会推迟绑定或预配，使卷符合该 Pod 的调度拓扑。在有 Pod 引用此声明并开始选择调度位置后，再检查 PVC 状态。
:::

## 从调度追踪到挂载

以下只读命令采用工单里的资源名称。操作顺序参照 [Kubernetes 动态配置指南](https://v1-37.docs.kubernetes.io/docs/concepts/storage/dynamic-provisioning/)和 [PV 绑定流程](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#binding)。

```bash
kubectl get pvc report-cache -n reporting -o yaml
kubectl get storageclass report-ebs -o yaml
kubectl describe pvc report-cache -n reporting
kubectl describe pod report-worker -n reporting
kubectl get pv
```

Pod 建立之前，等待第一个消费者可以是正常现象。Pod 出现后，确认它引用的 PVC，再读调度事件。scheduler 会综合考虑节点选择、资源和存储拓扑等条件。如果没有合适的可用区，随手创建一个卷可能仍然无法让 Pod 使用它。检查 workload 和 StorageClass 中的拓扑约束。延迟绑定需要 scheduler 参与，应采用受支持的调度约束。给 Pod 直接设置 `nodeName` 会绕过 scheduler，PVC 可能一直处于 Pending。

调度找到合适的位置后，运行正常的 provisioner 会为动态请求创建 PV。PVC 应显示 Bound，且 `spec.volumeName` 指向预期 PV。再检查 PV 的类名、claim reference 和拓扑限制。随后检查 Pod 的事件，确认需要的卷附加和挂载都已完成。如果 PVC 已经 Bound，而 Pod 报挂载错误，排查应转到 Pod、节点或存储后端。挂载后还要查 Pod 是否就绪，并确认容器里的目标路径。

把两个时序分别写进工单。Immediate 模式下，PVC 可能早于 Pod 绑定。如果先得到一个分可用区的卷，后续 Pod 的运行位置就可能受限。WaitForFirstConsumer 模式下，可在有授权的测试命名空间用测试 PVC 和采用相同调度条件的 Pod，检查可用区、StorageClass 和挂载能否配合。若测试命名空间应用的策略不同，关闭原工单前，再对实际报表 workload 重做读取检查。

如果工单还要求扩容，先查 StorageClass 的 `allowVolumeExpansion` 和已安装驱动的扩容支持情况，再增加 PVC 的容量请求。观察 PVC conditions 和确认后的容量，必要时在容器内核对文件系统容量。直接改 PV 记录的容量可能干扰正常的扩容流程。

:::exam-lens 根据证据解释 Pending
依次读取保存的类名和事件，区分还没有消费者、调度限制和 provisioner 故障。问题解决后检查绑定，也检查挂载。
:::
