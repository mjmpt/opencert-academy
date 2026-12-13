---
id: cka-l-4.1
exam: cka
lang: zh-hans
title: "StorageClass 与动态配置"
summary: "通过 StorageClass、provisioner、参数和绑定模式动态配置存储。"
---

## 场景

开发人员创建的 PVC 会 Pending 数小时，因为没有人为每个申请预先创建 volume。平台引入由 CSI driver 支持的 StorageClass，让 PVC 按需申请不同性能等级的 volume。动态配置省去了手动维护 PV 的工作，是 CKA 重点考查的现代存储模式。

## 需要了解的内容

### StorageClass 描述存储类别

StorageClass 会指定 provisioner driver 名称、传递给 driver 的参数、reclaimPolicy、volumeBindingMode 和允许的拓扑。开发人员在 PVC 的 spec.storageClassName 中引用类别名称，无需了解底层云磁盘类型。磁盘类型、IOPS 等级和文件系统类型等参数，可组成 fast-ssd 或 bulk-hdd 等平台类别。默认 StorageClass annotation 会指定 PVC 未填写该字段时使用的类别。场景中，团队把 gold 类别设为 production 默认值，把 silver 用于 staging 以控制成本。

StorageClass 表示平台提供的存储产品。PVC 使用类别，而不是直接指定磁盘。

### CSI Provisioner 按需创建 Volume

动态配置会调用 CSI controller provisioner，按 PVC 请求的大小创建 volume，再将 claim 绑定到 volume。Provisioner Pod 通常运行在 kube-system 或 driver 专属命名空间。若 PVC Pending 并出现 provisioner 事件，通常是 driver 或参数故障。专门场景仍可手动创建 PV，静态配置也受支持。场景中，管理员查看事件后发现 gold 类别中存在无效参数，修正参数并等待绑定完成。理解 provisioner 可将存储工单定位到 driver 配置。

Pending claim 的事件会指出 provisioner 故障。先读事件。

### 绑定模式决定何时创建 Volume

volumeBindingMode 为 Immediate 时，PVC 出现后便立即配置 volume。WaitForFirstConsumer 会推迟配置，直到使用该 claim 的 Pod 被调度，从而能根据拓扑在工作负载附近配置存储。延迟绑定可避免针对可用区部署的 driver 在错误区域创建 volume。场景因跨区附加失败而使用 WaitForFirstConsumer。考试会根据 PVC 状态时序检查你是否理解绑定模式。对拓扑无关的 driver，默认 Immediate 可能更合适。

WaitForFirstConsumer 用较晚配置换取正确的节点和区域位置。

### 扩容依赖 Driver 能力

若 CSI driver 支持调整大小，且 StorageClass 设置 allowVolumeExpansion: true，就允许扩展 PVC。许多云盘可在线扩展，但仍可能需要节点端扩展操作。不支持扩展的类别会拒绝增长请求，工作负载可能需要迁移。场景中管理员先确认扩容能力，再向开发人员承诺。参数和策略字段共同描述应用依赖的存储类别能力。了解这些属性可避免假设 driver 支持实际不具备的功能。

扩容是类别的能力，不是所有存储都默认支持。检查 allowVolumeExpansion。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查一直 Pending 的 claim 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把长期 Pending 的 claim 处理视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

提供 gold 和 silver 存储类别，并验证动态配置。

1. 为高速和大容量等级创建带 CSI provisioner 名称的 StorageClass。
2. 使用 annotation 将 production 类别设为默认值。
3. 为需要拓扑感知的类别设置 WaitForFirstConsumer。
4. 在各类别中创建 PVC，并验证动态绑定。
5. 使用错误参数重现 provisioner 事件，再修复问题。

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-ssd
  annotations: {storageclass.kubernetes.io/is-default-class: "true"}
provisioner: ebs.csi.aws.com
parameters: {type: gp3, encrypted: "true"}
reclaimPolicy: Delete
volumeBindingMode: WaitForFirstConsumer
allowVolumeExpansion: true
```

StorageClass 指定 CSI provisioner，传递磁盘类型和加密参数，并用 reclaim policy 决定 claim 删除后的卷处理方式。它等待第一个 consumer 决定调度位置，并允许扩容。默认 annotation 让未指定 storageClassName 的 PVC 使用该类别。考试可通过绑定时机和事件检查每个字段造成的可见行为。

| 字段 | 控制内容 | 配置错误的表现 |
|---|---|---|
| provisioner | 创建 volume 的 driver | PVC Pending，出现 provisioner 事件 |
| parameters | Driver 专属选项 | 错误事件中指出参数名称 |
| volumeBindingMode | 配置的时机 | Volume 落在错误可用区 |
| reclaimPolicy | 删除 claim 后的卷处理方式 | 数据丢失或留下孤立磁盘 |

## 常见错误

- **认为每个 PVC 都必须手动创建 PV。** 动态配置可自动管理。优先使用 StorageClass。
- **Provisioner 名称拼错。** Claim 会一直 Pending。事件会指出故障。
- **可用区 Driver 使用 Immediate 绑定。** Volume 可能落在错误区域。考虑 WaitForFirstConsumer。
- **意外的默认类别。** 未指定 StorageClass 时会自动选择。慎重设置默认 annotation。
- **没有确认能力就承诺扩容。** Claim 可能拒绝扩展。先检查 allowVolumeExpansion。

## 考试重点

- 使用 provisioner 和参数定义 StorageClass。
- 根据 PVC 请求动态配置 volume。
- 按拓扑需求选择 volumeBindingMode。
- 检查 provisioner 事件和绑定结果。

## 小结

- 处理长期 Pending 的 claim 前，先读取当前集群状态，再做变更。
- **StorageClass 描述存储类别：** StorageClass 指定 provisioner 名称、参数、reclaimPolicy、volumeBindingMode 和允许拓扑。
- **CSI Provisioner 按需创建 Volume：** 动态配置会调用 CSI controller provisioner 创建符合 PVC 请求大小的 volume，并完成绑定。
- **绑定模式决定何时创建 Volume：** Immediate 会在 PVC 出现后立即配置 volume。
- **扩容依赖 Driver 能力：** allowVolumeExpansion: true 允许支持调整大小的 CSI driver 扩展 PVC。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
