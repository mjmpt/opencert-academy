---
id: cka-l-3.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.5]
lang: zh-hans
title: "Ingress 控制器与 Ingress 资源"
summary: "使用 Ingress 规则、TLS 和控制器行为路由外部 HTTP 流量，并区分它与 Gateway API 的差异。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/
    title: "Ingress (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Each path in an Ingress", "longest matching path", "tls.crt"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["logical set of endpoints", "targetPort"]
  - url: https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/
    title: "Migrating from Ingress (Gateway API)"
    checked: 2026-12-23
    expect: ["Migrating from Ingress", "HTTPRoute"]
---

:::brief 验证同一个 HTTPS 入口背后的两条路由
报表团队拥有一个仪表板，以及一个专门服务于精确路径 `/reports/status` 的独立服务。两者共用同一个主机名和现有 IngressClass。需要编写可评审的规范，并用原始主机名和路径进行测试。变更工单需要证明控制器正确选中了两个后端，并使用了预期的监听器证书。
:::

## 确认资源、类和控制器

Ingress 用于描述 HTTP 或 HTTPS 路由，它是一个包含主机与路径规则、后端引用及可选 TLS 配置的 API 对象。Ingress 控制器利用自身管理的路由基础设施来实现该配置。选择 `ingressClassName` 之前，先确认环境如何将类关联到控制器；即使清单被 API 接纳，如果没有负责组件它也只是一份静态对象。IngressClass 是集群级资源，Ingress 位于应用命名空间内，通常引用同一命名空间的 Service。

具体实现还决定了地址分配方式及支持的配置项。托管控制器可能调谐外部负载均衡器，集群内控制器则可能上报其前置 Service 的地址。先查明已安装实现指定的入口。如果给应用选错了类，即使另一类的控制器健康，也不能说明本 Ingress 已被调谐。虽然可以配置默认 IngressClass，但显式指定能让本工单中的归属更加清晰。

核实实际部署配置中请求的入口是公网还是私网。路由规则中的 `host` 字段仅筛选发往该主机名的流量，并不会自动创建 DNS 记录、打通网络访问或添加应用认证。变更工单应写明 DNS 更新、证书签发和客户端白名单由谁负责。在测试公网路由前先确认应用负责人已批准该暴露范围。在本预发示例中，即使与生产使用相同主机名模式，也应通过获准客户端和地址进行测试。

Ingress 负责 HTTP 和 HTTPS 路由，Service 则承担暴露传输端点或关联一组 Pod 的职责。在本应用中，Ingress 通过 HTTP 路由规则选择 Service，再由 Service 的引用端口决定通往合格后端的网络路径。读取 Ingress 可获得 Service 名称与端口，读取 Service 和 slice 则能提供实际后端连通性证据。

## 为两个后端编写明确的路径规则

[Kubernetes Ingress 参考](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/#path-types)为每条路径显式指定了 `pathType` 和各自对应的 Service 端口。下方 YAML 将其改写为 `reports` 命名空间中的两个现有 Service 以及已安装的类 `reports-ingress`。两个被引用的 Service 均暴露 80 端口。TLS Secret `reports-edge-tls` 由同一命名空间内获准的证书流程管理，清单中仅包含 Secret 名称。

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: reports
  namespace: reports
spec:
  ingressClassName: reports-ingress
  tls:
    - hosts:
        - reports.example.com
      secretName: reports-edge-tls
  rules:
    - host: reports.example.com
      http:
        paths:
          - path: /reports/status
            pathType: Exact
            backend:
              service:
                name: reports-status
                port:
                  number: 80
          - path: /reports
            pathType: Prefix
            backend:
              service:
                name: reports-dashboard
                port:
                  number: 80
```

Prefix 匹配按斜杠分隔的路径段进行。`/reports` 会匹配 `/reports/` 和 `/reports/daily`，但不会匹配 `/reports-v2`。Exact 匹配是字面量且区分大小写。`/reports/status/` 不符合所写的 Exact 规则，因此仍可能命中仪表板的 Prefix 规则。在单个 Ingress 中若有多条规则适用，最长匹配优先；若匹配路径长度相同，Exact 优先于 Prefix。第三种路径类型 ImplementationSpecific 将匹配语义交由类实现决定。使用显式的标准化类型可以让预期结果更易评审。

核查后端引用时应读取 Service 端口，而不是从 Deployment 直接复制容器端口。如果 Service 暴露 80 并转发到容器 8080，在 Ingress 里填 8080 就会指向另一个端口或不存在的端口。如果选用端口名，应匹配 Service 端口条目上的名称，再顺着 Service 目标追踪到 EndpointSlices 和应用监听器。本工单需要对两个 Service 都做此核查；status 后端使用的端口不会约束 dashboard 后端的目标端口。

| 发往配置主机的请求 | 示例中命中的预期规则 |
|---|---|
| `/reports/status` | Exact 状态规则 |
| `/reports/status/` | 仪表板 Prefix 规则 |
| `/reports/daily` | 仪表板 Prefix 规则 |
| `/reports-v2` | 两条规则都不匹配 |

路径匹配不会自动执行重写。请检查目标应用实际提供的路径。通过控制器注解表达的重写功能属于实现特定行为；若应用需要重写，应依赖受支持且有文档说明的设置。未匹配时的结果可能取决于其他规则和实现的默认后端，因此请在测试主机上验证返回的应用身份或路由结果。

## 从客户端侧检查线上证书与路由

TLS 配置将主机名与包含证书和私钥的 Secret 配对。请在 TLS 配置和 host 规则中使用客户端实际请求的主机名。在共享监听器中，支持 SNI 时 TLS 会使用 Server Name Indication 选择主机。向另一个 HTTPS 主机名发送 HTTP Host 请求头不足以验证正确证书。请从获准客户端在 URL 中带上目标主机名发起测试，并使用环境常规信任库验证信任链和主机名。不要把私钥内容写入工单。

```bash
kubectl get ingressclass reports-ingress
kubectl -n reports describe ingress reports
kubectl -n reports get service reports-status reports-dashboard
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/daily
```

请将文档保留地址替换为实际分配的预发地址。DNS 覆盖允许在切换 DNS 前用预期主机名测试已知端点，发布后也应走常规 DNS 路径验证。如果主机解析到正确地址但 TLS 握手失败，排查监听器证书和信任路径。如果 TLS 成功但状态路由到达了仪表板，排查主机名、路径及控制器实际生效的配置。如果仅一个后端报错，检查该后端的 Service 和 slice 并与获准的内部健康请求对比。Ingress 被接纳并不能证明后端应用已启动，也不能证明公布地址对预期客户端可达。

保存准确的请求路径、HTTP 状态码以及能区分两个后端的响应细节。如果测试客户端自动跟随重定向，可能会掩盖最初返回响应的规则，因此当应用或控制器配置了重定向时应单独查看首次响应，再通过获准路径继续预期客户端流程。

## 在迁移过程中保持行为可衡量

[Gateway API 迁移指南](https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/)解释了从 Ingress 路由到 Gateway 与 HTTPRoute 的映射。在更换实现前先记录主机、路径、TLS 预期、后端端口以及控制器专属选项。替代路由应有意识地保留每项必要行为。将原始测试路径加上未匹配路径作为迁移前后的对比检查。在工单中附上当前 IngressClass 和应用归属，方便平台团队判断由哪个控制器负责服务各个端点。

:::exam-lens 验证类、请求主机、路径类型和后端端口
区分控制器的入口与规则背后的 Service。控制器调谐 Ingress 后，针对所选主机验证预期的用户请求与证书。
:::
