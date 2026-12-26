---
id: aip-l-5.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: zh-hans
title: 排查 API 错误、配额、智能体跟踪与微调作业故障
summary: 诊断 Amazon Bedrock API 状态码、配额节流与临时容量限制之间的区别、VPC 空闲连接断开、智能体编排跟踪以及微调失败等问题。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - transient capacity error
  - fixed idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - throttled by requests per minute
  - per-model quota allocations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - PrepareAgent request
  - step-by-step reasoning process
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/fine-tuning-troubleshooting.html
  title: Troubleshooting model customization issues
  checked: 2026-12-06
  expect:
  - conform to JSONL format
  - s3:PutObject permissions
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
一个运行在 Amazon Bedrock 上的生产环境支持助手，在早高峰流量期间开始出现故障。通过 NAT Gateway 出站访问的 Amazon EKS Pod 报告 HTTP 429、503 和 529 错误，同时在空闲一段时间后的首个请求会出现 70 秒的冷启动延迟。同一周，一位开发人员在工作草稿中更新了某个智能体的指令和操作组，但测试调用的行为仍与旧配置一致。与此同时，一个夜间运行的模型定制作业在训练开始之前就未能通过验证。您需要将账户配额限制与临时容量错误区分开来，修复空闲连接断开的问题，跟踪智能体的编排步骤，并隔离微调错误。
:::

## 核心知识

### 区分配额节流与临时容量错误

并非每一个速率或可用性错误都指向账户配额上限。Amazon Bedrock 使用不同的 HTTP 状态码，以便您的错误处理程序能够区分账户限制与服务范围内的需求高峰：

- **ThrottlingException（HTTP 429）。** 请求超出了您在 Amazon Bedrock 的账户配额。请在 Amazon Bedrock 的服务配额控制台中检查您的分配限额。使用带随机抖动的指数退避进行重试。对于可预测、持续的吞吐量，可在您所用模型支持的情况下评估预留层级或预配吞吐量，或通过您的客户经理或 AWS Support 申请提高配额。
- **ServiceUnavailable（HTTP 503）。** 服务暂时面临高需求或容量限制，这并非由账户配额或速率限制引起。请使用带随机抖动的指数退避进行重试，检查 AWS 服务健康状况仪表板；若问题持续，可切换区域、启用跨区域推理，或对稳定容量使用预留层级或预配吞吐量。
- **overloaded_error（HTTP 529）。** 模型暂时缺乏服务容量。与 503 一样，这是临时的容量错误，而非账户配额拒绝。请使用带随机抖动的指数退避进行重试；如存在 `Retry-After` 标头，应遵守其指示；避免多个客户端同步重试；并在支持的情况下使用跨区域推理分发流量。

理解配额的适用方式，可以避免错误地提交配额提高申请。模型推理受令牌用量配额约束，而某些模型消耗令牌的速率更高。嵌入模型是例外，它们受每分钟请求数（RPM）而非每分钟令牌数（TPM）的节流，因此嵌入的容量规划和提高申请必须针对 RPM。此外，`bedrock-runtime` 和 `bedrock-mantle` 两个端点分别维护各自的每模型配额分配，这意味着即使是相同的底层模型，流量发往一个端点也不会占用另一个端点的配额。最后，分配给账户的默认配额可能低于 AWS 通用参考中列出的数值，具体取决于区域因素、账户年限、使用历史、付款记录、欺诈性使用以及已批准的提高申请。配额提高不会自动批准，因此应先在 Service Quotas 中核实账户的实际有效限额。

### 身份验证、验证与模型访问错误码

客户端和配置错误通常返回 HTTP 400、403 或 404，仅靠重试无法解决：

