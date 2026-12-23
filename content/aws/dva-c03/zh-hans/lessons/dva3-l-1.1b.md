---
id: dva3-l-1.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: 从代码调用 AWS：SDK、CLI、重试与弹性
summary: SDK 和 CLI 如何签名并发送请求，采用指数退避与抖动的重试如何运作，以及如何为调用 AWS 和第三方服务构建弹性机制。
sources:
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - retry
  - backoff
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
  title: Error handling with DynamoDB
  checked: 2026-12-13
  expect:
  - provisionedthroughputexceededexception
  - exponential backoff
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
  title: Configuration and credential file settings (AWS CLI)
  checked: 2026-12-13
  expect:
  - credentials
  - profile
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro documentation overview
  checked: 2026-12-13
  expect:
  - Spec-driven coding
  - generating code, tests
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Carry out a conversation with the Converse API
  checked: 2026-12-13
  expect:
  - Converse API
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
  title: DVA-C03 in-scope AWS services
  checked: 2026-12-13
  expect:
  - Amazon Bedrock AgentCore
  - Amazon Quick
  - Kiro
- url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
  title: Converse (Amazon Bedrock Runtime API Reference)
  checked: 2026-12-13
  expect:
  - modelId
  - stopReason
---

:::brief SDK 重试将瞬时限流放大为重复扣款
您团队的导入作业每晚向 Amazon DynamoDB 复制 40,000 条记录。它每周两次会在中途因 `ProvisionedThroughputExceededException` 而失败，还有一次因为合作伙伴定价 API 停止响应而挂起了一个小时。该作业通过 SDK 调用 AWS，并通过普通 HTTP 调用合作伙伴接口。您必须让这两种调用都能在短暂故障中存活下来，同时避免对已经不堪重负的服务雪上加霜。
:::

## 安全配置 SDK 客户端、重试、超时与退避

### 每个 AWS 服务都是一个 HTTPS API

每个 AWS 服务都对外提供 HTTPS API。请求会指定一个操作（`PutItem`、`SendMessage`），携带参数，并使用签名版本 4（Signature Version 4）配合凭证进行**签名**，以便服务确认请求来自哪个主体。您很少需要手动构造签名：

- **AWS SDK**（Python boto3、JavaScript、Java、.NET、Go 等）将 API 封装为语言对象，负责请求签名、数据序列化和重试。
- **AWS CLI v2** 是基于相同 API 构建的命令行工具：`aws <service> <operation> --parameter value`。
- **基础设施工具**（如 AWS SAM 和 CloudFormation）也会替您调用相同的 API。

这些工具都会按照固定顺序查找凭证，称为**凭证提供程序链（Credential provider chain）**。典型的查找链依次检查：代码中的显式设置、环境变量、共享配置文件与凭证文件、Web 身份或 SSO，最后是容器或实例角色凭证。不同 SDK 的具体顺序略有差异，因此 AWS 上的通用准则都是：代码中不应包含密钥。在计算服务上，SDK 会自动获取 Lambda 函数、ECS 任务或 EC2 实例的角色凭证。

### 必须区分的错误类型

| 类别 | 示例 | 是否重试？ |
|---|---|---|
| 客户端错误（4xx），请求有误 | `ValidationException`、`AccessDeniedException`、`ResourceNotFoundException` | 否，请修复请求。 |
| 限流（Throttling） | `ThrottlingException`、`ProvisionedThroughputExceededException`、`TooManyRequestsException` | 是，使用退避策略重试。 |
| 服务端错误（5xx），临时性故障 | `InternalServerError`、`ServiceUnavailable` | 是，使用退避策略重试。 |
| 超时与连接重置 | 读取超时、DNS 失败 | 是，前提是该调用可安全重复执行。 |

重试一个永远不可能成功的请求（例如缺少权限）只会浪费时间和配额。

### 指数退避与抖动

如果许多客户端在同一时刻重试，它们会再次同时冲击服务端。**指数退避（Exponential backoff）**在每次失败后等待更长时间（例如 100 毫秒、200 毫秒、400 毫秒、800 毫秒）。**抖动（Jitter）**在每次等待中加入随机性，使客户端不会步调一致地重试。DynamoDB 文档建议对被限流的请求使用指数退避，而 AWS SDK 已经为您内置了这一机制。SDK 重试行为可配置以下参数：**最大尝试次数**、**重试模式**（例如 `standard` 或 `adaptive`）和超时时间。部分 SDK 中的 `adaptive` 模式在检测到限流时还会主动降低客户端发送速率。

