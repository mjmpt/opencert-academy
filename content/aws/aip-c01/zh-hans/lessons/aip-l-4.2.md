---
id: aip-l-4.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: zh-hans
title: 应用性能：延迟优化、流式输出、缓存与吞吐量扩展
summary: 借助延迟优化推理、ConverseStream、提示词缓存、跨区域推理以及感知令牌的重试处理，降低 Amazon Bedrock 的响应延迟并扩展吞吐量。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/latency-optimized-inference.html
  title: Optimize model inference for latency
  checked: 2026-12-06
  expect:
  - Latency-optimized inference for foundation models
  - Standard latency rates
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream response
  - ContentBlockDeltaEvent events
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Time To Live
  - cache checkpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/scaling-throughput-best-practices.html
  title: Scaling and throughput best practices
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - exponential backoff with random jitter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Route model inference requests across AWS Regions with cross-Region inference
  checked: 2026-12-06
  expect:
  - Geographic Cross-Region Inference
  - Global Cross-Region Inference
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
Amazon Bedrock 上的一款实时智能体辅助副驾驶在早高峰时段出现了两个生产瓶颈。第一，坐席在屏幕上出现任何文字之前需要等待数秒，因为后端在同步响应上阻塞，并且每一轮对话都要重新处理一段 3,000 个令牌的政策提示词。第二，单一区域的流量突增会触发 HTTP 429 和 503 错误，而过于激进的重试循环以及 `bedrock-mantle` 上过大的 `max_tokens` 值，则会更快地耗尽可用吞吐量。您需要借助延迟优化推理、`ConverseStream`、提示词缓存、跨区域推理以及感知令牌的并发控制，缩短首个令牌的生成时间，并干净地扩展吞吐量。
:::

## 核心知识

### 延迟优化推理

Amazon Bedrock 为部分选定模型提供延迟优化推理（预览版），无需微调，也不牺牲准确性，即可获得更快的响应时间。您可以在每个请求中通过传入 `"performanceConfig": {"latency": "optimized"}` 选择启用（`"standard"` 为默认值）。目前，延迟优化推理支持以下跨区域推理配置文件：Amazon Nova Pro（`us-east-1`、`us-east-2` 和 `us-west-2`）、Anthropic Claude 3.5 Haiku（`us-east-2` 和 `us-west-2`）、Meta Llama 3.1 70B Instruct（`us-east-2` 和 `us-west-2`），以及 Meta Llama 3.1 405B Instruct（`us-east-2`）。

有两条自动回退规则可以保障可用性：一旦您的账户达到某个模型的延迟优化用量配额，Bedrock 会尝试以标准延迟处理请求，并按标准延迟费率计费；对于 Meta Llama 3.1 405B，若请求的输入加输出令牌总数超过 11K，则会自动回退到标准模式。您可以在 API 响应、AWS CloudTrail 日志以及 CloudWatch 中 `"model-id+latency-optimized"` 下的记录里，核查实际提供的延迟配置。

### 使用 ConverseStream 进行流式响应

在长篇回答上阻塞等待完整的生成结果，会降低用户感受到的响应速度。调用 `ConverseStream`（需要 `bedrock:InvokeModelWithResponseStream` 权限）可通过 `stream` 字段逐步输出内容，从而缩短首个可见令牌出现的时间。事件按确定的顺序到达：

1. `messageStart`，仅出现一次，并带有助手的 `role`。
2. 对于由 `contentBlockIndex` 标识的每个内容块：`contentBlockStart`（用于工具调用），随后是一个或多个携带增量 `text`、`reasoningContent`（其 `signature` 必须在各轮对话中保持不变）或部分 `toolUse` JSON 的 `contentBlockDelta` 事件，最后是 `contentBlockStop`。
3. `messageStop`，仅出现一次，并带有 `stopReason`。
4. `metadata`，在末尾仅出现一次，携带 `metrics`（`latencyMs`）以及最终的 `usage`（`inputTokens`、`outputTokens`、`totalTokens`；启用提示词缓存时还包括 `cacheReadInputTokens` 和 `cacheWriteInputTokens`）。

