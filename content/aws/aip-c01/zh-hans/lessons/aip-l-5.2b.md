---
id: aip-l-5.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: zh-hans
title: 排查知识库检索、护栏与调用日志问题
summary: 诊断检索分块异常、测试知识库查询、借助护栏跟踪排查误报，并使用模型调用日志审计提示词。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - AgenticRetrieveStream operation
  - optional metadata filters
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases
  checked: 2026-12-06
  expect:
  - child and parent chunks
  - Breakpoint percentile threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - X-Amzn-Bedrock-Trace to ENABLED
  - returned only for the last chunk
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - CloudWatch Logs Insights
  - up to 100 KB in size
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
在 Amazon Bedrock 上部署面向客户的知识库助手之后，生产环境中出现了三个质量缺陷。第一，针对价格表的查询返回的分块数少于请求的 `numberOfResults`，并且若干 PDF 引用缺少页码。第二，关于账单争议的正常客户问题，在到达模型之前就意外被拦截。第三，部分用户请求触发了偏离主题的回答，而开发人员无法看到发送给模型的确切提示词正文。您需要解释分块如何改变检索到的段落，独立测试知识库检索，检查护栏跟踪以消除误报，并启用模型调用日志来审计有问题的提示词。
:::

## 核心知识

### 诊断错误、合并或缺失的检索分块

分块与解析规则直接决定了 `Retrieve` 返回的内容。默认分块会在保留句子边界的前提下，将文本切分为约 300 个令牌的片段；固定大小分块则允许您指定最大令牌数和重叠百分比。选择不分块则会将每个完整文档视为一个分块，这需要您自行预先切分文件，并且无法在引用中看到页码，也无法按 `x-amz-bedrock-kb-document-page-number` 元数据字段进行过滤。

在调试缺失或合并的分块时，有两条有文档记载的行为常常会让团队感到意外：

- **逻辑边界与表格或图表的扩展。** 当文档以 Markdown 形式处理时（即 `.md` 文件、高级或基础模型解析器的输出，或转换后的 HTML），分块器会遵守页面和章节等逻辑边界，即使您提高了令牌上限，也不会跨越这些边界进行合并。如果某个已解析的页面包含表格或图表，且整页或整个表格的长度不超过 10,000 个字符，Amazon Bedrock 知识库会将这一更广泛的上下文附加到该页面的每个分块上。在检索过程中，每个匹配的分块都会被替换为这一更广泛的上下文，而共享同一上下文的分块会合并为单个结果，因此返回的结果数会少于 `numberOfResults`。超过 10,000 个字符时，则不会附加更广泛的上下文，只返回匹配的分块。若要获得表格的分块级结果，请选择不分块，并在自定义转换 Lambda 函数中切分内容。
- **层级分块、语义分块与多模态分块。** 层级分块会以指定的重叠令牌嵌套子分块与父分块；它检索精确的子分块，并将其替换为范围更广的父分块，这同样可能使返回结果数少于请求数。在使用 S3 向量存储桶时，避免使用合计超过 8,000 个令牌的层级分块，因为更广泛的上下文和父分块会计入向量元数据大小限制；同时，应将 `AMAZON_BEDROCK_TEXT` 和 `AMAZON_BEDROCK_METADATA` 定义为不可过滤的元数据键。语义分块会产生额外的基础模型成本，可通过最大令牌数、缓冲区大小（将相邻句子一并嵌入）以及**断点百分位阈值**进行调优（阈值越高，要求的差异越大才会切分，因此会生成数量更少、体积更大的分块）。对于多模态文件，Nova 多模态嵌入会在模型层面以 1 至 30 秒为单位进行分块（默认为 5 秒；即使存在音频，视频文件也以视频时长为准），而 Bedrock Data Automation（BDA）解析器会先将媒体转换为转录文本和场景摘要，再应用标准的文本分块。

### 测试知识库检索与查询行为