您无需修改代码即可通过环境变量或共享配置文件设置这些参数：

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

也可以在 Python 中为单个客户端单独配置：

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

务必设置**超时（Timeouts）**。没有超时的调用可能会长时间挂起，持续占用您需要付费的线程、连接或 Lambda 调用时间。

### 第三方调用的弹性设计

SDK 会替您重试 AWS 调用。对于其他 HTTP 依赖项，您需要自己实现相同的思路：

- **带指数退避和抖动的重试**：仅针对临时性故障，并设置较小的最大次数。
- **超时**：为连接和读取阶段分别设置超时。
- **断路器（Circuit breaker）**：在连续失败一定次数后，断路器“打开”，在冷却期内让调用立即失败，从而同时保护您的线程和出现故障的服务。冷却期结束后，它会放行一次试探调用（“半开”状态），如果成功则重新闭合。
- **幂等性（Idempotency）**：重试不能产生第二次扣款或第二个订单。发送幂等性密钥供接收方忽略重复请求，或使用条件写入。
- **降级回退（Fallbacks）**：当依赖服务不可用时返回缓存或默认数据，并将当前无法完成的工作放入队列。
- **死信处理（Dead-letter handling）**：耗尽重试次数仍失败的任务应被送往专门位置，供人工或后台任务排查。

### 分页与批处理

列表和扫描操作会分页返回结果。响应中可能包含继续令牌（`NextToken`、`LastEvaluatedKey`、`NextContinuationToken`）。如果循环中忽略了该令牌，代码只会悄悄地处理第一页数据。SDK 提供了分页器（Paginator）。批处理操作（如 `BatchWriteItem` 每次最多 25 项，或 SQS `SendMessageBatch` 每次最多 10 条消息）能减少网络往返次数，但它们可能会**部分失败**：响应会列出未处理的项目，您必须仅针对这些项目进行重试。

### AI 辅助代码开发

代码助手可以根据规范起草函数、建议代码补全、解释代码或提出重构建议。应将每项输出视为待评估的更改。开发人员仍需在合并前检查行为、依赖项、权限和安全发现。如果规范没有包含边界情况，生成的测试可能会遗漏这些情况。将规范和验收测试纳入版本控制，以便审查人员将生成的更改与预期行为进行比较。

Kiro 支持规范驱动开发。应使需求、设计和实现任务保持可审查状态，然后使用测试和安全工具检查生成的代码。Amazon Bedrock Runtime 提供模型推理；Amazon Bedrock AgentCore 支持代理应用程序；Amazon Quick 是考试范围内的托管 AI 应用程序。应根据应用任务和数据控制选择服务。

### 集成 AWS 托管 AI 服务

应用程序可以通过 Amazon Bedrock Runtime API 调用托管模型。应用程序向获准的模型发送请求并处理返回结果。通过应用程序的 IAM 角色管理模型访问，谨慎选择模型，并验证请求和响应数据。模型响应是不可信输入，不得绕过授权或业务规则。

例如，支持服务可以将已删减敏感信息的工单摘要发送给模型以生成分类草案，然后保存结果供人工审核。应用程序应处理限流和服务错误，尽量减少发送的数据，并避免将生成文本视为可执行指令。Bedrock Converse API 为受支持的模型提供一致的消息接口。

| 开发任务 | 适用场景 | 开发人员必须检查 |
| --- | --- | --- |
| 代码补全 | 起草重复的本地代码 | 检查逻辑、依赖项和权限 |
| 代码审查辅助 | 标出潜在缺陷 | 根据代码和测试确认每项发现 |
| 托管模型推理 | 对获准输入分类或摘要 | 验证数据处理并将输出视为不可信 |