### 利用提示词缓存降低延迟

除了降低输入令牌成本之外，提示词缓存还能省去重复的前缀计算，使模型在处理长且重复的上下文（例如系统指令、工具目录和参考文档）时更快开始生成。为了最大限度地获得延迟收益，需避免一些容易被忽视的缓存未命中情况：

- **服务器亲和性与跨区域推理。** 缓存条目存储在处理写入请求的服务器上。在高需求时段将提示词缓存与跨区域推理结合使用时，若路由到其他区域或服务器，则会产生缓存写入而非缓存读取，从而减少延迟收益。
- **并发竞争。** 在第一个请求开始生成响应之前发送的相同请求，都会各自写入一个新的缓存条目，而不是读取已有的条目。
- **TTL 对齐。** 每次缓存命中都会重置生存时间（Claude 和 Nova 默认为 5 分钟；受支持的 Claude 模型可选 `"1h"`；GPT-5.6+ 和 Amazon Ergo-1.0 为 30 分钟）。选择 `"1h"` 可以为间隔超过 5 分钟的对延迟敏感的后续请求保持前缀处于预热状态；将稳定的 `tools` 和 `system` 块置于 `messages` 之前，则可防止前缀失效。

### 跨 Bedrock 端点扩展吞吐量与处理错误

Amazon Bedrock 的两个推理端点在吞吐量管理上存在根本差异：

- **`bedrock-runtime`。** 使用按模型、按区域合并计算的输入与输出令牌配额（并附有特定模型的输出令牌消耗速率），部分模型还设有 RPM 配额。只有 `bedrock-runtime` 支持批量推理、预配吞吐量以及自定义推理配置文件。
- **`bedrock-mantle`。** 不设 RPM 配额，对于设有公布限制的模型，采用独立的输入 TPM 与输出 TPM 配额。关键在于，`bedrock-mantle` 在准入时会将实际输入令牌加上整个请求的 `max_tokens` 值一并计入输入容量，且只有在请求完成后才会回补未使用的令牌。人为设置过高的 `max_tokens`，会不必要地限制并发量。

应将配额视为上限，而非有保障的容量。出现错误时，请仔细区分 HTTP 状态码与 API 错误类型：

- **HTTP 429。** 检查 API 错误类型（`ThrottlingException`、速率限制错误或 `ModelNotReadyException`）。在 `bedrock-mantle` 上，应检查独立的输入/输出 TPM 和 `max_tokens`；在 `bedrock-runtime` 上，则应检查合并的令牌配额和 RPM。
- **HTTP 503。** 表示暂时的高需求或容量限制（而非账户配额超限）。请使用带抖动的指数退避进行重试；如果问题持续，应停止逐步加压的流量，降低并发量，并评估跨区域推理。
- **HTTP 529（`overloaded_error`）。** 表示暂时的服务容量限制。应遵守所有 `Retry-After` 标头，并加入随机抖动，以免各工作进程的重试同步进行。

请配置有上限的重试次数（例如总计 6 次尝试：在 Boto3 中为 `Config(retries={"total_max_attempts": 6, "mode": "standard"})`，或在 OpenAI 和 Anthropic SDK 中为 `max_retries=5`），将读取超时设置为高于模型最长推理时长，以避免重复重试；使用感知令牌的客户端速率限制器与有界队列逐步增加流量（绝不能只依据 RPM），并将异步或非紧急流量转移至批量推理或 `flex` 服务层级。

### 跨区域推理以提升吞吐量与韧性

跨区域推理通过 AWS 的加密网络（绝不经过公共互联网）将请求路由至多个区域，从而在无需手动启用区域或产生路由附加费的情况下扩展有效容量（计费按调用方所在区域的费率进行）。您可根据合规性与成本，在两种配置文件类型之间做出选择：

