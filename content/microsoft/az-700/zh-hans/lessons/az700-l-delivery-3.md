---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: zh-hans
title: 配置 Front Door 路由、源站、TLS、缓存和规则
summary: 从终结点和域名开始，经过路由和源站组构建 Front Door 请求路径，然后应用 TLS、缓存、加速和 URL 规则。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
一家区域性媒体公司正将其客户门户迁移到 Azure Front Door 后面。变更工单要求配置一个全局主机名、位于不同区域的两个 Web 源站、供客户使用的 HTTPS，以及从旧主机名进行重定向。发布经理还希望静态资源缓存在靠近用户的位置，同时 API 调用仍能到达应用程序。你必须从终结点经过路由到源站组构建请求路径，然后设置 TLS 和规则，避免混淆边缘行为与应用程序行为。
:::

## 需要了解的内容

### Front Door 在请求路径中的位置

Azure Front Door 是 HTTP 层的全局应用程序交付服务。客户端解析 Front Door 终结点，并连接到一个边缘接入点。Front Door 根据配置的域名、路由、规则和源站配置评估请求；如果请求没有由缓存提供服务，就会将其转发到源站。用户看到的是公共主机名。后端看到的是经 Front Door 服务转发的请求。这与区域性第 4 层负载均衡器不同，后者分配 TCP 或 UDP 流量，不会评估 URL 路径或 HTTP 主机名。

将配置视为一条链。终结点为部署提供一个可从全球访问的名称。自定义域名允许服务响应组织控制的主机名。路由将一个或多个域名和路径模式绑定到源站组，并定义协议、转发和缓存行为。规则集可以在路由行为之前或过程中更改选定的请求。源站是实际的后端地址。源站组汇集源站并控制基于运行状况的选择。任何一环缺失，都可能导致无法通过预期主机名访问健康的后端。

Front Door 不是应用程序服务器。它不会修复应用程序响应，不会凭空让专用后端变为公共后端，也不会让有状态服务变为无状态服务。身份验证、授权、会话设计和正确的响应代码仍由应用程序负责。Front Door 可以改善入口、全球分发、加速和边缘策略。在绘制架构和调试失败请求时，请将这些职责分开。

### 根据所需功能选择层级

学习指南要求你根据需求选择层级。比较所需功能，而不要凭习惯选择。Standard 适用于常见的内容交付和应用程序加速需求。Premium 增加了安全和专用连接功能，其中包括在受支持的情况下通过 Private Link 访问源站。当源站不得接受直接公共入口，且请求路径必须使用托管专用连接时，Premium 层级就很重要。承诺提供特定的专用源站组合之前，请确认源站类型和区域是否支持。

层级选择影响的不只是价格。它决定哪些功能可以配置，以及可以实施哪些安全边界。可以使用受支持的源站保护控制，将公共源站限制为仅接受 Front Door 流量，但这并不等同于专用终结点。Private Link 为受支持的源站提供专用网络路径。如果策略要求服务不能暴露于公共网络，请记录这一确切要求，并选择受支持的 Premium 设计。如果源站已经位于内部负载均衡器后面或受支持的平台服务中，请先验证具体的源站集成，再构建路由。

### 源站和源站组

源站是 Front Door 联系的目标。根据受支持的源站类型，它可以是应用程序服务、存储终结点或其他后端的主机名或地址。源站主机名、证书名称、HTTP 主机头和后端侦听器名称彼此相关，但作用不同。对于 HTTPS，源站提供的证书必须对 Front Door 用于验证后端连接的名称有效。发送给应用程序的主机头也必须与应用程序路由请求的方式相符。即使 DNS 和网络可达性正常，不匹配也可能导致 TLS 失败、显示默认站点或出现应用程序错误。

源站组是一组逻辑后端。它可以配置运行状况探测和负载均衡设置。运行状况检查帮助 Front Door 避免向不健康的源站发送新请求。但它们不能证明每笔客户交易都能正常工作。请求 `/health` 的探测可能通过，但依赖数据库的结账路由仍可能失败。选择一个轻量级路径，使其能够反映有意义的就绪状态，同时避免单个瞬时依赖故障导致所有源站被移出。请谨慎配置探测协议、路径、间隔和预期响应，然后在受控测试期间观察后端日志。

优先级和权重解决的是不同的流量分配问题。优先级表示故障转移顺序。权重影响相同优先级下符合条件的源站之间的流量分布。如果两个源站需要分担正常负载，请为它们设置预期的优先级和相对权重。如果其中一个是备用源站，请使用受支持的优先级配置降低其优先级。运行状况仍然会影响源站是否符合条件。不要指望通过权重让不健康的主源站接收流量。

### 路由匹配请求

路由将域名与路径模式和源站组相关联。请求必须匹配配置的域名和路径行为，才能按预期转发。`/images/*` 路由可以将图像请求发送到存储源站组，而 `/api/*` 可以指向应用程序组。应检查路由顺序和重叠模式，因为宽泛的匹配可能会捕获原本应采用更具体行为的请求。测试有代表性的 URL，包括根路径、嵌套路径、查询字符串和未知路径。

