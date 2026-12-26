---
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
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
id: ckad-l-5.3
objective_ids:
- ckad-5.3
title: 使用 Ingress 规则路由 HTTP 流量
summary: 配置主机和路径规则，选择 Ingress 控制器，并追踪请求经过 Service 后端的过程。
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress (Kubernetes)
  checked: '2026-12-12'
  expect:
  - map traffic to different backends based on rules
  - pathType
  - ingressClassName
- url: https://kubernetes.io/docs/concepts/services-networking/ingress-controllers/
  title: Ingress Controllers (Kubernetes)
  checked: '2026-12-12'
  expect:
  - You need to select at least one ingress controller
  - there must be an ingress controller running
---

:::brief 场景
一家区域零售商正在计划内的发布期间，将其网上商店拆分为目录服务和结账服务。集群团队必须通过一个公共入口发布这两项服务，按主机名和 URL 前缀路由请求，并确保现有的 `/` 路由仍指向目录服务。浏览器请求到达了负载均衡器，却返回其默认后端页面，因此这次变更既需要正确的 Ingress 规则，也需要正常运行的控制器。
:::

## 需要了解的内容

### Ingress 描述 HTTP 路由意图

Ingress 是 Kubernetes API 对象，用于通过 HTTP 和 HTTPS 从外部访问 Service。它描述主机和路径规则，以及可选的 TLS 配置。规则会将匹配的请求映射到后端 Service 和端口。该对象采用声明式方式，在 API 中记录期望的路由配置。它本身不会接受连接、分配地址、配置云负载均衡器或运行代理。控制器会监视该对象，并使用特定的 Ingress 实现来落实其意图。

当对象存在但流量未到达时，这种区分很重要。`kubectl get ingress` 可以证明 API 已接受该对象，但不能证明控制器已选中它、发布了可用地址，或能够访问后端。应将 Ingress 清单视为请求路径的一部分：客户端 DNS 和网络可达性将请求带到控制器，控制器评估主机和路径，然后选定的后端 Service 将请求路由到就绪的 Pod。

Ingress 面向 HTTP 和 HTTPS 行为，例如主机名、URL 路径和 TLS 终止。如果环境支持相关集成，类型为 `LoadBalancer` 的 Service 会通过外部负载均衡器公开 Service，但它不提供 Ingress 的共享 HTTP 主机和路径规则。NodePort 会在集群节点上公开一个端口。它适用于某些环境和实验，但无法表达虚拟主机路由。应根据应用所需的接口进行选择，而不要只看这两种对象都可能参与外部流量处理。

### 控制器使 API 对象生效

集群必须运行并配置 Ingress 控制器。不同控制器的安装步骤、注解、支持的功能和运行行为各不相同。`ingressClassName` 字段将 Ingress 关联到 IngressClass。该类别标识了预期处理它的控制器实现。应检查集群中可用的类别和控制器说明，不要照搬其他实现的注解。

根据集群配置和控制器行为，缺少类别可能导致 Ingress 无人处理。如果控制器尚未发布地址，或环境中的实现没有按预期填充地址字段，该字段也可能为空。盲目更改后端路径无法解决这两种情况。首先应确认哪个控制器应该处理该对象，以及它是否已观察到该对象。

Kubernetes 文档现建议在新开发中使用 Gateway 取代 Ingress。Ingress 仍是稳定 API，但其 API 已冻结：Kubernetes 计划不再为它添加新功能。如果任务明确要求创建或调试 Ingress 规则，应使用该 API 和已安装的控制器。对于任务范围以外的新平台设计，应单独评估 Gateway 及其实现。

### 主机和路径匹配会选择后端

规则可以指定一个主机和一组 HTTP 路径。主机可让一个公共端点为不同的 DNS 名称路由请求。不带主机的规则可以匹配任何主机名的请求，但具体取决于控制器行为和其他规则。路径可以路由 `/shop` 这样的前缀，也可以路由 `/healthz` 这样的精确路径。每个路径都必须指定 `pathType`。标准值包括 `Exact`、`Prefix` 和 `ImplementationSpecific`，最后一种会将解释方式交给所选控制器。

`Prefix` 匹配基于路径元素。例如，`/shop` 会匹配 `/shop` 和 `/shop/cart`，但不会匹配 `/shopping`。这种区别可以避免常见的意外重叠。`Exact` 会精确匹配路径，包括大小写。不要假定 `Prefix` 支持任意正则表达式行为；控制器专属的路径功能需要单独配置，并且可能使用特定于实现的设置。

