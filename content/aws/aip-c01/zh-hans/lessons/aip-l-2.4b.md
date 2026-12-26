---
id: aip-l-2.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: zh-hans
title: 处理 Bedrock 错误、配额、SDK 重试行为与 API 密钥
summary: 诊断 Bedrock API 错误代码，规划 TPM 与 RPM 配额，配置标准和自适应 SDK 重试模式，并管理 Bedrock API 密钥。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - 429 ThrottlingException
  - idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - requests per minute
  - tokens per minute
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior
  checked: 2026-12-06
  expect:
  - exponential backoff with full jitter
  - client-side rate limiter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
  title: API keys
  checked: 2026-12-06
  expect:
  - Amazon Bedrock API keys
  - bearer token instead of AWS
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
一个在 NAT 网关后方的 Amazon ECS 上运行的企业文档摘要工作进程，在早高峰流量期间开始出现故障。CloudWatch 日志显示 HTTP 429 `ThrottlingException` 激增，偶发 HTTP 503 `ServiceUnavailable` 错误，并且在低流量时段之后出现莫名其妙的 70 秒延迟，随后是连接重置。与此同时，一位在独立沙箱账户中工作的开发人员把一个长期 Bedrock API 密钥硬编码到了测试容器中，触发了安全审查。您需要诊断每种故障模式，区分配额耗尽与服务容量限制，针对多租户与单资源工作负载分别调整 AWS SDK 的重试行为，修复 VPC 连接中断问题，并用一种适合生产环境的安全模式替换长期 API 密钥。
:::

## 核心知识

### Bedrock API 错误代码与连接重置

理解 HTTP 状态码和 Bedrock 错误类型，有助于避免浪费的重试和错误方向的升级处理：

- **客户端与授权错误（400、403、404）。** `ValidationError`（400，在 SDK 中也会显示为 `ValidationException`）表示载荷违反了 API 约束或架构规则。`NotAuthorized`（400）和 `AccessDeniedException`（403）指向缺失的 IAM 权限、已过期的临时凭据，或限制性的 SCP。`InvalidClientTokenId`（403）表示访问密钥 ID 无效，`IncompleteSignature`（400）表示签名不匹配，`RequestExpired`（400）则指向时钟偏差。`ResourceNotFound`（404）表示模型 ID 或端点名称有误，而 `FTUFormNotFilled`（404）则表示尚未提交 Anthropic 用例详细信息表单。基于 Marketplace 的模型在协议待处理期间也可能返回 403 错误（`MPAgreementBeingCreated`、`AWS Marketplace Agreement Pending after 15 minutes`，或 `AWS Marketplace Agreement Failed within 15 minutes`）。以上这些错误都不应在紧密循环中盲目重试。
- **账户配额限流（429 `ThrottlingException`）。** 当您的工作负载超出账户的 Bedrock 配额时返回。补救措施包括：指数退避加随机抖动、检查 Service Quotas、申请提高配额，或者针对可预测的持续流量采用 Reserved 层级或预置吞吐量。
- **瞬时容量与服务器错误（500、503、529）。** `InternalFailure`（500）、`ServiceUnavailable`（503）和 `overloaded_error`（529）表示临时的服务器问题、服务需求较高或服务容量不足，而不是您的账户配额问题。应对这些错误的方法包括：指数退避加随机抖动重试（并遵守任何 `Retry-After` 标头）、切换 AWS 区域、启用跨区域推理，或通过 Reserved 层级或预置吞吐量预留容量。
- **空闲 TCP 连接中断（350 秒超时）。** NAT 网关、接口 VPC 端点和网络负载均衡器会在 350 秒空闲后静默丢弃 TCP 连接，且不会通知客户端。当 ECS 任务、EKS Pod 或 EC2 实例在空闲一段时间后复用池化连接时，会在操作系统 TCP 超时（通常超过 70 秒）之前一直停滞，最终重置。解决此问题需要两项协调的更改：在 Boto3 `Config` 对象中设置 `tcp_keepalive=True`，**并且**将 Linux 内核的 `net.ipv4.tcp_keepalive_time` 从默认的 7200 秒（2 小时）降低到安全低于 350 秒的值，例如 `45` 秒。

