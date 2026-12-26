---
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-1
lang: zh-hans
origin: ai-draft
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: kcn-l-orch-1
title: 服务发现与稳定的集群端点
summary: Service 和 DNS 为不断变化的 Pod 端点提供稳定名称。
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service
  checked: '2026-12-12'
  expect:
  - ClusterIP
  - targetPort
- url: https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/
  title: DNS for Services and Pods
  checked: '2026-12-12'
  expect:
  - headless Services
  - fully qualified domain name
---

:::brief 场景
一家区域性在线零售商将结账应用拆分为一个 Deployment 和一个数据库 StatefulSet。在一次例行发布期间，结账 Pod 获得了新地址，而一个应用副本仍在尝试连接从旧事故工单中复制的地址。平台运维人员需要一个稳定的集群内目标，并需要一种方法确认流量只到达已就绪的应用副本。
:::

## 需要了解的内容

### Pod 是可替换的端点

Pod 会从集群网络获得一个 IP 地址，但该地址属于这个 Pod 实例。控制器可以在故障后或发布期间替换 Pod，替代 Pod 可能会使用不同的地址。因此，保存 Pod IP 的客户端依赖的是生命周期较短的实现细节。Kubernetes 网络让每个 Pod 在集群内可达，而更高层级的对象则为选择和访问不断变化的工作负载提供稳定方式。

Service 是一种 API 对象，用于定义一组逻辑端点以及访问这些端点的策略。它的 selector 通常与 Pod 上的标签匹配。当匹配的 Pod 被创建、删除或替换时，Service 的标识仍保持稳定。客户端可以访问 Service，而不必跟踪每个副本。selector 是对标签的查询，因此即使 Service 对象存在，拼写错误或标签不匹配也会导致 Service 没有端点。

这种关系采用声明式方式配置。运维人员在工作负载模板上设置标签，并在 Service 上设置匹配的 selector。Kubernetes 控制器会观察这些对象，并在 Pod 符合条件或不再匹配时更新端点数据。这不同于每次发布后都手动编辑 Pod 地址列表。这也意味着应当仔细检查 selector：范围过宽的 selector 可能会将流量发送到恰好带有相同标签的其他工作负载。

### Service 虚拟地址和类型

默认的 Service 类型是 `ClusterIP`。它会提供一个供集群内部使用的虚拟 IP。客户端可以连接到这个稳定地址，由集群的 Service 实现将流量路由到符合条件的后端。虚拟 IP 并不是分配给某个 Pod 的地址，而是由集群网络实现支持的一种抽象。

`NodePort` 基于 ClusterIP Service 构建，并在每个节点上开放一个端口，使流量可以通过节点地址和分配的端口到达 Service。`LoadBalancer` 会在平台或云集成可用时请求配置外部负载均衡器。该外部资源的详细信息和成本取决于环境。`ExternalName` 通过 CNAME 响应将 Service 名称映射到 DNS 名称；它不会创建代理，也不会选择 Pod。这些类型对应不同的暴露需求，而不是选择工作负载标签的不同方式。

对于结账应用到数据库的流量，内部 ClusterIP 通常是自然的抽象。公共入口应通过适当的 Ingress 或负载均衡器设计有意暴露。为每个内部组件创建 NodePort 或 LoadBalancer 会扩大可访问范围，也会让资源归属更难判断。

### DNS 为 Service 提供名称

集群 DNS 允许 Pod 解析 Service 名称。在同一命名空间内，客户端通常只需使用 Service 名称。Service 的完全限定名称包括 Service、命名空间和集群域，常见格式为 `service.namespace.svc.cluster-domain`。实际集群域可以配置，因此在可以使用合适的短名称或配置时，脚本不应硬编码假定的后缀。

DNS 记录取决于 Service 类型和配置。普通 Service 名称会解析为其 Service 地址。无头 Service 配置为 `clusterIP: None`，不会分配集群 IP，而是通过 DNS 返回端点地址。当客户端需要发现各个后端，例如 StatefulSet 成员，而不是通过一个虚拟 IP 连接时，无头 Service 很有用。无头 Service 会改变发现行为，但它本身不会为客户端提供感知健康状态的应用逻辑。

Service DNS 名称便于阅读配置，并减少对 Pod 地址的依赖。DNS 缓存仍然需要考虑。客户端可能会在一段时间内保留之前的解析结果，应用必须处理连接失败，并在后端变化时重新连接。名称解析只是服务发现的一部分，并不能保证发送请求时每个解析出的端点都健康。

### EndpointSlice 显示所选后端

Kubernetes 使用 EndpointSlice 对象跟踪 Service 后端。这些对象表示与 Service 关联的网络端点，并且可以包含就绪状态和地址族信息。它们是端点数据的可扩展 API 表示形式。排查 Service 没有流量的问题时，应检查其 selector、候选 Pod 上的标签、Pod 就绪状态以及关联的 EndpointSlice。

在常规客户端配置中，EndpointSlice 并不取代 Service 抽象。应用通常使用 Service 名称和端口。运维人员可以检查 EndpointSlice，查看控制平面当前将哪些地址关联到该 Service。缺少 EndpointSlice 或端点集合异常都是有用的证据，但应结合 Pod 状态和 Service selector 一起解读。

### 端口描述流量路径中的不同位置

