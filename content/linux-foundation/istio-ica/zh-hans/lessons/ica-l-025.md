---
id: ica-l-025
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-3
lang: zh-hans
title: 使用 TLS 保护 Istio 入口
summary: 使用 TLS 保护 Istio 入口。采用分阶段诊断路径来验证配置意图并确认运行时行为。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/
  title: Secure Gateways
  checked: '2026-12-13'
  expect:
  - Secure Gateways
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security Concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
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
一家区域性薪资服务提供商收到一项安全问题：其公共 API 网关接受 HTTPS 连接，但最近一次证书轮换后，有一个主机名仍在提供旧证书。平台团队必须确定 TLS 在哪里终止、Istio 如何找到密钥对，以及如何证明网关提供的是预期证书，然后才能关闭该问题。
:::

## 需要了解的内容

### 边缘 TLS 和网关

TLS 保护客户端与第一个终止 TLS 会话的端点之间的连接。在 Istio 中，入口网关通常接受外部 HTTPS 连接，根据请求的主机名选择证书，并将请求转发到网格内的服务。`Gateway` 资源描述监听器和 TLS 行为。`VirtualService` 或 Kubernetes `HTTPRoute` 描述已接受的请求将发往何处。这些资源承担不同的职责。仅有有效证书并不会创建应用路由，仅有路由也不会配置 TLS 监听器。

使用 Istio 网络 API 时，HTTPS 服务器使用端口 443、协议 `HTTPS`、主机条目、TLS 模式 `SIMPLE`，以及引用 Kubernetes Secret 的 `credentialName`。Secret 必须位于入口部署所期望的命名空间中，并且网关工作负载必须能够访问它。标准 Kubernetes TLS Secret 包含 `tls.crt` 和 `tls.key`。Istio 的安全网关任务也记录了其他受支持的密钥名称，以及用于双向 TLS 的独立 CA Secret。运维人员应始终遵循所选 Secret 格式，不要凭猜测重命名密钥。

`SIMPLE` 表示网关向客户端提供其服务器证书，但不要求客户端提供证书。边缘双向 TLS 会增加客户端证书验证和受信任客户端 CA。这与网格工作负载双向 TLS 不同，后者保护网格内部代理之间的连接。外部 HTTPS 监听器可以在网关处终止 TLS，而网关到服务这一段连接则可以有自己的网格安全策略。应将每一段连接视为单独的信任决策。

### 主机名、SNI 和证书选择

客户端通常会在 TLS 握手期间通过服务器名称指示（SNI）发送请求的 DNS 名称。网关使用已配置的主机和 SNI 信息来选择适用的服务器配置和证书。因此，向网关 IP 发起测试但未提供预期主机名，可能会使用不同的监听器，或导致握手错误。DNS 解析和 TLS 证书选择相关，但属于不同的检查：DNS 选择地址，SNI 则帮助选择该地址上的 TLS 身份。

证书必须涵盖客户端使用的主机名，客户端也必须信任签发证书链。使用私有测试 CA 进行测试时，必须在客户端中明确将该 CA 设为受信任。禁用证书验证后成功建立连接，几乎不能证明服务器身份正确。在生产检查中应使用正常的证书验证。在受控测试期间，`curl --cacert` 可以提供测试信任根，而无需更改整台机器的信任存储。

### Secret 分发与轮换

网关代理会获取凭据材料，并通过 Secret 发现服务（SDS）将其提供给 Envoy。集群中存在 Kubernetes Secret 只是整个流程的一部分。监听器必须引用正确的凭据名称，网关必须能够访问它，数据密钥必须符合受支持的格式，并且证书必须适用于已配置的主机。网关日志和监听器的活动代理配置有助于区分 Secret 缺失与路由错误。

应将轮换计划为受控变更。更新 Secret 前，确认新证书的主题备用名称、有效期、签发者链以及匹配的私钥。保留明确的回滚路径，并确保私钥不会暴露在工单或 shell 历史记录中。更新后，通过实际的公共监听器测试每个主机，并验证所提供的证书链。Kubernetes 对象创建成功本身并不能证明每个网关代理都已加载新凭据。

