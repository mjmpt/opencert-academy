---
id: ckad-l-1.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.2
lang: zh-hans
title: 为区域日志收集器选择控制器
summary: 控制器表达不同的期望状态。将这种模式应用于具体的 Kubernetes 工作负载，并验证其运行时行为。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A Deployment manages a set of Pods
- url: https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A DaemonSet ensures that all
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
一家媒体公司在三个可用区运行 Kubernetes 节点。日志收集器必须在每个符合条件的节点上运行；面向客户的 API 需要受控数量的可互换副本；每晚的报告则必须按计划运行一次。团队需要根据期望行为选择控制器，而不是为每个进程都选择 Deployment。
:::

## 需要了解的内容

### 根据生命周期选择控制器

Kubernetes 控制器会比较声明的期望状态与观察到的集群状态，并采取措施缩小差异。选择控制器时，要考虑初始创建请求之后必须持续满足什么条件。需要持续可用的 API，需要维持目标数量的可互换 Pod。节点代理需要覆盖符合条件的节点。报告需要运行有限时长的任务并退出。定期报告需要按计划创建有限时长的任务运行。

Deployment 管理 ReplicaSet，而 ReplicaSet 维持请求的 Pod 数量。这种层级结构支持无状态应用工作负载的滚动更新和替换。Deployment 的 replica 字段描述并发运行的期望 Pod 数量，而不是一段时间内的执行次数。如果一个 Pod 退出，ReplicaSet 会尝试创建替代 Pod。客户端应通过 Service 或其他稳定端点访问 API，因为 Pod 的身份可以被替换。

DaemonSet 会为每个符合其放置规则的节点调度一个 Pod 副本。“每个”是有条件的。节点选择器、亲和性、污点、容忍度和资源可用性决定哪些节点可以接收 Pod。因此，DaemonSet 适用于需要观察本地节点活动的日志收集器。这也意味着滚动更新会影响整个节点群，容量规划时要考虑资源请求乘以符合条件的节点数。

Job 会运行 Pod，直到满足所需的完成条件。它适用于生成导出文件或协调记录等有限任务。CronJob 会按计划创建 Job。计划本身不会让 Job 持续可用，也不保证某次运行会在下一个计划时间到来之前完成。Job 的重试行为和 CronJob 的并发策略应符合任务的幂等性和对重叠运行的容忍度。

这些控制器解决的是不同维度的问题。Deployment 表达副本数量。DaemonSet 表达节点覆盖范围。Job 表达任务完成。CronJob 表达按计划反复创建 Job。如果计划任务需要立即运行一次，可以直接创建 Job。如果需要每晚运行，CronJob 就是调度父对象，每个子 Job 都有自己的状态和 Pod。

### 放置与所有权

由控制器创建的 Pod 是其拥有的子对象。直接编辑该 Pod 只是临时操作，因为父对象会将它协调回模板定义的状态。应更改父对象的规范，然后观察新 Pod 的替换过程。对于 Deployment，检查其 ReplicaSet 和滚动更新状态。对于 DaemonSet，检查期望数、当前数和就绪数，并结合节点资格判断。对于 CronJob，检查计划以及它创建的 Job。

选择器将控制器意图与 Pod 关联起来。Deployment 选择器必须匹配其 Pod 模板中的标签。Service 选择器会独立选择后端 Pod。标签应当有明确含义，并且足够具体。如果两个工作负载共用过于宽泛的 Service 标签，即使两个控制器都健康，流量也可能到达错误的 Pod。控制器所有权和网络选择是两种不同的关系。

调度约束应反映收集器支持运行的节点。节点选择器可以将放置范围限制为带有指定标签的工作节点。容忍度允许 Pod 放置到存在指定污点的节点上，但不会强制 Pod 放置到某个节点。不要仅仅为了让 Pending 状态的 Pod 能够调度，就复制一组宽泛的容忍度。应先确认节点为何被排除，以及收集器是否应该运行在那里。

Deployment 更新会更改 Pod 模板，并通过新的 ReplicaSet 启动滚动更新。现有 Pod 会根据滚动更新策略逐步替换。DaemonSet 更新也会更改其管理的 Pod 模板，更新行为由其策略控制。CronJob 中的 Pod 模板适用于之后创建的 Job。更改 CronJob 模板不会改写正在运行的 Job。处理故障时，应确认失败的任务属于旧子对象，还是未来的一次运行。

### 可观测性与运维检查

父对象健康并不能证明应用已就绪，也不能证明任务输出正确。应查看控制器状态、Pod 条件、事件和日志。即使 Deployment 达到了请求的副本数，就绪探针仍可能使端点不可用。DaemonSet 可能只有部分 Pod 就绪，因为某些节点缺少资源或不符合放置规则。Job 即使进入终止状态，其进程也可能通过退出代码报告应用层失败。

API 的 Service 端点有助于确认就绪 Pod 是否匹配选择器。应将收集器覆盖的节点与符合条件的节点集合进行比较，而不是不加判断地与集群总节点数比较。应通过 Job 条件和输出目标检查报告是否完成。每项检查回答的问题各不相同：已创建、已调度、已就绪、已完成，或已产生有用结果。

对于计划任务，计划只是正确性的一部分。任务的运行时间可能超过其间隔。团队需要决定是否允许同时运行多个实例，是否应补跑错过的计划，以及保留多少已完成的运行记录才有助于运维人员排查问题。会更改清单数据的任务应能安全重试，或者使用应用层锁或检查点。Kubernetes 无法判断重复执行业务操作是否会产生重复效果。

