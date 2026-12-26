---
id: ica-l-026
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-1
lang: zh-hans
title: 更改网格前诊断 Istio 配置
summary: 更改网格前诊断 Istio 配置。使用分阶段的诊断路径验证预期并确认运行时行为。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/istioctl-analyze/
  title: Diagnose your Configuration with Istioctl Analyze
  checked: '2026-12-13'
  expect:
  - istioctl analyze is a diagnostic tool
  - It can run against a live cluster or a set of local configuration files
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod
  checked: '2026-12-13'
  expect:
  - SYNCED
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
某医疗分析团队报告称，一次配置发布后，某个服务路由返回了意外响应。其他命名空间仍然正常，控制平面也在运行。值班工程师需要确定清单是否无效、是否引用了缺失的服务，或者配置虽已接受却未在再次更改前下发到受影响的代理。
:::

## 需要了解的内容

### 区分验证与运行时下发

排查 Istio 配置问题时，最好按顺序检查证据。首先确定资源在语法上是否有效且已被接受。然后检查它引用的资源在集群中是否合理。最后检查相关代理是否收到了预期配置并已加载。这些属于不同的故障阶段。成功执行 Kubernetes apply 只能证明 API 服务器按照其准入规则接受了对象，并不能证明预期路由已在 Envoy 中生效，也不能证明目标可达。

使用与已安装控制平面版本接近的 `istioctl` 版本。诊断文档建议版本保持匹配，以避免意外行为。对于本地清单集，`istioctl analyze --use-kube=false` 可以在不查询集群状态的情况下识别分析器发现的问题。对于运行中的网格，`istioctl analyze --all-namespaces` 会检查当前资源并报告潜在问题。将本地文件与运行中的集群结合检查时，请确保本地文件集和选定的命名空间都能反映正在审查的更改。

分析器消息是排查线索，不能代替对预期设计的理解。缺少目标服务或与路由不匹配的主机可能表明存在实际缺陷。警告也可能反映有意安排的分阶段发布。阅读消息中的资源名称和命名空间，将它们与变更请求进行比较，并修正源清单，而不是添加无关资源来消除警告。

### 检查代理同步情况

`istioctl proxy-status` 提供网格范围内的代理视图，以及代理与 Istiod 之间的配置同步情况。未出现在输出中的代理当前未连接到任何 Istiod 实例，因此不会收到配置。`SYNCED` 表示 Envoy 已确认最近发送的配置。`STALE` 表示 Istiod 已发送更新但尚未收到确认；应排查 Envoy 与 Istiod 之间的连接或控制平面问题。`NOT SENT` 可能表示 Istiod 没有要发送的内容，因此应结合所请求的资源和代理状态进行解读。

不要推断每个处于 `STALE` 状态的代理都能解释每种用户症状。找出受影响的工作负载 Pod，并将其所在行与正常运行的同类 Pod 进行比较。如果只有一个代理处于过期状态，应排查该 Pod 的连接、生命周期和代理日志。如果多个命名空间中的许多代理都处于过期或缺失状态，应扩大检查范围，查看 Istiod 健康状况和网络可达性。通过比较可以避免在故障仅限于局部时重启整个网格。

### 检查 Envoy 已加载的配置

确定代理后，`istioctl proxy-config` 可以检查 Envoy 的集群、监听器、路由和端点。这些视图分别回答不同的问题。缺失的集群可能指向目标或策略发现问题。监听器或路由不匹配可能指向主机、端口、网关或 VirtualService 配置问题。端点列表中缺少就绪目标时，应转而检查 Kubernetes Service 选择器和端点就绪状态。

代理配置是运行时证据。将其与预期资源以及同一服务的正常代理进行比较。避免直接编辑生成的 Envoy 配置。修复应生成该配置的 Istio 或 Kubernetes 资源，然后确认代理已同步，且其运行时视图按预期发生变化。

### 从局部逐步扩大范围

从确切的请求、时间戳、主机名、客户端和受影响的 Pod 开始。在安全的情况下，从已知客户端重现问题。重启组件前，先检查资源状态和分析器输出。然后检查同步情况和代理配置。只有在确定相关组件和时间范围后，才查看日志。这样的顺序可以减少噪声，并保留 Pod 重启后可能消失的证据。

