---
id: dva3-l-4.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
lang: zh-hans
title: 优化应用程序：缓存、Lambda 内存与并发以及消息传递模式
summary: 让应用程序更快且更经济：API Gateway 和 CloudFront 缓存、Lambda 内存调优和预置并发、DynamoDB 和 ElastiCache 读取路径、批处理以及使用 SQS 进行异步处理。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
  title: Understand the cache key (CloudFront)
  checked: 2026-12-13
  expect:
  - cache key
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
  title: Configure Lambda function memory
  checked: 2026-12-13
  expect:
  - memory
  - cpu
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency for a function
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
  title: Viewing Lambda function recommendations (Compute Optimizer)
  checked: 2026-12-13
  expect:
  - lambda
  - memory
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - partial batch
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to identify optimization opportunities
  - Detect performance bottlenecks by using AWS services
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

:::brief 流量增长推高计算成本与尾延迟
产品目录 API 在峰值时每秒处理 2,000 个请求，其中大部分读取的是相同的 500 个热门产品。月度账单显示 Lambda 和 DynamoDB 的读取成本增长速度快于流量增长速度，每次部署后 p99 延迟达到 900 毫秒，而且一个夜间导入函数在处理大文件时会超时。工程经理提出工单要求：“在不重写代码的前提下，将目录成本削减三分之一，并将 p99 延迟保持在 300 毫秒以下。”本课涵盖开发人员应当掌握的优化工具以及如何衡量优化效果。
:::

## 利用缓存、Lambda 调优、并发与消息模式优化

### 先测量，再优化

优化始于数据：CloudWatch 指标（Lambda `Duration`、`ConcurrentExecutions`、`Throttles`；API Gateway `Latency`、`CacheHitCount`、`CacheMissCount`；DynamoDB 消耗容量）、用于查看耗时分布的 X-Ray 追踪，以及显示已用内存和初始化时长的 Lambda `REPORT` 行。AWS Compute Optimizer 会分析 Lambda 函数，并根据其历史记录推荐内存大小。

### 缓存层级

| 层级 | 缓存内容 | 关键设置 | 最适用于 |
|---|---|---|---|
| CloudFront | 边缘节点上的 HTTP 响应 | 缓存策略（TTL、缓存键：标头、Cookie、查询字符串） | 公开的、可缓存的 GET 响应和静态资产 |
| API Gateway 缓存（REST API 阶段） | 按阶段缓存端点响应 | TTL 默认 300 秒、最长 3600 秒；缓存键参数；容量 | 重复的相同 API 调用 |
| ElastiCache（Redis OSS、Valkey、Memcached） | 代码写入的任意数据 | TTL、驱逐策略、集群大小 | 会话、计算结果、数据库查询结果 |
| DynamoDB Accelerator (DAX) | DynamoDB 项目和查询结果 | 项目和查询缓存 TTL | 读取密集型 DynamoDB 表，微秒级读取 |
| 函数内缓存 | Lambda 执行环境全局变量中的数据 | 自定义过期时间 | 跨调用复用的配置、令牌、小型查找数据 |

在阶段上启用 API Gateway 缓存时，默认作用于 `GET` 方法，按缓存大小每小时计费，且属于尽力而为的缓存。只有当您允许并授权时，客户端才能发送 `Cache-Control: max-age=0` 来绕过缓存。**缓存键（cache key）**决定了什么使两个请求被视为“相同”：只应包含会改变响应的参数，否则命中率会急剧下降。

### Lambda 内存与 CPU

Lambda 按内存设置（128 MB 到 10,240 MB）成比例地分配 CPU。一个受 CPU 限制的函数在 512 MB 时运行 1,000 毫秒，在 1,536 MB 时可能只需 300 毫秒，成本可能持平甚至更低，因为计费依据是内存乘以持续时间。请通过实际测试或 Compute Optimizer 进行调优。对于相同的代码，`arm64` 架构（AWS Graviton）通常能提供更高的性价比。

### 冷启动与并发

当 Lambda 创建新的执行环境时会发生**冷启动（cold start）**：下载代码、启动运行时并运行您的初始化代码。减少其影响的方法包括：

- 保持程序包精简，并将高开销的初始化操作（SDK 客户端、连接）放在处理程序外部执行一次。
- **预置并发（Provisioned concurrency）**在版本或别名上保持设定数量的已初始化环境。它消除了该容量内的冷启动，并在配置期间持续计费。可使用 Application Auto Scaling 按高峰时段进行调度。
- **SnapStart**（适用于支持的运行时，如 Java、Python 和 .NET）在您发布版本时对已初始化环境拍摄快照，并在运行时从中恢复。

**预留并发（Reserved concurrency）**则不同：它为单个函数预留并限制了并发上限，这可以防止下游数据库遭到过多并行调用。将预留并发设为 0 会停止函数的所有调用。

### 异步处理与批处理

并非每个请求都必须在用户的请求路径中完成。将耗时操作（图像处理、电子邮件、数据导入）放入 **SQS 队列**或 EventBridge 并快速返回响应。使用 SQS 作为 Lambda 事件源时：

- **批处理大小（Batch size）**和**批处理窗口（batching window）**使单次调用能够处理多条消息，从而减少调用次数并降低成本。
- **部分批处理响应（Partial batch responses）**（`ReportBatchItemFailures`）仅返回失败的消息 ID，从而避免重新处理成功的消息。
- 根据针对 SQS 源的 Lambda 指南，队列的**可见性超时（visibility timeout）**应至少为函数超时时间的六倍再加上最大批处理窗口。
- 事件源映射上的最大并发数限制队列的排空速度。

