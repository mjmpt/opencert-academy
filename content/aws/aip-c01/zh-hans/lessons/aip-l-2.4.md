---
id: aip-l-2.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: zh-hans
title: 调用基础模型 API：InvokeModel、Converse、流式传输与令牌计数
summary: 在 InvokeModel 与 Converse 之间做出选择，流式传输响应，调整推理参数，强制执行结构化输出，并在 Amazon Bedrock 上统计令牌数。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - bedrock-runtime endpoint only
  - InvokeModel or InvokeModelWithResponseStream
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - Using the Converse API
  - JSON Pointer paths
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - Randomness and diversity
  - cumulative probability distribution
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - JSON Schema output format
  - 12 optional properties
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - CountTokens API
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
您的平台团队正在 Amazon Bedrock 上构建一个订单分诊服务。早期原型直接使用特定提供商的载荷调用 `InvokeModel`，硬编码了 `temperature` 设置，并通过正则表达式从自由格式的模型回复中提取 JSON 字段。在预发布环境中暴露出两个问题：切换到第二个模型系列后，请求序列化器和响应解析器失效；格式错误的 JSON 迫使团队进行代价高昂的重试，消耗了每分钟令牌配额。产品相关方还希望在网页控制台中实时流式显示令牌，并在计费发生之前通过预检令牌检查，让超大工单快速失败。您需要使用 Bedrock Runtime API 重新设计推理层，使多模型调用实现标准化，干净地流式传输增量内容，强制输出符合架构的有效 JSON，并提前统计输入令牌数。
:::

## 核心知识

### InvokeModel 与 Converse 的对比

Invoke API 和 Converse API 都仅在 `bedrock-runtime` 端点上运行。Invoke API 提供用于同步单提示词调用的 `InvokeModel`、用于流式响应的 `InvokeModelWithResponseStream`，以及用于异步视频生成的 `StartAsyncInvoke`。使用 `InvokeModel` 时，您需要传入 `modelId`（可以是基础模型 ID、推理配置文件 ID 或 ARN、Prompt management ARN、预置吞吐量 ARN，或自定义模型的预置吞吐量 ID），以及按目标模型原生 JSON 结构格式化的 `body` 字符串。由于每个提供商对提示词、图像和参数的载荷键定义各不相同，更换模型就需要重写序列化器和响应解析器。请注意，如果您在 `InvokeModel` 的 `modelId` 中提供 Prompt management ARN，则您传入的任何 `body` 字段都会被忽略。

Converse API（`Converse` 和 `ConverseStream`）为所有支持消息的 Amazon Bedrock 模型提供统一的接口，让您只需编写一次应用程序代码，即可在不更改载荷架构的情况下切换模型。调用 `Converse` 需要 `bedrock:InvokeModel` IAM 权限，调用 `ConverseStream` 则需要 `bedrock:InvokeModelWithResponseStream`。一个 Converse 请求包含 `modelId`、`messages`、可选的 `system` 指令（`SystemContentBlock`）、`inferenceConfig`、`additionalModelRequestFields`、`guardrailConfig`、`toolConfig`、`additionalModelResponseFieldPaths`、`requestMetadata`（记录在调用日志中的键值标签），以及 `serviceTier`（`reserved`、`priority`、`default` 或 `flex`）。`messages` 中的每一项都包含一个 `role`（`user` 或 `assistant`），以及一个由 `ContentBlock` 对象组成的 `content` 数组，支持 `text`、`image`、`document`、`video`、`cachePoint`、`guardContent`、`reasoningContent`、`toolUse` 和 `toolResult`。

对于多模态的 `Converse` 请求，AWS SDK 会自动处理原始 `bytes` 的 base64 编码，而 Amazon Nova 模型还接受 `s3Location` URI（需要 `s3:GetObject` 权限，若是跨账户存储桶还需要 `bucketOwner`）。发送 `document` 块时，您必须显式指定 `format`，因为 Bedrock 从不会根据 `name` 或 S3 URI 扩展名推断格式，并且必须附带一个 `text` 块。为防范通过文件名进行的提示词注入，请保持文档 `name` 中立。另请注意，`Converse` 会将响应规范化为 `output`、`stopReason`、`usage` 和 `metrics`。如果您仍需要特定于提供商的原生字段，例如 Anthropic Claude 的 `stop_sequence`，请在 `additionalModelResponseFieldPaths` 中传入 JSON Pointer 路径（RFC 6901），Bedrock 会将这些字段呈现在 `additionalModelResponseFields` 中。

### 使用 ConverseStream 与 InvokeModelWithResponseStream 进行流式传输

