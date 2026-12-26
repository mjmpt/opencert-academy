---
id: kcn-l-fund-1b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: zh-hans
title: Kubernetes 架构与组件职责
summary: 调度器将 Pod 分配给节点；该节点上的 kubelet 管理 Pod 中的容器。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-12'
  expect:
  - Control Plane Components
  - Node Components
  - kubelet
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: What is Kubernetes?
  checked: '2026-12-12'
  expect:
  - control plane
  - worker nodes
  - container runtime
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
一家媒体公司报告称，节点维护窗口结束后，新建的 Pod 一直处于 Pending 状态。应用团队怀疑是容器镜像问题，而基础设施团队确认 API server 状态正常。事件负责人需要一份组件职责图，厘清 API 接收请求、调度、节点执行以及网络或存储行为，再决定下一步诊断工作由谁负责。
:::

## 你需要了解的内容


### 控制平面协调集群

Kubernetes 控制平面提供并协调集群 API。API server 是 Kubernetes API 请求的入口。它对调用方进行身份验证和授权，验证对象，并提供 API 服务。控制器监视 API 状态，并协调资源。调度器为尚未分配节点的 Pod 选择合适的节点。这些组件各自承担不同职责，因此某个组件作出响应，并不能证明其他组件也已完成工作。

后端存储保存 API server 使用的集群状态。在自管理集群中，etcd 是 Kubernetes 使用的一致性、高可用键值存储。托管 Kubernetes 服务可能会代客户管理这一层，但其逻辑职责不变：已接受的对象状态必须得到存储，并可供控制平面组件使用。考试考查的是组件的功能，而不是特定云提供商的服务品牌名称。

调度器监视尚未分配节点的 Pod，评估资源请求和约束，并将 Pod 绑定到合适的节点。因此，Pending 状态的 Pod 可能表示没有符合条件的节点、请求的 CPU 或内存不足、存在没有匹配容忍度的污点、亲和性约束不满足，或存在存储约束。调度器不会拉取镜像或启动容器。这些属于分配节点后的节点侧任务。

控制器是控制循环，并不是一个由中央进程手动处理每个对象的系统。控制器观察期望状态和当前状态，然后采取行动以缩小两者之间的差距。Deployment 控制器创建或更新 ReplicaSet；ReplicaSet 控制器维护 Pod。看到 ReplicaSet 存在，并不代表节点已经启动了它的 Pod。每个阶段都有各自可观察的对象状态和事件。

### 节点执行已分配的工作负载

节点是运行 Pod 的机器。节点上的 kubelet 与 API server 通信，并根据 Pod 规范确保已分配 Pod 所描述的容器正在运行且运行正常。容器运行时负责拉取和启动容器。Kubernetes 使用容器运行时接口（CRI）集成兼容的运行时。kubelet 不是调度器；它接收分配给该节点的工作，并管理本地 Pod 生命周期。

网络代理组件通常称为 kube-proxy，具体取决于集群实现。它负责维护 Service 流量的网络规则。有些集群会使用其他组件实现 Service 路由。不能因为存在代理进程，就断定 Service 后端运行正常。Service 端点选择、网络实现、DNS 和应用监听行为是不同的检查项。

节点可以处于 Ready 状态，但特定 Pod 仍无法运行。Ready 表示节点的状态条件，并不表示每个镜像、卷或应用都运行正常。反过来，调度器可能已将 Pod 分配给某个节点，但 kubelet 随后报告镜像拉取或卷挂载错误。应查看 Pod 条件和事件，确定进度停止在哪个环节。

容器运行时运行容器；Kubernetes 调度和管理 Pod。容器不是调度单位。Kubernetes 将 Pod 分配给节点，而一个 Pod 可以包含一个或多个紧密耦合的容器，共享网络和指定卷。理解这一点有助于解释：即使直接症状与容器进程有关，命令和状态通常仍以 Pod 为对象。

### 根据证据追踪请求路径

用户通过 kubectl 提交清单。客户端向 API server 发送 API 请求，由 API server 验证并持久化对象。控制器观察变化并创建依赖对象。调度器为符合条件的 Pod 分配节点。所选节点上的 kubelet 请求运行时创建容器，并报告状态。随后，网络和存储组件提供配置的数据路径和挂载。具体实现会有所不同，但这些职责可作为实用的诊断顺序。

对于尚未调度的 Pod，请检查其 `spec.nodeName`、Pod 条件和事件。如果尚未分配节点，请查看调度器事件、节点容量或约束。如果已经分配节点，请检查与 kubelet 相关的事件和容器状态。`kubectl describe pod` 会显示与该 Pod 相关的事件。`kubectl get nodes` 会显示节点条件和可分配资源，而 `kubectl describe node` 会显示污点、容量和近期事件。这些读取操作不会改变事件现场的状态。

在基于 kubeadm 的集群中，控制平面组件可能以静态 Pod 的形式部署，但这是部署方式的实现细节，并不是这些组件的定义。托管服务可能不提供主机访问权限，但仍会公开相同的 Kubernetes API 概念。KCNA 重点考查架构角色和交互方式，不会假设只有一种安装布局。

API server 是访问集群状态的受支持接口。对于应用调度事件，直接编辑 etcd 数据或修改节点文件并非常规处理方式。这些操作会绕过验证和控制器预期行为。应从 API 对象和事件着手，再根据证据确定需要联系哪个组件的负责人。

### 可观测性与组件边界

