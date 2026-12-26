---
id: aip-l-4.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: zh-hans
title: Amazon Bedrock 成本优化：令牌计数、缓存、路由、批处理与蒸馏
summary: 在调用模型之前统计输入令牌、缓存重复的提示词前缀、动态路由提示词、运行批处理作业以及蒸馏模型，从而降低 Amazon Bedrock 的推理支出。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - CountTokens API
  - bedrock-mantle endpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Implicit Prompt Caching
  - Explicit Prompt Caching
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - InvokeModel or Converse API format
  - provisioned models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
  title: Understanding intelligent prompt routing in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - default prompt routers
  - response quality difference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Customize a model with distillation in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - teacher model
  - invocation logs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-management.html
  title: Track usage and costs in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Per-request metadata tagging
  - CUR 2.0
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
一个 SaaS 客户运营团队运行着三个 Amazon Bedrock 工作负载：一个交互式支持副驾驶，每轮用户对话都会附带 3,500 个令牌的系统提示词和工具目录；一个每晚运行、用于对 200,000 张支持工单进行分类的流水线；以及一个查询路由器，它会把每个英文常见问题和复杂的故障排查问题都发送给某个模型系列中最昂贵的模型。财务部门发现月度成本急剧上升，原因包括：未经统计的超大输入、相同提示词前缀被按全价重复处理、夜间批处理作业却使用同步的实时调用，以及模型选择的资源配置过高。您需要应用 Bedrock 令牌计数、提示词缓存、智能提示词路由、批量推理和模型蒸馏，在降低推理成本的同时，保持每个提示词的成本归因完整。
:::

## 核心知识

### 在推理之前估算并归因令牌成本

输入令牌和输出令牌都会产生推理费用，并计入您的每分钟和每日配额。`bedrock-runtime` 上的 `CountTokens` API 可以在您运行推理之前，计算某个请求将消耗的确切输入令牌数，且不产生费用。由于不同模型系列的分词方式各不相同，因此请始终同时传入目标 `modelId`，以及 `invokeModel.body` JSON 字符串或 `converse` 对象（`messages` 和 `system`）之一。调用方需要同时具备 `bedrock:CountTokens` 和 `bedrock:InvokeModel` 两项 IAM 权限。

有一条关键边界适用于仅能通过跨区域推理（CRIS）在 `bedrock-runtime` 上使用的 Anthropic Claude 模型。由于这些模型在 `bedrock-runtime` 上的 `CountTokens` 没有针对特定区域的端点，因此通过 SDK 调用 `count_tokens` 会失败并返回验证错误。此时，应改为发送经 SigV4 签名的 HTTP POST 请求（需要限定于 Project ARN 的 `bedrock-mantle:CountTokens` 权限），或发送带有 `x-api-key` 的请求，请求地址为 `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens`。请注意，`bedrock-mantle` 的计数端点会严格验证请求架构，并以 HTTP 400 拒绝不受支持的模型字段。

要验证成本优化是否真正降低了每次调用的支出，请将令牌计数与 Amazon Bedrock 成本跟踪结合使用。原生方法（IAM 主体归因、应用推理配置文件、Projects 和 Workspaces）会在 AWS Cost Explorer 和 CUR 2.0 中按用量类型、按天汇总账单金额；而逐请求的元数据标记则会在模型调用日志中按每次调用记录键值标签，以便进行精细的令牌分析。

### 使用提示词缓存降低输入令牌成本

提示词缓存允许受支持的模型复用较长且重复出现的提示词前缀，而不必在每一轮对话中重新处理，从而降低输入令牌成本和响应延迟。Amazon Bedrock 支持两种模式：

- **隐式提示词缓存（Implicit Prompt Caching）。** Bedrock 与模型会自动尝试复用匹配的提示词前缀，而无需您在请求中添加缓存标记。这是尽力而为的机制，即相同前缀并不保证会命中缓存。Amazon Nova 模型对文本提示词提供隐式缓存，但不会报告缓存用量字段，也不会对缓存读取计费；OpenAI GPT-5.5 及更早的模型会自动尝试缓存长度为 1,024 个令牌或以上的前缀，不收取缓存写入费用，并且缓存读取享有折扣。
- **显式提示词缓存（Explicit Prompt Caching）。** 您需要放置缓存检查点（在 `Converse` 中使用 `cachePoint`，对于受支持的 Claude 模型可在内容块上使用 `cache_control` 或使用顶层自动缓存，对于 OpenAI GPT-5.6 及更高版本则使用 `prompt_cache_breakpoint` 配合 `prompt_cache_options.mode`），以精确标记可复用的边界。