### TLS 终止与透传

TLS 终止允许网关在解密后检查 HTTP 层信息，并根据路径或其他 HTTP 属性进行路由。TLS 透传则根据 SNI 转发加密流量，不在网关处终止客户端 TLS 会话。之后由后端负责向客户端提供证书。应根据组织希望将 TLS 信任边界设在何处，以及网关是否需要执行 HTTP 路由来进行选择。如果设计要求后端原样提供自己的证书，就不要配置会终止 TLS 的监听器。

| 设计 | TLS 握手结束于 | 网关能否检查 HTTP 路径 | 证书所有者 |
|---|---|---|---|
| `SIMPLE` 终止 | Istio 入口网关 | 可以，解密后 | 网关 Secret |
| 双向 TLS 终止 | Istio 入口网关，客户端身份验证后 | 可以，解密后 | 网关 Secret 和客户端 CA 信任 |
| SNI 透传 | 后端服务 | 不可以，流量仍为加密状态 | 后端服务 |

## 实际工作方式

团队使用 Istio 网络 API 来实现 `api.example.net`。团队使用获批的证书文件创建命名空间级 TLS Secret，然后将该 Secret 绑定到监听器。HTTP 路由单独配置，以便审查人员能够分别检查 TLS 暴露和应用路由。

```sh
kubectl create -n istio-system secret tls api-edge \
  --key=api.example.net.key \
  --cert=api.example.net.crt
kubectl get secret api-edge -n istio-system
kubectl get pods -n istio-system -l istio=ingressgateway
```

```yaml
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: api-edge
  namespace: istio-system
spec:
  selector:
    istio: ingressgateway
  servers:
  - port:
      number: 443
      name: https-api
      protocol: HTTPS
    tls:
      mode: SIMPLE
      credentialName: api-edge
    hosts:
    - api.example.net
```

关联路由必须指定相同的主机和网关，并将流量导向预期的服务和端口。应用配置前，审查人员会检查命名空间、选择器标签、主机拼写、Secret 名称、证书 SAN 和后端服务端口。应用配置后，运维人员会获取网关地址，并使用正确的 SNI 名称进行测试，同时保留证书验证。

```sh
curl --resolve api.example.net:443:203.0.113.20 \
  --cacert organization-root.crt \
  https://api.example.net/health
kubectl logs -n istio-system deploy/istio-ingressgateway
```

在真实环境中，应使用实际分配的地址，而不是此处显示的文档示例地址。如果证书不正确，应检查网关 Secret 和网关日志中的凭据分发情况。如果证书正确但请求返回路由错误，应检查路由的主机和网关引用，以及目标服务。如果仅在通过 IP 连接时握手失败，应使用预期的 DNS 主机名重新测试，使 SNI 与监听器匹配。

轮换时，应在更新 Secret 前验证替换文件。通过获批的密钥管理流程应用更新，然后测试每个服务主机并检查日志中的分发情况。如果有多个网关副本，应确认通过该服务各个端点观察到的行为一致。仅在文档规定的回滚窗口内保留旧证书，绝不要将其私钥作为诊断证据发布。