### 跨模型与端点的配额

Bedrock 对大多数基础模型推理的控制依赖于每分钟令牌数（TPM）和每日令牌配额，其中某些模型消耗令牌的速率更高。嵌入模型是一个主要例外：它们受每分钟请求数（RPM）而非 TPM 限制，因此针对嵌入的容量规划和配额增加申请必须以 RPM 为目标。

另请注意，`bedrock-runtime` 和 `bedrock-mantle` 对每个模型分别执行独立的配额分配，这意味着即使是相同的底层模型，发往一个端点的流量也不会占用另一个端点的配额。此外，实际的账户配额不保证与文档中的默认值一致；AWS 会根据区域因素、账户年限、使用历史、付款历史、欺诈性使用以及已批准的增加申请，调整每个账户的配额。在规划流量规模之前，请务必在目标账户和区域中检查 Service Quotas。

### AWS SDK 重试模式、退避与重试配额

现代 AWS SDK 的重试行为（在成为内置默认值之前，可通过 `AWS_NEW_RETRIES_2026=true` 启用）提供三种模式：`standard`（默认）、`adaptive` 和 `legacy`。配置遵循从高到低的严格优先级：代码中显式的客户端 `Config`、环境变量（`AWS_RETRY_MODE`、`AWS_MAX_ATTEMPTS`）、共享的 `~/.aws/config` 键（`retry_mode`、`max_attempts`），以及 SDK 默认值。默认的 `max_attempts` 为 `3`（一次初始请求加两次重试）；将其设为 `1` 即可禁用重试。

SDK 首先根据错误代码、其次根据 HTTP 状态码对错误进行分类：

- **不可重试的错误**（`AccessDeniedException`、`ValidationException`、`ResourceNotFoundException`）会立即返回，不进行任何重试。
- **瞬时错误**（`RequestTimeout`、`InternalError`、I/O 故障，或无法识别的 HTTP 500/502/503/504）使用 `50 ms`的基础延迟。
- **限流错误**（`ThrottlingException`、`TooManyRequestsException`、`ProvisionedThroughputExceededException`、`SlowDown`，包括携带限流代码的 HTTP 5XX 响应）使用 `1,000 ms`的基础延迟。

`standard` 和 `adaptive` 模式都使用带有完全抖动的指数退避来计算延迟：`delay = random(0, 1) * min(20,000 ms, base_delay * 2^retry)`。当数百个工作进程同时失败时，完全抖动可以防止同步的重试风暴（即“惊群”问题）。单次重试退避的上限为 20 秒（当服务返回 `x-amz-retry-after` 毫秒标头时可达 25 秒，该标头会覆盖抖动，因为服务端自己会对其进行抖动）。

为防止持续中断期间出现级联重试风暴，`standard` 和 `adaptive` 模式会为每个客户端实例强制执行一个**重试配额**（令牌桶），初始值为 `500` 个令牌。每次瞬时重试扣除 `14` 个令牌，每次限流重试扣除 `5` 个令牌；成功的重试会恢复上一次重试的成本（`14` 或 `5`），而首次尝试即成功则恢复 `1` 个令牌。当令牌桶耗尽时，SDK 将停止重试并快速失败，直到成功调用补充预算。

**自适应模式**在 `standard` 模式之上叠加了客户端速率限制器，它会跟踪限流响应，并在发送初始请求之前对其进行延迟甚至阻塞。仅当客户端针对单个资源或单个 API 进行高流量访问，并且能够容忍初始请求延迟的波动时，才使用 `adaptive` 模式。在多租户或多资源服务中应避免使用 `adaptive` 模式，因为一个租户或模型上的限流会拖慢共享同一 SDK 客户端实例的所有请求。新代码应避免使用 `legacy` 模式，因为它缺乏标准化的重试配额，并且在不同 SDK 语言中的行为并不一致。

