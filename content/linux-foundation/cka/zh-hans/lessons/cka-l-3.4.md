---
id: cka-l-3.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.4]
lang: zh-hans
title: "Gateway API：超越 Ingress 的 HTTP 路由"
summary: "使用 GatewayClass、Gateway 和 HTTPRoute 资源建模入站流量，包括委派与优先级。"
sources:
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/
    title: "Gateway API"
    checked: 2026-12-23
    expect: ["Cross-Namespace routing"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/
    title: "ReferenceGrant (Gateway API)"
    checked: 2026-12-23
    expect: ["ReferenceGrant"]
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/
    title: "Traffic splitting (Gateway API)"
    checked: 2026-12-23
    expect: ["relative weights"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-spec/
    title: "Gateway API specification"
    checked: 2026-12-23
    expect: ["ResolvedRefs", "RefNotPermitted"]
---

:::brief 与一个应用命名空间共享预发监听器
平台团队在 `edge` 命名空间拥有一个 Gateway。报表团队在 `reports` 命名空间拥有一个 HTTPRoute 和一个 Service。该路由必须接收 `reports.example.com` 下 `/reports` 的请求。平台团队需要阻止其他命名空间的路由挂载到该监听器。请同时验证资源挂载情况以及通过配置地址发出的应用请求。
:::

## 顺着 Gateway API 对象理清所有权

Gateway API 使用扩展资源。使用这些清单前，确认环境已提供 Gateway API 资源并安装了兼容实现。CustomResourceDefinition 只是向 API 添加了类型，真正监听受支持类资源并下发路由数据平面的是 Gateway 控制器。仅安装类型不会有任何实现去调谐路由。请先查阅集群文档记录的类并在选择前检查其状态。

GatewayClass 是集群级资源，通过控制器名称标识实现并可暴露控制器专属配置。命名空间级的 Gateway 引用该类，描述监听器端口、协议、主机名以及允许挂载的路由类型或命名空间。命名空间级的 HTTPRoute 声明父对象以及 HTTP 匹配和转发规则，后端可以是提供应用的普通 Service。这种职责分离使平台团队能够在不授予各应用团队修改监听器权限的情况下委派路由变更。

路由负责人在创建 Route 前应向平台负责人获取 Gateway 命名空间、监听器名称和允许的主机名，这些值是应用接入契约的一部分。平台负责人应确认实现支持在该监听器上使用 HTTPRoute。如果后续新增第二个监听器，应在需要时继续在 `parentRefs` 中显式指定 `sectionName`，这样不仅评审时更清晰，在其他应用正常而某个路由失败时也能快速定位对应的状态项。

集群中可能存在多个 Gateway，先找出具有目标类和监听器的那个 Gateway 的地址和命名空间。共享实现也可能置备多个不同配置的入口，向其他网关地址发起成功请求并不能验证本监听器或路由。请将原始客户端主机名与监听器和 HTTPRoute 的主机名进行核对。

## 跨命名空间挂载到获准监听器

下方清单改写自上游 [Cross-Namespace routing](https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/) 示例，采用显式监听器准入与 HTTPRoute 父引用，并配置了用于本场景的预发 HTTP 监听器。前提是已存在 `edge` 和 `reports` 命名空间、示例 `shared-gateway-class` 以及监听 8080 端口的 Service `reports-api`。在你自己的预发环境中请使用已安装且获准的类。

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: shared-gateway
  namespace: edge
spec:
  gatewayClassName: shared-gateway-class
  listeners:
    - name: reports-http
      protocol: HTTP
      port: 80
      hostname: reports.example.com
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              kubernetes.io/metadata.name: reports
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: reports
  namespace: reports
spec:
  parentRefs:
    - name: shared-gateway
      namespace: edge
      sectionName: reports-http
  hostnames:
    - reports.example.com
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /reports
      backendRefs:
        - name: reports-api
          port: 8080
```

父引用指定了 Gateway 的命名空间和监听器分段名称。监听器侧则独立地仅允许选择器匹配命名空间中的 Route 挂载。两项配置缺一不可：如果负责人改了监听器名称，原来的 `sectionName` 就无法选中它；如果命名空间不在选择器范围内，父引用写得再对也无法挂载。HTTPRoute 和监听器的主机名必须重叠。`/reports` 的 PathPrefix 按路径段匹配 `/reports/health`，但不会匹配 `/reports-extra`。后端端口是 Service 端口，它可能继续转发到不同的应用 `targetPort`。

本 Route 引用的是自身命名空间内的后端。如果团队把 Service 迁移到另一个命名空间，请核实 Service 所在命名空间的 [ReferenceGrant](https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/) 是否授权了该路由类型和源命名空间的引用。监听器准入控制 Route 到 Gateway 的挂载，ReferenceGrant 则控制跨命名空间后端等受支持对象类型的引用。评审时务必分开核查，范围过宽的授权可能允许超出应用需求的引用。

修改匹配条件和修改后端会产生不同的可观察结果。修改后端名称后，匹配请求可能到达另一个健康应用；前缀写错则可能导致无法匹配或被更具体的路由接管。记录请求主机名和路径、所选父对象以及返回的应用身份。如果目标应用需要路径重写，请检查实现的过滤器支持并显式配置。前缀匹配仅决定适用规则，转发前不会自动剥离该前缀。

:::predict Gateway 允许来自 reports 的路由，但 HTTPRoute 选择了旧的监听器名称。你首先应该比较哪些对象字段？
比较 `HTTPRoute.spec.parentRefs[].sectionName` 和目标 Gateway 的 `spec.listeners[].name`。先确认父引用指向正确的 Gateway 名称和命名空间，再检查该 HTTPRoute 对应父级的 `Accepted` 条件。
:::

## 读取状态并发送预期请求

经评审应用到预发环境后，检查 Gateway 的监听器状态以及 HTTPRoute 针对所选父对象的状态，参考 [Gateway API 规范](https://gateway-api.sigs.k8s.io/reference/api-spec/)中的条件，并确认 `observedGeneration` 对应当前资源，避免被变更前的旧成功状态误导。Route 可能已被接受但其规则引用解析失败，因此应同时读取 `Accepted` 和 `ResolvedRefs` 及其原因与消息。Service 不存在与跨命名空间后端缺少授权需要完全不同的修复方式。确认 Gateway 已公布地址且 `Programmed` 条件就绪后，再用实际应用请求验证配置路径确实响应。

```bash
kubectl get gatewayclass shared-gateway-class
kubectl -n edge get gateway shared-gateway -o yaml
kubectl -n reports get httproute reports -o yaml
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
curl --max-time 5 --resolve reports.example.com:80:192.0.2.40 http://reports.example.com/reports/health
```

`curl` 命令中的地址是文档保留地址，请替换为预发监听器实际分配的 IPv4 地址。保留 URL 中的主机名可以验证目标虚拟主机。如果监听器使用 HTTPS，请使用预期主机名和受信任证书进行验证。直接请求后端 Service 成功并不能证明 Gateway 匹配了该路由。记录预期响应及实际处理请求的后端。负例路径 `/reports-extra` 不应命中本规则，不过监听器上可能有其他路由处理它。应根据后端身份判断结果，而不是依赖某个固定的默认状态码。

如果 Gateway 已有地址且 Route 的 Service 引用也已解析，继续检查该 Service 是否真的有合格端点。引用解析只说明引用存在且合法，不能说明后端 Pod 就绪或测试请求必然成功。在改动正常工作的 Gateway 监听器之前，先核对 Service 端口映射和应用就绪状态。

## 基础路由跑通后再规划按权重切流

上游 [Traffic splitting 指南](https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/)在同一条匹配规则下为多个 backendRefs 设置权重。在两个健康 Service 之间设置权重 9 和 1 表示 90% 与 10% 的相对分配。单次请求无法验证分布比例。先确认每个后端均可到达，再在预发环境采集代表性样本，通过应用版本或请求证据核对流量去向。回滚时恢复预期规则，并重新验证最新状态和实际响应。

:::exam-lens 分别验证类、监听器、挂载和后端
确认负责的实现，并检查 HTTPRoute 指名的同一父对象和监听器。状态条件与实际主机名加路径请求各自提供独立证据。
:::