- **IAM 与签名失败。** `AccessDeniedException`（HTTP 403）表示缺少 IAM 权限或临时安全凭证已过期。`NotAuthorized`（HTTP 400）表示缺少权限、角色信任关系被破坏，或组织或服务控制策略限制过严。`InvalidClientTokenId`（HTTP 403）表示 X.509 证书或访问密钥 ID 在 AWS 记录中不存在，这通常发生在轮换密钥之后。`IncompleteSignature`（HTTP 400）指向过时的 AWS SDK、配置错误的凭证或手动签名错误。`RequestExpired`（HTTP 400）发生在时间戳偏差时，需要跨时区同步时钟。
- **模型访问与 Marketplace 错误。** `FTUFormNotFilled`（HTTP 404）表示尚未为该账户提交 Anthropic 用例详情表单。`MPAgreementBeingCreated`（HTTP 403）表示 AWS Marketplace 订阅仍在处理中，应在 15 分钟后重试。`AWS Marketplace Agreement Pending after 15 minutes`（HTTP 403）表示应每 15 分钟重试一次，或联系 AWS Support Center。`AWS Marketplace Agreement Failed within 15 minutes`（HTTP 403）则需要修复根本原因，常见原因是无效的付款方式或地理位置限制。
- **请求与资源错误。** `InvalidAction`（HTTP 400）表示操作名称拼写错误，或 SDK 或 CLI 版本过旧。`ValidationError`（HTTP 400）表示缺少必需参数，或参数值超出允许的规则。`ResourceNotFound`（HTTP 404）表示模型 ID 或端点名称无效；应使用 `ListFoundationModels` 维护本地目录，并为替代模型建立回退路径。`InternalFailure`（HTTP 500）表示服务器错误，应使用带随机抖动的指数退避进行处理。

### 解决空闲或长时间运行调用的连接超时

运行在 Amazon EKS、Amazon ECS 或 Amazon EC2 上、并通过 NAT Gateway、接口 VPC 端点或 Network Load Balancer 访问外部的应用，经常在空闲一段时间后出现连接重置，或出现超过 70 秒的冷启动延迟。这些网络节点会强制执行固定的 350 秒空闲连接超时，并在不通知客户端的情况下悄悄丢弃空闲的 TCP 连接。当复用连接池中的连接时，客户端会停滞，等待操作系统层面的 TCP 重试，之后才会重新建立套接字。

解决这一问题需要两项设置协同生效，单独设置任何一项都无效：

1. 在构造 `bedrock-runtime` 客户端时，通过 `botocore.config` 传入 `Config(tcp_keepalive=True)`，在 SDK 客户端中启用 TCP keep-alive。
2. 将 Linux 内核的 keep-alive 定时器（`net.ipv4.tcp_keepalive_time`）从其默认的 7200 秒（2 小时）降低到一个明显低于 350 秒的值，例如 45 秒，具体命令为 `sysctl -w net.ipv4.tcp_keepalive_time=45`。

在 EKS 和 ECS 上，可在 Pod 或任务的 `securityContext`、初始化容器中应用该 `sysctl` 设置，或在自定义节点 AMI 中应用；在 EC2 上，则可将其持久化到 `/etc/sysctl.d/` 下。

### 测试智能体并检查编排跟踪

Amazon Bedrock Agents（现称 Amazon Bedrock Agents Classic）已不再接受新用户注册，现有用户仍可继续使用；而基于代码定义的智能体则使用 Strands Agents SDK 与 Amazon Bedrock AgentCore。在 Agents Classic 中，编辑会应用于工作草稿（`DRAFT` 版本）。每当您修改工作草稿后，都必须在测试之前通过控制台中的 **Prepare** 选项，或在构建时端点上调用 `PrepareAgent`，将更改打包。请始终检查控制台中的 `Last prepared time`，或 `GetAgent` 返回的 `preparedAt` 时间戳，以确认测试针对的是您最新的草稿，而非过时的打包版本。

请注意，AWS CLI 不支持 `InvokeAgent`。请使用控制台的测试窗口，或使用 SDK 调用，并传入 `agentId`、`agentAliasId`（`DRAFT` 使用 `TSTALIASID`，或使用静态版本别名）、`sessionId`（2 至 100 个字母数字字符）以及 `inputText`。对于 2025 年 3 月 31 日之后在控制台中创建的智能体，流式输出默认启用，因此智能体执行角色需要 `bedrock:InvokeModelWithResponseStream` 权限。