路由还控制协议处理。决定 HTTP 请求是重定向到 HTTPS 还是继续接受，并决定转发到源站时使用的协议。边缘 HTTPS 终止意味着客户端到 Front Door 的连接经过加密。端到端 TLS 还会加密 Front Door 到源站的连接。对于客户凭据或敏感数据，请在两段连接上都启用 HTTPS。在边缘终止 TLS 并不意味着后端连接会自动加密。

自定义域名需要证明控制权并配置 DNS。公共 DNS 记录使用受支持的记录配置将自定义名称指向 Front Door 终结点。该域名必须关联到相关终结点和路由。证书配置和域名验证各有独立状态。DNS 更改通过缓存传播可能需要时间，因此请检查权威记录和 Front Door 域名状态，而不要反复更改无关的路由设置。

### 规则、缓存和加速

规则集根据条件处理请求或响应转换。常见用途包括重定向、URL 重写、标头更改以及有选择地更改路由行为。重定向会告知客户端向另一个 URL 发起新请求。重写会更改用于源站路由的 URL，同时保持客户端看到的 URL 不变。应根据浏览器是否应显示并请求新地址来选择。重定向可能会影响书签和客户端缓存。当后端路径与公共路径不同时，重写很有用。

如果响应可以安全地供后续请求重复使用，就适合进行缓存。静态图像、带版本号的脚本和公共下载文件通常是合适的候选内容。个性化账户响应和快速变化的事务数据通常不应缓存，除非经过仔细设计缓存键和响应策略。缓存行为会与源站响应标头和路由设置交互。缓存命中可能会在测试期间掩盖源站部署或配置问题。验证已更改的响应时，请使用唯一的测试对象或受控清除缓存，并且不要假设成功的边缘响应就证明请求是从源站重新获取的。

流量加速通过全球边缘网络缩短用户与应用程序之间的距离或降低网络成本。加速不会减少应用程序自身的处理时间，也无法修复缓慢的数据库查询。请测量完整路径，包括客户端 DNS、边缘响应、源站耗时和应用程序依赖项。不要将加速描述为能保证所有用户或所有请求的延迟都会降低。

### 比较不同决策

| Requirement | Configuration choice | Reason |
| --- | --- | --- |
| 一个跨区域的公共应用程序入口 | 带路由的 Front Door 终结点 | 全局 HTTP 入口和源站选择 |
| URL 路径将请求发送到不同后端 | 独立路由或规则行为 | Front Door 可以评估 HTTP 请求属性 |
| 浏览器地址应更改为替代 URL | 重定向规则 | 客户端会收到重定向响应 |
| 后端路径改变，但公共 URL 保持不变 | 重写规则 | 客户端继续使用原始 URL |
| 源站不得暴露公共入口 | 受支持的 Premium Private Link 源站 | 为受支持的源站类型使用专用连接 |
| 不可变的公共脚本可以重复使用 | 为该内容配置路由缓存 | 重复请求可能由边缘提供服务 |
| 客户专属的 API 响应 | 禁用缓存或严格控制缓存 | 避免将一个用户的响应提供给另一个用户 |

## 实际工作方式

假设 `portal.contoso.example` 提供客户界面。应用程序有两个源站，`portal-east.azurewebsites.net` 和 `portal-west.azurewebsites.net`。存储源站在 `/assets/` 下提供带版本号的资源。公共路由将 `/assets/*` 发送到存储源站组，将其他路径发送到应用程序源站组。两个应用程序源站都使用 HTTPS。东部源站是主源站，西部源站用于故障转移。

首先，在符合源站安全和交付要求的层级上创建 Front Door 配置文件。创建终结点，然后定义两个源站组。添加每个应用程序源站，并设置正确的源站主机名和后端主机头。将源站协议设为 HTTPS，并验证证书名称。配置东部和西部源站的优先级，以表示主源站和故障转移行为。只有在应用程序团队确认 `/ready` 等探测路径能反映客户流量的就绪状态之后，才添加该路径作为运行状况探测路径。

接下来添加自定义域名。完成服务要求的域名验证，使用终结点值创建 DNS 记录，并等待域名通过验证。将域名绑定到相应路由。不要将生产 DNS 切换作为第一次探测。使用生成的终结点或暂存主机名进行测试，检查 Front Door 域名和路由状态，然后使用客户端请求根路径和嵌套 API 路径。

将路由行为创建为便于审核的映射。应用程序路由包含自定义域名、应用程序源站组和预期的路径模式。资源路由包含 `/assets/*`、存储源站组，以及适合不可变带版本号文件的缓存行为。如果纯 HTTP 应始终转到安全 URL，请启用 HTTPS 重定向。为旧主机名重定向创建单独的规则集，并确认目标 URL 是绝对 URL，且使用 HTTPS。

一个有用的验证顺序是检查响应标头、状态和后端日志，而不是仅凭页面成功渲染一次来判断：

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

