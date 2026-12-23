---
id: dva3-l-4.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.1
lang: zh-hans
title: 根因分析：CloudWatch Logs Insights、指标和 AWS X-Ray 追踪
summary: 定位应用程序失败原因：解读 Lambda 和 API Gateway 错误、使用 CloudWatch Logs Insights 查询日志、通过 AWS X-Ray 服务图和追踪定位请求路径，以及解读常见 HTTP 和服务错误码。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html
  title: "Set up AWS X-Ray with API Gateway REST APIs"
  checked: 2026-12-23
  expect: ["REST APIs", "active tracing"]
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: 2026-12-13
  expect:
  - logs insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html
  title: CloudWatch Logs Insights query syntax
  checked: 2026-12-13
  expect:
  - filter
  - stats
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray?
  checked: 2026-12-13
  expect:
  - trace
  - segment
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html
  title: AWS X-Ray concepts
  checked: 2026-12-13
  expect:
  - annotations
  - subsegment
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda function logs to CloudWatch Logs
  checked: 2026-12-13
  expect:
  - log group
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
  title: Throttle requests to your REST APIs (API Gateway)
  checked: 2026-12-13
  expect:
  - throttl
  - '429'
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to analyze errors and to generate troubleshooting suggestions
  - Interpret application metrics, logs, and traces
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/troubleshooting.html
  title: Troubleshooting CloudFormation
  checked: 2026-12-13
  expect:
  - stack events
  - failure event
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding

---

:::brief 间歇性 504 超时横跨 API Gateway、Lambda 与 DynamoDB
早上 09:40，支持队列涌入大量“结账失败”工单。API Gateway 控制面板显示 5xx 错误从接近零飙升至 8%，p99 延迟从 300 毫秒跃升至 6 秒。今天没有任何新部署。值班开发人员必须在 10:30 的故障电话会议前找出原因：究竟是代码问题、依赖项问题、配额限制还是异常数据？本课带您梳理 AWS 提供的证据以及如何快速解读它们。
:::

## 关联 CloudWatch Logs Insights、指标与 AWS X-Ray 追踪

### 从症状入手，逐步缩小范围

根因分析遵循从用户可见症状到失败组件、再到具体原因的路径。在 AWS 上，主要证据来源包括：

- **CloudWatch 指标**：各服务的计数和持续时间（API Gateway `5XXError`、`4XXError`、`Latency`、`IntegrationLatency`；Lambda `Errors`、`Throttles`、`Duration`、`ConcurrentExecutions`；DynamoDB `ThrottledRequests`、`ConsumedReadCapacityUnits`；SQS `ApproximateAgeOfOldestMessage`）。
- **CloudWatch Logs**：代码和服务写入的日志。每个 Lambda 函数写入日志组 `/aws/lambda/<function-name>`，每个执行环境对应一个日志流。Lambda 会添加 `START`、`END` 和 `REPORT` 行；`REPORT` 行显示持续时间、计费持续时间、已用内存以及冷启动时的初始化持续时间。
- **AWS X-Ray 追踪**：单个请求跨服务的路径，以及每个分段的耗时。
- **AWS CloudTrail**：谁在账户中修改了什么（例如被删除的权限、被修改的设置）。

### 解读 API Gateway 延迟

`Latency` 是 API Gateway 做出响应的总时间。`IntegrationLatency` 是后端（例如 Lambda）花费的时间。如果两者同时上升，说明后端变慢。如果只有 `Latency` 上升，请排查 API Gateway 本身：授权方（authorizers）、映射模板、节流。API Gateway REST 集成会在达到最大集成超时时间（默认 29 秒）后超时，客户端会看到 504 错误。

### 常见错误码及其通常含义

| 代码或错误 | 出现位置 | 常见原因 |
|---|---|---|
| 400 Bad Request | API Gateway、SDK | 输入无效，请求验证失败 |
| 403 Forbidden / AccessDenied | API Gateway、任意服务 | 缺少 IAM 权限、授权方拒绝、资源策略错误、WAF 拦截 |
| 404 Not Found | API Gateway | 路径或阶段错误，API 未重新部署 |
| 429 Too Many Requests | API Gateway | 受账户、阶段、方法或使用计划限制的节流 |
| 500 Internal Server Error | 集成 Lambda 的 API Gateway | Lambda 返回了未处理的错误或格式错误的代理响应 |
| 502 Bad Gateway | 集成 Lambda 代理的 API Gateway | 函数响应不符合预期格式 |
| 503 / 504 | API Gateway | 后端不可用或集成超时 |
| `ThrottlingException`、`ProvisionedThroughputExceededException` | SDK 调用 | 超出服务配额或 DynamoDB 容量；使用退避策略重试 |
| `TooManyRequestsException` | Lambda Invoke | 达到并发限制 |
| `Task timed out after N seconds` | Lambda 日志 | 函数达到超时时间，通常是在等待缓慢的依赖项 |