对于计费的缓存，写入缓存的令牌按该模型的缓存写入费率计费（该费率可能高于标准费率，例如 OpenAI GPT-5.6+ 为未缓存输入的 1.25 倍），缓存命中按折扣后的缓存读取费率计费，其余令牌则按标准输入费率计费。在 `Converse` 中，`inputTokens` 仅报告未缓存的令牌，因此输入令牌总数等于 `inputTokens + cacheReadInputTokens + cacheWriteInputTokens`。在 OpenAI Responses API 的响应中，`input_tokens` 已包含 `cached_tokens` 和 `cache_write_tokens`。对于 Anthropic 和 OpenAI 的缓存模型，从缓存中读取的令牌不计入速率限制。

请遵循准确的放置和 TTL 规则，以避免静默未命中或报错：

- **前缀顺序。** 检查点按 `tools`、`system`、`messages` 的顺序求值，最小令牌阈值（取决于模型，从 512 到 4,096 个令牌不等；Nova 上最大为 20K 个令牌）在每个检查点之前累计生效。修改 `tools` 会使已缓存的 `system` 和 `messages` 失效。每个请求最多允许 4 个检查点（或 4 次写入），并且 Claude 的回溯检查大约会覆盖检查点之前的 20 个内容块。
- **TTL 行为。** Claude 和 Nova 的默认 TTL 为 5 分钟（每次命中时重置）；GPT-5.6+（将 `prompt_cache_options.ttl` 设为 `"30m"`）和 Amazon Ergo-1.0 的默认 TTL 为 30 分钟。受支持的 Claude 模型接受 `"ttl": "1h"`，这适用于后续轮次在 5 分钟到 1 小时之间到达的场景；TTL 较长的条目必须始终排在 TTL 较短的条目之前，并且向仅支持 5 分钟 TTL 的模型发送 `ttl` 会触发 `ValidationException`。
- **端点限制。** 提示词缓存仅适用于按需端点，绝不能与批量推理 API 一起使用；缓存条目存在于处理服务器上（高需求的跨区域路由可能导致写入缓存而非读取缓存）。

### 智能提示词路由

Amazon Bedrock 智能提示词路由提供一个无服务器的单一端点，它会针对每个传入的提示词预测回答质量，并在同一模型系列的两个模型之间动态路由（支持的模型包括 Amazon Nova 和 Meta Llama 系列，具体取决于区域）。您可以立即使用 Amazon Bedrock 默认的提示词路由器，也可以通过 `CreatePromptRouter`（`create-prompt-router` CLI）创建已配置的路由器，并指定 `--models`、`--fallback-model` 和 `--routing-criteria`（`responseQualityDifference`）。

例如，若将 Amazon Nova Lite 设置为备用模型，并与 Amazon Nova Pro 搭配使用，且响应质量差异阈值为 10%，那么只有当 Nova Pro 预测的响应质量超过 Nova Lite 10% 以上时，路由器才会将请求转发给 Nova Pro；否则，由 Nova Lite 以较低成本作答。需牢记三项有文档记载的限制：智能提示词路由仅针对英文提示词进行了优化；无法根据您应用特定的性能数据动态调整；并且其在专业领域中的表现依赖于初始训练数据。

### 面向高吞吐异步工作负载的批量推理

当数千条提示词不需要即时回复时，批量推理会异步处理存储在 Amazon S3 中的 JSONL 输入文件，并将输出文件写回 S3（通过 EventBridge 发送通知，以避免轮询）。您可以使用 `InvokeModel` 或 `Converse` 来格式化记录，结构化输出在这两种调用类型中均可使用。在设计时有两项约束需要注意：批量推理不支持预配吞吐量模型；使用 `Converse` 调用类型的批处理作业不支持工具调用（`toolConfig` 会以 HTTP 400 失败；若您的批处理作业需要工具调用，请使用 `InvokeModel` 调用类型并采用模型原生的负载格式）。

### 模型蒸馏：更小、更快、更便宜的模型

模型蒸馏将特定任务的能力从更大、能力更强的教师模型转移到更小、更快、成本效率更高的学生模型。Amazon Bedrock 模型蒸馏会自动生成教师模型的回答，可选择应用专有的数据合成技术（最多可将训练数据集扩展到 15,000 个提示词-回答对，合成的教师调用按教师模型的按需费率计费）、将数据划分为训练集和验证集，并对仅您的账户可访问的私有学生模型进行微调。

