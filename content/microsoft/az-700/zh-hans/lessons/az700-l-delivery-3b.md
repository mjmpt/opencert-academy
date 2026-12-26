---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: zh-hans
title: 通过专用链接保护 Front Door 源站
summary: 使用 Front Door Premium 专用链接连接受支持的源站，完成审批，验证 TLS 和运行状况，并防止绕过直接访问源站。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
安全团队仅在 Web 应用没有公共入口路径时，才批准将 Front Door 用于客户门户。当前 App Service 主机名接受直接请求，这会让调用方绕过 Front Door 策略。团队已选用 Front Door Premium，并要求你通过专用链接连接源站，然后证明专用连接已获批准，且无法通过公共主机名绕过边缘节点。
:::

## 需要了解的内容

### 专用源站会改变信任边界

公共 Front Door 终结点和专用源站服务于连接的不同两端。客户端仍通过公共边缘节点访问 Front Door。Front Door Premium 通过 Azure Private Link 与受支持的源站建立专用连接。Front Door 路径要正常工作，源站不必接受任意公共应用流量。这样可以缩小暴露的攻击面，并让源站流量保留在 Microsoft 骨干网上，但不能替代应用身份验证或授权。

源站集成采用提供方与使用方工作流。Front Door 会为源站请求专用链接连接。目标资源会收到专用终结点连接请求，该请求必须达到已批准状态。在审批和预配完成之前，即使配置文件和路由配置看似正确，路由仍可能报告源站错误。审批是一项明确的安全决策。服务所有者应在接受意外请求前，核实请求配置文件和资源。

专用链接支持情况取决于源站类型和区域可用性。源站组配置会标明受支持集成所需的专用链接位置和目标资源详细信息。不要照搬无关资源类型的配置。请根据当前 Front Door 文档，确认具体的 App Service、Storage 或其他受支持目标，以及相关区域限制。连接到不同场景中服务的专用终结点，并不自动等同于 Front Door 托管的源站连接。

### 有意配置源站

Front Door 源站具有后端主机名和源站主机标头。主机名用于确定 Front Door 在何处建立连接。主机标头则告知应用应由哪个站点或租户处理请求。TLS 主题名称验证会检查源站证书是否与预期主机匹配。这些值通常相同，但自定义应用路由可能要求使用不同的主机标头。请在变更计划中记录这两个值，并与应用所有者一起测试。

为源站启用专用链接时，请选择受支持的目标和区域，保存配置，然后等待目标上出现相应的连接请求。拥有所需资源权限的管理员会审核并批准该请求。随后 Front Door 会预配托管的专用路径。此流程是异步的。保存源站配置并不能证明连接已获批准，连接获批也不能证明应用响应正常。

源站运行状况探测必须通过已配置的源站路径到达后端。如果探测使用应用拒绝的主机标头或路径，源站可能会被标记为运行状况不佳。相反，默认页的通用响应也可能造成假阳性。请创建一个就绪路径，只有实例能够处理预期工作负载时才返回明确的成功状态。如果应用依赖区域性资源，除非这正是预期的故障转移信号，否则不要让单个区域资源故障导致所有源站都被标记为运行状况不佳。

### 防止绕过

专用链接保护 Front Door 到源站的路径，但源站的公共网络访问设置仍是设计的一部分。对于 App Service 源站，请配置其访问限制或受支持的网络控制，确保调用方无法通过公共应用主机名另辟路径。请从不经过 Front Door 的网络发起请求来验证。预期结果应符合策略，通常是拒绝直接连接。不要在 Front Door 托管连接获批前，通过禁用所有源站访问来测试，因为这可能在设置期间造成假故障。

明确 DNS 的职责。客户主机名的公共 DNS 指向 Front Door。即使应用访问受到限制，App Service 主机名仍可能通过公共 DNS 解析。名称解析不代表已获准访问。安全验证必须同时测试解析和连接尝试。对于专用源站，请通过客户主机名验证 Front Door 运行状况和应用行为，然后从外部客户端测试直接访问源站。

采用分阶段推出方式。在非生产环境中创建 Front Door 配置文件和源站，发起并批准连接，验证源站运行状况，并测试公共路由。然后实施源站限制，再重复正向和负向测试。生产切换期间，监视连接审批、运行状况、TLS 状态和应用日志。准备回滚计划，以便恢复之前的路由或源站策略，同时避免让公共源站长期处于宽泛开放状态。

### 比较源站保护选项

| 要求 | 选项 | 实现效果 |
| --- | --- | --- |
| 源站可以保持公共访问，但只应接受 Front Door 流量 | 受支持的源站限制控制 | 使用文档说明的 Front Door 方法筛选直接请求 |
| 源站需要通过 Front Door 建立专用网络连接 | Premium 专用链接源站 | 为受支持的源站类型使用已批准的专用连接 |
| 后端 TLS 必须验证服务身份 | HTTPS 源站协议和证书验证 | 保护并验证源站连接段 |
| 应用有多个区域 | 使用探测和优先级或权重的源站组 | 控制健康状态资格、流量分配或故障转移 |
| 应用必须拒绝直接请求 | 源站网络访问控制加负向测试 | 防止通过公共主机名绕过预期入口 |