### CloudWatch Logs Insights

Logs Insights 可在指定时间范围内对一个或多个日志组运行查询。命令通过管道连接：`fields`、`filter`、`stats`、`sort`、`limit`、`parse`。它会自动发现 JSON 日志中的字段，并且对于 Lambda，还会从 `REPORT` 行公开 `@duration`、`@billedDuration`、`@maxMemoryUsed`、`@initDuration` 和 `@requestId`。结构化 JSON 日志使查询比纯文本容易得多。

### AWS X-Ray

X-Ray 收集**追踪（traces）**。一条追踪记录单个请求（由 `X-Amzn-Trace-Id` 标头中传递的追踪 ID 标识）的完整路径，由**分段（segments）**（每个处理请求的服务对应一个）和**子分段（subsegments）**（下游调用，如 DynamoDB `PutItem` 或对合作伙伴 API 的 HTTP 调用）组成。**批注（Annotations）**是建立索引的键值对，您可以按其进行筛选（例如 `customer_tier = "gold"`）；**元数据（metadata）**是不建立索引的额外调试数据。**服务图（service map / trace map）**绘制出每个服务及其之间的错误率和延迟，因此红色节点会直接指向故障依赖项。**采样规则（Sampling rules）**决定追踪多少请求（默认追踪每秒的第一个请求及额外请求的一定百分比）。

要追踪 Lambda，请为函数开启**主动追踪（active tracing）**；对于 API Gateway REST API，请在阶段上启用 X-Ray 追踪。当 SDK 经过插桩检测（X-Ray SDK 或 AWS Distro for OpenTelemetry）后，下游 AWS SDK 调用会显示为子分段。

### 其他快速检查

- **最近更改**：检查 CloudTrail 事件历史记录中的 `UpdateFunctionConfiguration`、`PutRolePolicy`、`UpdateTable` 及类似操作。
- **配额**：检查 Service Quotas 控制台和 Lambda `Throttles` 指标。
- **死信队列和失败目标**：其中的消息会显示哪些输入失败了。

### 部署证据和 AI 故障排查辅助

发布失败时，先收集服务输出，再更改代码。在 CodeBuild 中找出失败阶段并打开构建日志和测试报告。在 CodeDeploy 中检查部署状态、生命周期事件以及与该事件相关的代理或函数日志。对于 CloudFormation 部署，查看堆栈事件，确定第一个失败的资源及其原因。对于 ECS，将服务事件与已停止任务的原因和容器日志流进行比较。保存部署标识符和时间，以便与应用程序跟踪进行对照。

DVA-C03 包含用于分析错误并生成故障排查建议的 AWS AI 工具。助手可以总结错误片段或解释可能原因。只提供获批的最少上下文，然后根据源日志、指标、跟踪和服务文档验证建议。在非生产环境中复现问题或测试建议的修复方案。生成的解释是调查线索。证据和受控更改才能确定根本原因。

AWS Quick 可以将代码分析或调试任务委派给 Kiro。提供经过脱敏的错误片段和相关函数，然后根据 AWS 日志、指标、跟踪和服务文档验证每项建议。

```oca-walkthrough
{
  "id": "dva3-l-4-1-observability-flow",
  "mode": "flow",
  "platform": "CloudWatch and AWS X-Ray",
  "title": "跨 AWS 服务追踪慢请求",
  "caption": "追踪 ID 在分布式跳转中关联日志、指标与分段。",
  "trademark": "基于 AWS 官方文档的示意图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "apigw",
      "label": "API Gateway",
      "sub": "附加追踪头"
    },
    {
      "id": "lambda",
      "label": "Lambda",
      "sub": "处理程序分段"
    },
    {
      "id": "ddb",
      "label": "DynamoDB",
      "sub": "子分段延迟"
    },
    {
      "id": "xray",
      "label": "X-Ray & Logs",
      "sub": "根因视图"
    }
  ],
  "steps": [
    {
      "label": "1. 在边界开启追踪",
      "note": "API Gateway 为入口请求附加追踪 ID 请求头。",
      "activeNodes": [
        "apigw"
      ]
    },
    {
      "label": "2. Lambda 记录分段",
      "note": "主动追踪记录初始化时长与处理程序耗时。",
      "activeNodes": [
        "lambda"
      ]
    },
    {
      "label": "3. 捕获下游子分段",
      "note": "已插桩 SDK 记录 DynamoDB 调用的延迟与重试。",
      "activeNodes": [
        "ddb"
      ]
    },
    {
      "label": "4. 在 X-Ray 与日志中关联",
      "note": "筛选慢追踪并按相同 request ID 排查结构化日志。",
      "activeNodes": [
        "xray"
      ]
    }
  ]
}
```

