---
id: aip-l-4.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: zh-hans
title: 监控生成式 AI 应用：CloudWatch 指标、调用日志与异常检测
summary: 借助 CloudWatch 指标、调用日志和异常检测告警，为 Amazon Bedrock 运行时推理、知识库数据摄取和 Guardrails 构建全栈可观测性。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-runtime-metrics.html
  title: Monitor bedrock-runtime inference using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - upfront reservation of input tokens
  - Estimated Tokens Per Minute
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - invocation logging is disabled
  - Log entry format
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-bases-logging.html
  title: Monitor knowledge bases using CloudWatch Logs
  checked: 2026-12-06
  expect:
  - PutDeliverySource API
  - bedrock:AllowVendedLogDeliveryForResource permission
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-guardrails-cw-metrics.html
  title: Monitor Amazon Bedrock Guardrails using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - guardrails intervened
  - ApplyGuardrail API
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html
  title: Using CloudWatch anomaly detection
  checked: 2026-12-06
  expect:
  - ANOMALY_DETECTION_BAND metric
  - two weeks of metric data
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
一款企业支持应用在生产环境中运行于 `bedrock-runtime` 之上，并使用了知识库和 Guardrails。过去一周，用户反映早高峰期间出现间歇性故障，财务部门发现令牌消耗出现了意料之外的跃升，还有几份新的合规 PDF 未能出现在搜索回答中。运维仪表板仅按 `ModelId` 过滤并绘制 `Invocations` 图表，并使用固定阈值告警，因此漏掉了预校验阶段的错误，无法识别是哪个 IAM 调用方导致了令牌激增，也无法看到数据摄取失败的情况。您需要设计一套监控架构，涵盖运行时指标、模型调用日志、知识库投递日志、护栏指标以及异常检测。
:::

## 核心知识

### Bedrock 运行时指标与维度的细微差别

`bedrock-runtime.<region>.amazonaws.com` 端点会将推理指标发布到 Amazon CloudWatch 的 `AWS/Bedrock` 命名空间下。核心运营指标包括 `Invocations`、`InvocationLatency`、`TimeToFirstToken`（适用于 `ConverseStream` 和 `InvokeModelWithResponseStream`）、`InvocationClientErrors`、`InvocationServerErrors`、`InvocationThrottles`、`InputTokenCount`、`OutputTokenCount`、`OutputImageCount`、`LegacyModelInvocations`、`EstimatedTPMQuotaUsage`、`CacheReadInputTokenCount` 和 `CacheWriteInputTokenCount`。

有几条计数规则直接影响事件分诊和考试场景：

- **`Invocations` 的计数范围。** `Invocations` 包括 `bedrock-runtime` 上 `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream` 以及兼容 OpenAI 的 Responses 和 Chat Completions API 中、被 Bedrock 接受处理的请求，其中也包括之后因客户端或服务端错误而失败的请求。它不包括被节流的请求，以及在开始处理之前即在输入验证阶段被拒绝的请求。
- **错误与节流的区别。** `InvocationClientErrors` 统计客户端侧的失败，其中包括因超出服务配额而被拒绝的请求。这些配额拒绝不计为节流。`InvocationThrottles` 则单独跟踪被系统节流的请求（这些请求从不计入 `Invocations`、`InvocationClientErrors` 或 `InvocationServerErrors`），其计数取决于您的 SDK 重试行为。
- **配额估算与实际节流。** `EstimatedTPMQuotaUsage` 只是近似值。节流决策依赖于预先为输入令牌加上 `max_tokens` 进行的预留，因此在规划配额容量时，不要仅凭 `EstimatedTPMQuotaUsage` 作为唯一依据。另请注意，`CacheReadInputTokenCount` 对应的令牌按折扣费率计费，且不计入 TPM 配额；而 `CacheWriteInputTokenCount` 对应的令牌则会计入 TPM 配额。
- **维度陷阱。** Bedrock 会分别以包含和不包含 `ModelId` 的方式发布指标。在 Bedrock 确定目标模型之前即失败的请求，只会发布不带 `ModelId` 的指标，因此按 `ModelId` 过滤会低估错误数量。同样，以长上下文费率计费的请求，会在 `ModelId + ContextWindow`（维度值为 `1M`）下发布，作为 `ModelId` 的子集，而非独立叠加的序列；若要分离出标准上下文的用量，请用 `ModelId` 减去 `ModelId + ContextWindow`。