| 观察结果 | 可能的后续检查 | 可确认的内容 |
|---|---|---|
| 分析器报告缺少主机或服务 | 检查路由主机、命名空间和 Service 是否存在 | 声明的引用是否与集群资源相符 |
| 受影响的代理未出现在 proxy-status 中 | 检查 Pod 与控制平面的连接 | 代理是否已连接到 Istiod |
| 代理处于 `STALE` 状态 | 与同类代理比较并检查连接 | 更新是否未获确认 |
| 代理处于 `SYNCED` 状态，但路由仍然错误 | 检查 proxy-config 中的路由、集群和端点 | Envoy 实际加载了什么 |

## 实际操作方式

工程师确定 `reports-v2-7d9c.default` 是受影响的 Pod，并记录发布时间。首先分析运行中的配置，然后检查代理是否已连接并同步。在尝试重启或回滚前，他们会先使用只读命令。

```sh
istioctl version
istioctl analyze --all-namespaces
istioctl proxy-status
istioctl proxy-status reports-v2-7d9c.default
```

如果发布目录中有路由清单，工程师还会离线检查它。这样无需应用清单即可发现结构问题。

```sh
istioctl analyze --use-kube=false ./networking/
kubectl get virtualservice,destinationrule,service -n default
kubectl describe pod reports-v2-7d9c -n default
```

假设受影响的代理处于 `SYNCED` 状态，但其路由表中没有新的 URI 前缀。工程师会检查该 Pod 的路由配置，并核实 VirtualService 的主机和网关引用。如果路由存在但没有上游端点，他们会改为检查 Service 选择器和 EndpointSlices。每项检查都会将原因范围缩小到可由相应负责人修正的层面。

```sh
istioctl proxy-config routes reports-v2-7d9c -n default
istioctl proxy-config clusters reports-v2-7d9c -n default
istioctl proxy-config endpoints reports-v2-7d9c -n default
kubectl get endpointslices -n default
```

命令输出会随 Istio 版本和资源类型而变化。如果某个标志在已安装版本中的用法不同，请使用命令的帮助输出。保留输出并记录事件时间戳和 Pod 标识，但在分享前移除敏感请求数据。路由转储可能暴露内部主机名，因此应将其限制在运维访问范围内。

修正源缺陷后，重新运行分析，并通过常规变更流程应用配置。针对目标工作负载重新检查 `proxy-status`，并查看之前出错的特定路由或端点视图。然后发送受控请求，确认响应符合预期。关闭工单时应记录根本原因和证据，而不只是记录重启 Pod 后症状消失。

:::warning 常见误区
- **把成功应用配置当作运行时正常的证明。** 检查分析器输出和代理已加载的配置。
- **使用过时的 istioctl 二进制文件。** 诊断当前行为时，应使其版本与控制平面版本匹配。
- **收集证据前就重启。** 重启可能抹去有用的时间信息和代理状态线索。
- **只查看汇总状态。** 将受影响的 Pod 与同一工作负载中的正常 Pod 进行比较。
- **混淆路由存在与端点健康。** 将路由、集群和端点作为不同层分别检查。
- **手动修复生成的 Envoy 状态。** 修正源资源，并让 Istiod 负责分发。
:::

:::exam-lens 考试重点
- 为本地清单分析和运行中集群分析选择合适的诊断工具。
- 谨慎解读代理处于缺失、`SYNCED`、`STALE` 和 `NOT SENT` 状态的情况。
- 选择能够区分路由、集群和端点问题的代理配置视图。
- 更改或重启组件前，沿着由局部证据构成的路径进行排查。
:::

:::predict 10:12 应用了路由变更。10:14 的实时分析没有报告问题；VirtualService generation 为 18。受影响代理处于 SYNCED 状态，但其路由表仍指向子集 v1，而健康对等代理指向 v2。Kubernetes 对象包含 v2，目标端也有匹配的端点。最有力的解释是验证、分发还是路由意图问题？哪项观察可以解决这一分歧？
尚未解决的是代理已安装视图这一阶段。分析结果和已存储对象支持期望状态有效，匹配的目标端点也降低了子集缺失的可能性。SYNCED 表示代理确认了已分发的配置，并不证明路由符合预期或刚刚检查过。比较受影响代理上的确切路由与对等代理，检查时间戳和代理状态详情，然后确认检查的 Pod 是否正处理失败请求。这样可以避免根据未经核实的代理身份去修改有效资源。
:::

## 总结

- 配置是否被接受、代理是否同步以及应用是否可达是不同的检查项。
- `istioctl analyze` 可以检查本地资源、运行中的资源，或两者兼有。
- `proxy-status` 可以识别缺失、已同步或过期的代理。
- `proxy-config` 显示诊断路由、集群和端点所需的 Envoy 视图。
- 保留证据，修正源配置，并验证具体的运行时效果。
