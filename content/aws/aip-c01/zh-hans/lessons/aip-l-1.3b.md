---
id: aip-l-1.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: zh-hans
title: 处理多模态输入并为 Bedrock 模型格式化请求
summary: 借助 Bedrock Data Automation、Amazon Transcribe 和 Amazon Comprehend 提取结构化信号，并使用 Converse、InvokeModel、推理参数和结构化输出来格式化推理调用。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda.html
  title: Transform unstructured data into meaningful insights using Amazon Bedrock Data Automation
  checked: 2026-12-06
  expect:
  - Bedrock Data Automation
  - visual grounding
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda-how-it-works.html
  title: How Bedrock Data Automation works
  checked: 2026-12-06
  expect:
  - InvokeDataAutomationAsync
  - Custom output
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-12-06
  expect:
  - automatic speech recognition
  - PII content redaction
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-entities.html
  title: Entities
  checked: 2026-12-06
  expect:
  - DetectEntities
  - StartEntitiesDetectionJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream
  - additionalModelRequestFields
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - InvokeModelWithResponseStream
  - StartAsyncInvoke
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - probability distribution
  - Stop sequences
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - outputConfig.textFormat
  - additionalProperties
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
一个保险理赔平台需要摄取扫描的 PDF 理赔表格、损坏照片、客户录制的电话以及理赔员的自由文本备注。此前，工程团队串联了多个独立的 OCR 脚本、自定义正则解析器以及特定于模型的 JSON 封装器，每当切换基础模型时都会频繁出现解析异常。新的架构评审要求：在推理之前进行托管式多模态抽取，使用适用于所有模型提供商的统一对话 API，提供经过调优的生成控制，并为下游理赔数据库提供严格的 JSON 模式保证。
:::

## 核心知识

### 借助 Bedrock Data Automation、Transcribe 和 Comprehend 进行多模态抽取

非结构化的企业输入在组装 FM 请求之前通常需要预处理。三项 AWS 服务分别负责这条流水线的不同部分：

- **Amazon Bedrock Data Automation（BDA）。** BDA 通过一个由 API 驱动的统一接口，将非结构化文档、图像、视频和音频转换为结构化数据，无需自行编排独立的抽取模型。它提供内置的视觉定位和置信度分数，以提高结果的可信度。BDA 支持**标准输出**（默认摘要、音频转录以及通过项目调优的视频场景摘要）和**自定义输出**（仅适用于文档、音频和图像，使用预定义的目录蓝图或定义了具体提取字段的自定义蓝图）。您可以在 BDA **项目**中组织配置，并在 `InvokeDataAutomationAsync` API 调用中引用该项目。
- **Amazon Transcribe。** 当工作负载以自动语音识别为核心时，Amazon Transcribe 可以实时（流式）或从 Amazon S3 中（批量）将音频转换为文本。它支持自定义语言模型、多声道音频、说话人分区以及 PII 内容脱敏（脱敏和自定义模型需额外收费）。它按 1 秒为单位计费，没有最低时长要求；在所有运行区域中，它都支持 HIPAA 资格，并可自动识别 PHI 且无额外费用，不过批量和流式功能的可用性因区域而异。
- **Amazon Comprehend 实体。** 为了在提示之前用结构化元数据丰富文本或转录稿，Amazon Comprehend 可使用 `DetectEntities`、`BatchDetectEntities` 或异步的 `StartEntitiesDetectionJob` 检测预定义实体（`COMMERCIAL_ITEM`、`DATE`、`EVENT`、`LOCATION`、`ORGANIZATION`、`OTHER`、`PERSON`、`QUANTITY`、`TITLE`）。每个实体都包含置信度 `Score`、`Type`、`BeginOffset` 和 `EndOffset`，使您的流水线能够过滤掉置信度较低的匹配结果。预定义实体调用要求批次中的所有文档共享同一种主要语言。

### 使用 Converse 与 InvokeModel 格式化请求

所有单轮和对话式的运行时推理都在 `bedrock-runtime` 端点上运行。您可以通过 `GetFoundationModel`（`inputModalities`、`outputModalities`、`responseStreamingSupported`）检查模型的输入输出模态和流式支持情况，并在 `modelId` 中传入基础模型 ID、推理配置文件 ID/ARN、Prompt management ARN 或 Provisioned Throughput ARN。