- **地理跨区域推理（Geographic Cross-Region Inference）。** 将处理过程限定在指定边界之内（例如美国、欧盟或亚太地区），按标准价格计费，并要求 SCP 允许配置文件中的所有目标区域。
- **全局跨区域推理（Global Cross-Region Inference）。** 路由至全球所有受支持的商业区域，以获得最大容量并节省约 10% 的成本，要求 SCP 允许 `"aws:RequestedRegion": "unspecified"`。

CloudTrail 会在源区域记录所有跨区域请求，并通过 `additionalEventData.inferenceRegion` 标明推理实际运行的区域。请记住，推理配置文件不支持预配吞吐量。

## 实践运作方式

以下 Python 示例为 `bedrock-runtime` 客户端配置了有上限的 6 次尝试重试预算与明确的读取超时，指向跨区域推理配置文件 `MODEL_ID`，启用 `performanceConfig={"latency": "optimized"}`，并通过 `converse_stream` 流式输出 `contentBlockDelta` 文本事件，同时获取最终的 `latencyMs`：

```python
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(
    read_timeout=120,
    retries={"total_max_attempts": 6, "mode": "standard"},
)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

system_prompts = [
    {"text": "You are a concise customer support copilot."},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "List three steps to reset multi-factor authentication."}],
    }
]

try:
    response = bedrock_runtime.converse_stream(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"maxTokens": 300, "temperature": 0.2},
        performanceConfig={"latency": "optimized"},
    )
    for event in response["stream"]:
        if "contentBlockDelta" in event:
            text_chunk = event["contentBlockDelta"]["delta"].get("text", "")
            print(text_chunk, end="", flush=True)
        elif "metadata" in event:
            latency_ms = event["metadata"]["metrics"]["latencyMs"]
            print(f"\nLatency ms: {latency_ms}")
except ClientError as err:
    print("Stream error:", err.response["Error"]["Message"])
```

将 `maxTokens` 设为 `300`，而非一个过大的上限，可以让令牌预留保持紧凑；`converse_stream` 则会立即渲染第一个增量，而不是阻塞等待完整的生成结果。

### 选择合适的性能优化技术

| 技术 | 主要改善的指标 | 适用范围或要求 | 主要权衡 |
|---|---|---|---|
| `performanceConfig`（`optimized`） | 端到端响应延迟 | 预览版；部分 CRIS 模型与区域 | 配额耗尽或超过 11K 令牌（Llama 405B）时回退到标准模式 |
| `ConverseStream` | 首个令牌的生成时间 | 需要 `InvokeModelWithResponseStream` | 客户端必须拼接增量，并在末尾处理 `metadata` |
| 提示词缓存 | 前缀处理延迟与输入成本 | 动态输入之前的静态前缀 | 高需求的 CRIS 路由或并发突发可能导致缓存未命中 |
| 地理 CRIS | 边界内的多区域吞吐量 | 美国、欧盟或亚太配置文件；SCP 允许目标区域 | 按标准区域定价；不支持预配吞吐量 |
| 全局 CRIS | 全球容量与约 10% 的节省 | 商业区域；SCP 允许 `unspecified` | 数据可在全球任一商业区域处理 |

:::predict 请求队列低于每分钟请求数限制，但较长的提示和较高的 `max_tokens` 设置导致 `bedrock-mantle` 接入失败。团队应先调查哪个限制？
调查令牌接入和并发情况，包括输入令牌与 `max_tokens` 的合计预留量。设置符合实际的输出上限，跟踪令牌用量，并对暂时性容量响应采用有上限且带随机抖动的退避重试，不要只提高 RPM 限制。
:::

