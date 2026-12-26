---
id: ica-l-003
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-2
lang: zh-hans
title: 为工作负载组选择数据平面
summary: 根据工作负载行为、功能需求、发布边界和运维职责比较 sidecar 与 ambient 数据平面。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/overview/dataplane-modes/
  title: Istio data plane modes
  checked: '2026-12-13'
  expect:
  - sidecar mode
  - ambient mode
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - At the base, the ztunnel secure overlay
  - Waypoint proxies run outside of application pods
- url: https://istio.io/latest/docs/ambient/usage/add-workloads/
  title: Add workloads to the mesh
  checked: '2026-12-13'
  expect:
  - there is no need to restart applications
  - istio.io/dataplane-mode=ambient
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
一家区域零售商运行着数百个小型 Kubernetes 服务，希望在不更改每个应用部署的情况下启用网格加密。少数结账服务还依赖 HTTP 路由规则和请求级授权。平台团队必须选择一个支持这两组服务的数据平面，同时确保发布可以回退。
:::

## 需要了解的内容

### Sidecar 模式

在 sidecar 模式下，每个加入网格的 Pod 中都会有一个 Envoy 代理与应用容器并行运行。该代理参与工作负载的入站和出站流量路径。Istio 可以通过控制平面为代理配置路由、安全和遥测。应用本身无需实现这些网格行为，但其 Pod 会额外包含代理容器及其资源开销。

Sidecar 模型将代理边界放在每个工作负载附近。当团队需要针对每个工作负载实现 Layer 7 行为，或现有运维模式已经负责 sidecar 注入和代理生命周期管理时，这种模式很有用。Sidecar 也意味着代理资源请求、启动就绪状态和版本兼容性都属于应用 Pod 运维时需要考虑的事项。未加入网格的 Pod 不会仅仅因为集群中安装了 Istio 就获得 sidecar 的流量拦截能力。

### Ambient 模式

Ambient 模式将数据平面划分为节点级组件和可选的、独立于工作负载的组件。ztunnel 代理按节点运行，为加入网格的工作负载提供安全的 Layer 4 覆盖网络。它负责工作负载身份、双向 TLS、Layer 4 授权和遥测。它不会终止应用 HTTP 流量，也不会检查 HTTP 标头。

如果工作负载需要 Layer 7 功能，运维人员可以部署 waypoint 代理。Waypoint 在应用 Pod 外运行，并单独进行管理和扩缩容。因此，ambient 是一种分层模型：ztunnel 提供基础安全传输，waypoint 则提供选定的 Layer 7 行为。只需要基础功能的工作负载无需 waypoint。不要假设 ambient 会自动为每个工作负载提供与 sidecar 配置相同的 Layer 7 能力。

Istio 文档允许 sidecar 和 ambient 工作负载在支持 ambient 模式的网格中共存。这为团队提供了迁移路径。共存并不意味着可以不识别哪些工作负载以哪种模式加入网格、不测试策略行为，也不必了解流量在哪些位置被拦截。应将模式选择视为每个发布组的明确属性，而非整个集群的统一假设。

### 根据行为和约束进行选择

从流量功能和运维边界入手。如果需求是工作负载之间的加密传输和 Layer 4 授权，ztunnel 可以满足 ambient 的基础用例。如果 ambient 环境中的需求包括 HTTP 路由匹配或 Layer 7 授权，则应规划部署 waypoint。如果现有部署依赖每个 Pod 的 Envoy 行为，或依赖团队仅在 sidecar 模式下验证过的扩展，则在确认该依赖与 ambient 兼容之前，应保留 sidecar。

还要考虑组织部署工作负载的方式。Ambient 无需在每个应用 Pod 中添加代理容器，但会引入节点代理及其 CNI 流量重定向。Sidecar 将代理生命周期放在每个工作负载旁边，使每个 Pod 的资源影响更直观。两种选择都不能消除运维工作，只是将其分布在不同位置。

| 决策因素 | Sidecar 模式 | Ambient 模式 |
| --- | --- | --- |
| 代理位置 | 与每个加入网格的应用并行运行 Envoy | 每个节点运行 ztunnel，可选 waypoint 在应用 Pod 外运行 |
| 基础流量功能 | 代理处理其工作负载的流量 | ztunnel 提供安全的 Layer 4 覆盖网络 |
| Layer 7 行为 | 通过 sidecar 配置提供 | 需要 Layer 7 处理的功能必须使用 waypoint |
| 应用 Pod 开销 | 包含代理容器 | Ambient 加入网格不会添加 sidecar 容器 |
| 运维关注点 | 注入、代理资源和 Pod 生命周期 | 节点代理、流量重定向、ztunnel 和可选 waypoint 的生命周期 |
| 迁移选项 | 可与 ambient 工作负载共存 | 在受支持的网格中可为选定工作负载启用 |

这些是架构上的区别，并非普遍适用的性能排名。容量、网络插件、策略需求和 Istio 版本都会影响结果。在更改生产工作负载之前，应验证目标集群和版本所支持的安装流程及行为。

## 实际工作方式