第一个响应应到达应用程序路由。API 响应不应被意外缓存。根据配置的缓存行为和响应内容，重复请求后带版本号的资源可能会显示与缓存相关的标头。在应用程序日志中检查转发的主机名和路径。在 Front Door 监控中比较源站运行状况和请求结果。如果源站返回证书错误，请检查源站主机名、TLS 证书主题和后端主机头。如果流量到达了错误的源站，请先检查路由匹配和源站组优先级，再更改 DNS。

针对旧主机名，单独测试重定向。永久重定向可能会被浏览器记住，因此请先使用临时测试域名，或使用不会保留重定向状态的客户端。确认 `Location` 值，然后验证目标路由。如果使用重写，请确认浏览器地址保持不变，并且源站收到应用程序预期的重写路径。

:::predict 媒体门户通过存储源组提供 `/assets/*` 路由，并通过两个区域应用程序源提供 `/api/*` 路由。部署后用户报告静态资源过期，但 API 响应仍是最新内容。团队应先检查什么？
检查资源路由的缓存行为和确切版本资源的响应标头，然后确定测试请求是否命中了边缘缓存。Front Door 可以在不重新从源站获取内容的情况下返回缓存响应，因此成功响应本身并不能证明存储源站已有新对象。比较唯一版本的资源，或使用团队受控的缓存清除流程，并确认该路由将 `/assets/*` 发送到预期的存储源组。应单独检查 API 行为，因为这些响应不应沿用静态资源缓存的假设。如果受控的直接检查显示源站本身返回过期内容，应调查部署。如果只有边缘响应过期，则应先检查缓存策略和路由设置，再更改源站优先级或 DNS。
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "追踪过期资源响应",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "门户部署后，Front Door 终结点上的 `/assets/app.js` 看起来仍是旧版本，而存储源站已有新版本。工程师应先检查什么？",
      "choices": [
        {
          "label": "未检查资源路由就先更改源站优先级。",
          "verdict": "avoid",
          "outcome": "没有源站运行状况问题的证据，却更改了故障转移优先级。",
          "explain": "症状涉及缓存的资源内容，而不是源站是否符合使用条件。"
        },
        {
          "label": "检查路由缓存行为、响应标头，以及测试请求是否命中边缘缓存。",
          "verdict": "best",
          "outcome": "团队能够区分缓存交付问题和源站部署问题。",
          "explain": "缓存命中时可以直接返回内容，而不重新从源站获取。",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "同一版本的 API 响应是最新内容。调查资源缓存时，团队应如何验证 API 路由？",
      "choices": [
        {
          "label": "单独测试 API 路径并检查其路由、响应标头和后端日志。",
          "verdict": "best",
          "outcome": "检查 API 路由时，不假设它采用静态资源缓存行为。",
          "explain": "不同路由和响应语义可能使用不同的缓存设置。"
        },
        {
          "label": "假设 API 响应能证明资源请求刚刚到达存储源站。",
          "verdict": "avoid",
          "outcome": "把一条路由的证据套用到另一条路由。",
          "explain": "资源路径和 API 路径采用不同的路由和缓存行为。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- 将 Front Door 当作第 4 层负载均衡器。HTTP 层路由应使用 Front Door；如果需求是原始 TCP 或 UDP 流量分配，应使用第 4 层服务。
- 未记录所需的源站安全要求就选择层级。确认是否需要 Private Link，以及所选源站类型是否受支持。
- 设置了源站主机名，却未让应用程序主机头保持一致。应分别验证 TLS 名称验证和应用程序虚拟主机路由。
- 使用过于简单的运行状况探测，只报告进程存在，即使应用程序无法处理请求也会通过。与应用程序负责人一起选择并测试就绪终结点。
- 缓存个性化或事务性响应。根据响应语义定义可缓存性，并验证标头和缓存键行为。
- 混淆重定向和重写。重定向会更改客户端请求的目标；重写会更改 Front Door 发往源站的内容。
:::

:::exam-lens 考试重点
- 将全局 HTTP 交付需求映射到 Front Door，并区分其与区域性第 4 层负载均衡的差异。
- 根据所需的安全和交付功能选择层级，包括受支持的专用源站连接。
- 将终结点、自定义域名、路由、源站组和源站作为独立配置对象进行追踪。
- 选择源站运行状况、优先级和权重行为，以满足正常流量分配和故障转移需求。
- 区分边缘 TLS 和端到端 TLS，并根据客户端可见行为选择重定向或重写。
- 判断哪些响应可以缓存，并认识到加速无法修复缓慢的应用程序处理。
:::

## 总结

- Front Door 通过终结点、域名、路由、源站组和源站提供全局 HTTP 应用程序交付。
- 路由匹配请求并选择源站组；源站组定义后端运行状况和选择行为。
- 优先级表示故障转移偏好，权重控制符合条件的源站之间的相对流量分配。
- 从客户端到边缘的 HTTPS 本身不会加密从边缘到源站的连接。
- 重定向会更改客户端目标，而重写会更改源站请求路径。
- 只缓存对应用程序用户和响应语义而言可以安全重复使用的内容。