规则会根据请求的主机和路径进行评估。如果多个规则都可能匹配，Ingress 文档说明了优先级，而实现本身可能还有需要查阅其文档的细节。对于常规考试任务，应避免有歧义的重叠：明确指定主机和路径条件，并测试所需 URL。匹配 `/` 的路由可能成为范围很广的后备路由，因此应在清单中指定具体应用路径，并确认预期后端收到了每个测试请求。

### 后端指向 Service，而不是 Pod

Ingress 后端会指定一个 Service 及该 Service 暴露的端口，不会直接指向 Pod IP 或容器端口。即使 Pod 被替换或扩缩容，Service 仍提供稳定端点。Service 端口必须存在，其选择器或其他端点机制必须将流量导向预期工作负载。即使 Ingress 正确，只要配对的 Service 没有端点，运行时仍会失败。

按顺序检查请求链：Ingress 后端的 Service 名称和端口、Service 的端口和选择器、EndpointSlice 或端点，然后是 Pod 的就绪状态和应用监听器。这样比根据通用的 404 或 503 响应修改路由更快。控制器生成的默认后端响应通常表示没有规则匹配；若路由已匹配但后端不健康，故障可能出现在请求链的后续环节。具体响应行为取决于控制器，因此如果症状与实现相关，应查看其日志和文档。

### TLS 配置与主机关联

Ingress 可以包含 TLS 配置，其中指定主机和包含证书数据的 Secret。通常，Secret 与 Ingress 位于同一命名空间。TLS 主机应与规则使用的主机相对应，并且控制器必须支持和观察该配置。TLS 通常在 Ingress 控制器处终止，之后到后端的流量可能使用另一种协议和安全设计。不要假设指定 TLS Secret 会自动加密集群内部的每一段通信。

如果应用要求浏览器流量使用 HTTPS，应验证控制器提供的证书，并测试实际 DNS 名称。Secret 存在于命名空间中还不够：Ingress 必须正确引用它，证书必须涵盖请求的名称，并且控制器必须配置为使用它。不要在命令历史和课程示例中保留证书材料。在限时任务中，应重点检查所需的 Secret 引用和规则主机，然后验证控制器报告的状态。

### 将 API 验证与流量验证分开

应用 Ingress 时，Kubernetes 会验证资源结构和准入规则。`kubectl apply` 成功表示 API 服务器接受了资源。控制器会异步协调该资源。应用后检查资源，查看事件，在可用时检查控制器状态和日志，并使用目标 Host 标头发送请求。然后验证是哪个后端响应。这样可以区分语法错误、控制器选择问题、规则不匹配和 Service 端点问题。

## 实际工作方式

零售商的命名空间中已经有 `catalog` 和 `checkout` Service。每个 Service 都暴露端口 80，并选择就绪的 Pod。通过 `kubectl get ingressclass` 已确认已安装控制器的类别为 `public-edge`。创建两个基于主机的前缀路由和一个指向目录服务的根路由。此示例使用稳定的 `networking.k8s.io/v1` API。

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: storefront
  namespace: retail
spec:
  ingressClassName: public-edge
  rules:
  - host: shop.example.test
    http:
      paths:
      - path: /checkout
        pathType: Prefix
        backend:
          service:
            name: checkout
            port:
              number: 80
      - path: /catalog
        pathType: Prefix
        backend:
          service:
            name: catalog
            port:
              number: 80
      - path: /
        pathType: Prefix
        backend:
          service:
            name: catalog
            port:
              number: 80