### 短期与长期 Bedrock API 密钥

Amazon Bedrock API 密钥允许调用方使用不记名令牌（`Authorization: Bearer <token>` 或 `AWS_BEARER_TOKEN_BEDROCK`）进行身份验证，而不是使用 SigV4 凭据。它有两种类型：

- **短期 API 密钥**最长 12 小时后过期（或在生成它的控制台或 IAM 会话结束时失效），继承生成它的 IAM 主体的权限，并限定在生成它时所在的区域内。对于长时间运行的应用程序，请使用官方的 `aws-bedrock-token-generator` 包（Python 中为 `provide_token()`，JavaScript 中为 `getTokenProvider()`，Java 中为 `BedrockTokenGenerator`），它会自动缓存并刷新令牌。生产环境推荐使用短期密钥。
- **长期 API 密钥**通过针对 `bedrock.amazonaws.com` 的 `iam:CreateServiceSpecificCredential` 创建，与附加了策略的 IAM 用户绑定，并持续到配置的过期日期。长期密钥仅建议用于探索性用途。

所有使用不记名令牌的 API 调用都会记录到 AWS CloudTrail 中，但不会记录密钥本身。治理策略可以使用 `bedrock:CallWithBearerToken` 和 `bedrock-mantle:CallWithBearerToken`，并结合 `bedrock:bearerTokenType` 条件键（`SHORT_TERM` 或 `LONG_TERM`）来限制 API 密钥的使用，还可以通过 `iam:ServiceSpecificCredentialAgeDays` 限制长期密钥的有效期。如果密钥泄露，对于长期密钥，请停用、重置或删除该服务专用凭据；对于短期密钥，则应使会话失效，并拒绝 `CallWithBearerToken`。

## 实践运作方式

对于在 NAT 网关后方的多租户 ECS 工作进程，请保持使用 `standard` 重试模式（避免 `adaptive` 造成的跨租户减速），在延迟允许的情况下适度增加 `max_attempts`，启用 `tcp_keepalive=True` 并同时将操作系统的 `net.ipv4.tcp_keepalive_time=45` 设置好，并在需要不记名认证时动态获取短期不记名令牌：

```python
import os
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

os.environ["AWS_NEW_RETRIES_2026"] = "true"

MODEL_ID = "MODEL_ID"

retry_config = Config(
    retries={"mode": "standard", "max_attempts": 5},
    tcp_keepalive=True,
    connect_timeout=5,
    read_timeout=60,
)

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=retry_config,
)

try:
    response = client.converse(
        modelId=MODEL_ID,
        messages=[{"role": "user", "content": [{"text": "Summarize ticket 902."}]}],
    )
    print(response["output"]["message"]["content"][0]["text"])
except ClientError as err:
    code = err.response["Error"]["Code"]
    if code in ("ThrottlingException", "ServiceUnavailable"):
        print(f"Transient or quota limit after retries: {code}")
    else:
        raise
```