事件按时间顺序记录对象的重要状态变化，但它们不是永久的应用日志存储。Pod 日志报告容器输出，有助于诊断进程级故障。指标描述随时间变化的数值行为，例如资源使用量或请求速率。良好的事件调查会选择与疑似故障层相匹配的信号。调度器事件可以说明放置失败的原因；容器日志无法解释 Pod 为什么始终未到达节点。

控制平面正常时，数据平面仍可能发生故障。API 读取可能成功，但节点网络路径、DNS 查询或卷挂载仍可能失败。同样，应用可能正在提供流量，但控制器尚未达到期望副本数。应区分控制平面协调、工作负载执行和用户可见的服务行为。

按层检查。确认对象存在且已被接受。确认控制器创建了预期的子对象。确认 Pod 已完成调度。确认 kubelet 和运行时已启动容器。确认就绪状态和 Service 端点。最后，从相关客户端测试实际的应用路径。每项结果都会缩小故障边界，避免因猜测而对无关组件进行更改。

在媒体公司的事件中，初始症状是 Pending，而不是 CrashLoopBackOff。这首先指向调度和前置条件，而不是应用代码。如果后续事件报告镜像拉取退避，排查重点就转为镜像仓库连通性、凭据或镜像名称。应根据证据调整假设；初始状态只是线索，不是完整诊断。

## 实际操作方式

值班工程师先检查具体的 Pod，再通知应用开发人员。下面的命名空间和名称仅为示例；请替换为事件工单中的值。`describe` 会显示事件，节点检查有助于区分放置约束和节点健康问题。

```bash
kubectl get pod transcoder-7f6d8d9c9b-k2m4p -n media-prod -o wide
kubectl describe pod transcoder-7f6d8d9c9b-k2m4p -n media-prod
kubectl get nodes
kubectl describe node worker-03
kubectl get events -n media-prod --sort-by=.metadata.creationTimestamp
```

如果 `spec.nodeName` 为空且事件显示没有符合条件的节点，请将 Pod 请求和调度约束与节点的可分配资源值及污点进行比较。如果已分配节点但容器尚未启动，请检查镜像和卷相关事件。如果容器正在运行但未就绪，请检查就绪条件和应用日志。不要因为一个工作负载无法调度就重启 API server；API 读取已成功，说明应该进一步缩小调查范围。

| 症状边界 | 可能涉及的组件区域 | 首先查看的有效证据 |
|---|---|---|
| 对象被拒绝 | API server 请求路径 | kubectl 错误和架构定义 |
| Pod 没有节点 | 调度器和约束 | Pod 事件、资源请求、污点 |
| Pod 已分配节点，但容器不存在 | kubelet、运行时、镜像或卷 | Pod 事件和容器状态 |
| Pod 已就绪，但没有 Service 端点 | 标签、就绪状态、端点控制器 | Pod 标签和 EndpointSlices |
| 整个集群的 API 读取都失败 | API server 或后端控制平面 | API 错误和集群健康信号 |

## 对比

| 组件 | 主要职责 | 无法据此确认 |
|---|---|---|
| API server | Kubernetes API 验证和访问 | 工作负载正在运行 |
| 控制器管理器 | 协调其监视的资源 | Pod 已获得节点 |
| 调度器 | 将符合条件的 Pod 分配给节点 | 容器镜像能够启动 |
| kubelet | 管理分配给其所在节点的 Pod | 所有集群 Service 都能正确路由 |
| 容器运行时 | 创建并运行容器 | Kubernetes 期望状态本身 |
| etcd | 在自管理控制平面中持久化集群状态 | 应用健康状况 |

:::warning 常见误区
- **把 API server 健康当作工作负载健康的证明。** 沿着请求路径逐层检查。
- **要求调度器修复已经分配给节点的 Pod。** 应查看节点侧事件。
- **把没有节点分配的 Pod 归咎于运行时。** 先完成放置，再启动容器。
- **假设每个 Kubernetes 集群都以相同方式使用 kube-proxy。** 了解 Service 的功能，并核实实际实现。
- **用应用日志解释从未完成调度的对象。** 从事件和条件开始检查。
:::

:::predict 节点维护后，新的媒体 Pods 一直处于 Pending。API server 接受了 Deployment，scheduler 事件指出没有节点满足所请求的 CPU 和内存。镜像团队确认该标签存在。哪个组件的决策最能解释这些证据？接下来应检查什么？
Scheduler 的放置决策最符合该事件：Pod 尚未分配到节点，因为符合条件的节点容量无法满足其请求。API 对象被接受说明 API server 已存储请求，而镜像标签存在并不能解决调度约束。应与基础设施团队检查资源请求、节点可分配资源、taints 和放置规则。镜像拉取发生在 Pod 分配节点后的启动阶段，因此现有证据不支持先更改镜像标签。
:::

:::exam-lens 考试重点
- 识别 API server、调度器、控制器、etcd、kubelet 和运行时的职责。
- 追踪 Pod 从对象被接受到完成调度并运行的过程。
- 将 Pending、镜像、挂载和就绪状态症状对应到相关层。
- 区分控制平面协调、节点执行和应用行为。
:::

## 总结

- 调度器将 Pod 分配给节点；该节点上的 kubelet 管理 Pod 中的容器。
- API 接收请求、调度、启动容器、就绪和流量处理是不同的里程碑。
- 部署方式中的组件名称可能有所不同，但其 Kubernetes 职责仍然可以识别。
- 事件和条件有助于定位最先失败的状态转换。