## 实际工作方式

一张变更工单涉及 West Europe 区域中的 `app-prod`。该应用通过 Front Door 提供 `portal.contoso.example` 服务。由于安全要求指定使用专用源站访问，因此 Front Door 配置文件采用 Premium。工程师创建源站组，并根据文档使用专用链接目标和受支持的专用链接区域配置 App Service 源站。工程师启用到后端的 HTTPS，并记录应用使用的源站主机标头。

配置文件所有者保存源站。App Service 所有者在目标资源中检查待处理的专用终结点连接，并确认请求对应已批准的 Front Door 配置文件和环境。所有者批准请求。网络工程师等待连接和源站预配状态稳定，然后检查源站组的运行状况。如果运行状况检查失败，工程师会对比已配置的探测协议、路径、主机标头和响应，并通过直接应用就绪测试进行核对。他们不会把放宽访问限制作为首要故障排除步骤。

接下来，工程师配置客户路由并关联已验证的自定义域。公共 DNS 记录将客户流量指向 Front Door。客户端到 Front Door 以及 Front Door 到源站都必须使用 HTTPS。工程师测试正常路径，并从受控外部网络有意尝试直接访问源站。直接请求必须被拒绝，而 Front Door 请求应返回预期页面，并在应用日志中记录转发的请求。

简短的请求矩阵有助于避免验收结果含糊不清：

```text
测试 1：https://portal.contoso.example/ 通过 Front Door -> 预期 200
测试 2：从外部客户端访问 App Service 公共主机名 -> 预期遭到拒绝
测试 3：Front Door 源站运行状况探测 -> 预期运行正常
测试 4：向客户主机名发送 HTTP 请求 -> 预期重定向到 HTTPS
```

测试报告包含时间戳、源网络、主机名、状态和 Front Door 运行状况。如果带品牌标识的错误页掩盖了源站故障，仅凭状态代码不足以判断。请对比响应标头和应用日志。如果测试 1 失败且测试 3 的运行状况不佳，请排查源站连接、审批、探测设置和 TLS。如果测试 3 运行状况正常，但测试 1 返回错误站点，请排查主机标头和路由域关联。如果测试 2 意外成功，则说明源站限制不完整，即使主要客户路径正常工作也是如此。

发生中断时，应先检查连接是否仍处于已批准和已预配状态，再考虑重新创建资源。重新创建源站可能会生成不同的待处理连接，并留下过期审批记录。请在变更记录中保留已批准的源站标识，并使用服务的连接状态作为证据。除非响应计划要求，否则不要在事件响应期间删除正常运行的连接。

:::predict Front Door Private Link 连接已获批准，源站探测正常，但从外部访问 App Service 公共主机名时仍会返回应用页面。源站是否按预期受到保护？
不能。Front Door 路径正常并不能证明直接访问源站已被阻止。检查 App Service 访问限制或受支持的网络控制，然后分别通过客户主机名发送成功请求，并从外部网络发送应被拒绝的请求。保存两项结果，并记录来源、时间、主机名和源站健康状态。继续启用应用身份验证，因为源站的专用路径不负责用户授权。
:::

:::warning 常见问题
- 认为保存 Front Door 源站配置就表示已连接。请等待目标连接获批并完成预配。
- 将专用链接视为应用防火墙。请继续使用应用身份和授权控制。
- 专用路由正常工作后，仍保留公共源站路径。请从 Front Door 路径之外测试直接访问。
- 混淆源站主机名、证书名称和 HTTP 主机标头。请分别验证 TLS 和应用路由。
- 选择应用未通过实际主机标头提供服务的运行状况路径。请按已配置的方式测试探测请求。
- 未检查当前支持情况就使用某个区域或源站类型。请在变更窗口前确认文档所述的集成方式。
:::

:::exam-lens 考试重点
- 识别 Front Door Premium 是受支持的专用链接源站场景所需的层级。
- 梳理专用源站的异步请求、审批和预配流程。
- 区分源站主机名、主机标头、探测行为和 TLS 证书验证。
- 在保留 Front Door 路径的同时，保护源站免遭直接绕过。
- 通过检查连接审批、运行状况探测、路由关联和后端 TLS 来诊断运行状况不佳的源站。
:::

## 总结

- Front Door 专用链接为边缘节点到受支持源站提供专用路径。
- 目标资源必须先批准连接，路由才能依赖该连接。
- 专用连接不能替代应用身份验证或源站访问限制。
- 分别验证源站主机名、主机标头、探测和 TLS 设置。
- 测试预期的 Front Door 路由，以及未经授权的直接源站请求。
