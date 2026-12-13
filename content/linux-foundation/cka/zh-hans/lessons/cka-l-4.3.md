---
id: cka-l-4.3
exam: cka
lang: zh-hans
title: "管理 PersistentVolume 与 PersistentVolumeClaim"
summary: "将 claim 绑定到 volume，排查绑定失败，并安全管理 PV 生命周期。"
---

## 场景

一个 claim 一直处于 Pending，而看起来完全合适的 PV 却处于 Available。标签匹配，容量也合适，但绑定仍然失败。Claim 的存储类别为空，而 PV 属于 gold；当两者都指定类别时，绑定器要求类别相同。PV 和 PVC 生命周期管理将类别、模式与策略串联起来，是实际存储能力的核心。

## 需要了解的内容

### PV 是集群资源，PVC 是请求

PersistentVolume 是集群范围的存储资源，具有容量、访问模式、回收策略、存储类别和 volume 来源。命名空间中的 PersistentVolumeClaim 会请求资源，包括容量、模式、selector 和类别。绑定器会将 claim 与合适的 PV 匹配，或触发动态配置。Claim 状态从 Pending 变为 Bound。Volume 状态从 Available 变为 Bound；claim 删除后，则根据回收策略进入 Released 或 Failed。管理员要同时读取两个对象，因为绑定是双方之间的约定。

绑定是两个对象间的约定。两边都要检查。

### 匹配规则决定绑定结果

当容量足够、访问模式有交集、存储类别匹配（包括空值的细节），且 selector 标签匹配时，claim 才能绑定到 PV。多个候选项中会优先选择刚好满足请求的最小 PV。动态配置则根据类别模板创建精确匹配的 volume，绕过现有 PV 匹配。场景中的 Pending claim 因默认类别配置混乱，空类别无法匹配 gold PV。明确对齐类别即可修复。考试任务常通过一个字段不匹配来制造绑定故障，例如容量、模式、类别或 selector。

一个字段不匹配就会让绑定一直失败。逐项比较字段。

### 生命周期状态反映运维状况

Released PV 会保留数据和旧 claim 引用，直到回收处理清除它们；在编辑或重新创建之前，这会阻止复用。Retain 策略要求与数据所有者协同，人工处理 PV 回收。Failed PV 表示配置或附加出错，需要检查 driver。只要 claim 仍存在，直接删除 Bound PV 就会被拒绝。管理员在回收容量前，先验证 Released 数据库 volume 的数据。理解生命周期状态可避免仓促删除导致数据丢失，也能防止遗忘已释放卷造成容量泄漏。

Released 表示等待人工决定数据去向。自动化应记录见证，不要代替人删除。

### 排查从事件和成对视图开始

kubectl describe pvc 会显示绑定器事件和 conditions。并排列出 PV 和 PVC，能直观看出不匹配。检查 StorageClass 可验证 provisioner 是否正常。绑定后若 Pod 挂载失败，应转而检查 CSI 节点插件和节点附加限制。场景排查按此顺序推进：先查绑定器不匹配，再查配置过程，最后查附加。存储考试通过 claim 的 Bound 状态和 Pod 挂载成功来评估结果，分层诊断才更容易命中问题。

先查绑定器事件，再查 provisioner，最后查附加。按层排查能节省数小时。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于几乎匹配的 volume，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把几乎匹配的 volume 当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会成为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

通过对齐类别、模式、容量和 selector，使 Pending claim 完成绑定。

1. 列出 PV 和 PVC，找出 Pending 配对失败的原因。
2. 并排比较类别、模式、容量和 selector 字段。
3. 修正 claim 类别，并确认状态为 Bound。
4. 在 Pod 中挂载已绑定的 volume，确认 Pod 重建后写入仍然保留。
5. 在预发布环境测试 Retain 策略下的 Released 处理。

```bash
kubectl get pv,pvc -n database
kubectl describe pvc db-data -n database
kubectl get sc
kubectl describe pod db-0 -n database | grep -A5 Volume
```

并排列表能直观看出类别不匹配。修正前，PVC describe 事件会确认绑定器的判断。StorageClass 列表可验证目标类别及其 provisioner 是否正确。绑定后查看 Pod volume describe，可确认挂载来源，完成从 claim 请求到容器文件的整条检查链路。

| 状态组合 | 含义 | 操作 |
|---|---|---|
| PVC Pending，PV Available | 匹配失败 | 比较各字段 |
| PVC Bound，Pod Pending | 挂载或附加故障 | 检查 CSI 节点组件和事件 |
| PV Released | Claim 已删除，Retain 正在保留数据 | 复用前先决定数据去向 |
| PVC Pending，且无 PV | 配置流程问题 | 检查类别和 driver 事件 |

## 常见错误

- **类别不匹配时只猜测要改哪个标签。** 绑定会比较所有字段。应系统地比较差异。
- **直接删除 Bound PV。** Claim 会阻止删除。先删除 claim。
- **不加检查就回收 Released volume。** 数据归属尚未解决。先检查内容。
- **每个 claim 都使用静态 PV。** 已有动态配置。静态配置应留给特殊硬件。
- **忽略绑定后的附加错误。** 绑定成功不代表挂载成功。验证 Pod 写入。

## 考试重点

- 按类别、模式、容量和标签将 claim 匹配到 volume。
- 通过 StorageClass 使用动态配置。
- 处理 Released 和 Failed PV 生命周期状态。
- 根据绑定器事件排查绑定失败。

## 小结

- 先处理几乎匹配的 volume：变更前读取当前集群状态。
- **PV 是集群资源，PVC 是请求：** PersistentVolume 是集群范围的存储资源，具有容量、访问模式、回收策略、存储类别和 volume 来源。
- **匹配规则决定绑定结果：** 容量足够、访问模式有交集、存储类别匹配（包括空值的细节），且 selector 标签匹配时，claim 才能绑定到 PV。
- **生命周期状态反映运维状况：** Released PV 会保留数据和旧 claim 引用，直到回收处理清除它们；在编辑或重新创建前，这会阻止复用。
- **排查从事件和成对视图开始：** kubectl describe pvc 会显示绑定器事件和 conditions。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