若要在生产环境中阻止任何 IAM 角色接受长期 API 密钥，同时在需要时仍允许短期不记名令牌，请附加以下 IAM 策略：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Deny",
      "Action": [
        "bedrock:CallWithBearerToken",
        "bedrock-mantle:CallWithBearerToken"
      ],
      "Resource": "*",
      "Condition": {
        "StringEquals": {
          "bedrock:bearerTokenType": "LONG_TERM"
        }
      }
    }
  ]
}
```

### AWS SDK 重试模式对比

| 特性 | Standard 模式 | Adaptive 模式 | Legacy 模式 |
|---|---|---|---|
| 默认状态 | 所有工作负载的默认值 | 仅可选启用 | 仅用于向后兼容 |
| 标准化重试配额 | 是（500 令牌桶） | 是（500 令牌桶） | 因 SDK 而异 |
| 可延迟初始请求 | 否 | 是（客户端速率限制器） | 否 |
| 按错误类型区分的退避 | 是（瞬时 50 毫秒，限流 1000 毫秒） | 是（瞬时 50 毫秒，限流 1000 毫秒） | 因 SDK 而异 |
| 最适合的工作负载 | 通用服务和多租户服务 | 单资源、限流频繁的作业 | 仅限现有的旧代码 |

:::predict 证据：worker 在早间突发期间记录到 HTTP 429 响应，而连接池中的连接在长时间空闲后停滞。应优先调查哪两个原因？
将 429 响应视为配额限流，并检查受影响端点对应的账户和模型配额。单独调查空闲连接，检查 TCP keepalive 设置是否低于网络空闲超时。退避机制可缓解限流压力，而 keepalive 可防止重新使用已过时的连接池连接。
:::

:::warning 常见误区
- **将 503 `ServiceUnavailable` 当作账户配额限制。** 429 `ThrottlingException` 表示超出了账户配额，而 503 和 529 `overloaded_error` 则表示临时的服务容量限制，此时跨区域推理或预留容量会更有帮助。
- **启用 `tcp_keepalive=True` 却不修改 Linux sysctl。** 由于 Linux 默认将 `net.ipv4.tcp_keepalive_time` 设为 7200 秒，除非将内核间隔降低到 350 秒以下，否则 NAT 网关和 VPC 端点仍会在 350 秒时静默丢弃空闲连接。
- **在共享的多租户客户端上使用 `adaptive` 重试模式。** 由于自适应速率限制器作用于每个 SDK 客户端实例，因一个租户或模型而触发的限流，会拖慢使用该客户端的所有其他租户的初始请求。
- **按 TPM 而非 RPM 规划嵌入流水线的规模。** 嵌入模型受每分钟请求数（RPM）而非每分钟令牌数（TPM）限制。
- **将长期 Bedrock API 密钥部署到生产环境。** 长期密钥会创建持久的 IAM 用户凭据，仅适用于探索性用途；生产工作负载应使用 IAM 角色或自动刷新的短期令牌。
:::

:::exam-lens 考试重点
- 区分 `ThrottlingException`（429，账户配额）与 `ServiceUnavailable`（503，容量）、`overloaded_error`（529，容量），以及 `ValidationError`（400，不可重试的输入错误）。
- 掌握修复 NAT/VPC 端点 350 秒空闲中断的两部分方案：SDK 的 `tcp_keepalive=True`，以及将操作系统的 `net.ipv4.tcp_keepalive_time` 降至 350 秒以下。
- 了解标准与自适应重试模式、配置优先级（客户端代码 > 环境变量 > `~/.aws/config` > SDK 默认值）、完全抖动公式，以及 500 令牌的重试配额。
- 了解 `bedrock-runtime` 和 `bedrock-mantle` 分别跟踪配额，并且嵌入模型使用 RPM 而非 TPM。
- 了解短期（最长 12 小时、继承会话、限定区域）与长期 API 密钥的区别，以及 IAM 控制项（`bedrock:CallWithBearerToken`、`bedrock:bearerTokenType`、`iam:CreateServiceSpecificCredential`）。
:::

## 总结

- 将错误处理与根本原因相匹配：对 400/403/404 客户端错误快速失败，对 429/500/503/529 错误应用带抖动的退避，并使用跨区域推理或预置吞吐量来保障持续容量。
- 文本生成容量应围绕 TPM 配额规划，嵌入容量应围绕 RPM 配额规划，并牢记 `bedrock-runtime` 与 `bedrock-mantle` 各自维护独立的配额。
- 将 `standard` 重试模式保持为默认设置，使完全抖动和 500 令牌的重试配额能够保护服务，同时不会因无关资源而延迟初始请求。
- 仅对预期频繁限流、对延迟容忍度较高的单资源批处理调用方使用 `adaptive` 重试模式。
- 优先使用 IAM 角色或自动刷新的短期令牌，而不是长期 API 密钥，并通过 `bedrock:CallWithBearerToken` 条件来强制执行令牌规则。