**Converse API**（`Converse` 和 `ConverseStream`，需要 `bedrock:InvokeModel` 和 `bedrock:InvokeModelWithResponseStream` IAM 权限）为所有支持消息的 Bedrock 模型提供一致的模式，使您无需重写载荷结构即可切换提供商。一个 Converse 请求包括：

- **`messages` 与 `system`。** `messages` 包含一个由 `Message` 对象组成的数组，这些对象交替使用 `role`（`user` 或 `assistant`）以及一个由 `ContentBlock` 项组成的数组：`text`、`image`、`document`、`video`、`cachePoint`、`guardContent`、`reasoningContent`、`toolUse` 和 `toolResult`。`system` 用于设置任务指令或角色设定。请注意，Amazon Nova 模型可在 image、document 和 video 块中接受 Amazon S3 URI（`s3Location`，跨账户存储桶可选填 `bucketOwner`），而其他模型则需要原始 `bytes`（由 AWS SDK 自动进行 base64 编码），并会以验证错误拒绝 `s3Location`。对于 `document` 块，务必同时包含一个配套的 `text` 块并指定 `format`（否则 Bedrock 会抛出 `ValidationException`），并选择中性的 `name`，因为 `name` 字段容易受到提示注入攻击。
- **通用字段与模型专属字段。** 基础参数位于 `inferenceConfig` 中（`maxTokens`、`stopSequences`、`temperature`、`topP`），而 `top_k` 等特定于提供商的选项则放在 `additionalModelRequestFields` 中。您还可以附加 `guardrailConfig`、`toolConfig`、`serviceTier`、用于筛选调用日志的 `requestMetadata`、以 JSON 指针形式给出的 `additionalModelResponseFieldPaths`，以及 `promptVariables`（当 `modelId` 引用 Prompt management 提示词时，请求中不能传入 `system`、`inferenceConfig`、`toolConfig` 和 `additionalModelRequestFields`）。

**Invoke API**（`InvokeModel`、`InvokeModelWithResponseStream`，以及用于异步视频生成的 `StartAsyncInvoke`）要求您为每个模型系列构建原生 `body`：例如，Amazon Titan Text Premier 使用 `inputText` 和 `textGenerationConfig`（`maxTokenCount`、`temperature`）；OpenAI GPT 模型使用 `messages` 和 `max_tokens`；Amazon Titan Image Generator 使用 `taskType` 和 `imageGenerationConfig`；Amazon Titan Text Embeddings V2 使用 `inputText` 和 `embeddingTypes`。对于可移植的多轮和多模态聊天应用，请选择 Converse；当目标是图像生成、嵌入或异步视频等非对话式模态时，请选择 InvokeModel。

### 借助推理参数控制生成

推理参数决定下一个词元的概率分布，或限制输出长度：

- **Temperature。** 调节概率分布。较低的值会使分布更陡峭，从而得到更确定的答案；较高的值会使分布更平坦，增加低概率词元被选中的机会。
- **Top K。** 无论概率分布如何散布，都将候选池大小固定为概率最高的 `K` 个词元（部分模型支持，通过 `additionalModelRequestFields` 或原生 `body` 设置）。
- **Top P。** 从累积概率达到 `P`% 的最小一组高概率词元中动态选择（例如，`0.8` 表示覆盖前 80%）。
- **长度控制。** 响应长度（Converse 中的 `maxTokens`，或原生载荷中的 `max_tokens`/`maxTokenCount`）、词元惩罚，以及**停止序列**，即一旦匹配到指定字符便立即停止生成。

### 借助结构化输出强制生成有效 JSON

基于提示词的 JSON 格式化常常会因模型添加多余文字或遗漏必需键而导致重试循环。Bedrock **结构化输出**会约束解码过程，从而在 `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream`、跨区域推理、批量推理以及 `bedrock-mantle` 上的 Anthropic Messages API 中保证符合模式。您可以通过 JSON Schema 输出启用它（Converse 中使用 `outputConfig.textFormat`；由于 `output_format` 已弃用，InvokeModel 上的 Anthropic Claude 使用 `output_config.format`；开源权重模型使用 `response_format`），也可以使用严格工具调用（在工具定义中设置 `strict: true`）。

Bedrock 会根据 JSON Schema Draft 2020-12 的子集验证模式，并立即以 HTTP 400 拒绝不受支持的功能。以下关键规则和限制适用：

