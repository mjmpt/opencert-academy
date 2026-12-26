---
id: ica-l-011
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-2
lang: zh-hans
title: 按主机、路径和工作负载版本路由网格请求
summary: 使用 VirtualService 匹配条件和目标来选择预期的网格内服务端点。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/request-routing/
  title: Request Routing (Istio)
  checked: '2026-12-13'
  expect:
  - PathPrefix
- url: https://istio.io/latest/docs/reference/config/networking/virtual-service/
  title: Virtual Service reference (Istio)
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
某区域性在线零售商在一个 Kubernetes 集群中运行 `checkout` 和 `catalog`。新的搜索界面应仅在调用方请求 `/v2/search` 时访问 `catalog`；现有商品页面必须继续使用稳定的处理程序。服务团队需要一条网格路由，在不更改 Kubernetes Services 或将该路由暴露到入口的情况下区分请求形式。
:::

## 需要了解的内容

### 路由描述请求决策

Istio 使用 `VirtualService` 表示发往一个或多个主机的流量的路由规则。主机标识调用方使用的服务名称。随后，HTTP 路由可以匹配请求属性，例如 URI 前缀或标头，并将匹配的流量发送到某个目标。这将稳定的服务标识与决定由哪个工作负载接收请求分离开来。

对于网格内 HTTP 流量，发往 `catalog.shop.svc.cluster.local` 的请求可以匹配并路由到目标主机和可选子集。目标可以指定一个 Kubernetes 服务，而子集是在其他位置的 `DestinationRule` 中定义的端点命名组。本课重点介绍路由决策。如果团队已为工作负载版本添加标签并配置相应的目标策略，则子集很有用。

路由按顺序进行评估。具体条件应排在宽泛的兜底规则之前。如果宽泛的前缀匹配排在首位，那么对于它已经捕获的请求，后续的专用匹配可能永远不会被考虑。应将路由列表视为可执行策略，而不是无序的示例集合。

### 匹配表达需求的层级

URI 匹配可以使用精确匹配、前缀匹配或正则表达式形式。标头匹配可以选择携带特定值的请求，方法匹配可以区分 HTTP 动词。这些都是 HTTP 层面的决策。TCP 路由则匹配端口并转发连接，而不解析 HTTP 路径。请选择符合请求需求且能识别协议的路由，并确保网格配置将服务端口识别为 HTTP。

主机匹配和 URI 匹配解决的是不同问题。主机选择规则适用的服务名称或域名。URI 条件则筛选发往该主机的请求。标头条件可以支持受控行为，例如将带有测试标头的请求发送到测试子集。此类标头是路由信号，不能证明用户身份。身份验证和授权仍是独立的控制措施。

当路由使用权重指定多个目标时，Istio 会按照配置比例在这些目标之间分配流量。这是一种流量迁移模式。具有单一目标和请求匹配条件的路由则是普通请求路由。排查意外目标时，应区分这些概念。

### 范围和归属很重要

`VirtualService` 的作用范围可能受其命名空间限制，也可能引用通过服务发现可见的主机。应用路由前，团队应确认服务主机的拼写和命名空间。简短的 Kubernetes 服务名称可能因资源所在位置不同而解析到不同对象。在示例中使用完全限定的服务名称，可以明确预期目标。

多个路由资源可能影响同一主机，网关也可以附加到 `VirtualService`。对于仅限内部的行为，除非确实需要外部入口流量，否则不要将入口网关附加为网关。网格路由不同于配置入口网关侦听器。请求在网格内可能有效，但仍无法从集群外部访问。

## 实际工作方式

该零售商在命名空间 `shop` 中有一个名为 `catalog` 的 Kubernetes Service。其所有 Pod 都带有稳定的应用标签。团队首先检查服务端口是否为 HTTP，以及调用方使用的服务主机是否与规则中的主机相同。然后，他们创建一条路由，将范围较窄的 URI 条件放在前面，默认目标放在后面：

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: catalog-routes
  namespace: shop
spec:
  hosts:
    - catalog.shop.svc.cluster.local
  http:
    - match:
        - uri:
            prefix: /v2/search
      route:
        - destination:
            host: catalog.shop.svc.cluster.local
            port:
              number: 8080
    - route:
        - destination:
            host: catalog.shop.svc.cluster.local
            port:
              number: 8080
