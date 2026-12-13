---
id: cka-l-5.1
exam: cka
lang: zh-hans
title: "排查集群与节点：conditions 和事件"
summary: "根据 describe 输出和事件诊断节点 NotReady、kubelet 故障及集群健康状况。"
---

## 场景

多个 Pod 一直 Pending，其中一个节点间歇性地变为 NotReady。节点路由和 kubelet 重启问题交替出现。管理员在处理工作负载前，会读取节点 conditions、kubelet journal 错误和集群事件。集群与节点排查是 CKA 权重最高的领域之一，与相关任务合计占百分之三十。

## 需要了解的内容

### 节点 conditions 描述节点健康状况

kubectl describe node 会报告 Ready、MemoryPressure、DiskPressure、PIDPressure 和 NetworkUnavailable 等 conditions，并附带原因、消息和最近转换时间。Ready 为 Unknown 或 False，且 kubelet 心跳停止，通常指向节点或 kubelet 故障。DiskPressure 可解释镜像垃圾回收压力和 Pod 驱逐。场景中的节点显示 NetworkUnavailable 为 True，这将 Pod 网络故障定位到该节点的 CNI。Condition 是结构化的健康状态陈述，比根据工作负载症状猜测更可靠。

带有原因的 condition 比 Pod 症状更快定位节点故障。

### 应检查 Kubelet 这个节点代理

每个节点都运行 kubelet，它负责管理 Pod、探针、镜像拉取，并向 API 报告状态。journalctl -u kubelet 可显示 runtime、CNI 和探针故障。Kubelet 配置和证书会影响 API 连接。若 kubelet 故障后节点变为 NotReady，恢复 kubelet 并重新报告状态后，节点会恢复为 Ready。管理员会先查看受影响节点的 kubelet 日志，再考虑重启其他组件。考试环境会在预设集群中模拟节点故障，考查读取 condition 和查看日志的规范流程。

Kubelet 日志会指出各节点上的 CNI、runtime 和探针故障。

### 事件按时间记录集群行为

事件会记录调度决策、拉取失败、探针故障和绑定结果，并在各对象上带有时间戳。事件期间查看集群范围的事件列表，可以按顺序梳理因果关系。场景中的事件显示网络插件错误早于 Pod 故障，帮助按正确顺序调查。事件保留时间有限，因此应在故障发生后尽快读取。kubectl get events --sort-by=.metadata.creationTimestamp 是生成故障时间线的命令。综合判断组件健康状况时，应结合事件、conditions 和日志。

事件时间线能按顺序展示原因和结果。故障发生时应尽早读取。

### 使用 cordon 安全隔离故障节点

节点运行异常时，可以先 cordon，阻止新工作负载调度到该节点，同时继续诊断；若决定撤离工作负载，再使用 drain。节点修复决策需要权衡工作负载中断和故障扩散。场景中，CNI 修复期间先 cordon 反复故障的节点，避免新 Pod 落到网络异常的节点上。CKA 排查任务会同时评估隔离措施和诊断结果。安装课程中学到的节点生命周期操作，在这里成为故障处理工具。

节点异常时先 cordon。继续诊断，避免产生新的受害工作负载。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于反复变为 NotReady 的节点，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把反复变为 NotReady 的节点当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会成为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

根据 conditions、kubelet 日志和事件诊断 NotReady 节点。

1. 查看节点 conditions，找出故障原因。
2. 在节点上检查 kubelet journal 中的 CNI 或 runtime 错误。
3. 围绕故障时间段整理事件时间线。
4. 对节点执行 cordon，在修复期间阻止新工作负载调度。
5. 修复故障原因，并确认 Ready condition 恢复。

```bash
kubectl describe node node3 | grep -A12 Conditions
kubectl get events -A --sort-by=.metadata.creationTimestamp | tail -30
ssh node3 journalctl -u kubelet -n 80 --no-pager
kubectl cordon node3
kubectl get nodes
```

节点 conditions 会在访问主机前指出故障类别。事件时间线可以按顺序对照插件故障与 Pod 症状，确认先后关系。节点上的 kubelet journal 能揭示 condition 背后的机制。Cordon 可在修复期间保护待调度工作负载，节点列表则用于确认隔离情况和最终恢复状态。

| 信号 | 来源 | 可能指向 |
|---|---|---|
| Condition 原因 | describe node | 压力或网络故障 |
| Kubelet journal | 节点主机日志 | Runtime、CNI、探针错误 |
| 事件时间线 | API 对象 | 调度和拉取失败 |
| Pod 症状 | 工作负载状态 | 结果，而非原因 |

## 常见错误

- **节点故障时只重启 Pod。** 根因仍然存在。先读取 conditions。
- **忽略压力 condition。** DiskPressure 会驱逐 Pod，且有原因记录。应有计划地释放磁盘空间。
- **太晚才查看事件。** 事件保留期会使证据过期。尽早整理时间线。
- **根因未修复就 uncordon。** 新 Pod 仍会落到故障节点。先确认 condition 已恢复。
- **远程猜测主机状态。** Kubelet 日志能定位故障机制。应读取节点 journal。

## 考试重点

- 读取节点 conditions 和压力信号。
- 根据 kubelet 日志解释节点本地故障。
- 在故障期间整理事件时间线。
- 通过 cordon 和 drain 决策隔离故障节点。

## 小结

- 优先处理反复变为 NotReady 的节点：变更前读取当前集群状态。
- **节点 conditions 描述节点健康状况：** kubectl describe node 会报告 Ready、MemoryPressure、DiskPressure、PIDPressure 和 NetworkUnavailable 等 conditions，并附带原因、消息和最近转换时间。
- **应检查 Kubelet 这个节点代理：** kubelet 在每个节点运行，负责管理 Pod、探针、镜像拉取，并向 API 报告状态。
- **事件按时间记录集群行为：** 事件会记录各对象的调度决策、拉取失败、探针故障和绑定结果，并附带时间戳。
- **使用 cordon 安全隔离故障节点：** 节点异常时，cordon 会在诊断期间阻止新工作负载调度；若决定撤离工作负载，则使用 drain。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
