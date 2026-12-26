---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: zh-hans
title: 配置 Application Gateway TLS 和重写行为
summary: 选择 TLS 的终止位置，在需要时保留到后端的加密，并在请求处理的正确阶段应用重写规则。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
某医疗门户已将其公共 TLS 终结点迁移到 Application Gateway。合规审查发现，从网关到患者记录服务的流量仍使用 HTTP，并且一个旧版应用还需要添加响应标头，并将旧 URL 路径映射到新路由。网络工程师必须纠正传输安全，同时将重写范围限制到足够精确，以免更改无关请求。
:::

## 需要了解的内容

### TLS 在网关两侧分别配置

HTTPS 侦听器接受加密的客户端流量，并使用证书在 Application Gateway 上终止 TLS。终止 TLS 后，网关可以检查 HTTP 请求属性，以便进行路由和策略决策。后端连接在后端设置中单独配置。如果后端也使用 HTTPS，加密会从网关继续传输到服务器。这是在两个独立 TLS 会话之间实现的端到端 TLS，并不是从客户端到后端的一次连续握手。

侦听器证书必须与公共主机名匹配，并且必须有效，以便客户端信任。后端 HTTPS 要求 Application Gateway 根据其配置和平台要求建立并验证后端连接。主机名处理很重要，因为后端可能根据 TLS SNI 或 HTTP Host 标头选择站点。如果池地址是 IP 或内部名称，且与公共站点名称不同，请有意设置后端主机名。不要在没有经过批准的安全设计时，通过禁用验证来解决证书不匹配问题。

HTTP 设置还定义后端端口、请求超时、亲和性、连接排空和其他连接行为。前端端口与后端端口不必相同。例如，公共侦听器可以接受 443，并连接到使用 8443 的后端，前提是服务和网络安全规则支持这种配置。分别记录这两段连接，避免误以为侦听器 TLS 会自动加密后端流量。

### 重写集会更改 HTTP 数据

重写规则可以添加、删除或更新请求和响应标头，也可以重写 URL 路径或查询字符串的值。重写规则集与路由规则关联。条件会检查请求或响应数据，并决定是否执行操作。这适用于添加关联标头、删除标识服务器的标头，或将旧路径映射到后端路由，而不更改客户端看到的 URL。

不要将重写与重定向混淆。重写会更改 Application Gateway 在请求流中发送的内容。重定向会返回响应，告知客户端向另一个 URL 发起新请求。这会影响浏览器地址栏、缓存、相对链接和应用行为。必须使用包含编码路径、查询字符串和可能缺失的标头的测试用例，验证 URL 重写表达式和条件。避免使用范围过广的模式，以免意外重写静态文件或运行状况检查。

操作顺序会影响结果。条件应检查预期的原始值或当前值，并且目标后端必须接受重写后的路径。响应标头重写无法修复后端 TLS 握手，因为只有在收到后端响应后，这项操作才会发生。同样，URL 重写不会更改 DNS 解析，也不会创建终结点。将每项转换限定到特定路由规则，并使用测试矩阵验证匹配和不匹配的请求。

### 比较 TLS 和 URL 操作

| 要求 | 配置 | 效果 |
| --- | --- | --- |
| 加密浏览器到网关的流量 | 带证书的 HTTPS 侦听器 | TLS 在网关处终止 |
| 加密网关到后端的流量 | HTTPS 后端设置 | 单独的 TLS 连接保护后端链路 |
| 后端站点需要特定主机名 | 后端主机名行为 | 使连接标识与应用主机处理保持一致 |
| 转发前更改标头 | 请求标头重写 | 后端收到修改后的标头 |
| 更改发送给客户端的标头 | 响应标头重写 | 客户端看到修改后的响应标头 |
| 更改后端 URL，但不触发浏览器导航 | URL 重写 | 网关转发更改后的路径或查询字符串 |
| 将浏览器发送到另一个 URL | 重定向操作 | 客户端向目标地址发起新请求 |

## 实际工作方式