```

此示例展示了决策点，但两个目标目前都指向同一服务。应用必须提供所请求路径的内容。路由本身不会创建端点，也不会更改应用行为。若 `DestinationRule` 定义了相应子集，且对应 Pod 带有匹配标签，则更实用的发布方式可以将匹配路径指向一个命名子集。

操作员在受控环境中应用并检查该资源：

```sh
kubectl apply -f catalog-routes.yaml
kubectl get virtualservice catalog-routes -n shop -o yaml
istioctl analyze -n shop
```

接下来，操作员从网格工作负载发送请求，并检查响应以及代理配置或访问日志。成功执行 `kubectl apply` 只能确认 Kubernetes 接受了该对象。它不能证明路由匹配了请求、目标拥有健康端点，或所选端口使用 HTTP 协议。验证应包括对 `/v2/search` 的请求、对普通页面的请求，以及来自实际命名空间中调用方的请求。

如果团队希望将带有 `x-preview: enabled` 的请求发送到预览子集，可以在默认路由之前添加标头匹配条件。路由应严格限定到预期主机，并且不能依赖客户端可控制的标头实施访问控制。除非其他控制措施阻止，否则调用方可以设置该标头。

### 对比：路由匹配条件和目标

| 元素 | 回答的问题 | 示例 |
|---|---|---|
| `hosts` | 此规则适用于哪个服务或域名？ | `catalog.shop.svc.cluster.local` |
| `match` | 哪些请求使用此路由？ | URI 前缀 `/v2/search` |
| `route.destination.host` | 哪个服务接收匹配的请求？ | `catalog.shop.svc.cluster.local` |
| `route.destination.subset` | 哪个命名端点组接收请求？ | `preview`，在 `DestinationRule` 中定义 |
| `gateways` | 哪个网关或网格上下文使用此规则？ | 网格默认上下文中省略 |

### 解读请求路径

对于内部调用，客户端选择服务主机，并发送带有路径的 HTTP 请求。Istio 数据平面接收请求，并应用由控制平面下发的路由配置。如果匹配成功，代理会将请求转发到配置的目标。如果没有专用匹配成功，后续的默认路由可以处理该请求。除非路由明确更改受支持的请求属性，否则应用仍会收到普通请求。

此模型提供了实用的故障排查顺序。首先确认请求主机和路径。确认 `VirtualService` 主机涵盖该名称。按顺序查看 HTTP 路由。检查所选目标和端口是否对应现有服务。如果存在子集，则通过关联的 `DestinationRule` 和 Kubernetes 对象检查其选择器标签和端点成员。

```oca-lab
{
  "id": "ica-l-011-decision-lab",
  "title": "追踪并验证服务变更",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "/v2/search 请求到达稳定版。宽泛的 /v2 路由排在第一位，且两个端点组都已就绪。首先应做什么更改？",
      "choices": [
        {
          "label": "将具体的 /v2/search 规则移到宽泛的 /v2 路由之前。",
          "verdict": "best",
          "next": "second",
          "outcome": "搜索请求可以匹配专用规则。",
          "explain": "有序规则可能会让宽泛匹配先捕获请求。"
        },
        {
          "label": "移除稳定版，只保留一个组。",
          "verdict": "avoid",
          "outcome": "普通用户失去了稳定版目标。",
          "explain": "移除健康的稳定端点会带来风险，也无法修正路由顺序。"
        }
      ]
    },
    "second": {
      "prompt": "重新排序后，哪些证据可以作为变更完成的依据？",
      "choices": [
        {
          "label": "只检查 Kubernetes 是否接受了对象。",
          "verdict": "avoid",
          "outcome": "实际选中的后端仍不明确。",
          "explain": "对象被接受不能证明哪个路由处理了流量。"
        },
        {
          "label": "重放预览搜索、普通产品和不匹配请求，并验证各自目标。",
          "verdict": "best",
          "outcome": "可验证例外规则和回退行为。",
          "explain": "代表性请求可以验证新匹配和回退行为。"
        }
      ]
    }
  }
}
```

:::predict checkout 发往 catalog.shop.svc.cluster.local、路径为 /v2/search 的请求仍到达稳定处理程序；VirtualService 将 /v2/search 规则放在宽泛的 /v2 前缀规则之后，且两个目标都有健康端点。应修正什么？
将更具体的 /v2/search 匹配规则移到更宽泛的 /v2 规则之前，然后验证该具体规则的目标并重放相同请求。端点健康使后端故障的可能性较低，而排在前面的宽泛规则可能会在检查专用规则之前捕获请求。不要更改 Service selector 或通过 ingress 暴露路由，因为证据指向网格内规则顺序。
:::

:::warning 常见问题
- **将兜底规则放在首位。** 宽泛路由可能在后续路径规则之前捕获流量。应将具体匹配条件放在前面。
- **使用服务短名称但未检查命名空间范围。** 在需要明确性的场景中，写出完全限定的服务主机名。
- **假设路由会创建版本组。** 在 `DestinationRule` 中定义子集，并为目标工作负载添加标签。
- **将标头视为授权。** 标头可以选择流量行为，但必须单独实施访问策略。
- **期望路由实现应用路径。** 应用必须提供该 URI 的内容，或者通过已配置的重写有意更改该路径。
- **将仅适用于网格的规则称为入口配置。** 外部流量还需要相应的网关和侦听器配置。
:::

:::exam-lens 考试重点
- 确定何时使用 HTTP URI、标头或方法匹配。
- 理解路由顺序，区分具体规则和默认路由。
- 跟踪匹配请求从主机到目标及可选子集的路径。
- 区分内部网格路由和入口网关暴露。
:::

## 总结

- `VirtualService` 将主机与有序的请求路由规则关联起来。
- HTTP 匹配条件根据 URI、标头或方法等属性选择请求。
- 目标标识服务，可选子集则需要匹配的策略配置。
- 成功应用资源并不能证明请求会匹配规则或到达健康端点。
- 路由选择不等同于身份验证、授权或入口暴露。