您可以提供 `.jsonl` 格式的输入提示词（可选择包含黄金提示词-回答对），也可以复用经 `requestMetadata` 过滤后的生产环境 CloudWatch Logs 或 S3 调用日志。如果您直接从调用日志中提取提示词-回答对，只要蒸馏作业中指定的教师模型与日志中记录的模型一致，Bedrock 就会跳过重新生成教师回答的步骤，从而节省教师推理成本。

## 实践运作方式

在发送支持副驾驶请求之前，应用会使用 `count_tokens` 检查输入令牌量（以便在计费前修剪超大提示词），在较长的静态系统指令之后立即放置 `cachePoint`，并附加 `requestMetadata`，使调用日志能够记录每个工作负载的令牌用量：

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
TOKEN_BUDGET = 8000
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

system_blocks = [
    {"text": "You are a support operations assistant. " * 250},
    {"cachePoint": {"type": "default"}},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Summarize refund eligibility for annual enterprise plans."}],
    }
]

count_resp = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"system": system_blocks[:1], "messages": messages}},
)
if count_resp["inputTokens"] > TOKEN_BUDGET:
    raise ValueError(f"Prompt exceeds budget: {count_resp['inputTokens']} tokens")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_blocks,
        messages=messages,
        requestMetadata={"workload": "support-copilot", "tier": "cached"},
    )
    usage = response["usage"]
    total_input = (
        usage["inputTokens"]
        + usage.get("cacheReadInputTokens", 0)
        + usage.get("cacheWriteInputTokens", 0)
    )
    print(f"Total input tokens: {total_input}, cached read: {usage.get('cacheReadInputTokens', 0)}")
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

请注意，`count_tokens` 接收的是不含 `cachePoint` 的文本块，而 `total_input` 则会将未缓存、缓存读取和缓存写入的计数相加，因为 `Converse` 在 `inputTokens` 中只报告未缓存的令牌。

### 选择合适的 Bedrock 成本优化手段

| 优化手段 | 降低成本的机制 | 最适合的工作负载 | 关键约束 |
|---|---|---|---|
| `CountTokens` | 以零 API 费用防止超大输入 | 预先修剪提示词与成本估算 | 仅通过 CRIS 使用的 Claude 模型需要 `bedrock-mantle` 端点 |
| 提示词缓存 | 对重复前缀的读取给予折扣并节省配额 | 多轮对话、智能体、重复的系统指令与工具 | 仅限按需端点；前缀最小令牌数为 512 至 4,096 |
| 智能提示词路由 | 将简单查询路由到同系列中更便宜的模型 | 复杂度混合的英文提示词（Nova/Llama） | 仅限英文；在同一系列的两个模型之间选择 |
| 批量推理 | 对大型数据集进行异步 S3 处理 | 夜间分类与离线补充 | 不支持预配吞吐量模型；`Converse` 批处理中不支持 `toolConfig` |
| 模型蒸馏 | 以经过微调的学生模型取代大型教师模型 | 范围狭窄、吞吐量高的专业任务 | 合成的教师数据会产生按需教师费用 |

:::predict 支持助手使用重复的系统提示和工具定义，但其最新的 `Converse` 指标显示 `inputTokens` 下降，而 `cacheReadInputTokens` 上升。较低的 `inputTokens` 数值代表完整输入量吗？
不代表。对于 `Converse`，应将 `inputTokens`、`cacheReadInputTokens` 和 `cacheWriteInputTokens` 相加，计算完整输入量。在调整提示布局前，先比较这些数值与延迟和成本，并将稳定内容放在针对具体请求的消息之前，以便可复用的前缀继续使用缓存。
:::