大型作业可以使用 Step Functions（针对大量项目使用 Distributed Map）进行拆分，而不要用单个运行时间很长的 Lambda 调用。

### 数据访问优化

- DynamoDB：使用带键的 `Query` 而非 `Scan`；仅获取所需属性（`ProjectionExpression`）；使用 `BatchGetItem`；合理设计键以分散负载；在可接受的场景下使用最终一致性读取（成本仅为强一致性读取的一半）。
- S3：对大对象使用字节范围读取（byte-range reads）和分段上传（multipart upload）；在静态内容前端部署 CloudFront。
- 在 SDK 客户端中复用 HTTP 连接（keep-alive）。

### AI 辅助优化决策

DVA-C03 包含用于发现优化机会的 AWS AI 工具。编码助手可以检查运行缓慢的代码路径并建议重构，AWS 服务建议功能也可能指出值得测量的资源设置。请将每项输出视为假设。确认受影响的请求路径，建立延迟、错误、吞吐量和成本的基线，然后每次只更改一个因素。使用有代表性的输入重复负载并比较结果。如果重试、内存或下游调用增加，函数变短并不意味着成本必然降低。

对于 Lambda，请根据内存和架构设置比较运行时长和计费时长。对于容器服务，请检查 CPU 和内存使用量、任务重启次数以及负载均衡器响应时间。对于队列，请在更改批次大小或并发数前检查最早消息的等待时间和接收次数。当建议带来可测量的改进，同时保持正确性和所需服务级别时，它才有实际价值。

AWS Quick 可以请求 Kiro 重构模块。请审查建议的更改，运行相同负载，并在接受前将测量结果与基线进行比较。

## 每次改动前后分别测量 p95/p99 延迟与成本

团队先进行测量，然后一次只更改一项配置。

**1. 缓存热门读取。** 产品详情端点 `GET /products/{id}` 很少变化。他们启用了 API Gateway 阶段缓存，设置 300 秒 TTL，并仅将 `id` 路径参数作为缓存键：

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

一小时后 `CacheHitCount` 显示命中率为 85%，该路径的 Lambda 调用次数随之下降了相同比例。

**2. 调优内存。** 使用相同事件在不同内存大小下进行测试：

| 内存 | 平均持续时间 | 每次调用相对成本 |
|---|---|---|
| 512 MB | 820 ms | 1.00 |
| 1,024 MB | 390 ms | 0.95 |
| 1,769 MB | 240 ms | 1.01 |

团队选择了运行在 `arm64` 上的 1,024 MB：速度更快且略微便宜。

**3. 消除高峰期部署后的冷启动。** 在 `live` 别名上设置 50 个预置并发，并使用 Application Auto Scaling 在 08:00 至 20:00 期间调度：

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. 修复夜间导入。** 导入流程现在分批将文件的每一行写入 SQS；消费者函数按每批 100 条、10 秒批处理窗口读取消息，并报告部分失败：

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            upsert_product(json.loads(record["body"]))
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

两周后的结果：p99 延迟降至 210 毫秒，Lambda 和 DynamoDB 读取成本下降 38%。

:::predict 为什么提高 Lambda 内存有时反而能降低单次调用的计费成本？
更大内存会按比例带来更多 CPU，可能大幅缩短执行时长并减少总计费 GB-秒。
:::

:::warning 避免在没有基线的情况下同时改动多个变量
- **未测量就优化。** 在每次更改前后都应使用指标、追踪和 Compute Optimizer。
- **以为内存越低越便宜。** 更高的内存可能完成得更快，总成本反而更低。请实际测试。
- **把所有标头和查询字符串都放进缓存键。** 命中率会跌至接近零。只包含会改变响应的内容。
- **混淆预留并发和预置并发。** 预留并发设定并发上限并保障容量；预置并发预先初始化环境以消除冷启动。
- **整批重试。** 如果不使用部分批处理响应，一条错误消息就会导致整批消息被重新处理。
- **在未将用户纳入缓存键的情况下缓存必须实时更新或按用户区分的数据。** 这会导致一个用户看到另一个用户的数据。若无正确的键，切勿缓存个性化响应，甚至完全不要缓存。
:::

:::exam-lens 将瓶颈与缓存、批处理或合理规格匹配
- 为特定场景选择缓存层（CloudFront、API Gateway 缓存、ElastiCache、DAX、函数内缓存），并设置 TTL 和缓存键。
- 调优 Lambda 内存、架构和初始化代码，以减少持续时间和成本。
- 区分预留并发、预置并发和 SnapStart。
- 将耗时任务移至基于 SQS 的异步处理，并使用批处理和部分批处理响应。
- 优化 DynamoDB 和 S3 的数据访问。

核心要点：

- 在做出任何更改前，先使用指标、追踪和 Compute Optimizer 进行测量。
- 借助精心设计的缓存键，在边缘、API、内存存储或函数内部进行缓存。
- Lambda 内存决定了 CPU 分配；最便宜的配置往往不是最小的内存。
- 预置并发和 SnapStart 可减少冷启动；预留并发用于设定上限和提供保护。
- 异步队列、批处理和部分批处理响应让后台任务更快且更经济。
:::
