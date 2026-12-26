---
id: ica-l-013
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-3
lang: zh-hans
title: 使用 DestinationRule 子集整形服务流量
summary: 定义服务级和特定版本的目标策略，然后将子集连接到路由规则。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/destination-rule/
  title: DestinationRule reference (Istio)
  checked: '2026-12-13'
  expect:
  - outlier detection
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic management concepts (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
  - routing rules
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
某区域性在线零售商在 Kubernetes 中运行 `catalog` 服务。新构建版本与稳定版本并行部署，发布团队希望为一小组内部测试人员设置路由。团队还需要一项服务级负载均衡策略，以及针对候选版本的单独连接数限制。路由和目标策略中的服务名称与子集名称必须一致。
:::

## 需要了解的内容

### 路由和目标策略各司其职

Istio 将目标选择与应用于该目标的策略分开处理。`VirtualService` 匹配请求并将其发送到某个服务，还可以指定一个子集。`DestinationRule` 描述服务的子集，并为该服务或其子集配置策略。虚拟服务路由完成后才会评估目标规则，因此目标规则作用于已解析的目标。排查问题时，这一区别很重要。如果请求进入了错误的服务，请检查路由。如果请求到达了预期服务，但使用了意料之外的负载均衡或连接策略，请检查目标规则。

目标规则中的 `host` 用于标识网格服务注册表已知的服务。Kubernetes 短名称会根据目标规则所在的命名空间进行解析。在命名空间 `shop` 中名为 `catalog` 的规则表示 `catalog.shop.svc.cluster.local`，即使预期服务位于其他命名空间也是如此。如果命名空间可能导致解释不明确，请优先使用完全限定服务名称。拼写错误或未知主机不会创建服务，并且服务注册表中不存在的主机所对应的规则会被忽略。

### 服务策略和子集

服务级 `trafficPolicy` 适用于整个目标服务。它可以配置负载均衡、连接池、异常检测、TLS 以及其他受支持的流量设置。子集是按名称划分的端点组，通常根据 Kubernetes 标签（例如 `version: stable` 或 `version: candidate`）进行选择。子集可以覆盖部分服务级策略字段。未覆盖的字段会保留适用的父级策略，具体取决于嵌套设置和端口级设置各自的 API 行为。

定义子集并不会将流量发送到该子集。路由必须指定该子集。这样可以避免常见的误解，即添加一个 `candidate` 子集就会自动将一定比例的请求导向它。流量决策由路由负责。目标规则为路由提供一个命名端点组，以及可选的组级策略。

### 作用范围和优先级

目标规则根据命名空间可见性规则进行解析。默认情况下，规则会导出到所有命名空间，除非 `exportTo` 缩小了可见范围。根据解析层级和可见性，客户端可能会采用另一个命名空间中的规则。如果策略似乎未生效，请检查客户端工作负载运行的位置、目标规则的存放位置、规则的主机以及规则的导出范围。

策略可以在服务级、子集级和目标端口级指定。端口级设置针对目标服务的某个端口，并覆盖该端口的目标级设置。参考文档提醒，端口级覆盖中省略的字段会采用默认值，而不会继承目标级的值。不要假定少量端口覆盖设置会合并所有父级字段。请明确声明该端口所需的设置，并验证最终的代理配置。

### 根据症状选择适当的策略

负载均衡控制符合条件的端点如何接收请求。连接池设置限制上游连接和请求行为。异常检测根据配置的故障观测结果，将不健康的主机从负载均衡池中移除。这些控制在不同环节发挥作用。即使端点健康，连接数上限较低也可能在负载下导致本地拒绝。故障发生后，异常检测可能会缩小可用端点池。两者都不能代替路由匹配或版本选择。

| 需求 | DestinationRule 区域 | 变更内容 |
|---|---|---|
| 为服务选择首选负载均衡算法 | `trafficPolicy.loadBalancer` | 端点选择行为 |
| 为某个版本设置不同策略 | 子集 `trafficPolicy` | 路由选择该子集后的行为 |
| 限制上游连接量 | `connectionPool` | 连接和待处理请求容量 |
| 暂时移除故障端点 | `outlierDetection` | 可用负载均衡池中的成员资格 |
| 更改某个服务端口的策略 | `portLevelSettings` | 具有覆盖语义的端口专属策略 |

## 实际工作原理

发布工程师为稳定版和候选版 Deployment 添加标签。示例使用命名空间 `shop` 中的服务，目标规则也位于 `shop`。VirtualService 将带有内部测试标头的请求路由到候选子集。其他所有请求都使用稳定版。服务级策略使用 `LEAST_REQUEST`，而候选版则为数据库支持的预览工作负载配置了有限连接池。

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: catalog
  namespace: shop
spec:
  host: catalog.shop.svc.cluster.local
  trafficPolicy:
    loadBalancer:
      simple: LEAST_REQUEST
  subsets:
  - name: stable
    labels:
      version: stable
  - name: candidate
    labels:
      version: candidate
    trafficPolicy:
      connectionPool:
        tcp:
          maxConnections: 40
```

路由必须使用与 `DestinationRule` 主机和子集完全匹配的名称。简化的路由可以使用标头匹配来识别内部测试组，并为其他请求设置常规默认路由。子集声明提供标签选择器，但不会单独配置流量分流。

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: catalog
  namespace: shop
spec:
  hosts:
  - catalog.shop.svc.cluster.local
  http:
  - match:
    - headers:
        x-release-ring:
          exact: preview
    route:
    - destination:
        host: catalog.shop.svc.cluster.local
        subset: candidate
  - route:
    - destination:
        host: catalog.shop.svc.cluster.local
        subset: stable
```

首先验证 Pod 上的 Kubernetes 标签和服务端点。然后通过团队的常规变更流程应用目标规则和虚拟服务。协调完成后检查这两个资源。分别发送带有预览标头和不带预览标头的请求。使用访问日志或受控测试端点确认由哪个版本响应。如果候选版策略似乎未生效，请确认请求确实选择了 `candidate`，然后检查 sidecar 收到的配置。此流程可以分别验证标签选择、路由选择和策略应用。

对于加权发布，VirtualService 可以通过权重将流量路由到两个命名子集。权重属于路由，而子集名称和策略属于目标规则。如果目标规则只包含 `candidate` 子集，但路由仍将所有流量发送到未指定子集的服务，路由就不会选择候选版专属行为。如果路由指定 `canary`，而规则定义的是 `candidate`，则名称不匹配会导致预期子集无法按预期解析。

如果策略似乎未生效，请按以下顺序排查：

1. 确认目标规则的命名空间和完全限定主机名。
2. 确认服务存在于网格服务注册表中，并且客户端命名空间可以看到该规则。
3. 检查就绪端点上的标签，而不只是 Deployment 模板中的标签。
4. 精确比较路由的目标主机和子集与规则中的对应值。
5. 检查最终的代理集群配置，确认策略是否已传递到数据平面。

不要一开始就提高限制。更改限制可能会掩盖症状，却让路由继续指向错误的子集。同样，`kubectl apply` 成功只表示 Kubernetes 接受了该对象。它不能证明路由选择了该对象、端点标签匹配，或代理收到了预期配置。

```oca-lab
{
  "id": "ica-l-013-decision-lab",
  "title": "追踪并验证服务变更",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "candidate Pod 已就绪且标签正确，但预览流量使用稳定版，代理中也没有 candidate 集群。首先比较什么？",
      "choices": [
        {
          "label": "比较 VirtualService 主机和子集与 DestinationRule 主机和子集，然后检查可见性。",
          "verdict": "best",
          "next": "second",
          "outcome": "可核对路由引用与子集定义。",
          "explain": "标签不会选择子集；路由名称和策略可见性必须能够解析。"
        },
        {
          "label": "提高 candidate 的连接上限。",
          "verdict": "avoid",
          "outcome": "缺失的子集仍然不可用。",
          "explain": "容量上限无法创建缺失的集群。"
        }
      ]
    },
    "second": {
      "prompt": "名称匹配，但调用方命名空间看不到该规则。下一步是什么？",
      "choices": [
        {
          "label": "增加副本，并假定可见性会随之改变。",
          "verdict": "avoid",
          "outcome": "新增副本仍然看不到该策略。",
          "explain": "副本数不会改变命名空间可见性。"
        },
        {
          "label": "在策略允许的范围内调整资源位置或导出可见性，完成协调后验证代理集群和响应。",
          "verdict": "best",
          "outcome": "预期调用方可以解析目标子集。",
          "explain": "可见性决定策略解析；协调后应确认配置已下发。"
        }
      ]
    }
  }
}
```

:::predict catalog DestinationRule 定义了 candidate 子集，标签为 version: candidate，连接上限为 40；就绪的 candidate Pod 也有该标签，但 preview 请求仍使用稳定端点，代理中看不到 candidate 集群。下一步修复应由哪些证据决定？
比较 VirtualService 的目标主机和子集名称与 DestinationRule 的主机和 candidate 名称，然后验证调用方命名空间是否能看到该规则，并在协调完成后检查最终代理配置。匹配的 Pod 标签证明 candidate 端点存在，但 DestinationRule 子集本身不会转移流量。路由必须选择 candidate，且该客户端必须能解析到策略。由于 candidate 集群尚未被选择，不要提高连接上限。
:::

:::warning 常见问题
- **将子集视为流量分流。** 在 VirtualService 中定义路由，然后在其中引用命名子集。
- **在错误的命名空间中使用短主机名。** 如果命名空间解析可能存在歧义，请使用完全限定服务主机名。
- **定义没有任何就绪 Pod 使用的标签。** 排查策略字段之前，请检查实际端点的标签和就绪状态。
- **期望目标策略选择路由。** DestinationRule 在路由选定目标后控制其行为。
- **假定端口覆盖会合并所有父级字段。** 查看文档中说明的覆盖语义，并明确指定所需的端口设置。
:::

:::exam-lens 考试重点
- 区分 VirtualService 中的请求路由与 DestinationRule 中的目标策略。
- 理解子集名称和标签选择器如何描述特定版本的端点。
- 认识到路由必须明确引用子集，其策略才会生效。
- 当观察不到策略时，评估主机命名空间解析和规则可见性。
- 比较服务级、子集级和端口级流量策略。
:::

## 总结

- DestinationRule 策略在路由解析出目标后应用。
- 子集通过标签选择端点，并可以覆盖服务策略。
- VirtualService 必须引用子集，子集专属策略才会生效。
- 主机名、命名空间范围、端点标签和路由名称必须一致。
- 端口级策略覆盖需要仔细检查省略的字段。