```oca-lab
{
  "id": "aip-l-4-1-prompt-cache-review",
  "type": "branch",
  "title": "审核提示缓存证据",
  "prompt": "根据请求指标和提示布局，选择有测量依据的缓存处理方式。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "支持请求重复使用相同的系统指令和工具，而指标显示有缓存读取。估算输入量前，管理员应核实什么？",
      "choices": [
        {
          "label": "将 inputTokens、cacheReadInputTokens 和 cacheWriteInputTokens 相加，然后确认稳定内容位于可变消息之前。",
          "verdict": "best",
          "next": "second",
          "outcome": "估算包含缓存输入，并保留了可复用前缀",
          "explain": "Converse 的 inputTokens 不包含缓存令牌，而且更改较早的内容可能使后续缓存内容失效。"
        },
        {
          "label": "将 inputTokens 视为完整请求总量，并把用户内容移到提示最前面。",
          "verdict": "avoid",
          "outcome": "估算遗漏了缓存令牌，并削弱了前缀复用",
          "explain": "该指标不包含缓存令牌数，而且将可变内容放在稳定内容之前会降低缓存复用率。"
        }
      ]
    },
    "second": {
      "prompt": "修正统计后，缓存读取保持稳定，但新部署更改了工具区块。接下来应检查什么？",
      "choices": [
        {
          "label": "假设请求数量没有变化，所以之前的缓存命中率仍然适用。",
          "verdict": "avoid",
          "outcome": "这个结论忽略了提示布局的变化",
          "explain": "请求数量相同，并不能说明工具变更后仍有相同内容可供缓存。"
        },
        {
          "label": "工具变更后，检查下游系统和消息的缓存行为，然后比较新的指标。",
          "verdict": "best",
          "outcome": "审核检查了受影响的缓存顺序",
          "explain": "更改工具可能使下游的系统和消息缓存失效，因此需要用新证据评估新的布局。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 `Converse` 启用提示词缓存时误读 `inputTokens`。** 在 `Converse` 中，`inputTokens` 不包含缓存令牌；计算输入总量时，必须加上 `cacheReadInputTokens` 和 `cacheWriteInputTokens`，而 OpenAI Responses API 的 `input_tokens` 已包含这两者。
- **将可变内容放在静态内容之前，或将 TTL 顺序颠倒。** 修改 `tools` 会使其下游的 `system` 和 `messages` 缓存失效；若将 5 分钟 TTL 的检查点放在 1 小时 TTL 的检查点之前，则违反了排序规则。
- **对仅通过 CRIS 使用的 Claude 模型在 `bedrock-runtime` 上调用 `count_tokens`。** 这些模型需要使用 SigV4 或 API 密钥，在 `bedrock-mantle` 上向 `/anthropic/v1/messages/count_tokens` 发送 HTTP POST 请求。
- **提交包含 `toolConfig` 的 `Converse` 批处理作业。** 使用 `Converse` 调用类型的批处理作业会以 HTTP 400 拒绝 `toolConfig`；工具调用的批处理记录应改用 `InvokeModel` 进行格式化。
- **期望智能提示词路由能从实时反馈中学习。** 提示词路由器依赖于针对英文提示词预先训练的质量预测，不会根据您应用特定的指标调整路由决策。
:::

:::exam-lens 考试重点
- 了解何时在 `bedrock-runtime` 上使用 `CountTokens`，何时在 `bedrock-mantle` 上使用 `/anthropic/v1/messages/count_tokens`，并记住 `CountTokens` 不产生推理费用。
- 掌握显式提示词缓存的机制：`tools -> system -> messages` 的求值顺序、累计的最小令牌阈值、最多 4 个检查点的上限、TTL 规则（`5m`、`1h`、`30m`），以及为何批量推理无法使用提示词缓存。
- 理解智能提示词路由中 `responseQualityDifference` 与备用模型的工作方式，以及其仅限英文和单一系列两个模型的约束。
- 认识在何种情况下，模型蒸馏可以复用调用日志中现有的提示词-回答对（经 `requestMetadata` 过滤并与教师模型匹配），以及在何种情况下需要合成最多 15,000 组新的教师输出。
:::

## 总结

- `CountTokens` 可在推理之前以零费用精确计算特定模型的输入令牌数：标准模型使用 `bedrock-runtime`，仅通过 CRIS 使用的 Claude 模型则使用 `bedrock-mantle`。
- 提示词缓存可降低 `tools`、`system` 和 `messages` 中重复前缀的成本，但需要注意检查点最小值、TTL 排序以及各 API 特有的令牌计量方式。
- 智能提示词路由会根据相对于备用模型的预测回答质量差异，在同一系列的两个模型之间动态选择。
- 批量推理异步处理大型 S3 JSONL 数据集，而模型蒸馏则从教师输出或调用日志中微调出更小、更便宜的私有学生模型。
- 将推理前计数、缓存与 `requestMetadata` 结合起来，团队便可以在调用日志中结合 Cost Explorer 和 CUR 2.0 核实节省的成本。