交互式聊天和副驾驶界面应当流式传输令牌，而不是阻塞等待完整补全结束。在 Python SDK（Boto3）中，`invoke_model_with_response_stream` 会产生原始 JSON 数据块，其内部结构因提供商而异；而 `converse_stream` 则会发出统一的、带类型的事件序列。请注意，AWS CLI 不支持流式操作。

在 `ConverseStream` 中，`stream` 字段发出的事件具有可预测的顺序：

1. `messageStart` 在开始时发送一次，并带有助手的 `role`。
2. 对于每个内容块（按 `contentBlockIndex` 分组），流会发出 `contentBlockStart`（用于工具使用）、一个或多个携带增量 `text`、`reasoningContent` 或部分 `toolUse` JSON 的 `contentBlockDelta` 事件，以及一个结束的 `contentBlockStop`。
3. `messageStop` 发送一次，并附带 `stopReason`（例如 `end_turn` 或 `max_tokens`）。
4. `metadata` 最后发送，包含最终的 `usage`（`inputTokens`、`outputTokens`、`totalTokens`，以及在提示词缓存启用时的缓存读取和写入计数）和 `metrics`（`latencyMs`）。

在流式传输 `reasoningContent` 时，请记住保留返回的 `signature`，并在多轮对话中将其与所有未经修改的先前消息一起发回，因为更改早期消息会导致后续的 `Converse` 调用出错。

### 推理参数与模型特定字段

推理参数决定下一个令牌的概率分布，并限制输出长度。在 `Converse` 中，常用参数位于 `inferenceConfig` 中：`temperature`、`topP`、`maxTokens` 和 `stopSequences`。降低 `temperature` 会使概率质量函数更加陡峭，使模型倾向于选择概率更高、更具确定性的令牌；提高 `temperature` 则会使分布更平坦，增加多样性。`topP` 会将采样限制在累积概率分布达到 P 百分比的最小一组候选令牌中（例如，`0.8` 保留前 80%），因此候选池的大小会在每一步发生变化。

某些模型还公开了未包含在 `inferenceConfig` 中的额外参数，例如 `top_k`（无论概率分布如何，都将候选池固定为前 K 个令牌）、长度或重复惩罚，或最小令牌数。在 `Converse` 中，请通过 `additionalModelRequestFields` 传递这些特定于模型的设置（例如 `{"top_k": 200}`）；使用 `InvokeModel` 时，则将其放入原生 `body` 中。如果您在 `Converse` 或 `ConverseStream` 中引用 Prompt management ARN，则无法在调用中传递 `inferenceConfig`、`additionalModelRequestFields`、`system` 或 `toolConfig`，因为这些设置属于已存储的提示词版本；此时应改为传递 `promptVariables` 来填充占位符。

### 用于验证 JSON 的结构化输出

结构化输出可保证模型响应符合 JSON Schema Draft 2020-12 的子集或严格的工具定义，从而消除脆弱的正则后处理和重试循环。您可以在 `Converse` 和 `ConverseStream` 上使用 `outputConfig.textFormat` 启用 JSON Schema 输出格式；在 `InvokeModel` 上，针对 Anthropic Claude 使用 `output_config.format`（替代已弃用的 `output_format` 字段）；针对开放权重模型则使用 `InvokeModel` 上的 `response_format`。对于函数调用，请在每个工具规范中添加 `strict: true`，使工具名称和输入参数遵循您的架构。结构化输出还可直接适用于跨区域推理和批量推理，并可在 `bedrock-mantle` 端点上与 Anthropic Claude 配合使用。

生产环境的实现必须遵守结构化输出的四项已记载约束：

- **严格的对象封闭。** 架构中的每个对象都必须设置 `"additionalProperties": false`。若省略该设置或将其设为其他值，会立即触发 HTTP 400 `ValidationException`。
- **支持的子集与正则规则。** 支持基本类型（`object`、`array`、`string`、`integer`、`number`、`boolean`、`null`）、`enum`、`const`、`anyOf`、`allOf`（有限制）、内部 `$ref`/`$defs`、字符串格式（`date-time`、`email`、`uuid` 等）、`minItems`（0 或 1），以及 `pattern`（不含前后查找或反向引用）。不支持递归架构、外部 `$ref`、`minimum`/`maximum`、`minLength`/`maxLength`，以及强制执行的 `default` 值。
- **复杂度限制与编译延迟。** 架构最多允许 12 个可选属性（未列在 `required` 中的属性，统计所有嵌套对象），以及最多 16 个联合类型属性（如 `["string", "null"]` 之类的 `type` 数组或 `anyOf`）。若要为超过 12 个可为空的字段建模，请将它们放入 `required` 中，并使用可为空的类型数组（最多 16 个）。使用新架构的第一个请求会编译一个受约束的解码语法，该过程最长可能需要约 90 秒，之后会缓存 24 小时（使用 AWS 托管密钥加密）。请将 SDK 客户端的读取超时设置为至少 120 秒，以免首次编译时超时。
- **令牌预算与功能冲突。** 将 `maxTokens`（或 `max_tokens`）设置得足够高，以容纳整个 JSON 载荷；如果生成因 `max_tokens` 而停止，JSON 将被截断。对于 Anthropic 模型，请勿将结构化输出与引用（citations）结合使用，否则会返回 400 错误。