```oca-lab
{
  "id": "aip-l-4-2-token-capacity-review",
  "type": "branch",
  "title": "审核推理容量信号",
  "prompt": "根据已记录的令牌预留量和请求证据，选择容量处理方式。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "bedrock-mantle 队列未达到 RPM 上限，但长提示和过大的 max_tokens 值同时出现接入失败。操作员应检查什么？",
      "choices": [
        {
          "label": "提高 RPM 上限，同时保持最大输出预留量不变。",
          "verdict": "avoid",
          "outcome": "此更改没有解决观察到的限制",
          "explain": "记录的失败与令牌预留压力相符，即使请求速率仍低于限制。"
        },
        {
          "label": "测量令牌用量以及输入令牌加 max_tokens 的预留量，然后设置符合实际的输出上限。",
          "verdict": "best",
          "next": "second",
          "outcome": "调查方向符合接入信号",
          "explain": "RPM 本身无法反映令牌接入情况，而且过高的输出上限会在生成前预留容量。"
        }
      ]
    },
    "second": {
      "prompt": "现在的输出上限符合实际，但短暂突发仍收到临时 503 响应。受控的后续处理是什么？",
      "choices": [
        {
          "label": "每次失败后立即重试，直到请求成功。",
          "verdict": "avoid",
          "outcome": "这种重试方式可能加剧容量压力",
          "explain": "连续立即重试可能让调用方的请求同步发生，并在服务暂时受限时增加负载。"
        },
        {
          "label": "设置有上限的重试，并使用退避和随机抖动；存在 Retry-After 时遵循该值，同时观察感知令牌用量的队列深度。",
          "verdict": "best",
          "outcome": "重试节奏受到控制，容量证据仍清晰可见",
          "explain": "有上限且带随机抖动的重试可避免同步突发，同时感知令牌用量的队列监控会跟踪相关工作负载。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 `bedrock-mantle` 上将 `max_tokens` 设为模型上限。** 由于准入检查会预留 `input tokens + max_tokens`，虚高的限制会在未使用的令牌回补之前，就耗尽并发容量。
- **使用仅基于 RPM 的速率限制器。** 每分钟请求数相同的工作负载，其令牌量可能相差极大；务必强制执行感知令牌的并发控制和队列上限。
- **在没有退避或抖动的情况下激进地重试 503 或 529 错误。** 同步的重试风暴会放大容量限制；应遵守 `Retry-After` 标头，加入随机抖动，并限制总尝试次数。
- **以为全局 CRIS 可在严格的区域锁定 SCP 下运行。** 全局跨区域推理需要在 SCP 中允许 `"aws:RequestedRegion": "unspecified"`，而地理 CRIS 则需要允许配置文件中的每个目标区域。
- **期望在推理配置文件上使用预配吞吐量。** 跨区域推理配置文件与预配吞吐量是两种独立的机制；推理配置文件不支持预配吞吐量。
:::

:::exam-lens 考试重点
- 了解 `performanceConfig: {"latency": "optimized"}` 在配额耗尽时的行为（回退到标准模式并按标准费率计费），以及 Meta Llama 3.1 405B 的 11K 令牌限制。
- 理解 `ConverseStream` 的事件顺序（`messageStart`、`contentBlockStart`、`contentBlockDelta`、`contentBlockStop`、`messageStop`、`metadata`），以及 `latencyMs` 和缓存令牌指标出现的位置。
- 对比 `bedrock-runtime` 的配额（合并令牌加可选的 RPM）与 `bedrock-mantle` 的配额（独立的输入/输出 TPM、`max_tokens` 准入预留、无 RPM）。
- 比较地理 CRIS（数据驻留、标准成本）与全局 CRIS（全球路由、约 10% 节省、`unspecified` SCP 规则、CloudTrail 中的 `additionalEventData.inferenceRegion`）。
:::

## 总结

- 延迟优化推理通过 `performanceConfig` 在受支持的 CRIS 模型上缩短响应时间；当超过配额或令牌阈值时，则回退到标准模式。
- `ConverseStream` 通过立即流式输出 `contentBlockDelta` 事件，并在结束时的 `metadata` 事件中报告 `usage` 和 `latencyMs`，从而降低用户感知的延迟。
- 当静态的 `tools` 和 `system` 块位于动态消息之前，并保持服务器亲和性时，提示词缓存可加速重复的长前缀。
- 稳健的吞吐量扩展，需要结合感知令牌的速率限制、严格的 `max_tokens` 上限、针对 429、503 和 529 响应的带抖动指数退避，以及逐步增加流量。
- 地理与全局跨区域推理配置文件通过 AWS 私有网络扩展容量，同时在数据驻留合规性与成本节省之间取得平衡。
