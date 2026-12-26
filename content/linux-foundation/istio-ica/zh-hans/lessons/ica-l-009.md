---
id: ica-l-009
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-1
lang: zh-hans
title: 通过入口网关发布网格服务
summary: 通过 Istio 入口网关将公共主机名路由到内部 Kubernetes 服务。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/ingress-control/
  title: Istio Ingress Gateways
  checked: '2026-12-13'
  expect:
  - Istio ingress gateways
  - Gateway configuration
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/
  title: Secure Ingress Gateway
  checked: '2026-12-13'
  expect:
  - Secure Gateways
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
一家区域性医疗服务公司将其预约 API 迁移到 Kubernetes。应用团队可以从测试 Pod 访问 `appointments` 服务，但外部客户端收到的负载均衡器响应中没有应用路由。变更工单要求通过 HTTPS 让 `api.example.test` 访问该服务，同时在网络暴露和应用路由之间保持清晰的边界。
:::

## 需要了解的内容

### 网关和路由各自承担不同职责

Istio 入口网关是位于网格边缘的代理。其 Kubernetes 工作负载和服务提供了外部流量进入的入口点。`Gateway` 资源用于配置监听器，包括接受的主机、端口和传输安全模式。`VirtualService` 描述匹配的请求如何继续转发。在常见的 HTTP 场景中，它会匹配主机和可选的 URI，然后指定 Kubernetes 服务目的地和端口。应将这些对象作为一对来处理：没有路由的监听器可以接受连接，却无法选择预期的后端；未关联到适用网关的路由本身不会创建公共可达性。

Istio 配置文件或平台团队可能已经安装了网关部署和服务。安装 Istio 与配置应用路由是不同的工作。在创建资源之前，先检查集群中是否存在入口网关服务，并了解平台公开的外部地址或 DNS 名称。示例中常见名称 `istio-ingressgateway`，但不应假设每个安装都使用此名称。云负载均衡器、本地地址、防火墙和 DNS 记录都位于路由配置之外，必须将流量指向实际的网关服务。

### 主机匹配是一项运维约定

主机值会在网关监听器和路由之间进行匹配。网关可以接受诸如 `api.example.test` 这样的主机名；随后 VirtualService 可以绑定该主机名，并通过命名空间和名称引用网关。主机名不一致时，问题常常看起来像网络故障，因为 TCP 连接成功了，但 Envoy 返回默认响应。在探测请求中包含 Host 标头，并确认 DNS 记录解析到网关地址。在更改 DNS 之前进行 HTTP 路由测试时，可以使用 `curl` 显式提供预期的 `Host` 标头。

路由目的地是服务名称，而不是 Pod 地址。Kubernetes 服务发现为代理提供稳定的目标，即使 Pod 在扩缩容和部署期间发生变化。若路由位于另一个命名空间，或显式限定范围便于审核，请使用服务的完全限定名称。选择 Kubernetes 中声明的服务端口，而不是容器中无关的目标端口。服务端口是路由应使用的稳定接口。

### TLS 终止应位于明确的边界

要在网关处终止 HTTPS，请配置 TLS 监听器，并引用网关所在命名空间中包含证书和密钥的 Kubernetes Secret。监听器的凭据名称必须与 Secret 名称匹配。随后，路由处理解密后的 HTTP 请求。此设计可集中管理边缘证书，并支持解密后的 HTTP 路径路由。如果策略要求流量在到达工作负载之前始终加密，还应有意配置上游连接和工作负载策略。边缘 TLS 本身无法证明集群内部的每一跳都已加密。

证书必须涵盖客户端使用的主机名。即使 Secret 格式有效，如果证书对应的是其他名称，客户端仍会报错。证书轮换是一项运维变更：准备替换证书，确认预期的 Secret 命名空间和名称，并在更新后观察网关配置。不要在课程、工单或源代码仓库中放置私钥材料。请遵循平台的密钥处理流程。

### Gateway API 和 Istio API

Istio 支持其自身的 `Gateway` 和 `VirtualService` API，也支持 Kubernetes Gateway API。应使用哪种接口取决于已安装的控制器、团队约定和所需路由功能。在不了解优先级和所有权的情况下，不要为同一主机定义相互竞争的路由。组织可以为应用团队统一采用一种 API，同时由平台团队管理网关基础设施。重要的运维分工仍然是：监听器控制流量如何进入；路由控制匹配的流量去往何处。

| 配置 | 主要职责 | 通常的负责人 |
|---|---|---|
| 网关工作负载和 Service | 提供边缘代理和可访问地址 | 平台团队 |
| Istio Gateway 资源 | 配置监听器、主机、端口和 TLS 模式 | 平台或网络团队 |
| VirtualService | 匹配主机或 URI 并选择后端 | 应用团队 |
| DNS 和外部防火墙 | 将客户端数据包送达网关 | 网络团队 |

## 实际工作方式

假设入口网关已在 `istio-system` 中运行，应用服务在 `appointments` 中运行，并且 TLS Secret `api-example-test-credential` 已存在于网关命名空间中。首先检查网关服务及其外部地址。具体地址字段取决于 Kubernetes 环境，因此在修改公共 DNS 之前，先确认 Service 是否具有外部 IP 或主机名。

创建 HTTPS 监听器和 HTTP 路由。以下对象特意使用完全限定的服务名称，以明确指定跨命名空间的目的地。