在改写系统提示词之前，请先将检索质量与模型生成隔离开来。您可以直接调用 `Retrieve` 操作来检查返回的分块，也可以运行查询并生成的测试，以验证由这些检索段落构成的最终答案。在测试期间，可以附加可选的元数据过滤器，以限制哪些源文档参与检索；还可以测试重排序模型，将更相关的分块推到前面。

测试选项还取决于您运行的是客户托管还是 Amazon Bedrock 托管的知识库。托管知识库通过 `AgenticRetrieveStream` 操作支持智能体式检索，该操作会将复杂查询分解为子查询，并跨数据源迭代检索相关段落。

### 借助测试窗口与跟踪排查护栏误报

当护栏拦截了合法流量时，应先在工作草稿（`DRAFT`）上迭代，然后再发布新的不可变版本。对 `DRAFT` 或新创建版本的更改，在应用程序明确引用该版本标识符之前，永远不会影响生产应用。在控制台中，打开 Guardrails 测试窗口（或 Text playground），选择 `Working draft` 或已保存的版本，选择模型，运行提示词，在 **Guardrail check** 下查看违规计数，然后选择 **View trace**，以检查 **Prompt** 和 **Model response** 标签页。

对于 `InvokeModel`、`InvokeModelWithResponseStream` 或 `Converse` 上的自动化 API 测试，请将 `X-Amzn-Bedrock-Trace` 设为 `ENABLED`，同时设置 `X-Amzn-Bedrock-GuardrailIdentifier` 和 `X-Amzn-Bedrock-GuardrailVersion`，并在 JSON 请求正文中包含 `"amazon-bedrock-guardrailConfig"`。该对象支持用于输入标记的 `tagSuffix`，以及用于 `InvokeModelWithResponseStream` 的 `streamProcessingMode`（`SYNCHRONOUS` 或 `ASYNCHRONOUS`）。若启用了护栏却没有提供 `amazon-bedrock-guardrailConfig`，若禁用了护栏却仍发送 `amazon-bedrock-guardrailConfig`，或使用了非 `application/json` 的 `Content-Type`，Amazon Bedrock 都会拒绝该请求。另请注意，Cohere Command 模型在使用护栏时，仅允许 `num_generations` 等于 1。

在响应中，`amazon-bedrock-guardrailAction` 会报告 `INTERVENED` 或 `NONE`，而 `amazon-bedrock-trace.guardrail` 则详细列出 `modelOutput`、`input` 和 `outputs`。每项评估会进一步细分为：`topicPolicy.topics`、`contentPolicy.filters`（包括 `type`、`confidence`、`filterStrength` 和 `action`）、`wordPolicy`（`customWords` 以及 `PROFANITY` 等 `managedWordLists`）、`sensitiveInformationPolicy`（`piiEntities` 以及显示 `BLOCKED` 或 `ANONYMIZED` 的 `regexes`），以及 `invocationMetrics`（`guardrailProcessingLatency`、`usage` 和 `guardrailCoverage`）。在 `InvokeModelWithResponseStream` 中，护栏跟踪信息仅在最后一个分块中返回。

### 借助模型调用日志审计提示词与响应

模型调用日志默认处于禁用状态。一旦通过控制台或 `PutModelInvocationLoggingConfiguration` 启用（可配合 `GetModelInvocationLoggingConfiguration` 和 `DeleteModelInvocationLoggingConfiguration` 管理），它便会在 `bedrock-runtime` 端点上为 `Converse`、`ConverseStream`、`InvokeModel` 和 `InvokeModelWithResponseStream` 捕获完整的请求、响应和元数据。发送至 `bedrock-mantle` 的调用不会被调用日志捕获。您可以记录 Text、Image、Embedding 和 Video 模态的任意组合。

日志可以发布到 CloudWatch Logs、Amazon S3，或两者同时发布，前提是目标位于同一账户和同一区域。CloudWatch Logs 事件和 S3 经 gzip 压缩的 JSON 批次，会以内联方式存储最多 100 KB 的 JSON 正文；图像等二进制负载，或超过 100 KB 的 JSON 正文，则会作为独立对象上传到 S3 的 data 前缀下，并在日志条目中附带引用。S3 存储桶需要禁用 ACL，以使针对 `bedrock.amazonaws.com` 的存储桶策略（`s3:PutObject`，若使用 SSE-KMS 还需 `kms:GenerateDataKey`）生效；而 CloudWatch Logs 则需要一个授予 `logs:CreateLogStream` 和 `logs:PutLogEvents` 权限的服务角色。

