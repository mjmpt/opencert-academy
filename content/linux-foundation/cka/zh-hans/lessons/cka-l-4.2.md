---
id: cka-l-4.2
exam: cka
lang: zh-hans
title: "Volume 类型、访问模式与回收策略"
summary: "结合访问模式、回收策略和数据安全影响，正确配置 Volume 类型。"
---

## 场景

数据库 claim 需要单节点读写挂载，共享缓存则需要多节点读写。管理员在部署任一工作负载前，会检查 CSI driver 能力、访问模式和回收策略。这三项必须相互匹配，否则存储会在绑定或挂载时失败。它们都是 CKA 存储考点，配置错误会导致明确的故障。

## 需要了解的内容

### Volume 来源类型有根本差异

PersistentVolume 可使用 CSI 存储或 NFS 共享目录。ConfigMap 和 Secret 等 Pod volume 会投射配置数据，无需持久化 claim。Block volume 适合采用单写入者附加语义的数据库。一些网络文件系统支持多节点访问，而其他 driver 的能力各不相同。依赖共享访问前，应检查 CSI driver 和存储后端文档。场景中的数据库需要 CSI block volume，共享缓存则需要文件存储。来源类型不匹配会贯穿后续各层：没有任何访问模式能让 block 存储变成共享文件系统。

检查存储 driver 的能力。仅凭后端标签无法证明它支持某种访问模式。

### 访问模式声明共享能力

ReadWriteOnce 表示一次可从一个节点以读写方式挂载。根据 driver 和工作负载，同一节点上的多个 Pod 可能都能使用该 volume。ReadWriteOncePod 会将支持的 CSI volume 限制为整个集群中仅一个 Pod 使用。ReadOnlyMany 允许多个读取者。只有存储 driver 支持时，ReadWriteMany 才允许从多个节点进行读写挂载。不要仅凭 block 或 file 标签推断支持情况。PV 用访问模式声明能力，PVC 用它提出请求；绑定要求两者兼容。请求 ReadWriteMany 的 claim 无法绑定到没有声明兼容模式的 volume。准确声明模式可避免后续调度和挂载失败。

访问模式必须符合 driver 能力和工作负载的共享需求。

### 回收策略决定数据去向

删除 PVC 后，已绑定的 PV 会遵循 reclaimPolicy：Delete 会随 claim 一并删除云 volume 数据；Retain 会保留 volume 和数据，等待人工处理，并将其标记为 Released；Recycle 是旧式的 NFS 清理行为，现已基本淘汰。Delete 适合临时工作负载和成本管理。Retain 适合需要取证恢复窗口的数据库。场景中的数据库类别采用 Retain，因为一次意外删除 claim 差点毁掉唯一副本。回收策略是编码在存储类别中的数据安全策略。

Retain 保护数据库。Delete 保护预算。应审慎选择。

### 临时用途的 Volume 类型也各不相同

emptyDir 提供 Pod 生命周期内的临时空间，并可供 Pod 内多个容器共享。configMap 和 secret volume 用于投射少量数据。downwardAPI 可暴露 Pod 元数据。这些临时类型不需要 PV，并会随 Pod 消失。将临时存储用于持久数据，会在 Pod 重建时丢失数据，这是考试场景常见的架构错误。管理员审查使用 emptyDir 存放且必须在重启后保留的缓存，并将其迁移到 PVC。Volume 类型知识涵盖持久和临时两类。

临时 Volume 会随 Pod 消失。持久数据应放在 PVC 中。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于无法绑定的共享缓存，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把无法绑定的共享缓存当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会表现为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

为数据库和共享缓存选择正确的 volume 类型与模式。

1. 确认数据库和缓存工作负载使用 block 还是 file 后端。
2. 单节点附加合适时，在数据库 PVC 中请求 ReadWriteOnce。
3. 只有存储 driver 支持多节点读写挂载时，才声明 ReadWriteMany。
4. 数据库类别设置 Retain 回收策略，临时类别设置 Delete。
5. 验证 claim 以兼容模式完成绑定，并在预发布环境测试回收行为。

```bash
kubectl get pv,pvc -A
kubectl describe pv pv-db-01 | grep -E "Access Modes|Reclaim|StorageClass"
kubectl get sc fast-ssd bulk-nfs -o yaml | grep -E "name:|reclaimPolicy|provisioner"
```

PV 的 describe 输出会显示控制绑定和数据去向的访问模式与回收策略。StorageClass 列表可确认动态配置的 volume 会从类别继承回收策略。完整列表中的 PVC 状态能证明模式在挂载前已兼容并完成绑定。

| 模式 | 含义 | 适用后端 |
|---|---|---|
| ReadWriteOnce | 从一个节点进行读写挂载，该节点上可能有多个 Pod | 常见于单节点 block volume |
| ReadOnlyMany | 多个读取者 | 共享只读数据集 |
| ReadWriteMany | 从多个节点进行读写挂载 | 明确支持此模式的 driver |
| ReadWriteOncePod | 整个集群中仅一个 Pod 使用，前提是受支持 | 严格单 Pod volume |

## 常见错误

- **后端不支持却请求 ReadWriteMany。** Claim 可能无法绑定或挂载。先确认 driver 能力。
- **不可替代的数据采用 Delete 回收。** 意外删除 claim 会销毁副本。数据库应采用 Retain。
- **用 emptyDir 保存必须持久的数据。** Pod 终止会丢失数据。持久化应使用 PVC。
- **忽略类别继承的回收策略。** 动态 PV 会从类别继承数据处理方式。审查各类别。
- **凭愿望填写访问模式。** 绑定要求能力匹配。应准确声明。

## 考试重点

- 根据工作负载需求选择 volume 来源。
- 为后端声明兼容的访问模式。
- 将回收策略作为数据安全决策来设置。
- 区分临时 volume 类型与 PVC 支持的存储。

## 小结

- 先处理无法绑定的共享缓存：变更前读取当前集群状态。
- **Volume 来源类型有根本差异：** PersistentVolume 可使用 CSI 存储或 NFS 共享目录。ConfigMap 和 Secret 等 Pod volume 可在没有持久化 claim 时投射配置。
- **访问模式声明共享能力：** ReadWriteOnce 表示一次可从一个节点以读写方式挂载。同一节点上的多个 Pod 可能都能使用该 volume，具体取决于 driver 和工作负载。受支持的 CSI volume 可通过 ReadWriteOncePod 限制为整个集群中仅一个 Pod 使用。
- **回收策略决定数据去向：** 删除 PVC 后，已绑定的 PV 会遵循 reclaimPolicy：Delete 会一并删除云 volume 数据，Retain 会保留 volume 和数据以便人工处理，并标记为 Released；Recycle 是现已基本淘汰的旧式 NFS 清理行为。
- **临时用途的 Volume 类型也各不相同：** emptyDir 提供 Pod 生命周期内可供多个容器共享的临时空间。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