- **强制性对象约束。** 模式中的每个对象都必须设置 `"additionalProperties": false`，否则 Bedrock 会返回 400 `ValidationException`。不支持递归模式、外部 `$ref` 链接、数值边界（`minimum`、`maximum`）、字符串长度边界（`minLength`、`maxLength`），以及正则表达式的前瞻/后顾或反向引用。
- **复杂度限制。** 一个模式最多允许 **12 个可选属性**（即未列入 `required` 的属性），并且最多允许 **16 个联合类型属性**（例如 `["string", "null"]` 或 `anyOf`）。如果您需要超过 12 个可能缺失的字段，请将它们标记为 `required`，并将其中最多 16 个设为可为空。
- **语法编译与词元预算。** 使用新模式的第一个请求最多需要约 90 秒来编译受约束的语法，因此请将客户端读取超时设置为至少 120 秒。编译后的语法会以加密形式缓存 24 小时。务必将 `maxTokens` 或 `max_tokens` 设置得足够高，以容纳完整载荷，因为即使启用了结构化输出，达到词元上限也会导致 JSON 被截断。此外，结构化输出与 Anthropic 模型的引用（citations）功能不兼容。

## 实践运作方式

理赔团队对扫描的理赔资料包使用 BDA 项目，对录制的通话使用 Amazon Transcribe 加 Comprehend，然后调用带有 `outputConfig.textFormat` 的 Bedrock Converse API，以生成有保证的 JSON 理赔记录：

```json
{
  "system": [
    {
      "text": "Extract structured claim details from the adjuster note and attached PDF."
    }
  ],
  "messages": [
    {
      "role": "user",
      "content": [
        {
          "text": "Extract the claim summary and next action from this document."
        },
        {
          "document": {
            "format": "pdf",
            "name": "claim_packet_01",
            "source": {
              "s3Location": {
                "uri": "s3://amzn-s3-demo-bucket/claim.pdf",
                "bucketOwner": "111122223333"
              }
            }
          }
        }
      ]
    }
  ],
  "inferenceConfig": {
    "temperature": 0.2,
    "topP": 0.9,
    "maxTokens": 1500
  },
  "outputConfig": {
    "textFormat": {
      "type": "json_schema",
      "structure": {
        "jsonSchema": {
          "name": "claim_extraction",
          "description": "Extract validated claim fields",
          "schema": "{\"type\":\"object\",\"properties\":{\"claim_id\":{\"type\":\"string\"},\"summary\":{\"type\":\"string\"},\"next_steps\":{\"type\":\"string\"}},\"required\":[\"claim_id\",\"summary\",\"next_steps\"],\"additionalProperties\":false}"
        }
      }
    }
  }
}
```

请注意，`document` 中的 `s3Location` 适用于 Amazon Nova 模型；如果目标是其他模型，则应改为传入原始 `bytes`。

### 比较多模态与推理选项

|| 能力 | 主要 API 或字段 | 最佳使用场景 | 关键约束 |
||---|---|---|---|
|| Bedrock Data Automation | 带项目的 `InvokeDataAutomationAsync` | 多模态文档、图像、视频、音频抽取 | 自定义蓝图仅适用于文档、音频和图像 |
|| Amazon Transcribe + Comprehend | 流式/批量 ASR + `DetectEntities` | 专用语音转录、PII 脱敏、实体偏移量 | Comprehend 批量调用要求每个批次只使用一种语言 |
|| Converse API | `Converse`、`ConverseStream` | 跨 FM 的可移植多轮和多模态聊天 | 除非列在 `additionalModelResponseFieldPaths` 中，否则会丢弃原生字段 |
|| Invoke API | `InvokeModel`、`StartAsyncInvoke` | 嵌入、图像生成、异步视频、原生载荷 | 请求 `body` 模式因模型提供商而异 |

:::predict 发票提取结果是有效 JSON，但总额字段与源页面上显示的金额不一致。工作流可以将发票标记为已付款吗？
不能。有效 JSON 只能确认响应结构正确。应暂停付款操作，保留来源引用，并将差异交由人员核验，确认前不得更改任何财务状态。
:::

根据下一阶段所需信息选择处理步骤。对于录制的客户通话，Transcribe 可以生成供后续分析检查的文本。Comprehend 可以识别文本中受支持的语言信号，Bedrock Data Automation 可以从受支持的多模态文档中提取结构化信息。将原始来源引用和转换状态与提取结果一起保存，以便评审人员在字段不明确时返回来源核查。提取置信度高或响应格式正确，都不能保证该值适用于业务决策。