要调试异常行为，可在 `InvokeAgent` 中传入 `enableTrace=True`，或在控制台中选择 **Show trace**。跟踪会流式输出智能体逐步的推理过程、提示词、推理设置、知识库引用以及操作组调用。您可以将单个操作组或知识库在 `Enabled` 与 `Disabled` 之间切换，重新 Prepare 智能体，然后再次运行测试，从而隔离故障。如果某个操作组使用的是控制权返回而非 Lambda 函数，`InvokeAgent` 会返回包含 `invocationId` 和 `invocationInputs`（`ApiInvocationInput` 或 `FunctionInvocationInput`）的 `ReturnControlPayload`，以便您在测试期间提供模拟输出。

### 诊断模型定制与微调故障

微调作业通常在训练运行之前的 S3 访问检查或数据集解析阶段失败。首先，请确认权限和区域是否一致：S3 存储桶必须与定制作业位于同一区域，并且服务角色的信任策略必须允许 `bedrock.amazonaws.com`。`Could not validate GetObject permissions` 之类的错误，表明训练或验证 URI 缺少 `s3:GetObject` 或 `s3:ListBucket` 权限；而 `Amazon S3 perms missing (PutObject)` 则表明输出 URI 缺少 `s3:PutObject` 权限。如果存储桶使用客户托管的 KMS 密钥，请为该角色授予 `kms:Decrypt`。

其次，请验证数据集文件。`Unable to parse Amazon S3 file` 表示文件不符合 JSONL 格式：每一行都必须是有效的 JSON，并包含字符串类型的 `"input"` 和 `"output"` 键，且不得有空行或多余的换行符。超出大小限制的记录会触发 `Input size exceeded`（字符配额）或令牌限制相关的消息（`Maximum input token count`、`Maximum output token count` 或 `Max sum of input and output token length`）。最后，`Fine-tuning materials inconsistent with third-party's license terms` 表示训练记录与 Anthropic 的使用政策相冲突；而 `Encountered an unexpected error` 则表示内部错误，应重试或升级给 Support 处理。

## 实践运作方式

为消除 VPC 空闲连接断开的问题并检查智能体的工作草稿，应将保持连接活跃的运行时客户端与 `prepare_agent`、`get_agent` 和 `invoke_agent` 的跟踪结合起来。在 Linux 主机或 EKS Pod 上，首先降低内核定时器：

```bash
sysctl -w net.ipv4.tcp_keepalive_time=45
```

然后在 Python 中配置 SDK 客户端，使连接池中的套接字保持活跃，并从 `TSTALIASID` 别名流式输出智能体跟踪：

```python
import boto3
from botocore.config import Config

runtime_config = Config(tcp_keepalive=True)
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1", config=runtime_config)

agent_build = boto3.client("bedrock-agent", region_name="us-east-1")
agent_runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "MYAGENTID1"
agent_build.prepare_agent(agentId=agent_id)
agent_info = agent_build.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"].get("preparedAt"))

response = agent_runtime.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="debugSession01",
    inputText="Check order status for account 1042.",
    enableTrace=True,
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        print("CHUNK:", event["chunk"]["bytes"].decode("utf-8"))
```

在调用 `invoke_agent` 之前核实 `preparedAt`，可以确保 `TSTALIASID` 运行的是最新的草稿；而 `enableTrace=True` 则会实时展示每一个编排步骤。

### 对比容量、节流与超时故障