门户的侦听器在端口 443 上为 `records.fabrikam.example` 接受 HTTPS。证书绑定到该侦听器。后端服务通过 HTTPS 侦听 8443，并提供适用于 `records.internal.fabrikam.example` 的证书。操作员将后端 HTTPS 配置为使用端口 8443，并将后端主机行为设置为该服务所需的内部主机名。网络安全组允许网关子网访问端口 8443，并且探测使用相同的协议和主机要求。

不能仅仅因为 VM 可以响应 ping，就认为网关运行状况正常。工程师会验证后端证书链和名称，检查已配置的主机值，并确认运行状况探测能够访问预期的就绪终结点。如果服务使用专用证书颁发机构，团队会遵循适用于其网关代次和 SKU 的受支持信任配置。团队不会为了让探测状态变为正常而悄悄回退到未加密的 HTTP。

旧版应用会从旧客户端收到 `/member/records/v1?id=42`，但后端现在提供 `/records?id=42`。URL 重写条件会匹配旧路径前缀，并且只更改路径部分。查询字符串会保留。路由规则仍与同一个后端池和后端设置关联。工程师会测试旧路径、现代路径、带多个参数的查询字符串，以及不带可选参数的请求。

系统还会添加一个响应标头，以支持下游监控系统。规则会先检查响应状态或其他相关条件，然后再设置标头。团队会验证该操作不会意外覆盖现有安全标头。按照 HTTP 语义，标头名称不区分大小写，但配置的规则仍应使用一致的拼写，以便审查。门户的重写规则集编辑器提供条件和操作；部署模板也可以编码相同的资源关系，以便重复部署。

验证矩阵包括外部 TLS 握手、证书主机名和到期时间检查、后端探测状态、一项匹配的重写、一项不匹配的请求，以及应用访问日志中显示的最终后端路径。推出期间，某个 canary 主机名会使用新的规则集。如果重写将有效流量发送到不存在的路由，请移除重写关联或恢复之前的规则集，同时保留侦听器和后端池。这样可以将回滚范围限制在发生变化的行为。

:::predict `records.fabrikam.example` 侦听器已完成客户端 TLS 握手，但网关到后端的连接改为 HTTPS 8443 端口后，请求记录服务失败。后端证书的名称是 `records.internal.fabrikam.example`。哪些检查能区分 TLS 身份问题和重写问题？
首先检查后端 TLS 证据：确认后端设置使用 HTTPS 8443，配置的后端主机行为与证书及服务要求相符，并确认探测使用所需主机名和就绪路径。确认网关子网可以访问该端口。然后检查应用程序日志中的后端路径，并比较符合旧规则的请求与不符合规则的请求。重写只会影响满足其条件的请求，而响应标头操作无法修复在收到后端响应之前就已失败的握手。如果规则只更改路径，应保留查询字符串。按此顺序检查，可以确定故障发生在后端连接建立期间，还是请求到达应用程序之后。
:::

:::warning 常见问题
- 以为 HTTPS 侦听器会自动加密网关到后端的链路。
- 配置后端 HTTPS 时，没有使主机名、证书、端口和探测要求相互匹配。
- 当要求是让客户端导航到新地址时，却使用 URL 重写。
- 试图通过更改响应标头来解决发生在后端响应生成之前的故障。
- 重写范围过广的路径模式，导致运行状况检查或静态资源也被匹配。
- URL 重写期间忘记保留查询参数或有意转换查询参数。
:::

:::exam-lens 考试重点
- 将侦听器 TLS 和后端 TLS 视为彼此独立的配置决策。
- 使后端主机名和端口行为与后端证书和应用相匹配。
- 区分内部 URL 重写与客户端可见的重定向。
- 识别请求和响应标头重写的适用场景及其条件。
- 使用匹配和不匹配的流量验证重写。
:::

## 总结

- HTTPS 侦听器会在 Application Gateway 上终止客户端 TLS 会话。
- HTTPS 后端设置会建立一条从网关到服务器的独立加密连接。
- 主机名、证书、端口和探测设置必须保持一致，后端 TLS 才能正常运行。
- 重写集可以在路由规则内修改标头和 URL 组成部分。
- 重定向会要求客户端发起新请求，重写则不会。
- 使用范围精确的条件和有针对性的测试矩阵，可以减少意外转换。
