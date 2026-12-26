---
id: ica-l-015
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-4
lang: zh-hans
title: 通过加权路由切换服务版本
summary: 使用加权路由逐步开放新工作负载版本，并监控其影响。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/
  title: Traffic Shifting (Istio)
  checked: '2026-12-13'
  expect:
  - sequence of routing rules
  - migrated traffic
- url: https://istio.io/latest/docs/reference/config/networking/virtual-service/
  title: Virtual Service (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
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
一家区域票务公司正在替换 `inventory.shop.svc.cluster.local` 后面的库存 API。版本 1 能可靠处理结账，版本 2 则增加了新的预留路径。团队希望在有人值守的变更窗口期间有限度地向生产环境开放新版本，并在错误率上升时能够快速更改路由。两个版本必须能够独立扩缩容，并且不能把 Pod 数量当作流量控制手段。
:::

## 需要了解的内容

### 加权目标地址

Istio 可以在 HTTP 路由中将请求分配给多个目标地址。路由位于 `VirtualService` 中；每个目标地址可以指定一个服务，也可以在使用该服务内的版本时指定一个子集。配置的权重是相对值。某个目标地址获得的流量份额等于其权重除以路由中所有权重之和。因此，权重值不必加起来等于 100，不过总和为 100 更便于操作人员看懂变更。

例如，权重 95 和 5 与权重 19 和 1 表示相同比例。权重为零的目标地址不会收到该路由的流量。如果路由只有一个目标地址，该地址会收到全部流量。加权路由控制与该路由匹配的请求在各目标地址之间的选择；它不会改变 Pod 数量，不保证小样本中的精确请求数，也不会评估应用是否健康。

### 版本标识和子集

Kubernetes 服务通常根据标签选择 Pod。Istio 的 `DestinationRule` 可以定义命名子集，其标签选择器用于标识版本，例如 `stable` 和 `candidate`。然后，`VirtualService` 可以将流量发送到同一服务主机，但使用不同子集。路由引用的子集名称必须与规则中的定义相对应，并且 Pod 标签必须确实与这些选择器匹配。即使 YAML 能通过解析，拼写错误或标签不匹配也可能导致目标地址没有端点。

路由还需要一个与客户端访问的服务相匹配的主机名。使用完全限定的服务名称可以减少跨命名空间的歧义。路由和目标策略应使用相同的主机名；如果观察到的流量分配与预期不同，请检查已部署的资源。成功执行 `kubectl apply` 只能确认 Kubernetes 接受了该对象，并不能确认每个代理都有可用的路由或端点。

### 版本发布推进和独立扩缩容

金丝雀发布通过有计划的步骤调整权重。团队可以先为候选版本分配较小的流量份额，然后查看请求量、延迟、错误率和业务结果；如果证据支持继续推进，再增加流量。具体的增量和观察窗口取决于服务的风险和流量特征。对于低流量 API，百分之五的流量份额可能只产生很少的请求，因此仅凭百分比无法获得有意义的样本。

Istio 加权路由与部署扩缩容相互独立。每个版本可以有自己的副本数和自动扩缩容行为，而路由控制发送到该版本的流量比例。扩缩候选版本的 Deployment 本身不会将指定比例的流量导向该候选版本。反过来，调整路由权重也不能确保候选版本拥有足够的容量。容量规划和请求分配是相关决策，但使用的是不同的控制手段。

### 控制平面和数据平面

`VirtualService` 描述路由意图。Istiod 会将配置分发给处理流量的 Envoy 代理。发布期间，请同时检查 Kubernetes 资源以及代理配置或遥测数据。代理配置过时、路由未被选中，或目标地址没有健康端点，都可能导致实际行为与清单不一致。应尽可能按目标地址或版本细分流量指标，避免候选版本的错误率上升被服务汇总图表掩盖。

加权请求路由并不保证每个客户端看到固定的版本顺序，也不保证同一用户的所有请求都留在同一个版本。如果应用需要会话亲和性，应分别评估相关路由和应用行为。不要根据百分比分流推断请求具有持久性。此处的目标是配置目标地址之间的流量分配，并安全地解读版本发布情况。

## 实际操作方式

假设服务 Pod 带有 `app: inventory`，并且版本标签为 `stable` 或 `candidate`。首先验证这些标签和服务端点，然后定义子集和路由。以下示例会将百分之五的匹配 HTTP 流量发送给候选版本：

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: inventory
  namespace: shop
spec:
  host: inventory.shop.svc.cluster.local
  subsets:
  - name: stable
    labels:
      version: stable
  - name: candidate
    labels:
      version: candidate
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: inventory
  namespace: shop
spec:
  hosts:
  - inventory.shop.svc.cluster.local
  http:
  - route:
    - destination:
        host: inventory.shop.svc.cluster.local
        subset: stable
      weight: 95
    - destination:
        host: inventory.shop.svc.cluster.local
        subset: candidate
      weight: 5
```

应用之前，请对照运行中的服务检查命名空间、主机名、标签和子集名称。将变更与版本发布工单一同保存，并遵循团队的常规审查流程。然后检查路由并监控特定版本的遥测数据。如果候选版本表现符合预期，并且收到的请求具有足够的代表性，可以在后续修订中提高其权重。要完全提升该版本，可将 stable 的权重设为零、将 candidate 设为 100，或者只保留 candidate 作为目标地址。Istio 流量切换任务演示了如何从流量分配逐步推进到全部流量转向新版本。

如果候选版本引发错误，将其权重调回零，并将路由流量导向 stable。这是路由回滚；它不会回滚不兼容的数据库迁移、撤销已完成的写入，也不会移除候选 Pod。应独立规划数据兼容性和应用回滚。更改路由后，请确认代理已收到更新后的配置，并确认请求再次到达预期版本。

当路由使用 80 和 20 这两个权重时，在适当的样本量下，预期分配比例为五分之四和五分之一。这并不保证连续五个请求中恰好有一个请求到达候选版本。短时间窗口、低流量、重试或客户端请求速率不均，都可能导致观察到的请求数波动。请比较具有足够代表性的时间窗口，并使用各版本的指标，不要假设单个小样本就能证明配置有误。

## 对比

| 控制项 | 更改内容 | 无法确定的内容 |
|---|---|---|
| VirtualService 路由权重 | 发送到每个匹配目标地址的相对流量份额 | 候选版本的健康状况或容量 |
| Deployment 副本数 | 可用的工作负载实例数量 | 请求的预期百分比 |
| DestinationRule 子集 | 哪些带标签的端点代表某个版本 | 分配给该版本的流量份额 |
| 应用回滚 | 根据部署流程更改代码或数据行为 | 除非更改路由，否则不会立即改变代理的路由分配 |

:::warning 常见问题
- **扩缩 Pod，而不是切换请求流量。** 增加副本会影响可用容量，不会改变配置的版本流量份额。要调整流量分配，请更改路由权重。
- **认为权重总和必须等于 100。** 权重是相对值。总和为 100 更便于人们理解，但比例由每个权重除以权重总和计算得出。
- **路由到不存在的子集。** 在变更窗口开始前，检查 `DestinationRule` 子集名称和匹配的 Pod 标签。
- **把小样本当作精确比例。** 百分比表示跨请求的分配目标，而不是固定顺序。请检查足够的样本和各版本指标。
- **把路由回滚称为完整的版本发布回滚。** 它会更改后续匹配请求的去向。数据库变更、正在处理的工作和候选版本容量都需要单独处理。
:::

:::predict 结账服务发布期间，金丝雀版本承载 20% 流量，5xx 响应占 6%，而 stable 子集为 0.2%；请求量均衡，新 Pod 也通过了就绪检查。变更负责人下一步应怎么做？
暂停提高权重，并比较金丝雀日志、依赖调用和版本专属配置与 stable 的差异，再决定是否回滚。证据表明错误率升高集中在新子集，但就绪检查通过只说明配置的探针正常。如果影响仍在，全面回滚可以作为保护措施，同时仍应查明依赖项或仅金丝雀使用的设置是否造成差异。不要仅凭就绪状态继续增加流量。
:::

:::exam-lens 考试重点
- 将 `VirtualService` 识别为向各目标地址分配流量份额的资源。
- 根据配置的权重计算相对流量份额。
- 区分路由权重和 Deployment 副本扩缩容。
- 确保子集引用与 `DestinationRule` 定义及工作负载标签相匹配。
- 描述金丝雀发布的推进过程以及路由回滚的局限。
:::

## 总结

- HTTP 路由权重会按比例将匹配的请求分配给多个目标地址。
- 权重为零会将该目标地址排除在路由流量之外。
- 子集用于命名端点组，VirtualService 则选择这些端点组的流量份额。
- 副本数和流量权重解决的是不同的运维问题。
- 增加流量份额之前，应观察各版本的健康状况和容量。
- 路由回滚会重新导向流量，但不会撤销数据或代码变更。