| 故障现象 | 根本原因 | 诊断检查 | 主要补救措施 |
|---|---|---|---|
| HTTP 429 `ThrottlingException` | 超出账户 RPM 或 TPM 配额 | 在 Service Quotas 中检查 `bedrock-runtime` 或 `bedrock-mantle` | 带抖动的退避、预留层级或预配吞吐量，或提交配额申请 |
| HTTP 503 `ServiceUnavailable` | 服务临时面临高需求或容量限制 | 检查 AWS 服务健康状况仪表板 | 带抖动的退避、跨区域推理或切换区域 |
| HTTP 529 `overloaded_error` | 模型服务容量临时不足 | 检查 `Retry-After` 响应标头 | 带抖动的退避、错开客户端重试、跨区域推理 |
| 70 秒以上的停滞或重置 | NAT、VPC 端点或 NLB 上 350 秒的空闲 TCP 断开 | 检查 VPC 中的空闲连接池行为 | 同时设置 `tcp_keepalive=True` 和 `net.ipv4.tcp_keepalive_time=45` |

:::predict 客户端从嵌入模型收到 HTTP 429 响应，但令牌用量很低。操作员应检查哪项配额？
检查嵌入模型的每分钟请求数配额。令牌用量低并不能排除请求速率触发限流，因为本课的故障排查案例中，嵌入模型受 RPM 限制。
:::

:::warning 常见误区
- **为嵌入模型申请 TPM 提高。** 嵌入模型受每分钟请求数（RPM）而非每分钟令牌数（TPM）的节流，因此应针对 RPM 配额申请容量。
- **启用 SDK keep-alive 却不调整 Linux 内核。** 由于 Linux 默认的 `net.ipv4.tcp_keepalive_time=7200`，仅设置 `tcp_keepalive=True` 时，keep-alive 探测永远不会在 350 秒的 NAT 或 VPC 端点超时之前触发。
- **在未调用 `PrepareAgent` 的情况下测试智能体草稿。** 对工作草稿的编辑在您 Prepare 智能体并核实 `preparedAt` 之前不会生效。
- **尝试从 AWS CLI 测试 `InvokeAgent`。** AWS CLI 不支持 `InvokeAgent`；请使用控制台测试窗口或 AWS SDK。
- **微调数据集中留有空行或未配置 KMS 权限。** 空行会破坏 JSONL 解析；而使用客户托管 KMS 的存储桶，除 `s3:GetObject`、`s3:ListBucket` 和 `s3:PutObject` 之外，还需要 `kms:Decrypt`。
:::

:::exam-lens 考试重点
- 准确区分 HTTP 429 `ThrottlingException`（账户配额）与 HTTP 503 `ServiceUnavailable` 或 HTTP 529 `overloaded_error`（临时的服务或模型容量），并了解 `bedrock-runtime` 与 `bedrock-mantle` 如何分别跟踪配额。
- 记住嵌入模型使用 RPM 配额而非 TPM 配额，并且配额提高不会自动批准。
- 掌握 VPC 空闲连接超时修复的两个要素（`tcp_keepalive=True` 加上低于 350 秒的操作系统级 `net.ipv4.tcp_keepalive_time`）。
- 熟悉智能体测试的生命周期（`DRAFT`、`PrepareAgent`、`GetAgent` 的 `preparedAt`、`TSTALIASID`、`enableTrace=True`，以及切换操作组或知识库），以及微调失败时需要检查的 S3、KMS、JSONL 格式和令牌限制。
:::

## 总结

- 将账户节流（429）与临时容量错误（503 和 529）区分开来，并在申请提高配额之前，先在 Service Quotas 中核实实际有效的 RPM 或 TPM 限额。
- 通过修复 IAM 策略、信任关系、系统时钟、Anthropic FTU 或 Marketplace 协议以及模型 ID，解决 400、403 和 404 类客户端错误。
- 将 `Config(tcp_keepalive=True)` 与 `net.ipv4.tcp_keepalive_time=45` 配合使用，可防止 NAT Gateway、VPC 端点和 NLB 上 350 秒的空闲重置。
- 在调试智能体行为时，始终调用 `PrepareAgent`，核实 `preparedAt`，并使用 `enableTrace=True` 调用 `TSTALIASID`。
- 在重新运行失败的定制作业之前，验证同区域的 S3 与 KMS 权限、严格的 JSONL `"input"` 与 `"output"` 格式，以及令牌上限。