```

将清单保存为 `storefront.yaml`。应用前检查命名空间和类别，避免拼写错误导致路由创建在错误的位置，或指向不存在的类别。

```bash
kubectl get ingressclass
kubectl get service -n retail
kubectl apply -f storefront.yaml
kubectl get ingress storefront -n retail -o wide
kubectl describe ingress storefront -n retail
```

该清单限定了命名空间，因此明确指定了 `retail` 命名空间。检查 `kubectl get ingressclass` 中是否存在该类别名称。确认两个 Service 名称及其端口 80 都有效。应用后，检查事件；如果实现会报告地址，也要检查控制器发布的地址。

从能够访问控制器的客户端测试路由。如果 DNS 尚未指向控制器地址，curl 可以直接向可访问地址发送 Host 标头。将示例地址替换为环境中的实际地址。

```bash
curl -i -H 'Host: shop.example.test' http://192.0.2.40/catalog
curl -i -H 'Host: shop.example.test' http://192.0.2.40/checkout
curl -i -H 'Host: shop.example.test' http://192.0.2.40/shopping
```

第一个请求应到达 catalog，第二个应到达 checkout；在此示例中，`/shopping` 应遵循指向 catalog 的根路由。路径区别很重要：`/catalog` 是前缀；如果应用需要不同的行为，可以添加匹配范围更具体的路径。应使用应用响应标记或控制器访问日志来证明哪个后端进行了响应，而不要只看 HTTP 状态码。

如果请求到达控制器后返回默认页面，应确认 Host 标头和路径，然后检查运行中的控制器是否处理该 Ingress 类别。如果路由已选中但响应是上游故障，应检查 Service 端点和 Pod 就绪状态。测试范围应保持明确：每条规则发送一个请求，并在有帮助时使用不匹配的主机作为负向对照。

| 暴露方式 | 路由模型 | 典型适用场景 | 主要检查项 |
|---|---|---|---|
| Ingress | 将 HTTP 或 HTTPS 主机和路径规则路由到 Service | 多个 Web 应用共用一个入口点 | 控制器类别和后端 Service |
| LoadBalancer Service | 为一个 Service 提供外部负载均衡器 | 某个 Service 需要独立的外部端点 | 云或平台集成，以及 Service 状态 |
| NodePort Service | 在集群节点上暴露端口 | 将流量路由到节点地址的受控环境 | 节点可达性和分配的 Service 端口 |
| Gateway API | 具有角色分离的侦听器和路由资源 | 需要使用不断演进的路由 API 的新设计 | 已安装的 Gateway 实现和支持的功能 |

:::warning 常见误区
- **假设 Ingress 对象就是代理。** 它只声明路由。应确认控制器已安装并处理其类别。
- **使用错误的类别名称。** 有效对象也可能无人处理。将 `ingressClassName` 与集群的 IngressClass 资源进行比较。
- **将后端指向容器端口。** Ingress 后端指定的是 Service 和 Service 端口。应确认 Service 会将流量映射到工作负载。
- **将 Prefix 当作原始字符串前缀。** 根据基于路径元素的 Prefix 语义，`/shop` 不会匹配 `/shopping`。应明确测试边界路径。
- **只调试清单。** 路由正确时，Service 仍可能没有就绪端点。应沿着请求路径检查 Service 和 Pod。
- **假设 TLS 会保护每一段通信。** Ingress TLS 配置涉及面向控制器的连接。需要时应单独验证后端传输。
:::

:::exam-lens 考试重点
- 识别 Ingress 对象中用于主机、路径、路径类型、类别和 Service 后端的字段。
- 区分 Ingress 路由与 Service 暴露类型。
- 了解资源要影响流量就必须有控制器。
- 将请求的主机和路径匹配到预期后端，包括 Prefix 边界。
- 匹配路由未到达应用时，验证 Service 及其端点。
:::

## 总结

- Ingress 声明外部 HTTP 和 HTTPS 路由规则，控制器负责实现这些规则。
- 如果集群使用控制器类别，应将 `ingressClassName` 设为预期的类别。
- 每个后端都引用 Service 名称和 Service 端口，而不是 Pod 地址。
- `Exact` 和 `Prefix` 定义不同的路径匹配方式；Prefix 根据路径元素进行匹配。
- 成功应用资源只代表 API 验证通过。应通过向控制器发送请求来验证实际行为。
- Ingress 仍是稳定 API，而 Kubernetes 建议在新开发中使用 Gateway。

:::predict 对 `/shopping` 的请求到达 Ingress controller 并返回目录服务响应，而 `/checkout` 返回 controller 默认后端页面。Ingress 配置了 `/checkout` Prefix 路径和目录服务的 `/` 路径。哪些证据最能区分路由规则选择和后端健康问题？

使用配置中的确切 Host header 发送请求，并检查 controller 访问记录或事件中选中的规则。然后检查 checkout Service 和 EndpointSlices。默认页面表示可能没有规则匹配；如果 checkout 路由已匹配但端点不可用，故障就在后端链路的后续环节。
:::