每条 `ModelInvocationLog` 记录（`schemaVersion` 为 `"1.0"`）都包含 `timestamp`、`requestId`、`operation`、`modelId`、`identity.arn`、可选的调用方提供的 `requestMetadata`、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson` 和 `output.outputTokenCount`。通过 CloudWatch Logs Insights 查询（按 `identity.arn` 分组或按令牌计数过滤），或借助 Amazon Athena 分析 S3 对象，可以发现格式错误的提示词、缺失的上下文或异常的调用方流量。

## 实践运作方式

要通过 `InvokeModel` 复现护栏误报并检查已捕获的调用日志负载，请发送一个包含 `amazon-bedrock-guardrailConfig` 的 JSON 请求正文，并设置 `X-Amzn-Bedrock-Trace: ENABLED`，然后在 Python 中解析跟踪和日志字段：

```json
{
  "prompt": "Explain why my billing invoice shows two charges.",
  "amazon-bedrock-guardrailConfig": {
    "tagSuffix": "support-turn",
    "streamProcessingMode": "SYNCHRONOUS"
  }
}
```

一旦跟踪信息或 `ModelInvocationLog` 记录到达，一个轻量的诊断脚本即可精确定位哪一项护栏策略进行了干预，并从日志记录中提取确切的提示词正文和调用方身份：

```python
import json

trace_payload = {
    "amazon-bedrock-guardrailAction": "INTERVENED",
    "amazon-bedrock-trace": {
        "guardrail": {
            "input": {
                "gr-111122223333": {
                    "topicPolicy": {
                        "topics": [{"name": "billing-disputes", "type": "DENY", "action": "BLOCKED"}]
                    },
                    "contentPolicy": {"filters": []},
                    "invocationMetrics": {"guardrailProcessingLatency": 42},
                }
            }
        }
    },
}

log_entry = {
    "schemaType": "ModelInvocationLog",
    "schemaVersion": "1.0",
    "operation": "Converse",
    "modelId": "MODEL_ID",
    "identity": {"arn": "arn:aws:sts::111122223333:assumed-role/SupportApp/session-1"},
    "requestMetadata": {"environment": "production"},
    "input": {"inputContentType": "application/json", "inputBodyJson": {"messages": []}, "inputTokenCount": 25},
    "output": {"outputContentType": "application/json", "outputBodyJson": {}, "outputTokenCount": 150},
}

if trace_payload["amazon-bedrock-guardrailAction"] == "INTERVENED":
    guardrail_data = trace_payload["amazon-bedrock-trace"]["guardrail"]["input"]["gr-111122223333"]
    print("Blocked topics:", guardrail_data["topicPolicy"]["topics"])
    print("Latency ms:", guardrail_data["invocationMetrics"]["guardrailProcessingLatency"])