### 推理前的令牌计数

`bedrock-runtime` 上的 `CountTokens` 可在您发送 `InvokeModel` 或 `Converse` 请求之前，计算该请求将消耗的精确输入令牌数，且不产生费用。由于不同模型系列的分词策略各不相同，您必须始终传入目标 `modelId`，以及格式为 `invokeModel.body`（一个 JSON 字符串）或 `converse`（一个包含 `messages` 和可选 `system` 块的 JSON 对象）的 `input` 载荷。调用方同时需要 `bedrock:CountTokens` 和 `bedrock:InvokeModel` 两项 IAM 权限。使用 `CountTokens` 可以估算请求成本、修剪接近上下文或配额上限的提示词，并规划 TPM 容量。

有一个重要的边界情况适用于仅通过跨区域推理（CRIS）在 `bedrock-runtime` 上提供的 Anthropic Claude 模型。由于这些模型在 `bedrock-runtime` 上没有针对 `CountTokens` 的特定区域端点，AWS SDK 对 `count_tokens` 的调用会返回验证错误。此时，请改为向 `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens` 发送经过 SigV4 签名的 HTTP POST，或发送带 API 密钥（`x-api-key` 标头）的请求。该操作需要 `bedrock-mantle:CountTokens` IAM 操作，其范围限定为 Amazon Bedrock 项目资源（`arn:aws:bedrock-mantle:<region>:<account-id>:project/<project-name>`）。

## 实践运作方式

为了对订单分诊服务进行标准化，请配置一个 `bedrock-runtime` Boto3 客户端，并将读取超时设置为 120 秒，以承受首次的语法编译。在调用模型之前，将 `Converse` 的消息和系统提示词传递给 `count_tokens`，以验证工单是否符合令牌预算。然后调用 `converse`，其中 `inferenceConfig` 设置为确定性提取，`outputConfig` 强制执行 `additionalProperties: false`：

