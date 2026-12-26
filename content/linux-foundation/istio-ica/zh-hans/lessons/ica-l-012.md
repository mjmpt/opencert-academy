---
id: ica-l-012
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-2
lang: zh-hans
title: 组合有序匹配项并安全地路由到目标
summary: 设计精确的网格路由规则，并验证匹配项如何选择目标。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/request-routing/
  title: Request Routing (Istio)
  checked: '2026-12-13'
  expect:
  - PathPrefix
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic Management Concepts (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
  - routing rules
- url: https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/
  title: Traffic Shifting (Istio)
  checked: '2026-12-13'
  expect:
  - Apply weight-based routing
  - approximately 50% of the time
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
某医疗软件团队运行一个内部 `records` API，该 API 使用稳定的工作负载，并新部署了一个 `v2` 工作负载。在计划的变更窗口期间，团队必须将带有新客户端标记的请求发送到 `v2`，让旧客户端继续使用稳定工作负载，并为所有其他请求保留安全的默认行为。只需编辑一个路由资源即可撤销此变更。
:::

## 需要了解的内容

### 明确表达每项决策

Istio `VirtualService` 可以为某个主机定义多条 HTTP 路由。每条路由可以包含一个或多个匹配块，以及一个或多个目标。匹配项按书写顺序进行评估，因此路由顺序具有运维意义。应将预期范围最窄的条件放在宽泛条件之前，并为应遵循默认行为的流量保留最后一条路由。

HTTP 路由可以组合 URI、方法和标头值等条件。一个匹配块中的多个字段描述的是必须同时满足这些条件的请求。路由下的多个匹配块则表示多个可选条件。这一区别很重要：在同一个块中组合路径和标头，比将它们分别列为多个可选条件的范围更窄。应仔细阅读 YAML 结构，不要假定所有条件都会隐式组合。

路由目标用于标识主机，也可以标识端口或子集。服务主机通常保持稳定，而子集用于区分端点组。子集在 `DestinationRule` 中声明，其中的标签用于选择工作负载实例。API 可能接受一个不存在的子集名称，但流量无法按预期传送。应将这两个资源作为一次变更进行验证。

### 区分路由与流量迁移

加权目标会将匹配的请求分配到多个目标。这种方式称为流量迁移，常用于逐步引入新版本。匹配项可以限定参与迁移的调用方，而权重则控制所列目标之间的流量分配。权重表示比例，并不保证每一小批请求都恰好符合该比例。

基于标头的选择适用于定向验证，例如指定客户端或测试人员。不要将其与生产环境中的百分比发布混为一谈。调用方可以提供标头，因此任何安全决策都必须通过身份验证或授权机制来实施。加权路由也不能替代运行状况检查或应用监控。运维人员应在扩大流量范围之前监控错误率和延迟。

### 选择预期的请求上下文

主机决定路由适用于哪些服务名称。针对 `records.health.svc.cluster.local` 的规则不会自动适用于其他命名空间中所有名称相似的服务。在评审中明确写出服务名称可以减少歧义。如果 `VirtualService` 只面向网格流量，则网关附加方式应与这一意图保持一致。附加到网关会改变路由规则所使用的上下文。

协议也很重要。HTTP 路由支持路径、标头和方法属性。TCP 路由在连接级别工作，不会检查 HTTP 路径。如果未正确标识服务端口，对 HTTP 应用程序的请求仍可能被当作不透明的 TCP 流量处理。在调查匹配语法之前，先确认协议和端口声明。

## 实际运行方式

记录团队在命名空间 `health` 中有一个 `records` Service。其稳定 Pod 带有 `track: stable`，新 Pod 带有 `track: v2`。一个 `DestinationRule` 定义了这些子集。第一条路由阶段会将带有标记的客户端发送到新子集。下一条路由则将所有剩余请求发送到稳定版本：

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: records-routing
  namespace: health
spec:
  hosts:
    - records.health.svc.cluster.local
  http:
    - match:
        - headers:
            x-client-channel:
              exact: pilot
      route:
        - destination:
            host: records.health.svc.cluster.local
            subset: v2
            port:
              number: 8080
    - route:
        - destination:
            host: records.health.svc.cluster.local
            subset: stable
            port:
              number: 8080
```

这种配置可以确定性地处理匹配指定标头的请求，并为其他客户端提供稳定的目标。对于基于百分比的发布，团队可以在定义子集后，改为让一条路由包含两个带权重的目标。例如，`v2` 的权重为 10，`stable` 的权重为 90，表示到达该路由的请求按 10 比 90 分配。这并不表示在每个短时间间隔内，每一百个请求中都恰好有十个会使用 `v2`。

变更流程也是正确性的一部分。运维人员先检查子集选择器是否与工作负载标签匹配，再应用 `DestinationRule`，然后应用 `VirtualService`。他们检查这两个资源并运行分析，然后再使用测试客户端。在实验环境中，可以使用如下代表性命令：

```sh
kubectl apply -f records-destination.yaml
kubectl apply -f records-routing.yaml
istioctl analyze -n health
kubectl get destinationrule,virtualservice -n health
```

然后，团队发送两个受控请求：一个包含 `pilot` 标头，另一个不包含该标头。团队通过应用程序日志或代理遥测观察目标。如果两个请求都到达稳定版本，应检查实际请求主机名是否匹配 `hosts` 条目，以及客户端和配置预期的标头拼写和大小写是否一致。如果带标记的请求失败，应先检查子集定义和端点，再更改路由顺序。

回滚只需编辑路由。团队可以移除专用路由或将其指向稳定版本，然后应用并确认生成的配置。在更新路由之前删除 `v2` 部署，可能会导致目标引用仍然存在但没有端点。应将路由回滚和工作负载清理纳入同一个变更计划。

### 比较：定向匹配与加权路由

| 需求 | 匹配设计 | 目标设计 | 主要验证内容 |
|---|---|---|---|
| 让受控调用方测试新版本 | 标头精确匹配 | 一个 `v2` 子集 | 确认只有预期客户端设置了该标头 |
| 将部分匹配流量发送到新版本 | 宽泛匹配或限定范围的匹配 | 稳定版本和带权重的 `v2` | 观察实际流量、错误和延迟 |
| 让所有常规流量继续使用当前版本 | 在特定规则之后设置兜底规则 | 稳定子集 | 确认默认路由位于最后 |
| 按 API 版本区分 HTTP 路径 | URI 精确匹配或前缀匹配 | 所选服务或子集 | 测试匹配和不匹配的路径 |

### 按固定顺序调试

从客户端实际发送的内容开始检查：目标主机、端口、路径、方法和标头。将这些值与 `VirtualService` 主机及有序路由列表进行比较。接着验证所选目标的主机、端口和子集。然后检查 `DestinationRule` 选择器和 Kubernetes 端点。按照这一顺序，可以一次专注于一个决策。

如果资源包含多个匹配块，应分别测试每个可选条件。如果单个匹配块包含多个字段，则发送满足所有必需字段的请求。测试失败可能是因为路由范围过窄，而不是代理故障。对于加权路由，观察少量请求可能无法显示预期比例。应生成足够的代表性流量，并使用能识别目标版本的遥测数据。

:::predict records API 变更期间，带有 x-client-ring: preview 且路径为 /v2/search 的请求到达稳定工作负载；VirtualService 将未限定的 /v2 前缀路由放在标头专用路由之前，而且回滚请求必须只影响路由。最安全的修正是什么？
调整路由顺序，使同时匹配 preview 标头和 /v2/search 的规则先执行，并将其指向 v2 目标，之后保留稳定版默认路由。然后分别测试 preview、旧版客户端和不匹配的请求。观察到稳定版响应符合前面的宽泛匹配，不一定代表 v2 部署失败。只修改 VirtualService 即可回滚路由变更，避免更改工作负载标签或 Kubernetes Service。
:::

:::warning 常见陷阱
- **将宽泛路由写在专用路由之前。** 特定流量可能会落入错误的决策路径。应有意安排规则顺序。
- **混淆可选条件与组合条件。** 检查条件是在同一个匹配块中，还是分布在不同块中。
- **引用未定义的子集。** 创建 `DestinationRule` 子集，并确保 Pod 标签满足其选择器。
- **认为权重代表短时间内的精确数量。** 应将其视为分配目标，并使用有代表性的流量量验证。
- **将调用方标头用作安全边界。** 授权决策应使用身份和策略控制。
- **在移除路由之前删除某个版本。** 先更新路由，并确认没有活动规则指向即将退役的子集。
:::

:::exam-lens 考试重点
- 根据给定的主机、路径、标头和方法，确定匹配的有序路由。
- 说明匹配块如何表示组合条件或可选条件。
- 区分定向请求路由与加权流量迁移。
- 将子集目标追溯到其 `DestinationRule` 选择器和工作负载标签。
:::

## 总结

- 路由顺序和 YAML 结构决定哪些请求会匹配。
- 匹配项可以先限定流量，再由路由选择目标。
- 子集需要匹配的 `DestinationRule` 和工作负载标签。
- 权重表示多个目标之间的流量分配比例，而非短期内的精确数量。
- 在变更窗口期间验证请求、所选目标和回滚行为。
