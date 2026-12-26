---
id: awsscs-l-005
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: zh-hans
title: 选择并关联网络与工作负载日志
summary: 将网络和应用程序日志源与调查问题匹配，然后集中收集并查询记录，避免将缺失数据误认为正常活动。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Determine and configure appropriate log sources based on network design, threats, and attacks
  - Use AWS services to normalize, parse, and correlate logs
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs? (AWS)
  checked: '2026-12-13'
  expect:
  - centralize the logs from all of your systems, applications, and AWS services
  - CloudWatch Logs also supports querying your logs with a powerful query language
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - modified, deleted, or unchanged
  - does not validate the integrity of the files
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
某支付平台发现反复登录失败，随后有来自陌生网络的连接成功建立。CloudTrail 显示发生了角色变更，但事件响应团队无法确定访问了哪个服务端点，也无法确认应用程序是否接受了这些请求。日志负责人必须整合网络、DNS、负载均衡器和应用程序记录，同时说明每种来源能够和不能够证明什么。
:::

## 需要了解的内容

### 选择网络路径上的日志

先明确调查必须回答的问题。VPC Flow Logs 会记录 VPC 中网络接口的进出 IP 流量信息。它们有助于识别源地址和目标地址、端口、协议、数据包数和字节数，以及流量是被接受还是被拒绝。流记录不是数据包捕获。它不会显示 HTTP 路径、请求正文、用户身份，也无法在所有情况下显示确切的防火墙规则决策。可用它缩小网络通信范围，并将其与服务级记录关联起来。

Transit Gateway Flow Logs 有助于调查经过 Transit Gateway 的流量。Route 53 Resolver 查询日志为已配置的 VPC 提供 DNS 查询信息。由于路由设计决定流量和名称解析发生的位置，这些属于不同的日志源。如果工作负载使用集中式出站流量，请检查相关网络接口和网关上的流记录来源。如果客户端使用自定义解析器，Resolver 查询日志可能无法反映通过该路径发出的查询。选择日志之前，先梳理实际的网络架构。

应用程序和边缘服务会提供不同的细节。根据配置，负载均衡器访问日志可以显示请求级元数据，例如目标、路径、状态和耗时。CloudFront 日志有助于审查边缘位置的查看者请求。API Gateway 访问日志或执行日志可用于 API 故障排查，具体取决于配置和权限。应用程序日志应包含可与服务日志关联的请求标识符或跟踪标识符。避免在应用程序输出中记录密码、访问令牌或不必要的个人数据。

### 集中收集、保留和分析

CloudWatch Logs 可将 AWS 服务和应用程序的日志收集到日志组和日志流中。它支持搜索和 CloudWatch Logs Insights 查询、指标筛选器、保留控制以及数据保护功能。对于多账户运维，CloudWatch Logs 集中化可以跨账户和区域复制选定日志。日志组的类别会影响可用功能，因此应根据日志组是否需要完整功能支持，或主要用于低成本的低频访问来选择类别。保留期限需要明确设置：否则日志会无限期保留，因此应使其符合调查和合规要求。

S3 适用于持久化存档，也可为 Athena 或其他数据湖工具提供数据。CloudWatch Logs 适用于交互式运维搜索和告警。OpenSearch 可以在查询时或摄取时为记录编制索引并进行关联，而数据湖可以保留大量原始数据集。选择时应考虑查询延迟、架构需求、保留期限、访问隔离和预期数据量。将所有数据复制到各处会增加成本，也会产生更多需要保护的访问路径。

### 关联需要可信字段

不同服务的日志采用不同的字段名称、时间戳、账户标识符和格式。仅对含义一致的字段进行规范化。保留原始记录，以便核查转换结果。请求 ID 等关联键只有在每一跳都传递该值，且该值不容易与其他请求混淆时才有用。处理时间戳时需要谨慎：服务可能记录事件时间、摄取时间或传送时间。尽可能同时保留这些时间，并考虑时区和时钟差异。

记录缺失可能表示某个来源未启用、筛选器排除了该事件、权限阻止了传送，或事件经过了另一条网络路径。也可能是摄取延迟所致。在断定活动没有发生之前，应验证来源配置、日志传送状态、选择器范围、保留期限和查询时间范围。CloudTrail 完整性验证有助于识别已传送 CloudTrail 文件的更改，但无法证明 VPC Flow Logs 或应用程序日志记录具备完整覆盖范围。

| 来源 | 最适合提供的证据 | 重要限制 |
|---|---|---|
| VPC Flow Logs | 网络接口流量元数据以及接受或拒绝结果 | 不包含数据包内容或应用程序身份 |
| Route 53 Resolver 查询日志 | 通过已配置 Resolver 路径处理的 DNS 查询 | 不包含通过无关自定义解析器发出的查询 |
| 负载均衡器或边缘访问日志 | 已配置服务边界上的请求元数据 | 仅包含该服务启用并保留的字段 |
| 应用程序日志 | 业务操作和应用程序特定结果 | 取决于代码质量和安全的字段选择 |