这家零售商将服务分为两个发布组。目录和库存服务需要经过身份验证的加密服务流量以及 Layer 4 策略。结账服务需要基于 HTTP 的流量切换和请求路径授权规则。团队在为任何命名空间添加标签之前，先记录这些需求。

首先，平台工程师按照该版本的文档流程安装支持 ambient 的 Istio。他们在预发布集群中验证控制平面、CNI 节点代理和 ztunnel 的运行状况，并确认集群的平台先决条件和网络行为兼容。他们不会一开始就让所有生产命名空间加入网格。

接下来，团队选择风险较低的目录命名空间，并使用文档规定的命名空间标签启用 ambient 加入网格：

```shell
kubectl label namespace catalog istio.io/dataplane-mode=ambient
kubectl get pods -n catalog
```

启用 ambient 加入网格无需重启应用。运维人员仍需检查工作负载运行状况，确认承载工作负载的节点上有 ztunnel 运行，并测试目录服务之间的请求。仅仅成功执行标签命令，并不能证明流量路径正常工作。

团队通过一条允许的请求和一条拒绝的请求来测试身份和策略行为。他们检查服务遥测和应用运行状况，然后观察连接错误和延迟变化。如果某个节点上的 ztunnel 不健康，或流量重定向配置不正确，即使应用容器看起来运行正常，流量仍可能受到影响。因此，平台团队将节点级组件视为工作负载依赖链的一部分。

结账服务有一项额外需求：基于 HTTP 路由的流量切换。团队按照当前 waypoint 指南，为所需的服务账户或命名空间范围部署 waypoint。然后应用路由配置，并验证请求是否遵循预期路径。如果结账功能需要 Layer 7 处理，waypoint 就是明确的依赖项。团队会将这项行为与 ztunnel 基础覆盖网络分开测试。

如需回滚，平台团队通过受控发布流程移除 ambient 加入网格配置，并将该工作负载组恢复到此前选定的模式。团队先验证替代数据路径运行正常，然后根据部署要求排空或重启工作负载。具体切换步骤取决于迁移指南和已安装的版本。只要工作负载仍依赖节点组件的流量重定向状态，运维人员就不应擅自删除这些组件。

在评审期间，变更请求应列明目标命名空间、所选模式、所需的 Layer 7 功能、策略测试、健康信号和回滚触发条件。这样可以审计决策，也能揭示常见的隐性依赖：团队可能会说自己需要“网格”，但实际需求却是特定的 HTTP 策略或扩展。明确这项需求可以避免资源配置过多和迁移失败。

:::warning 常见问题
- 因为 ambient 可以移除每个 Pod 的代理就选择它，随后却假设无需 waypoint 即可使用 HTTP 路由。在启用网格前，应将每项所需功能映射到对应的数据平面组件。
- 将 ztunnel 视为所有 Envoy 功能的替代品。ztunnel 处理 Layer 3 和 Layer 4 职责，不负责应用 HTTP 终止或标头解析。
- 为命名空间启用加入网格后跳过验证。应用标签后，应确认实际流量路径和工作负载运行状况。
- 认为安装了 Istio 控制平面就代表每个 Pod 都已加入网格。加入网格状态以及注入或 ambient 标签决定哪些工作负载参与其中。
- 在一次变更中迁移所有服务。从低风险组开始，测试策略和遥测，并在回滚路径明确后再逐步扩大范围。
- 只根据代理数量比较模式。在设计评审中，还应考虑 CNI 流量重定向、节点代理、可选 waypoint、资源请求和运维职责。
:::

:::exam-lens 考试重点
- 区分 sidecar 模式中每个 Pod 的 Envoy 部署方式与 ambient 的节点代理模型。
- 将 ztunnel 与安全的 Layer 4 流量处理相关联，将 waypoint 与 Layer 7 能力相关联。
- 认识到在支持 ambient 模式的网格中，sidecar 和 ambient 工作负载可以共存。
- 根据具体的应用需求和运维约束选择模式，而不是笼统地认为某种模式总是更好。
- 在安装决策中纳入加入网格、组件运行状况、策略行为和回滚计划。
:::

:::predict 已加入 ambient 模式的命名空间，其服务连接加密正常，但需求要求基于 HTTP header 的授权。团队提议立即将命名空间标签改为 sidecar 模式。下一步设计应依据哪些证据？
先确认需求确实属于 Layer 7，并明确工作负载范围；然后评估为该范围配置 ambient waypoint，或根据当前版本支持的功能规划 sidecar 迁移。ztunnel 提供 Layer 4 安全覆盖，无法检查 HTTP header。Layer 4 已正常工作，并不能满足独立的 HTTP 策略需求。
:::

## 总结

- Sidecar 模式会在每个加入网格的工作负载旁部署 Envoy 代理。
- Ambient 模式使用节点上的 ztunnel 提供安全的 Layer 4 覆盖网络。
- Waypoint 在应用 Pod 外运行，提供所需的 Layer 7 行为。
- 网格可以支持使用这两种数据平面模式的工作负载。
- 应根据每个工作负载组的功能和运维需求选择并验证模式。