启用模型调用日志后，Bedrock 还会在 `AWS/Bedrock`（`Across all model IDs`）下发布日志投递健康指标：`ModelInvocationLogsCloudWatchDeliverySuccess`、`ModelInvocationLogsCloudWatchDeliveryFailure`、`ModelInvocationLogsS3DeliverySuccess`、`ModelInvocationLogsS3DeliveryFailure`、`ModelInvocationLargeDataS3DeliverySuccess` 和 `ModelInvocationLargeDataS3DeliveryFailure`。

### 将模型调用日志投递至 CloudWatch Logs 与 Amazon S3

模型调用日志会为 `bedrock-runtime` 上的 `Converse`、`ConverseStream`、`InvokeModel` 和 `InvokeModelWithResponseStream` 调用捕获完整的请求正文、响应正文和元数据（发往其他端点（例如 `bedrock-mantle`）的调用不会被捕获）。该功能默认禁用；一旦通过控制台或 `PutModelInvocationLoggingConfiguration` 启用后，可使用 `GetModelInvocationLoggingConfiguration` 和 `DeleteModelInvocationLoggingConfiguration` 进行查看和删除，在配置被删除之前，日志会持续投递。

您可以仅将日志投递至 Amazon S3、仅投递至 CloudWatch Logs，或同时投递至两者，前提是目的地位于同一个 AWS 账户和同一个区域。您可以按模态（`Text`、`Image`、`Embedding`、`Video`）进行过滤，需要注意的是，选择某一模态会记录所有支持该模态作为输入、输出或两者的模型。请留意负载大小限制：CloudWatch Logs 事件和 S3 经 gzip 压缩的 JSON 批次，可内联保存最多 100 KB 的 JSON 请求和响应正文。任何超过 100 KB 的 JSON 正文，或图像等二进制数据，都会作为独立对象上传到 S3 的 data 前缀下，因此大型负载和二进制输出必须使用 S3 作为目的地。