```oca-lab
{
  "id": "ica-l-025-gateway-cert-branch",
  "type": "branch",
  "title": "验证入口证书分发",
  "prompt": "根据客户端可见的证据追踪各网关副本上的证书状态。",
  "start": "mapping",
  "nodes": {
    "mapping": {
      "prompt": "地址 203.0.113.20 为 payroll.example.test 提供指纹 A，地址 203.0.113.21 提供指纹 B。被引用的 Secret 中包含预期证书及其匹配的密钥。",
      "choices": [
        {
          "label": "将每个地址对应到网关 Pod，并在更改 Secret 之前比较其提供的指纹、已加载的代理状态和日志。",
          "verdict": "best",
          "outcome": "已将过期状态定位到一个网关实例。",
          "explain": "同一主机名和凭据通过一个地址正常工作，而且 Secret 已正确。逐 Pod 比较可以检查分发情况，同时保留证据。",
          "next": "closeout"
        },
        {
          "label": "再次替换共享 Secret，因为任何不一致都证明其内容有误。",
          "verdict": "avoid",
          "outcome": "正常网关也会再次收到凭据变更。",
          "explain": "一个地址已提供 A。再次轮换共享 Secret 前应检查向提供 B 的代理分发证书的情况。"
        }
      ]
    },
    "closeout": {
      "prompt": "受影响代理完成同步后，两个地址现在都提供指纹 A。工单应记录什么？",
      "choices": [
        {
          "label": "仅根据 Secret 内容和 Pod 的 Ready 状态结束工单。",
          "verdict": "avoid",
          "outcome": "客户端仍可能收到旧证书。",
          "explain": "就绪状态无法证明此主机名实际提供的证书链。请逐个地址检查握手。"
        },
        {
          "label": "在两个地址上重新检查主机名和证书链，记录匹配的指纹和代理状态，并保留回滚引用。",
          "verdict": "best",
          "outcome": "已在每个地址验证客户端可见的行为。",
          "explain": "Secret 内容和就绪状态不能证明监听器实际提供了什么。TLS 握手可以检查实际的外部结果。"
        }
      ]
    }
  },
  "trademark": "Istio 是 Linux Foundation 的商标。OpenCert Academy 与 Linux Foundation 无关联，也未获其认可。"
}
```

:::warning 常见问题
- **将 TLS Secret 当作监听器。** Secret 用于存储凭据材料。Gateway 仍需要配置 TLS 监听器并引用其名称。
- **使用了错误的命名空间。** 确认入口网关期望凭据所在的位置，以及 Secret 的创建位置。
- **只通过 IP 测试。** 提供实际主机名，以便通过 SNI 和证书主机名验证来测试生产路径。
- **禁用证书检查。** 跳过身份验证的握手无法证明客户端信任预期服务器。
- **混淆边缘 TLS 与工作负载双向 TLS。** 分别记录并验证连接的两段。
- **轮换时未检查 SDS 分发。** 确认活动网关已收到凭据，然后测试客户端实际看到的证书。
:::

:::exam-lens 考试重点
- 识别 Gateway 监听器、TLS 模式、主机和凭据引用的作用。
- 区分服务器端 TLS、双向 TLS 和 SNI 透传。
- 从 Secret 内容、命名空间、网关选择和客户端 SNI 追踪证书故障。
- 选择能够检查信任和主机身份，而非仅检查可达性的验证方法。
:::

:::predict 证书轮换后，通过一个网关地址访问 payroll.example.test 会呈现新证书，通过第二个地址则呈现旧证书。Gateway 引用 credentialName payroll-edge。网关命名空间中的 Secret 包含预期证书及匹配的密钥，而且两个 Pod 均为 Ready。最可能的解释是主机名选择、Secret 内容还是逐 Pod 网关分发？重启前应收集哪些证据？
最可能的问题是逐 Pod 网关分发或已加载状态，因为相同主机名和凭据下，一个地址呈现预期证书，另一个却呈现旧证书。将每个地址映射到对应网关 Pod，通过受控握手记录实际呈现证书的指纹，并比较代理状态和日志。确认两个 Pod 选择了相同的 Gateway 和凭据命名空间。Ready 状态不能证明已加载证书是最新的。客户端看到的指纹可以将此情况与共享 Secret 配置错误区分开。
:::

## 总结

- 边缘 TLS 在入口监听器上配置，并使用 Kubernetes Secret 等凭据来源。
- `SIMPLE` 提供网关证书，但不要求客户端提供证书。
- SNI 和主机匹配会影响客户端连接到哪个监听器并获得哪个证书。
- TLS 终止使网关能够执行 HTTP 路由；透传则由后端处理 TLS。
- 每次证书轮换后，都要验证凭据分发情况和客户端可见的身份。