print("Caller:", log_entry["identity"]["arn"], "Input tokens:", log_entry["input"]["inputTokenCount"])
```

### 排查检索、护栏与日志症状

| 观察到的症状 | 可能原因 | 如何确认 | 建议的修复方式 |
|---|---|---|---|
| 返回的分块数少于 `numberOfResults` | 已解析表格的更广泛上下文，或层级分块中的父分块替换 | 检查分块长度以及 Markdown 或解析器设置 | 对表格使用不分块加自定义转换 Lambda 来实现分块级结果 |
| 引用中缺少页码 | 选择了不分块，从而禁用了 `x-amz-bedrock-kb-document-page-number` | 检查数据源的分块配置 | 改用默认、固定大小、层级或语义分块 |
| 护栏误拦截（假阳性） | 拒绝主题过于宽泛、内容过滤强度或托管词表设置不当 | 将 `X-Amzn-Bedrock-Trace` 设为 `ENABLED`，并检查 `amazon-bedrock-trace` | 优化主题定义，降低过滤强度，并在 `DRAFT` 中测试 |
| 缺少 `ModelInvocationLog` 负载 | 调用发往了 `bedrock-mantle`，或正文超过 100 KB 且未投递至 S3 | 检查端点名称和 `GetModelInvocationLoggingConfiguration` | 记录 `bedrock-runtime` 调用，并在同一区域添加 S3 目的地 |

:::predict 知识库查询请求十条结果，但返回数量较少，而且返回的区块包含经过解析的表格所提供的更广泛上下文。将其判定为检索失败前，操作员应检查什么？
检查区块内容和解析行为，确认是否共享了更广泛的上下文。经过解析的表格或图形可能返回合并了重叠内容的上下文，即使请求的结果上限较高，独立结果的数量也可能减少。
:::

:::warning 常见误区
- **假定 `Retrieve` 始终返回 `numberOfResults` 个结果。** 已解析表格或图表的共享更广上下文，以及层级分块中的父分块替换，会将重复的上下文合并为单个结果。
- **在 S3 向量存储桶上对层级分块使用较高的令牌数。** 合计超过 8,000 个令牌的分块可能触及向量元数据限制，除非您将分块大小控制得更小，并将 `AMAZON_BEDROCK_TEXT` 和 `AMAZON_BEDROCK_METADATA` 设为不可过滤的键。
- **在护栏已禁用时仍发送 `amazon-bedrock-guardrailConfig`。** 在没有启用中的护栏时传入该配置字段、在护栏已启用时省略该字段，或使用非 JSON 的 `Content-Type`，都会引发请求错误。
- **期望在流式响应的前面几个分块中看到护栏跟踪。** 对于 `InvokeModelWithResponseStream`，`amazon-bedrock-trace` 仅出现在最后一个分块中。
- **在 CloudWatch Logs 中查找发送至 `bedrock-mantle` 的调用，或超过 100 KB 的图像。** 调用日志仅捕获 `bedrock-runtime` 操作，而超过 100 KB 的负载或二进制图像需要使用 S3 目的地。
:::

:::exam-lens 考试重点
- 了解为何解析后的 Markdown 表格或图表（最多 10,000 个字符）以及层级分块中子分块到父分块的替换会减少返回结果数，以及为何不分块会移除 `x-amz-bedrock-kb-document-page-number`。
- 知道如何借助 `Retrieve`、重排序、元数据过滤器，以及托管知识库的 `AgenticRetrieveStream`，单独测试检索。
- 掌握护栏跟踪请求头（`X-Amzn-Bedrock-Trace: ENABLED`）、`amazon-bedrock-guardrailConfig` 的规则，以及 `amazon-bedrock-trace` 的结构（`topicPolicy`、`contentPolicy`、`wordPolicy`、`sensitiveInformationPolicy`、`invocationMetrics`）。
- 了解 `bedrock-runtime` 的适用范围、CloudWatch Logs 100 KB 的内联上限、S3 的 ACL 与 KMS 要求，以及 `ModelInvocationLog` 字段（`identity.arn`、`requestMetadata`、`inputBodyJson`、`inputTokenCount`）。
:::

## 总结

- 在调整生成提示词之前，先使用 `Retrieve`、元数据过滤器和重排序器直接测试检索；对于托管知识库，则使用 `AgenticRetrieveStream`。
- 当分块看似缺失时，应考虑 Markdown 表格上下文的附加（最多 10,000 个字符）、层级分块的父分块替换，以及 `no chunking` 选项在元数据方面的取舍。
- 在 `DRAFT` 中使用 `X-Amzn-Bedrock-Trace: ENABLED` 测试护栏变更，并检查 `amazon-bedrock-trace` 策略和 `invocationMetrics`，以解决误报问题。
- 为 `bedrock-runtime` 启用模型调用日志，将其投递到 CloudWatch Logs 以及同一区域的 S3，然后查询 `ModelInvocationLog` 记录，以审计提示词和令牌用量。