每条日志记录都遵循统一的 `ModelInvocationLog` JSON 架构（`schemaVersion`、`timestamp`、`accountId`、`region`、`requestId`、`operation`、`modelId`、`identity.arn`、可选的 `requestMetadata`、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson` 和 `output.outputTokenCount`）。除 `requestMetadata` 只有在调用方提供时才会出现之外，其余字段均自动填充。即使没有自定义标签，您也可以在 CloudWatch Logs Insights 中按 `identity.arn` 分组，将 `input.inputTokenCount` 和 `output.outputTokenCount` 归因到特定的 IAM 角色或会话。

### 知识库摄取日志与护栏指标

若要调试特定文档为何索引失败，请为 Amazon Bedrock 知识库启用投递日志（`APPLICATION_LOGS`）。与模型调用日志不同，知识库日志使用 CloudWatch 投递日志 API（`PutDeliverySource`、`PutDeliveryDestination` 和 `CreateDelivery`，或 CloudFormation 的 `DeliverySource`、`DeliveryDestination` 和 `Delivery`），并且需要 `bedrock:AllowVendedLogDeliveryForResource` 权限。支持的目的地包括 CloudWatch Logs、Amazon S3 和 Amazon Data Firehose，输出格式可为 `json`、`plain`、`w3c`、`raw` 或 `parquet`。对于由结构化数据存储或 Kendra GenAI Index 支撑的知识库，不支持日志投递。

知识库日志会输出两类事件：作业级别的 `StartIngestionJob.StatusChanged`（报告 `ingestion_job_status` 和 `resource_statistics`），以及文档级别的 `StartIngestionJob.ResourceStatusChanged`（报告 `document_location`、`status`、`status_reasons` 和 `chunk_statistics`）。`RESOURCE_IGNORED`、`EMBEDDING_FAILED`、`INDEXING_FAILED` 和 `PARTIALLY_INDEXED` 等资源状态，使 CloudWatch Logs Insights 查询能够立即定位失败的 S3 URI。

Amazon Bedrock Guardrails 会在 `AWS/Bedrock/Guardrails` 命名空间下发布独立的运行时指标，包括 `Invocations`（针对 `ApplyGuardrail`）、`InvocationLatency`、`InvocationClientErrors`、`InvocationServerErrors`、`InvocationThrottles`、`TextUnitCount` 和 `InvocationsIntervened`，以及自动推理指标（`InvokeAutomatedReasoningCheck` 的 `FindingCounts`、`TotalFindings`、`Invocations` 和 `Latency`）。通过维度，您可以按 `Operation`、`GuardrailContentSource`（`Input` 或 `Output`）、`GuardrailPolicyType`（`ContentPolicy`、`TopicPolicy`、`WordPolicy`、`SensitiveInformationPolicy`、`ContextualGroundingPolicy`），以及带有 `GuardrailVersion` 的 `GuardrailArn`，对干预情况进行切分统计。

### 借助 CloudWatch 异常检测实现主动告警

静态阈值难以应对随工作时间上升、深夜下降的生成式 AI 流量。CloudWatch 异常检测会对历史指标数据应用统计与机器学习算法，建立预期值模型，该模型同时考虑趋势以及每小时、每日和每周的季节性。该算法最多使用两周的数据进行训练（不过数据量较少时也可以启用），将模型绑定到特定的指标和统计量（例如 `AVG`），并随着流量的变化持续重新训练。您还可以将重大部署等异常时段排除在训练之外，以免扭曲基线。

您可以设置异常检测阈值，以放宽或收紧预期的灰色带，并在原始指标或指标数学表达式上创建告警，使其在带外的上方、下方或外部触发（`PutAnomalyDetector`）；同时，可以通过带有 `ANOMALY_DETECTION_BAND` 的 `GetMetricData` 以编程方式获取带的上下边界。

| 遥测来源 | CloudWatch 命名空间或目的地 | 捕获的关键信号 | 主要诊断用途 |
|---|---|---|---|
| Bedrock 运行时指标 | `AWS/Bedrock` | `Invocations`、`InvocationLatency`、`TimeToFirstToken`、`InvocationThrottles`、令牌计数 | 实时健康状况、延迟、配额压力 |
| 模型调用日志 | CloudWatch Logs 和/或 Amazon S3 | 完整的提示词/响应 JSON（内联 <= 100 KB）、`identity.arn`、`requestMetadata` | 调用方令牌归因与提示词检查 |
| 知识库日志 | CloudWatch Logs、S3 或 Firehose（`APPLICATION_LOGS`） | `StartIngestionJob.StatusChanged` 和 `ResourceStatusChanged`（`status_reasons`） | 定位被忽略或失败的摄取文件 |
| Guardrails 指标 | `AWS/Bedrock/Guardrails` | `InvocationsIntervened`、`TextUnitCount`、`FindingCounts`、`GuardrailPolicyType` | 跟踪策略拦截和安全单元量 |

## 实践运作方式

为了恢复对失败的合规 PDF 的可见性，运维工程师使用精确的 CloudWatch Logs 投递 API（`PutDeliverySource`、`PutDeliveryDestination` 和 `CreateDelivery`），将知识库投递日志配置到 CloudWatch Logs。工程师首先确保其 IAM 身份具有 `bedrock:AllowVendedLogDeliveryForResource` 和 `logs:CreateDelivery` 权限：

```python
import boto3

logs = boto3.client("logs", region_name="us-east-1")
kb_arn = "arn:aws:bedrock:us-east-1:111122223333:knowledge-base/my-kb-id"
log_group_arn = "arn:aws:logs:us-east-1:111122223333:log-group:/aws/bedrock/kb-ingestion"

source_resp = logs.put_delivery_source(
    name="my-knowledge-base-delivery-source",
    resourceArn=kb_arn,
    logType="APPLICATION_LOGS",
)

dest_resp = logs.put_delivery_destination(
    name="my-knowledge-base-delivery-dest",
    outputFormat="json",
    deliveryDestinationConfiguration={
        "destinationResourceArn": log_group_arn
    },
)