推理时，如果需要跨受支持模型使用一致的对话接口，可使用 Converse；如果必须采用提供商专用的请求格式，则使用 InvokeModel。发送前验证输入，存储或据此采取行动前验证结构化输出。架构检查可以发现字段缺失或类型错误，但无法证明事实准确。将格式错误的输出视为可供评审的失败，保留安全的重试策略，并且在应用完成业务验证之前，不要触发下游变更。模型参数应与任务相匹配，并使用相同的代表性输入集比较变更。

```oca-lab
{
  "id": "aip13b-branch-01",
  "type": "branch",
  "title": "评审运维决策",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "文档提取结果中的金额符合架构要求，但与源图像不一致。应用应如何处理？",
      "choices": [
        {
          "label": "暂停下游操作，并将差异交由人员核查来源。",
          "verdict": "best",
          "outcome": "核实前，来源仍是权威依据。",
          "explain": "结构有效并不能证明提取值正确。",
          "next": "second"
        },
        {
          "label": "JSON 验证已通过，因此接受该字段。",
          "verdict": "avoid",
          "outcome": "错误值可能触发业务操作。",
          "explain": "架构检查验证的是格式，不是事实准确性。"
        }
      ]
    },
    "second": {
      "prompt": "修正后的提取结果已准备好进行推理。哪种请求路径适合使用通用的跨模型对话接口？",
      "choices": [
        {
          "label": "模型成功返回后就跳过响应检查。",
          "verdict": "avoid",
          "outcome": "格式错误或内容不完整可能被忽略。",
          "explain": "调用成功不代表业务数据有效。"
        },
        {
          "label": "使用 Converse，并在存储前验证结构化响应。",
          "verdict": "best",
          "outcome": "应用使用一致的请求路径并检查结果。",
          "explain": "Converse 为受支持的提供商提供统一接口。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 Converse 中向非 Nova 模型传递 `s3Location`。** 只有 Amazon Nova 模型在 `image`、`document` 和 `video` 内容块中接受 S3 URI；其他模型会以验证错误拒绝它们。
- **在 `document` 块中省略 `format` 或使用不可信的文件名。** Bedrock 不会从 `name` 或 S3 扩展名推断格式，而且模型可能会将 `name` 字符串当作提示指令来执行。
- **在结构化输出中遗漏 `"additionalProperties": false`。** 在任何嵌套对象上省略它都会触发 400 `ValidationException`，而可选属性超过 12 个则会在语法编译阶段失败。
- **在首次结构化输出调用中保留 SDK 的默认读取超时。** 首次语法编译可能需要约 90 秒；请将客户端读取超时设置为至少 120 秒。
- **对视频使用自定义 BDA 蓝图。** 标准输出支持文档、图像、视频和音频，而自定义输出蓝图仅支持文档、音频和图像。
:::

:::exam-lens 考试重点
- 了解 BDA 标准输出与自定义输出的区别（蓝图、项目、`InvokeDataAutomationAsync`、视觉定位）、Amazon Transcribe 批量与流式的区别以及 PII/PHI 功能，以及 Amazon Comprehend 实体检测 API 和置信度分数。
- 了解 `Converse`/`ConverseStream`（统一的 `messages`、`ContentBlock`、`inferenceConfig`、`additionalModelRequestFields`）与 `InvokeModel`/`StartAsyncInvoke` 在结构上的差异。
- 了解 `temperature`、`Top K`、`Top P` 和 `stopSequences` 如何改变词元选择和输出长度。
- 了解结构化输出的配置（`outputConfig.textFormat`、`output_config.format`、`response_format`、`strict: true`）、Draft 2020-12 规则（`additionalProperties: false`、12 个可选属性和 16 个联合类型属性的限制），以及 90 秒编译和 24 小时缓存的行为。
:::

## 总结

- Bedrock Data Automation 通过 `InvokeDataAutomationAsync` 从多模态文件中提取标准或由蓝图驱动的自定义结构化输出；Transcribe 和 Comprehend 则负责专门的 ASR、脱敏和实体偏移量提取。
- Converse API 为 Bedrock 模型统一了对话式和多模态请求；而 `InvokeModel` 面向模型原生载荷、嵌入、图像和异步视频（`StartAsyncInvoke`）。
- 推理参数（`temperature`、`Top K`、`Top P`、`maxTokens`、`stopSequences`）在确定性与多样性之间取得平衡，并控制输出边界。
- 当模式强制执行 `additionalProperties: false`、保持在复杂度限制之内，并留出足够的编译超时和 `maxTokens` 时，结构化输出可保证符合模式的 JSON 和严格的工具参数。