`port` 是 Service 暴露的端口。`targetPort` 是流量要转发到的所选端点上的端口。`targetPort` 可以是数字，也可以是命名的容器端口。NodePort Service 使用的 `nodePort` 是节点级端口。这些值可以不同。例如，Service 可以在端口 443 接受连接，并将流量转发到监听 8443 的容器。

如果 Deployment 和 Service 的更新保持一致，命名端口可以让 Service 更好地适应后端端口变更。但它们不能消除应用监听器必须兼容的要求。成功创建 Service 对象并不能证明进程正在监听、防火墙允许流量，或网络策略允许连接。

## 实际工作方式

零售商在 Deployment 模板中为结账 Pod 添加标签。Service selector 使用相同的稳定应用标签。此精简清单假设应用在每个容器内监听 TCP 端口 8080，用于说明 Service 关系，并不是完整的生产环境 Deployment。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: retail
spec:
  type: ClusterIP
  selector:
    app: checkout
  ports:
    - name: http
      protocol: TCP
      port: 80
      targetPort: 8080
```

首先验证 Service 及其当前端点集合。然后从同一命名空间内获准使用的诊断 Pod 测试名称解析。具体诊断镜像和访问方式应遵循集群获准的运维流程。

```bash
kubectl get service checkout -n retail -o wide
kubectl describe service checkout -n retail
kubectl get pods -n retail -l app=checkout --show-labels
kubectl get endpointslices -n retail -l kubernetes.io/service-name=checkout
kubectl exec -n retail deploy/checkout -- getent hosts checkout
```

如果 EndpointSlice 中没有端点，请比较 Service selector 与实际 Pod 标签，然后检查 Pod 是否处于 Ready 状态。如果存在端点但请求失败，请检查 Service 端口和目标端口、监听器状态、策略规则以及应用日志。DNS 查询成功只能确认名称解析正常，不能证明 TCP 连接或应用请求成功。

对于位于其他命名空间的客户端，可以使用限定名称明确目标范围：

```text
checkout.retail.svc.cluster.local
```

这里的 `cluster.local` 是常见集群域示例，并不是通用常量。集群 DNS 搜索路径按常规方式配置时，`observability` 中的客户端可以解析 `checkout.retail`。跨命名空间命名不会授予网络访问权限；连接是否允许仍由策略和路由决定。

## 对比

| 选择 | 发现或暴露方式 | 典型适用场景 | 主要限制 |
|---|---|---|---|
| ClusterIP | 集群内的稳定虚拟 IP 和 Service DNS | 内部应用客户端 | 本身不是外部入口 |
| NodePort | 节点地址加节点端口，由 Service 提供后端支持 | 有意暴露节点端口的环境 | 每个节点地址和端口都会成为访问设计的一部分 |
| LoadBalancer | 集成提供的外部地址，并通过 Service 路由 | 需要平台管理的外部端点的服务 | 配置和行为取决于平台 |
| ExternalName | 指向外部名称的 DNS 别名 | 通过 Service 名称引用外部 DNS 名称 | 不代理流量，也不选择 Pod 端点 |
| 无头 Service | DNS 返回端点地址，不提供虚拟 IP | 需要直接发现端点的客户端 | 客户端负责选择端点并处理连接行为 |

:::warning 常见问题
- **在应用配置中保存 Pod IP。** 使用 Service 名称，这样替换 Pod 时就不需要重新配置客户端。
- **因为 Service 对象存在就认为 selector 正确。** 将 selector 的键和值与当前 Pod 标签进行比较。
- **混淆 `port` 和 `targetPort`。** 沿流量路径检查客户端访问的端口如何对应到实际进程监听器。
- **把 DNS 查询成功当作连接正常的证明。** 检查端点、策略、路由、监听器状态以及应用响应。
- **硬编码集群 DNS 后缀。** 确认集群域，或在适当情况下使用较短的集群内名称。
- **把 `ExternalName` 当作代理使用。** 它只提供 DNS 间接指向。
:::

:::predict 结账服务名称解析成功，但一次发布后请求失败。EndpointSlices 列出两个 Ready 地址，Service 将端口 80 映射到 targetPort 8080。接下来应检查哪些证据，以区分监听器或策略问题与 DNS 故障？
从获准的诊断 Pod 测试到 Service 的连接，并确认被选中的容器正在监听 8080。然后检查网络策略和应用日志。名称解析成功且 EndpointSlices 有条目，说明 DNS 记录缺失和选择器没有匹配结果这两种情况不成立；但这不能证明流量已获准通过，也不能证明进程正在接受连接。
:::

:::exam-lens 考试重点
- 根据客户端是集群内部客户端还是需要外部暴露，选择 Service 类型。
- 说明标签 selector 如何将 Service 关联到不断变化的 Pod 副本。
- 区分 Service 端口、目标端口和节点端口。
- 在排查服务发现问题时，使用 DNS 名称和 EndpointSlice 作为证据。
- 认识到 DNS 发现和网络授权是两个独立问题。
:::

## 总结

- Pod 地址可能变化，而 Service 为客户端提供稳定目标。
- selector 匹配 Pod 标签，EndpointSlice 表示所选后端端点。
- ClusterIP 是默认的内部 Service 类型；其他类型会改变暴露方式或 DNS 行为。
- DNS 名称有助于发现服务，但仅名称解析成功并不能证明请求能够成功。
- `port`、`targetPort` 和 `nodePort` 表示流量路径中的不同位置。
