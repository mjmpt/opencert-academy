---
id: ckad-l-3.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.3
lang: zh-hans
title: 使用 kubectl 诊断繁忙的结账服务
summary: 使用 kubectl 诊断繁忙的结账服务。涵盖运维决策、命令使用、验证和常见故障模式。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - resource usage for node and pod
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - common issues with Kubernetes resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家外卖公司在导入新的目录后，发现其 checkout Deployment 间歇性出现延迟。值班工程师可以通过终端访问 Kubernetes 集群，需要判断是否有一个 Pod 消耗了异常的 CPU 或内存、某个节点是否承受压力，以及问题是否影响整个命名空间。此任务要求使用内置命令行工具进行检查，而不是搭建新的监控系统。
:::

## 需要了解的内容

### 从限定范围的快照开始
`kubectl get` 是快速确认对象是否存在及其当前概要状态的方法。使用工单中指定的命名空间，在需要查看节点分配或 Pod IP 时添加 `-o wide`。命令范围指定了错误的命名空间时，系统可能看起来是空的。如果上下文不确定，请检查 `kubectl config current-context` 并显式查询命名空间。在限时任务中，每条命令都应明确显示范围，不要依赖记忆中的默认命名空间。

对于 Deployment，先检查期望副本数和可用副本数，然后检查其标签选中的 Pod。`kubectl get deployment checkout -n orders` 会显示发布状态的副本数。`kubectl get pods -l app=checkout -n orders -o wide` 会显示每个 Pod 的就绪状态、重启次数、运行时长、IP 和节点。`kubectl describe` 会补充状态条件和近期事件。这些视图回答的问题各不相同：Deployment 概要可能显示副本数不足，而 Pod 视图可以找出与之相关的具体副本及其所在节点。

## 实际工作方式

### 使用 top 查看资源指标
如果集群已提供资源指标管道，`kubectl top pod` 和 `kubectl top node` 会报告当前 CPU 和内存消耗。例如：

```sh
kubectl top pods -n orders
kubectl top pod checkout-7c9f8b6d5f-k4m2p -n orders --containers
kubectl top nodes
```

第一条命令用于比较工作负载命名空间中的 Pod。容器视图会将 Pod 总量拆分到各个容器；当 sidecar 对资源使用有显著贡献时，这一点很重要。节点视图用于比较当前各节点的资源使用情况。这些命令不会显示历史图表、request 和 limit 配置，也不会显示完整可观测性系统提供的所有指标。它们展示的是某个时间点的资源使用情况。

如果未安装指标 API 或其提供程序运行异常，指标可能不可用。提示指标 API 不可用的错误，与 Pod 的 CPU 使用量为零并不相同。将指标缺失解释为低使用量之前，应先检查 API 发现结果和集群的指标组件。除非考试任务明确要求，否则不要安装提供程序。使用环境已经提供的数据源。

CPU 通常按近期时间窗口内的速率报告，常见单位是 millicores。内存值表示当前工作集。读数 250m 表示在测量窗口内使用了四分之一的 CPU 核心，不是 250 个核心。内存读数应与容器配置的 request 和 limit 对照，但 `top` 不会显示这些设置。检查 Pod 规格或使用 `kubectl describe pod` 查看资源声明，以及 OOM kill 等事件。

### 可重复的调查步骤
对于 checkout 工单，先记录范围和工作负载状态：

```sh
kubectl get deploy checkout -n orders
kubectl get pods -n orders -l app=checkout -o wide
kubectl top pods -n orders --containers
kubectl top nodes
```

假设两个 checkout Pod 的资源使用正常，而另一个 Pod 的 CPU 使用量很高。这种模式说明问题可能与某个特定副本的工作负载、数据或代码路径有关。如果所有 checkout 副本的使用量都很高，而相邻工作负载正常，应调查应用变更或流量模式。如果一个节点上的多个无关 Pod 都出现较高延迟，且该节点接近其可分配容量，那么节点压力的可能性更高。`kubectl top` 有助于进行比较，但不能证明因果关系。

接下来检查偏离正常状态的具体对象：

```sh
kubectl describe pod checkout-7c9f8b6d5f-k4m2p -n orders
kubectl get events -n orders --sort-by=.metadata.creationTimestamp
kubectl get deployment checkout -n orders -o yaml
```

检查重启、就绪探针失败、调度事件、镜像变更、资源 requests 和 limits。事件的保留时间较短，也可能混有大量无关活动，因此应按命名空间筛选，并确认事件对象名称与正在检查的 Pod 一致。当前 Deployment YAML 可确认 API server 中存储的配置，但它不一定与源文件逐字节相同，因为默认值填充和控制器可能会修改字段。

### 比较：top、describe 和 logs
| 工具 | 最适合的用途 | 单独使用时无法回答的问题 |
|---|---|---|
| `kubectl top pod` | 当前 Pod 或容器的资源消耗 | 进程为何使用这些资源，或此前发生了什么 |
| `kubectl top node` | 当前节点级资源消耗 | 哪个工作负载导致了节点状态异常 |
| `kubectl describe` | 状态条件、已配置资源和相关事件 | 时间序列或应用级跟踪 |
| `kubectl get` | 快速盘点对象并比较状态 | 详细事件历史或容器输出 |