```python
import json
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(read_timeout=120)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

schema = {
    "type": "object",
    "properties": {
        "order_id": {"type": "string"},
        "priority": {"type": "string", "enum": ["low", "normal", "urgent"]},
        "summary": {"type": "string"},
    },
    "required": ["order_id", "priority", "summary"],
    "additionalProperties": False,
}

system_prompts = [
    {"text": "Extract structured triage fields from customer order tickets."}
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Order ORD-4821 arrived damaged. Need replacement today."}],
    }
]

token_count = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"messages": messages, "system": system_prompts}},
)
print(f"Estimated input tokens: {token_count['inputTokens']}")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"temperature": 0.0, "maxTokens": 512},
        outputConfig={
            "textFormat": {
                "type": "json_schema",
                "structure": {
                    "jsonSchema": {
                        "name": "order_triage",
                        "description": "Order triage extraction payload",
                        "schema": json.dumps(schema),
                    }
                },
            }
        },
    )
    print(response["output"]["message"]["content"][0]["text"])
    print("Stop reason:", response["stopReason"])
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

如果团队之后将 `MODEL_ID` 切换为另一个受支持的模型，则无需更改任何请求或响应解析代码。对于交互式 UI 响应，可将 `converse` 替换为 `converse_stream`，并在 `contentBlockDelta` 文本块到达时逐个渲染。

### 选择合适的 Bedrock 推理 API

|| 操作 | 端点 | 载荷格式 | 最适合的场景 |
||---|---|---|---|
|| `InvokeModel` | `bedrock-runtime` | 模型原生 JSON `body` | 嵌入、图像生成或模型特定功能 |
|| `InvokeModelWithResponseStream` | `bedrock-runtime` | 模型原生 JSON `body` | 使用提供商原生数据块结构进行流式传输 |
|| `Converse` | `bedrock-runtime` | 统一的 `messages` 和 `system` | 可移植的多轮文本、多模态、工具使用和 JSON 架构 |
|| `ConverseStream` | `bedrock-runtime` | 统一的 `messages` 和 `system` | 跨多个模型提供商的实时流式 UI |
|| `StartAsyncInvoke` | `bedrock-runtime` | 模型原生异步载荷 | 稍后获取结果的异步视频生成 |
|| `CountTokens` | `bedrock-runtime` 或 `bedrock-mantle` | `invokeModel.body` 或 `converse` | 免费的预检输入令牌计数和提示词规模评估 |

:::predict 在暂存环境变更期间，团队从一个受支持的模型系列切换到另一个，发现响应解析器失败。同一服务还需要在控制台实时显示文本，并输出机器可读的分诊字段。哪些 API 和输出选项能满足这些需求？
使用 Converse 为受支持的模型提供统一消息接口；如果控制台需要增量事件，则使用 ConverseStream。按照架构请求结构化 JSON，并将对象设为封闭结构，把 additionalProperties 设为 false，同时为完整负载提供足够的 maxTokens。如果需要在推理前进行预算检查，则先统计输入 token 数量。
:::

:::warning 常见误区
- **在结构化输出中省略 `additionalProperties: false`。** `outputConfig.textFormat` 或 `output_config.format` 中的每个 JSON 对象都必须显式将 `additionalProperties` 设为 `false`，否则 Bedrock 会以 400 `ValidationException` 拒绝该请求。
- **对新架构使用默认的 SDK 读取超时。** 首次语法编译在缓存 24 小时之前最长可能需要约 90 秒，因此较短的 HTTP 读取超时会导致首次请求失败。
- **在受架构约束的调用中将 `maxTokens` 设置得过低。** 当生成先达到 `maxTokens` 时，响应会以 `max_tokens` 停止，并返回被截断且无法解析的 JSON，即使已启用结构化输出。
- **在带有 Prompt management ARN 的请求中传递 `inferenceConfig`。** 当 `Converse` 或 `ConverseStream` 中的 `modelId` 指向已存储的提示词时，不允许使用 `inferenceConfig`、`system`、`toolConfig` 和 `additionalModelRequestFields`。
- **对仅限 CRIS 的 Claude 模型调用 `bedrock-runtime` 的 `CountTokens`。** 在 `bedrock-runtime` 上仅通过跨区域推理提供的模型，在 `count_tokens` 上会验证失败；应改为以 `bedrock-mantle` 的计数令牌端点为目标。
- **使用推理模型时修改对话历史。** 更改早期消息会使 `reasoningText.signature` 哈希失效，并导致后续的 `Converse` 请求失败。
:::

:::exam-lens 考试重点
- 了解何时为了多模型可移植性、统一的 `usage` 和 `metrics`，以及 `additionalModelResponseFieldPaths` 的 JSON Pointer，而优先选择 `Converse` 和 `ConverseStream`，而非 `InvokeModel`。
- 了解 `ConverseStream` 的事件序列（`messageStart`、`contentBlockStart`、`contentBlockDelta`、`contentBlockStop`、`messageStop`、`metadata`），以及 AWS CLI 不支持流式传输。
- 了解 `temperature`、`topP`、`topK`（通过 `additionalModelRequestFields`）、`maxTokens` 和 `stopSequences` 如何影响下一个令牌的采样以及输出长度。
- 了解结构化输出的参数（`outputConfig.textFormat`、`output_config.format`、`response_format`、`strict: true`）、架构限制（12 个可选属性、16 个联合类型字段、`additionalProperties: false`），以及 90 秒的首次编译窗口。
- 了解 `CountTokens` 是免费的，需要同时具备 `bedrock:CountTokens` 和 `bedrock:InvokeModel` 权限，并且对于仅限 CRIS 的 Claude 模型应回退到 `bedrock-mantle`。
:::

## 总结

- `InvokeModel` 使用特定于模型的载荷，而 `Converse` 和 `ConverseStream` 则在各提供商之间标准化消息、系统提示词、推理参数、工具和护栏。
- `ConverseStream` 发出有序的事件，最后是携带令牌用量和 `latencyMs` 的 `messageStop` 和 `metadata`。
- 对于跨模型参数（`temperature`、`topP`、`maxTokens`、`stopSequences`）使用 `inferenceConfig`，对于 `top_k` 等特定于提供商的控制项则使用 `additionalModelRequestFields`。
- 当架构保持在 12 个可选属性、16 个联合类型字段和 `additionalProperties: false` 的范围内时，结构化输出可保证符合 JSON Schema Draft 2020-12，并保证工具参数严格有效。
- `CountTokens` 在 `bedrock-runtime` 上以零推理成本精确估算输入令牌数；对于仅限 CRIS 的 Anthropic Claude 模型，则应改用 `bedrock-mantle`。