## 区分函数自身执行时间与慢下游分段

值班开发人员按步骤排查证据。

**1. 指标。** API Gateway `IntegrationLatency` 随 `Latency` 一起上升，因此问题出在后端变慢。Lambda `Errors` 上升，`Throttles` 为零，且结账函数的 `Duration` 接近其 6 秒超时时间。

**2. Logs Insights** 查询过去一小时 `/aws/lambda/checkout` 的日志：

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

大多数错误是 `Task timed out after 6.00 seconds`。第二个查询按每五分钟对比持续时间：

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

持续时间在 09:38 急剧上升。

**3. X-Ray。** 服务图显示结账函数呈黄色，并且指向外部 `payments.partner.example` HTTP 端点的连线呈红色。失败请求的追踪记录显示，在调用合作伙伴的子分段上耗时 5.8 秒。使用批注 `payment_provider = "partner-a"` 筛选追踪记录，证实所有慢请求都使用了该提供商。

**4. 结论与措施。** 合作伙伴 API 变慢，导致函数一直等待直到自身超时，进而使 API Gateway 返回 5xx。团队将 HTTP 客户端超时降为 2 秒（带一次重试），改为返回“请重试”响应而非挂起，并通过功能开关启用备用提供商。延迟在几分钟内恢复正常。后续改进：为合作伙伴调用延迟设置告警，并引入断路器（circuit breaker）。

如果是另一类故障（如 429 激增），分析则会从 API Gateway 节流设置和使用计划入手；如果日志中出现 `ProvisionedThroughputExceededException`，则指向 DynamoDB 容量不足或热分区键。

:::predict 某个 API 的 p50 正常但 p99 延迟偏高，哪种工具能指出慢请求卡在哪个下游调用？
AWS X-Ray 分布式追踪可按分段展示 API Gateway、Lambda 与下游 AWS 服务的延迟。
:::

:::warning 避免仅凭单一平均指标猜测根因
- **只看代码本身的报错信息。** “Timed out”只是表面症状；追踪记录才能揭示到底在等待哪个调用。
- **把调高 Lambda 超时时间当作修复方案。** 这只会掩盖缓慢的依赖项，并让用户等待更久。请将客户端超时时间设在函数超时时间以下。
- **使用自由文本日志。** 自由文本难以查询。请记录包含请求 ID 和关键字段的 JSON 日志。
- **在生产环境关闭追踪。** 请开启带有采样的 X-Ray，以便故障发生时手头就有现成的追踪数据。
- **混淆 403 和 429。** 403 是权限或授权方问题；429 是节流问题。
- **忽视最近的配置变更。** 即使“没有部署任何代码”，也要检查 CloudTrail。
:::

:::exam-lens 按症状选择 Logs Insights 查询、指标或 X-Ray
- 解读 CloudWatch 指标和日志以定位故障组件，包括 Lambda `REPORT` 行。
- 使用 `filter`、`stats` 和 `bin` 编写简单的 Logs Insights 查询。
- 利用 X-Ray 服务图、追踪、分段、子分段和批注找出缓慢或失败的调用。
- 解读 API Gateway 返回的 HTTP 状态码和常见的 SDK 异常。
- 区分节流、权限、超时以及格式错误的响应问题。

核心要点：

- 利用指标、日志、追踪和 CloudTrail，从症状到组件再到根因逐步排查。
- 对比 API Gateway `Latency` 与 `IntegrationLatency`，可判断是否是后端变慢。
- Logs Insights 能快速查询结构化日志；Lambda `REPORT` 字段展示持续时间和内存使用量。
- X-Ray 追踪和服务图能指明哪个下游调用失败或发生等待。
- 修复根本原因（超时、重试、容量、权限），而不仅仅是掩盖症状。
:::