delivery_resp = logs.create_delivery(
    deliverySourceName=source_resp["deliverySource"]["name"],
    deliveryDestinationArn=dest_resp["deliveryDestination"]["arn"],
)
print(delivery_resp["delivery"]["id"])
```

一旦 `APPLICATION_LOGS` 流入 CloudWatch Logs，工程师便运行一条 Logs Insights 查询，筛选 `level = "ERROR" or level = "WARN"` 以及 `event.status = "RESOURCE_IGNORED"`，以读取被跳过 PDF 的 `status_reasons`。与此同时，他们将模型调用日志同时启用到 CloudWatch Logs 和一个加密的 S3 存储桶（这样超过 100 KB 的负载也能成功记录），运行一条按 `identity.arn` 对 `input.inputTokenCount` 分组的 Logs Insights 查询，以找出导致令牌激增的角色；同时移除错误告警上的 `ModelId` 过滤条件，以捕获路由之前的失败；并在 `InputTokenCount` 上附加一个异常检测告警，以动态捕获未来的流量突增。

:::predict CloudWatch 错误警报按 `ModelId` 过滤后一直没有触发，但调用方报告了验证失败，而且该指标没有 `ModelId` 维度。操作员应先检查什么？
从错误警报中移除 `ModelId` 过滤条件，并检查未过滤的错误序列。在 Bedrock 解析出目标模型之前被拒绝的请求可能没有此维度，因此即使应用程序看到错误，带过滤条件的警报也可能漏报。
:::

:::warning 常见误区
- **仅按 `ModelId` 过滤错误告警。** 在 Bedrock 解析出目标模型之前即失败的请求，只会发布不带 `ModelId` 的指标，导致仪表板低估客户端错误和验证错误。
- **将 `EstimatedTPMQuotaUsage` 视为精确的配额容量。** 节流是由输入令牌加 `max_tokens` 的预先预留驱动的，因此仅依赖估算用量指标，可能导致意外的 `InvocationThrottles`。
- **在没有 S3 的情况下将大型负载或图像发送到 CloudWatch Logs。** CloudWatch Logs 仅内联存储最多 100 KB 的 JSON 正文；更大的正文和二进制图像需要使用 S3 目的地，并存放在 data 前缀下。
- **将 `ModelId + ContextWindow` 加到 `ModelId` 总数上。** `ContextWindow`（`1M`）序列是 `ModelId` 的子集，而非额外的计数；将两者相加会重复计算长上下文用量。
- **在不受支持的存储类型上尝试知识库日志投递。** 对于配置了结构化数据存储或 Kendra GenAI Index 的知识库，不支持 `APPLICATION_LOGS` 投递。
:::

:::exam-lens 考试重点
- 了解哪些请求会计入 `Invocations`、`InvocationClientErrors` 和 `InvocationThrottles`，以及为何按 `ModelId` 过滤会掩盖早期失败。
- 记住模型调用日志中 100 KB 内联 JSON 的界限、为何更大的负载和二进制图像必须使用 S3，以及即使没有 `requestMetadata`，`identity.arn` 如何支持调用方归因。
- 区分知识库投递日志（通过 `PutDeliverySource`、`PutDeliveryDestination`、`CreateDelivery` 实现的 `APPLICATION_LOGS`）与模型调用日志（`PutModelInvocationLoggingConfiguration`）。
- 了解 `AWS/Bedrock/Guardrails` 的维度（`GuardrailContentSource`、`GuardrailPolicyType`），以及 CloudWatch 异常检测如何适应生成式 AI 流量的季节性模式。
:::

## 总结

- `bedrock-runtime` 会将运营指标发布到 `AWS/Bedrock`，其中 `Invocations`、配额错误、`InvocationThrottles`、提示词缓存读写以及 `ContextWindow` 子集各有不同的计数语义。
- 模型调用日志会将完整的提示词、响应、令牌计数、`identity.arn` 以及可选的 `requestMetadata` 记录到 CloudWatch Logs 和/或 Amazon S3。
- 知识库投递日志（`APPLICATION_LOGS`）会呈现作业级和文档级的摄取状态，例如 `RESOURCE_IGNORED`、`EMBEDDING_FAILED` 和 `INDEXING_FAILED`。
- 护栏会在 `AWS/Bedrock/Guardrails` 下输出干预、文本单元、延迟以及自动推理结论等指标。
- CloudWatch 异常检测会基于长达两周的数据学习每小时、每日和每周的趋势，无需依赖脆弱的静态阈值，即可在令牌或延迟出现异常变化时发出告警。