常见错误包括不经测试就合并生成代码、未经政策批准发送敏感数据、向应用程序授予过宽的 IAM 权限，以及直接执行生成的输出。

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "排查 SDK 重试与重复扣款故障",
  "prompt": "下游短暂变慢后，支付工作进程出现 ThrottlingException 激增并产生两笔重复扣款。请选择下一步。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "工作进程无延迟地在紧循环中立即重试。哪种做法能安全化解重试风暴？",
      "choices": [
        {
          "label": "使用带抖动的有界指数退避与幂等令牌",
          "next": "verify",
          "verdict": "best",
          "outcome": "重试流量趋于平稳，重复扣款停止",
          "explain": "带抖动退避减少争用，幂等键防止重复副作用。"
        },
        {
          "label": "在零延迟下将最大重试次数翻倍",
          "verdict": "avoid",
          "outcome": "限流更严重，重复写入进一步增加",
          "explain": "立即重试只会进一步压垮已限流的下游端点。"
        }
      ]
    },
    "verify": {
      "prompt": "服务器已提交写入后客户端仍超时。如何安全确认状态？",
      "choices": [
        {
          "label": "使用相同的幂等键重试，让服务器完成去重",
          "verdict": "best",
          "outcome": "服务器返回既有结果而不会重复扣款",
          "explain": "网络结果不确定时，幂等性确保重试安全。"
        },
        {
          "label": "每次重试都生成新的订单 ID",
          "verdict": "avoid",
          "outcome": "每次重试都会创建一笔新扣款",
          "explain": "更换键值会使服务端去重失效。"
        }
      ]
    }
  }
}
```

## 将重试与抖动（jitter）及幂等键结合

支持处理程序接收获准的模型 ID 和已由脱敏步骤处理的工单摘要。该调用会在同一请求中返回草稿。检查 `stopReason`，并在使用文本前交由人工审查。模型输出仍应视为不可信数据。

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


通过三个步骤修复夜间导入作业。

1. **让 SDK 重试限流错误。** 调高 `max_attempts` 并使用 `standard` 模式。如果之后 DynamoDB 仍持续限流，真正的解决办法是调整容量（参见 DynamoDB 相关课程），而不是一味增加重试次数。
2. **处理部分批处理失败。** `BatchWriteItem` 可能会返回 `UnprocessedItems`。请配合退避策略循环重试，直到该列表为空：

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **保护合作伙伴接口调用。** 为 HTTP 请求包裹超时设置、有上限的重试和断路器。一个最简断路器只需要一个失败计数器和一个时间戳：

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

当断路器处于打开状态时，导入作业将记录写入“稍后重试”队列，而不是原地等待。导入作业得以顺利完成，失败的价格数据则在次日清晨得到处理。

当您在脚本中调试“访问被拒绝”错误时，若想确认 CLI 将使用哪组凭证，请运行 `aws sts get-caller-identity`。它会打印账号 ID 以及 SDK 凭证链最终解析出的主体 ARN，这是检查作业是否按预期角色运行的最快方式。

:::predict 为什么在短暂限流期间给指数退避加上抖动（jitter）会有帮助？
抖动会把重试时间分散开，避免所有客户端同时涌回而加剧下游限流。
:::

:::warning 避免在非幂等写操作上无限制重试
- **重试所有错误。** `AccessDeniedException` 和 `ValidationException` 重试后仍会失败。仅重试限流、5xx 和网络错误。
- **不带退避的重试。** 紧密的重试循环会把短暂的性能下降演变成全面故障，因为所有客户端都在同时冲击服务端。
- **不设置超时。** 挂起的依赖项会拖垮您的 Lambda 直至达到函数最大超时时间，您还得为等待时间付费。
- **忽略 `UnprocessedItems` 或分页令牌。** 作业表面上报告成功，实际上数据却遗漏了。
- **在代码或容器镜像中硬编码访问密钥。** 请改用角色和凭证提供程序链，并将本地密钥保存在 `~/.aws/credentials` 配置文件中。
- **盲目重试非幂等调用。** 重试“银行卡扣款”可能会造成重复扣款。请使用幂等性密钥。
:::

:::exam-lens 诊断限流、超时与重试风暴
- 为限流场景选择带抖动的指数退避，并了解 SDK 默认已经启用了重试机制。
- 区分应当重试的错误（限流、5xx）与应当修复的错误（4xx 授权与验证错误）。
- 识别断路器模式用于应对故障第三方依赖，死信队列用于承接持续失败的任务。
- 解释凭证提供程序链的工作方式，以及为什么角色优于嵌入式密钥。
- 在代码中正确处理分页与部分批处理失败。

核心要点：

- SDK 和 CLI 负责对 API 调用进行签名，并通过凭证提供程序链查找凭证。
- 使用带抖动的指数退避重试限流和临时性错误；不要重试授权或验证错误。
- 为每个客户端设置超时时间和最大尝试次数。
- 对第三方调用使用断路器、降级回退和幂等性密钥。
- 对分页令牌以及批处理调用返回的 `UnprocessedItems` 进行循环处理。
:::