```yaml
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: appointments-edge
  namespace: istio-system
spec:
  selector:
    istio: ingressgateway
  servers:
  - port:
      number: 443
      name: https
      protocol: HTTPS
    hosts:
    - api.example.test
    tls:
      mode: SIMPLE
      credentialName: api-example-test-credential
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: appointments-api
  namespace: appointments
spec:
  hosts:
  - api.example.test
  gateways:
  - istio-system/appointments-edge
  http:
  - match:
    - uri:
        prefix: /v1
    route:
    - destination:
        host: appointments.appointments.svc.cluster.local
        port:
          number: 8080
```

使用团队的部署工作流应用清单，然后检查这两个资源。确认 Gateway 上的选择器与预期入口网关 Pod 的标签匹配。如果它没有选择到任何 Pod，Istio 就无法在预期位置配置监听器。确认 VirtualService 在 `istio-system` 中列出了 Gateway，因为路由资源位于另一个命名空间。检查 `appointments` Service，并确认其公开了端口 8080。Kubernetes 可以接受路由，但该路由仍可能引用不可用或名称错误的服务。

分层测试。首先解析外部 DNS 名称并连接到网关地址。然后发送请求，其主机为 `api.example.test`，路径以 `/v1` 开头。确认应用响应；如果失败，则检查网关访问日志或代理配置。如果 DNS 尚未就绪，请在测试时使用可将主机映射到网关地址的客户端选项，同时保留 TLS 主机名验证。不要将禁用证书验证作为常规测试，因为这会掩盖证书名称和信任问题。

如果负载均衡器运行正常，但应用未收到流量，请检查路由的主机和网关绑定，然后检查后端服务端点。如果浏览器报告证书错误，请在更改 VirtualService 之前检查证书 SAN 和凭据引用。如果出现未知路由响应，请将请求的主机和路径与监听器及路由的匹配条件进行比较。这些检查可以隔离不同层，而不是同时更改 DNS、TLS 和服务路由。

```oca-lab
{
  "id": "ica-l-009-decision-lab",
  "title": "追踪并验证服务变更",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "外部请求已到达 gateway，证书有效，但应用路由不存在。应检查什么？",
      "choices": [
        {
          "label": "比较主机、listener、gateway 绑定、路径和目标。",
          "verdict": "best",
          "next": "second",
          "outcome": "可定位缺失的网关绑定。",
          "explain": "可达性和 TLS 已确认，问题很可能在路由附加或匹配。"
        },
        {
          "label": "更改 DNS 并替换有效证书。",
          "verdict": "avoid",
          "outcome": "该路径仍无法匹配路由。",
          "explain": "DNS 和证书变更无法修复路由绑定。"
        }
      ]
    },
    "second": {
      "prompt": "VirtualService 引用了未带命名空间的 gateway，且匹配 /v2。应采取什么针对性修复？",
      "choices": [
        {
          "label": "增加副本，但不修复绑定或路径。",
          "verdict": "avoid",
          "outcome": "更多 Pod 等待无法到达的流量。",
          "explain": "路径匹配后请求才能到达副本。"
        },
        {
          "label": "绑定到 istio-system/appointments-edge，并添加指向正确 Service 端口的预期 /v1 匹配。",
          "verdict": "best",
          "outcome": "网关现在可以转发目标路径的请求。",
          "explain": "绑定使路由关联到监听器。重放该路径的请求，检查目标。"
        }
      ]
    }
  }
}
```

:::predict 负载均衡器在 443 上接受 TCP 连接，并提供对 api.example.test 有效的证书，但带有该 Host 标头且访问 /v1/appointments 的请求返回网关默认响应；appointments Service 在 8080 端口上有就绪端点。应首先检查哪些配置证据？
确认 HTTPS Gateway listener 接受 api.example.test，VirtualService 主机名完全匹配，其 gateways 字段指定 istio-system/appointments-edge，并且 /v1 路由指向 appointments.appointments.svc.cluster.local 的 Service 端口 8080。现有证据已支持网络可达、证书选择和后端端点健康。更可能的问题是 listener 与路由的绑定或匹配，因此更改 DNS 或替换证书无法解决问题。
:::

:::warning 常见陷阱
- **只创建 VirtualService。** 它不会创建外部可访问的代理。确认网关工作负载、服务和监听器都已存在。
- **使用不匹配的主机名。** 使 DNS、监听器主机、路由主机和证书名称保持一致。
- **选择了错误的网关 Pod。** 选择 Gateway 选择器之前，先检查实际标签。
- **路由到 Pod IP。** 使用 Kubernetes Service，使端点变化对客户端保持透明。
- **用容器端口代替 Service 端口。** 查看 Service 清单，并将路由指向其中声明的服务端口。
- **假设边缘 TLS 覆盖内部链路。** 如有要求，应单独评估并配置网格内连接。
:::

:::exam-lens 考试重点
- 区分网关监听器与用于选择后端的路由。
- 沿着 DNS 和负载均衡器、监听器到服务目的地的路径追踪公共可达性。
- 将主机不匹配问题与后端端点问题分开诊断。
- 确认 TLS 终止所需的命名空间和证书凭据。
:::

## 总结

- 入口网关提供边缘代理；Gateway 用于配置其监听器。
- VirtualService 绑定主机和网关，然后将请求路由到 Kubernetes Service。
- DNS 和外部网络控制必须能够访问网关的实际地址。
- HTTPS 终止需要匹配的主机和可用的证书凭据。
- 将监听器、路由、服务和端点作为不同层分别测试。
