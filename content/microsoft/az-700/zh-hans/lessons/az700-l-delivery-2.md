---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: zh-hans
title: 构建 Application Gateway 侦听器、池、探测和路由规则
summary: 通过基本规则或基于路径的规则，将面向客户端的侦听器连接到 HTTP 设置和运行正常的后端池，并周密设计扩展与探测。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
一家区域保险门户正将客户网站和理赔 API 迁移到同一个 Application Gateway 后方。公共主机名应提供网站服务，`/claims/*` 应转发到单独的 API 池，而运行异常的实例必须停止接收新请求。容量评审还要求确定应手动设置固定实例数，还是让网关随着理赔流量变化自动缩放。
:::

## 需要了解的内容

### Application Gateway 是感知 HTTP 的入口

Application Gateway 在应用层处理 HTTP 和 HTTPS 流量。它在前端 IP 和侦听器上接受客户端连接，评估请求路由规则，并使用后端设置将请求转发到后端池。它可以仅根据侦听器选择池，也可以在基于路径的路由中，根据请求 URL 路径选择池。与 Azure Load Balancer 不同，网关能够识别 HTTP 主机和路径信息。它属于区域级服务，因此全球多区域架构需要额外的全局路由层。

请求路径可以描述为：客户端、前端 IP、侦听器、路由规则、后端池、后端设置和后端服务器。运行状况探测决定哪些服务器符合接收流量的条件。任何环节不匹配都可能表现为通用网关错误。例如，侦听器可能接受预期的主机名，而后端设置发送了不同的主机标头，导致应用拒绝请求。应逐个诊断每一跳，而不是盲目更改后端池。

### 侦听器和规则

侦听器绑定前端 IP、端口、协议，以及在基于主机的侦听器中使用的主机名。基本侦听器接受流量，但不匹配特定主机名。多站点侦听器支持在共享前端地址和端口上承载基于主机的站点。HTTPS 侦听器还会绑定用于 TLS 终止的证书。确保 DNS 将预期主机名解析到网关前端，并且证书名称涵盖客户端提供的主机名。

基本路由规则会将与其侦听器关联的所有请求发送到一个后端池。基于路径的规则会将 URL 路径模式映射到不同的池，例如将 `/claims/*` 映射到 API，将 `/` 映射到 Web 层。路径匹配依据 URL 路径，而不是查询参数。应规划规则优先级和侦听器匹配，避免宽泛的侦听器或路径捕获原本应由更具体路由处理的流量。重定向和重写是单独的操作，需要各自配置。

### 后端池、设置和探测

后端池用于指定目标，例如虚拟机、规模集或受支持的服务终结点。后端设置描述 Application Gateway 如何连接这些目标，包括协议、端口、基于 Cookie 的会话关联行为、连接排空、请求超时和主机名行为。后端在传输层可能运行正常，但应用仍会返回错误，因此如果默认检查无法反映就绪状态，应使用自定义探测。

默认探测使用与后端设置关联的端口和预设行为。自定义探测允许指定协议、路径、主机、间隔、超时、不正常阈值和接受的状态范围。探测路径应返回能够表明服务器已准备好处理所路由工作负载的响应。如果应用承载多个站点，应设置探测主机，以便由预期站点响应。Application Gateway 会停止向其判定为运行异常的服务器发送流量，并在探测再次确认其运行正常后恢复发送。

### 容量选择

手动容量使用选定的实例数。这种方式提供固定且经过规划的资源规模，但团队必须估算峰值需求，并在流量增长前进行扩展。自动缩放会在配置的最小值和最大值之间调整实例容量。它能减少对每次流量激增进行预测的需求，但子网仍需有足够的地址容量，而且扩展需要时间。必须一并检查可用区支持、区域可用性、网关 SKU 和容量设置。自动缩放不能取代容量规划或后端扩展。

| 设计选项 | 适用情况 | 运维注意事项 |
| --- | --- | --- |
| 基本侦听器和规则 | 单个站点和单种后端行为 | 所有请求都使用关联的池和设置 |
| 多站点侦听器 | 多个主机名共享一个前端 | 主机匹配和证书名称必须一致 |
| 基于路径的路由 | 一个主机名承载多个应用层 | 路径模式不得意外重叠 |
| 默认探测 | 后端使用预期的默认响应 | 可能无法反映应用就绪状态 |
| 自定义探测 | 需要控制主机、路径或响应行为 | 网络规则必须允许探测流量 |
| 手动容量 | 需求稳定且容量经过明确规划 | 运维人员负责扩展变更和余量 |
| 自动缩放 | 需求变化且需要有界弹性 | 子网空间和缩放限制仍会约束增长 |

