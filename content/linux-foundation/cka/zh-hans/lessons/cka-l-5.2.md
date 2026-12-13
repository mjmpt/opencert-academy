---
id: cka-l-5.2
exam: cka
lang: zh-hans
title: "排查集群组件：控制平面健康状况"
summary: "检查 API server、scheduler、controller manager 和 etcd 的健康状况，并定位组件故障。"
---

## 场景

kubectl 命令间歇性卡住，新 Pod 一直无法调度，而现有 Pod 仍在运行。API server 响应迟缓，scheduler 日志显示 leader election 反复切换，etcd 也出现高延迟。管理员会系统地检查组件健康状况，而不是重启所有组件。集群组件排查是 CKA 中独立于节点故障的明确考点。

## 需要了解的内容

### 组件健康状况有直接探针

API server 的 /healthz、/readyz 和 /livez 端点可区分存活状态与就绪状态，供负载均衡器和 kubelet 使用。kubectl cluster-info 会探测服务发现，kubectl get --raw=/healthz 可直接查询 healthz。Scheduler 和 controller manager 也会在安全端口提供类似的健康端点。控制平面节点上的静态 Pod 日志会暴露由 kubelet 管理的组件错误。场景中 healthz 响应缓慢，先将问题定位到 API 竞争，再排除 scheduler 症状造成的误导。组件检查用端点证据取代凭感觉判断。

健康、就绪和存活端点回答的问题不同。应有针对性地探测。

### 静态 Pod 运行控制平面程序

Kubeadm 控制平面组件以静态 Pod 方式运行，其 manifest 位于 /etc/kubernetes/manifests，并由每个控制平面节点上的 kubelet 管理。kubectl get pods -n kube-system 会将它们显示为 mirror Pod。直接编辑 manifest 文件会重新配置组件；在高可用集群中若未协调操作，风险很高。管理员在处理 manifest 前先查看 etcd Pod 日志中的 quorum 警告。了解静态 Pod 有助于解释控制平面 Pod 为何没有 Deployment，以及升级时为何表现不同。

控制平面 Pod 是由 kubelet 管理的静态 Pod。Manifest 是它们的规格定义。

### Scheduler 与 Controller 故障症状不同

Scheduler 故障会使 Pod 处于 Pending，且没有绑定事件，但 API 仍健康。Controller manager 故障会使 ReplicaSet 自动恢复、滚动更新和 endpoint 更新停滞，而调度仍继续。API 故障则会阻止所有操作，包括 kubectl 读取。症状组合能先缩小组件范围，再由日志确认。场景中 API 延迟与 scheduler 无法调度同时出现，最终追查到 etcd 磁盘延迟拖慢了整个集群范围的 watch。将症状匹配到组件，能指导日志检查目标。

API 健康但 Pod Pending，问题指向 scheduler。Controller 停滞，则检查 controller manager。

### etcd 健康状况会悄然影响一切

etcd 保存所有集群状态；延迟或 quorum 丢失会同时拖慢 API 写入、watch 和 leader election。成员健康检查、数据库体积增长和磁盘 fsync 延迟都是运维信号。CKA 课程目标已移除 etcd 备份职责，因此这里要求掌握健康诊断，而不是练习备份流程。管理员会在故障期间检查 etcd 成员健康和磁盘性能。如果怀疑 etcd，quorum 丢失的迹象就很明显：API 不可用，组件 Pod 也同时遇到问题。

etcd 变慢会拖慢整个控制平面。API 故障时应尽早检查成员健康。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于卡住的控制平面，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把卡住的控制平面当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会成为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

通过 API、scheduler 和 etcd 健康状况定位控制平面性能下降。

1. 探测 API 健康端点，并测量响应情况。
2. 检查 Pending Pod 和绑定事件。
3. 查看 controller 与 scheduler 组件的静态 Pod 日志。
4. 检查 etcd 成员健康和节点磁盘延迟信号。
5. 定位性能下降的组件，并通过健康端点验证恢复情况。

```bash
kubectl cluster-info
kubectl get --raw=/healthz
kubectl get pods -n kube-system -o wide
kubectl logs -n kube-system etcd-node1 --tail=40
kubectl get componentstatuses 2>/dev/null || kubectl top nodes
```

cluster-info 和 raw healthz 可分别确认 API 可达性和响应情况。系统命名空间中的 Pod 列表可显示静态控制平面组件及其所在节点。etcd 日志可揭示 API 症状背后的 quorum 或延迟警告。完整排查流程中，scheduler Pod 事件可确认绑定停滞。综合这些证据可以定位故障组件，避免不加区分地重启所有服务。

| 组件 | 故障症状 | 首要探测方式 |
|---|---|---|
| API server | kubectl 卡住或报错 | /healthz 和 /readyz |
| Scheduler | Pod Pending，无法绑定 | Pod 事件和 scheduler 日志 |
| Controller manager | 副本和 endpoints 停滞 | Controller 日志和 conditions |
| etcd | 所有操作变慢或不可用 | 成员健康和日志 |

## 常见错误

- **随意重启组件。** 先收集证据，再采取行动。探测端点。
- **随意编辑静态 manifest。** 高可用集群需要协调变更。编辑前先看日志。
- **把控制面停滞归咎于工作负载。** 组件负责服务工作负载。先检查平台健康状况。
- **忽视 etcd 延迟。** 磁盘同步延迟会传播到整个系统。检查成员健康。
- **混淆 healthz 和 readyz。** 存活与就绪状态不同。应分别探测。

## 考试重点

- 探测 API 和组件健康端点。
- 识别静态控制平面 Pod 和 manifest。
- 根据症状判断 scheduler、controller 或 API 故障。
- 控制平面性能下降时检查 etcd 成员健康。

## 小结

- 优先处理卡住的控制平面：变更前读取当前集群状态。
- **组件健康状况有直接探针：** API server 的 /healthz、/readyz 和 /livez 端点可区分存活状态与就绪状态，供负载均衡器和 kubelet 使用。
- **静态 Pod 运行控制平面程序：** Kubeadm 控制平面组件以静态 Pod 方式运行，manifest 位于 /etc/kubernetes/manifests，并由各控制平面节点上的 kubelet 管理。
- **Scheduler 与 Controller 故障症状不同：** Scheduler 故障会使 Pod Pending 且没有绑定事件，同时 API 仍保持健康。
- **etcd 健康状况会悄然影响一切：** etcd 保存所有集群状态；延迟或 quorum 丢失会拖慢 API 写入、watch 和 leader election。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