节点级收集器会在每个符合条件的节点上占用 CPU、内存、磁盘和网络资源。增加资源请求或启用额外缓冲区之前，应先估算整个节点群的成本。滚动更改可能会暂时降低覆盖率，因此就绪状态应能反映代理是否确实能够收集并传递数据。将权限限制在收集器所需的主机访问范围内，并单独审查这些访问权限与控制器选择。

## 实践中的工作方式

变更工单要求每个带有指定标签的工作节点运行一个收集器，API 运行三个副本，报告每晚运行一次。以下片段只展示收集器。选择器与模板标签匹配，节点选择器则明确指定了目标工作节点集合。应用前，请将镜像替换为已批准的注册表引用。

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: node-log-agent
  namespace: operations
spec:
  selector:
    matchLabels:
      app: node-log-agent
  template:
    metadata:
      labels:
        app: node-log-agent
    spec:
      nodeSelector:
        observability: enabled
      containers:
        - name: agent
          image: registry.example.invalid/ops/log-agent:2.4
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
```

这是结构示例，并不建议部署保留用于示例的域名。生产环境镜像必须来自组织信任的注册表。节点标签必须通过集群常规的节点管理流程应用。此示例有意不添加任何容忍度。团队只应添加已批准的收集器需要容忍的污点。

应用之前先检查目标节点集合，然后在 DaemonSet 完成协调后进行检查：

```bash
kubectl get nodes -l observability=enabled
kubectl apply -f node-log-agent.yaml
kubectl rollout status daemonset/node-log-agent -n operations
kubectl get daemonset node-log-agent -n operations
kubectl get pods -l app=node-log-agent -n operations -o wide
kubectl describe daemonset node-log-agent -n operations
```

应结合所选节点来解读状态计数。如果某个选定节点上没有 Pod，应检查事件和节点条件。如果 Pod 存在但未就绪，应检查容器状态和日志。团队确认新增节点受到支持之前，不要扩大选择器范围。

| 需求 | 控制器 | 要检查的证据 |
|---|---|---|
| 维持指定数量的服务 Pod | Deployment | ReplicaSet、滚动更新、就绪副本数、Service 端点 |
| 在选定节点上运行代理 | DaemonSet | 符合条件的节点、期望数和就绪数、Pod 放置情况 |
| 完成一次有限操作 | Job | Job 条件、重试、Pod 退出状态、输出 |
| 反复启动有限操作 | CronJob | 计划、并发策略、子 Job 历史记录 |

对于 API，应先验证 Deployment 的滚动更新，然后确认 Service 选择了就绪副本。对于报告，应检查 CronJob 和它最近创建的 Job，而不是统计长时间运行的 Pod。单次 `kubectl get pods` 的结果无法说明进程类型是否符合业务需求。

:::predict operations DaemonSet 报告 `DESIRED=5`、`READY=4`；第五个节点带有 `observability=enabled` 标签，但也带有 `maintenance=reserved:NoSchedule` 污点，且该节点上没有 Pod。团队应增加副本，还是先检查调度资格？
先检查 DaemonSet 的容忍度、第五个节点的状态和相关事件。DaemonSet 的期望覆盖范围根据符合条件的节点计算；如果没有匹配的容忍度，`NoSchedule` 污点可能会排除该节点。因此，数量差距可能来自放置规则，而非副本不足。确认该保留节点是否应运行此代理，以及该污点是否为已批准的边界。只有确认后，才进行范围明确的放置变更，并根据获准的节点集合验证期望数和就绪数。
:::

:::warning 常见陷阱
- **把 DaemonSet 当成固定副本池。** 它的数量取决于符合条件的节点。应将节点选择规则与要求的覆盖范围进行比较。
- **假设每个节点都符合条件。** 选择器和污点可能会排除某些节点。诊断缺少 Pod 之前，应先确认目标节点集合。
- **用 Deployment 运行本应退出的任务。** Deployment 会替换已完成的 Pod。有限任务应使用 Job，计划任务应使用 CronJob。
- **编辑由控制器管理的 Pod。** 父对象会根据模板替换它。应更新所属控制器并观察其滚动更新。
- **把 Pod 创建等同于服务可用。** API 是否能接收流量取决于就绪状态和 Service 端点。
- **假设 CronJob 的运行时间设置能避免重复副作用。** 应设计任务，使其能够容忍重试和可能的重叠运行，并有意选择并发行为。
:::

:::exam-lens 考试重点
- 区分副本维护、按节点放置、有限执行和计划执行。
- 跟踪 Deployment 到 ReplicaSet 和 Pod 的关系，以及 CronJob 到 Job 和 Pod 的关系。
- 结合节点选择器和污点解读 DaemonSet 状态。
- 确定更改应放在父对象模板中，还是放在单独的 Service 选择器中。
- 验证就绪条件和完成条件，不要只依赖对象是否存在。
:::

## 总结

- Deployment 通过 ReplicaSet 维持目标数量的应用 Pod。
- DaemonSet 针对符合条件的节点，实际放置受调度约束影响。
- Job 表示有限任务，CronJob 则负责按计划创建 Job。
- 父对象模板定义由控制器管理的 Pod 及其后续替换对象。
- 分别验证节点覆盖范围、就绪状态、任务完成情况和任务输出。