数值高并不自动代表故障。CPU 使用量可能因有用的工作而上升。内存接近 limit 可能带来风险，但必须检查 limit 配置和重启证据。应比较同类对象：容器与容器、副本与副本，或节点与节点。将 Pod 汇总值与单个容器读数进行比较，可能得出错误结论。

### 高效的 CLI 模式
`-l` 按标签选择对象。`-n` 限定命名空间。`-o wide` 会显示有用的节点分配详情。如果任务需要稳定的视图，`--sort-by` 可以按字段排序。只有在症状跨越多个命名空间或任务明确要求盘点整个集群时，才使用 `kubectl get pods -A`。输出范围过大会浪费时间，也可能掩盖工单中提到的对象。

如果命令没有返回对象，应先确认命名空间、标签和上下文，再考虑修改工作负载。如果 `top` 没有返回指标，应区分 API 是否可用与资源消耗情况。如果输出过多，应按名称选择单个对象并检查。任务只要求诊断时，应先进行只读检查，再做修改。

### 从症状到有用的比较
有用的监控命令应能进行比较。尽可能在接近的时间记录目标 Pod 列表和当前资源读数。如果任务提到某个副本延迟较高，应将其 CPU 和内存与同一应用的其他副本比较。如果所有副本都受影响，应与共享节点或依赖项的相邻工作负载比较。这不能代替跟踪或应用指标，但可以区分局部异常与更广泛的集群状况。

资源 requests 会影响调度，并为资源分配提供基准。Limits 会限制某些资源的使用。当前读数高于 request 仍可能是正常的。读数接近内存 limit 时应引起关注，但在判定为 OOM 故障前，应检查容器终止状态和事件。简单的 top 输出不会说明 CPU throttling 的原因。考试可能要求监控资源使用情况，而生产环境中的诊断可能还需要节点级遥测和历史数据，这些不是内置命令提供的。

保持终端操作可复现。在事件记录中记下确切的命名空间、资源名称和读数观察时间。使用工作负载提供的稳定标签，不要根据可能随发布变化的部分 Pod 名称进行选择。如果在两条命令之间 Pod 被替换，应刷新列表并确认名称仍指向同一个副本。Kubernetes 对象名称并不是应用实例的持久标识。

如果输出必须适应较小的终端，可以使用受支持的输出格式只选择相关列，或通过标签缩小查询范围。该目标强调使用提供的 CLI 工具，因此基本的 `get`、`describe` 和 `top` 命令是可靠的起点。避免使用会掩盖错误，或依赖考试环境中可能没有的实用程序的 shell 管道。如果排序有帮助，应选择资源输出支持的字段，并确认排序结果，不要假设存在自定义指标。

:::warning 常见陷阱
- 未确认指标是否可用就运行 `top`，然后把 API 错误当成零使用量。
- 将多容器 Pod 的总量与单个容器比较，而没有始终启用 `--containers`。
- 忘记指定命名空间，转而调查其他位置中名称相似的工作负载。
- 将单次 CPU 或内存采样当成趋势。该命令提供的是当前快照。
- 没有比较节点上的其他 Pod，就因为一个 Pod 变慢而归咎于节点。
- 在证据表明配置是所需修复之前，就修改 requests 或 limits。
:::

:::exam-lens 考试重点
使用内置工具回答任务中的具体监控问题。指标 API 可用时，`kubectl top` 用于查看当前资源使用情况。`get` 可快速查看状态和节点分配。`describe` 会提供配置、状态条件和事件。每条命令都应限定到指定的命名空间和对象。说明证据支持什么结论，不要声称某个时间点的指标能够证明问题原因。
:::

:::predict Checkout Pod `checkout-7c9f8b6d5f-k4m2p` 的 CPU 读数为 780m，同组 Pod 约为 220m，而节点上的其他 Pod 看起来正常。下一步适合进行什么诊断？
('检查该 Pod 的容器级用量，并与同伴 Pod 的请求量和近期 rollout 背景进行比较，再判断原因。', 'checkout-7c9f8b6d5f-k4m2p')
:::

## 总结

有条理的 CLI 调查应从上下文、命名空间和工作负载状态开始。使用 `kubectl top` 比较副本和节点，然后通过 `describe`、事件和当前配置检查异常对象。指标是快照，且需要指标 API 正常运行。用它们缩小调查范围，不要据此推断历史或因果关系。

- 解读工作负载状态前，先明确上下文和命名空间范围。
- 资源指标 API 可用时，`kubectl top` 会报告当前 CPU 和内存使用情况。
- 在同一时间比较容器、副本和节点，以定位异常对象。
- `describe`、事件和当前清单可以补充配置和近期故障证据。
- 将资源读数视为缩小调查范围的快照，而不是原因或历史的证明。
