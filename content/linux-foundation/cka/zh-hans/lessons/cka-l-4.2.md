---
id: cka-l-4.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.2]
lang: zh-hans
title: "Volume 类型、访问模式与回收策略"
summary: "结合访问模式、回收策略和数据安全影响，正确配置 Volume 类型。"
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

:::brief 维护窗口需要处理三种存储
报表服务生成报表时会写入中间文件。另一组分布在不同节点的副本只读取最后得到的参考数据集。数据库管理员还要在迁移期间保留一个已有卷。分别判断哪些数据要跨 Pod 替换存活，哪些工作负载会同时访问存储，以及哪项存储资产必须在删除 PVC 后保留。
:::

## 根据数据生命周期选择存储

Pod 可以让多个容器共用 `emptyDir` 来存放中间文件。Kubernetes 在 Pod 分配到的节点上创建目录。同一个 Pod 里的容器重启后还能读到原有文件。Pod 离开该节点后，`emptyDir` 数据被删除。报表 Pod 可以重新生成中间结果，因此适合这种临时目录。参考数据集的唯一副本应当保存在别处，因为滚动更新或驱逐都可能替换 Pod。

PVC 引用拥有独立生命周期的存储。数据集和数据库都可以使用 PVC，由符合各自要求的后端提供 PV。改用 PVC 解决的是 Pod 生命周期的问题。删除 PVC 后会发生什么，由回收策略另行决定。无论怎样选择，都要另行记录备份，并验证底层存储出现故障后应用能否恢复。

卷模式决定 Pod 看到的接口。`Filesystem` 是默认卷模式，提供可挂载到容器内相应路径的文件系统。`Block` 可将原始块设备交给需要直接使用设备的软件。在 Pod 中，前者通过 `volumeMounts` 使用，后者通过 `volumeDevices` 使用。检查应用的实际配置和驱动的能力。Filesystem 和 Block 的选择本身没有规定这个卷能否同时供其他节点使用。

## 将访问模式与客户端、驱动能力对齐

先统计需要同时使用卷的节点数，再确认每个客户端是否需要写入。仅数 Pod 可能得出错误结论。确认驱动和存储后端支持哪些访问模式。[Kubernetes PV 文档](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#access-modes)列出了这些模式，也说明了为什么模式名称不足以预测每次挂载结果。

| PVC 访问模式 | 面向的挂载方式 | 审查问题 |
|---|---|---|
| `ReadWriteOnce` | 一个节点读写 | 同一节点可能有两个 Pod 吗？ |
| `ReadOnlyMany` | 多个节点只读 | 后端允许共享，并能落实只读权限吗？ |
| `ReadWriteMany` | 多个节点读写 | 后端和应用都能处理并发写入吗？ |
| `ReadWriteOncePod` | 整个集群只允许一个 Pod 挂载此卷 | 这套 CSI 部署支持此模式吗？ |

`ReadWriteOnce` 的边界是节点。位于同一节点的多个 Pod 仍可能使用该卷。要严格限制一个 Pod，应选择支持 `ReadWriteOncePod` 的 CSI 卷，并检查 CSI 组件是否满足官方文档列出的条件。更新应用时尤其要关注区别，因为待删除的旧 Pod 可能与替换 Pod 同时存在。访问模式也无法代替数据库自身的协调和一致性协议。

访问模式有助于 Kubernetes 匹配 PVC 和 PV。只声明 `ReadOnlyMany` 不能保证挂载后无法写入。只读客户端可以在挂载时设置 `readOnly: true`。如果必须从存储层防止写入，还应配置后端权限或只读导出。用预期的客户端身份和所在节点验证访问。一次成功的附件操作只能确认该次附加，无法覆盖所有节点。

:::predict 数据库卷采用 ReadWriteOnce。更新期间两个 Pod 被调度到同一个节点。在兼容驱动上，应该选哪个访问模式才能限制为单个 Pod？
对兼容的 CSI 卷选择 `ReadWriteOncePod`。`ReadWriteOnce` 允许一个节点以读写方式挂载卷，同一节点上的两个 Pod 仍可使用该卷。`ReadWriteOncePod` 将访问限制在整个集群中的一个 Pod。
:::

## 迁移前检查和修改回收策略

动态配置的 PV 从 StorageClass 继承回收策略。StorageClass 未指定策略时，默认采用 `Delete`。如果后端支持这种回收方式，回收流程将移除使用 Delete 的 PV 以及对应存储。`Retain` 会把存储留给管理员处理。删除对应 PVC 后，PV 可以进入 Released，但仍保存之前的数据。Released 与可供新 PVC 绑定的 Available 含义不同。

已经创建的卷以 PV 本身的策略为准。修改供未来创建卷使用的 StorageClass，不会把已有 PV 的回收策略改掉。[Kubernetes 回收策略任务文档](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/)给出了直接修改 PV 的命令。下面先用工单中的命名空间和 PVC 名查出 PV，再执行官方例子中的 patch。只在你有管理权限、已经绑定且准备保留的练习卷上执行修改。

三个需求要分别核对。报表服务能用原始输入重新运行，临时写入可以随 Pod 消失。存储团队提供的只读参考数据集可以跨应用 Pod 保留，即使应用团队没有修改导出的权限。数据库应沿着绑定关系找到已存在的存储记录，在处理 PVC 前和负责人确认保留策略。核对应用负责人能找到可恢复的副本，也能说明它对应的事务或恢复点。这两种持久数据都能跨 Pod 替换存活，但迁移窗口所需的验证记录不同。

```bash
pv_name="$(kubectl get pvc database-data -n reporting -o jsonpath='{.spec.volumeName}')"
if [ -n "$pv_name" ]; then
  kubectl get pv "$pv_name"
  kubectl patch pv "$pv_name" -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
  kubectl get pv "$pv_name" -o jsonpath='{.spec.persistentVolumeReclaimPolicy}{"\n"}'
fi
```

在工作集群修改任何设置之前，先记下 PV 名称和 claim reference。如果 patch 成功，最后一条命令应输出 `Retain`。还要查看 PV 的 claim reference 是否仍然指向正确 PVC。这个例子只修改策略。验证策略时不需要删除 PVC，故意删除生产 PVC 可能中断写入，也可能按现有的回收策略丢失数据。真正的释放和恢复演习只在获授权的环境使用已知测试数据进行。

如果保留的卷后来进入 Released，先确认后端存储资产和数据负责人，再分配给其他应用。单独验证恢复副本，并按后端流程复制、清理或退役资产。驱动可能创建附加的存储对象或产生费用，在迁移工单中为保留和最终清理指定负责人。底层存储仍可能故障，因此保留策略不能代替恢复验证。

:::exam-lens 分别选择生命周期、设备接口、访问模式和回收策略
临时数据按 Pod 生命周期考虑，访问模式依据驱动能力选择。删除 PVC 后的结果取决于绑定 PV 的回收策略。读取这项设置所在的 PV 来验证。
:::