## 实际工作方式

门户使用 `portal.fabrikam.example` 提供客户网站，使用 `api.fabrikam.example` 提供理赔服务。两个主机名都解析到公共前端，但由于证书和请求行为不同，团队选择基于主机的侦听器。门户侦听器将 `/claims/*` 路由到 `pool-claims`，其他门户路径则路由到 `pool-web`。API 主机名使用单独的侦听器和基本规则路由到 `pool-claims`。

理赔服务通过 HTTPS 443 侦听，并要求保留原始主机名。后端设置使用 HTTPS，并配置正确的主机行为。团队安装后端所需的证书链，并验证网关能够解析池目标。自定义探测会使用理赔主机名请求 `/ready`。它只接受服务文档规定的运行正常状态范围，且后端子网规则允许来自 Application Gateway 子网的流量。

配置模型如下：

```text
前端：      公共 IP，TCP 443
侦听器：    HTTPS，主机 api.fabrikam.example，证书 api-cert
规则：      basic，侦听器 api-listener
后端池：    pool-claims，claims 服务实例
后端：      HTTPS 443，主机 api.fabrikam.example
探测：      HTTPS /ready，主机 api.fabrikam.example
```

这是用于评审的示意图，并非可部署的 CLI 命令记录。在更改线上网关之前，工程师会在门户或部署模板中确认侦听器主机名、前端端口、证书绑定、后端协议、探测主机和池成员。随后从外部客户端进行测试，并在网关的监控视图中检查后端运行状况。TLS 握手失败通常指向侦听器证书或协议配置问题。如果侦听器正常而所有后端都显示运行异常，则问题可能出在探测路径、主机、端口、证书、名称解析或网络访问。

Web 层在工作日的需求可预测，而重大天气事件后理赔流量会急剧上升。团队在评审后选择了限定最小值和最大值的自动缩放，而不是根据平均流量分配固定实例数。他们为网关最大规模预留子网容量，并确认后端能够以相匹配的速率扩展。负载测试会验证完整路由，并记录延迟、运行正常的后端数量和缩放行为。

部署时，团队会并行添加新的侦听器和规则，同时保留现有路由。新主机名通过证书和运行状况检查后，团队会在获批的维护窗口内更改 DNS。回滚时，将 DNS 恢复到现有终结点，并且只有在检查连接和日志之后才移除新规则。切换期间应避免更改新旧规则共用的后端设置，因为这可能同时影响两条路径。

:::predict 新的 `api.fabrikam.example` 侦听器拥有有效证书并可接受外部 HTTPS 连接，但 claims 后端被标记为不健康，尽管其虚拟机正在运行。在扩展网关之前，工程师应比较哪些设置？
比较后端设置和自定义探测中的协议、端口、主机名、路径及预期响应，然后确认 Application Gateway 子网能够解析名称并访问网络。后端使用 HTTPS 443 侦听，且要求 API 主机名，因此探测若使用默认主机或无关的根路径，即使进程正在运行也可能失败。检查后端证书、服务在 `/ready` 路径上的响应，以及允许探测流量通过的子网规则。扩展只能增加网关容量，无法修复主机名、证书或就绪检查不匹配的问题。修正具体的不匹配项后，验证后端运行状况，并通过侦听器发送真实请求，然后再调整容量限制。
:::

:::warning 常见问题
- 需求取决于 HTTP 主机或 URL 路径，却使用 Load Balancer。
- 创建侦听器时未确认 DNS 和证书主机名相匹配。
- 因为 VM 正在运行，就假设后端池成员运行正常。
- 后端需要主机标头或就绪路径，却仍探测根页面。
- 允许宽泛的路径模式遮蔽更具体的应用路由。
- 启用自动缩放，却没有足够的子网地址空间或后端容量。
:::

:::exam-lens 考试重点
- 梳理前端、侦听器、路由规则、后端设置、池和探测之间的关系。
- 选择基本或多站点侦听器，以及基本或基于路径的路由。
- 通过检查探测协议、主机、端口、路径和网络访问，诊断运行异常的后端。
- 在容量和子网限制下比较手动实例数与自动缩放。
- 区分区域级 Application Gateway 职责与全局流量选择。
:::

## 总结

- Application Gateway 使用侦听器和路由规则路由 HTTP 和 HTTPS 请求。
- 侦听器匹配前端流量，规则则选择后端行为。
- 基于路径的规则按 URL 路径选择池，而不是按查询字符串选择。
- 后端设置和探测必须反映应用的实际响应方式。
- 手动容量和自动缩放都需要规划余量和子网容量。
- 按组件逐一排查请求链。