## 实际运作方式

对于支付事件，团队首先绘制路径：客户端、CloudFront、Application Load Balancer、私有服务和数据库。团队记录每个组件所属的账户和区域。团队确认已启用 CloudFront 和负载均衡器访问日志、应用程序请求 ID、相关接口上的 VPC Flow Logs，以及使用 Amazon 提供的 DNS 的 VPC 的 Resolver 查询日志。在依赖这些数据之前，团队会检查传送权限和存储保留设置是否已启用。

分析人员从可疑时间范围和源地址入手。CloudWatch Logs Insights 查询可按请求 ID 缩小结构化应用程序事件的范围：

```text
fields @timestamp, requestId, principal, action, result, sourceIp
| filter sourceIp = "203.0.113.42"
| sort @timestamp asc
| limit 100
```

以上字段名称只是应用程序架构示例，并非所有日志源的内置字段。如果日志采用非结构化格式，团队必须解析消息或输出结构化 JSON。随后，分析人员会在访问日志中查找相同的请求 ID，并将其与连接期间的流记录进行比较。流记录可以证明网络通信被接受还是被拒绝，但需要访问日志才能将 HTTP 请求与路径和状态关联起来。

团队会查询同一时间段内的 Resolver 日志，以查找目标名称。DNS 答案有助于解释主机名如何解析，但不能证明客户端连接到了该地址。分析人员会检查后续网络连接和服务访问记录。如果记录的时间戳语义不同，团队会扩大关联时间范围并记录不确定性，而不是强行要求时间戳完全匹配。

如果日志归档到 S3，安全数据工程师会在相关字段可用时，按账户、区域、服务和日期定义分区策略。Athena 可以查询归档，而无需将原始对象移入单独的搜索索引。架构必须考虑服务日志格式的差异。对于频繁查询的字段，结构化格式和分区可以减少扫描量；如果快速跨源关联是明确的运维需求，则可以采用 SIEM 或 OpenSearch 管道。

事件负责人会在调查结果旁记录覆盖范围说明：包括哪些账户和区域、哪些来源处于活动状态、记录保留了多久、是否报告了任何传送错误，以及哪些事件不在所选数据事件或网络范围内。如果团队发现缺口，会创建受控的日志记录变更，用无害事件进行测试，并验证传送情况。这比将查询中没有结果视为活动从未发生的证据更安全。

对于重复发生的调查，团队可以使用 CloudWatch Logs 指标筛选器匹配定义明确的模式，并使用告警监控需要及时关注的速率。筛选器的效果取决于事件格式和筛选条件。请求 ID 等高基数值通常适合作为查询维度，但不一定适合作为指标维度。单独的原始日志保留路径可以在汇总指标触发告警时保留上下文。告警和证据存储应一同设计，但它们服务于不同的响应阶段。

:::predict CloudTrail 在陌生登录活动后记录了一次角色变更，但响应人员无法确认终端或应用是否接受了请求。应关联哪些证据？
将 CloudTrail 身份与 API 活动和 VPC Flow Logs 网络流量记录、Route 53 Resolver DNS 活动查询日志、负载均衡器已处理请求的访问日志以及应用接受请求的记录关联起来。明确说明每种来源的局限；没有任何单一日志能证明完整链路。
:::

:::warning 常见陷阱
- **期望流日志显示 HTTP 内容。** 使用服务访问记录和应用程序记录获取请求级证据。
- **只启用 CloudTrail。** 根据实际架构和威胁问题添加网络和工作负载日志源。
- **仅根据近似时间戳关联记录。** 优先使用传递下来的标识符，并保留时间戳上下文。
- **假设 Resolver 日志涵盖所有 DNS 路径。** 确认每个工作负载的查询由哪个解析器处理。
- **将每条日志复制到所有分析服务。** 选择符合运维需求的搜索和存档目标。
- **将查询无结果解读为没有活动的证据。** 验证配置、传送状态、筛选条件、保留期限和时间覆盖范围。
:::

:::exam-lens 考试重点
- 根据流量路径选择 VPC、Transit Gateway、DNS、边缘和应用程序日志。
- 说明流量元数据能够显示什么，以及无法证明什么。
- 在 CloudWatch Logs 交互式分析和基于 S3 的存档分析之间做出选择。
- 识别解析、规范化、时间戳和关联标识符等跨源问题。
- 在解读空搜索结果之前，验证日志配置和传送情况。
:::

## 总结

- 每种日志源都能回答调查中的不同问题。
- 网络拓扑和解析器路径决定哪些网络日志与调查相关。
- CloudWatch Logs 支持集中式运维搜索；S3 支持持久化分析模式。
- 关联取决于可靠的标识符、字段含义和时间戳解读。
- 审查证据时必须考虑传送和保留状态。
- 在确认来源覆盖范围之前，空查询结果不能证明没有发生任何活动。
