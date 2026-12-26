---
id: aip-l-4.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: zh-hans
title: 成本跟踪与分摊：推理配置文件、预配吞吐量与服务层级
summary: 借助应用推理配置文件和成本分配标签归因 Bedrock 支出，落实标记最佳实践，合理配置预配吞吐量，并选择合适的服务层级。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-application-inference-profiles.html
  title: Application inference profiles
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - aggregated billed dollars
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-best-practices.html
  title: Best practices for cost attribution
  checked: 2026-12-06
  expect:
  - low-cardinality keys
  - shared client wrapper
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
  title: Set up a model invocation resource using inference profiles
  checked: 2026-12-06
  expect:
  - predefined in Amazon Bedrock
  - Application inference profiles
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved Tier
  - where ResolvedServiceTier shows the actual tier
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
某企业平台团队在 Amazon Bedrock 上为财务、法务和客户支持团队托管共享的生成式 AI 服务。财务部门抱怨，每月的 Bedrock 账单只显示一个笼统的总额，因此无法进行内部成本分摊。与此同时，各团队的请求标记做法并不统一，一名开发人员甚至误将客户邮箱地址放入了会话标签中。平台架构师还需要决定：何时使用预配吞吐量或预留服务层级购买固定容量，何时将后台作业路由至 Flex 层级。您需要实施准确的成本分摊、集中化的标记治理，以及与工作负载相匹配的容量层级。
:::

## 核心知识

### 系统定义的推理配置文件与应用推理配置文件

Amazon Bedrock 中的推理配置文件定义了一个基础模型，以及请求可被路由到的一个或多个 AWS 区域。Bedrock 提供两种类型：

- **跨区域（系统定义）推理配置文件。** 由 AWS 维护的预定义配置文件，跨越多个区域，以提供容量和可用性。
- **应用推理配置文件（AIP）。** 由用户创建的资源，专门用于跟踪某个模型在单个区域（引用该区域的基础模型）或多个区域（引用系统定义的跨区域推理配置文件）中的成本和用量指标。

您可以在 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、知识库生成与解析、模型评估作业、Prompt Management 以及 Bedrock Flows 的 `modelId` 中传入推理配置文件 ARN。计费始终按照您调用该推理配置文件所在区域的模型价格计算。

### 借助应用推理配置文件进行成本分配

应用推理配置文件允许您为 `bedrock-runtime` 工作负载（`InvokeModel`、`Converse` 和 `Chat Completions`）附加 AWS 成本分配标签，使账单金额能够以每日、按用量类型的粒度流入 AWS Cost Explorer 以及 AWS 成本和用量报告（经典 CUR 和 CUR 2.0）。创建并标记 AIP 之后，您必须在 AWS Billing and Cost Management 控制台的“成本分配标签”下激活这些标签键。激活不具备追溯效力，标签最多可能需要 24 小时才会出现在报告中。

在使用 AIP 时，需要注意两项重要的架构约束：

- **API 兼容性。** 无论是 `bedrock-runtime` 还是 `bedrock-mantle` 端点，`Responses` 和 `Chat Completions` API 均不支持应用推理配置文件；向这些 API 传入 AIP 会以 HTTP 400 错误失败。请在 `bedrock-mantle` 上使用 Projects，或改用 IAM 主体归因和逐请求元数据标记。系统、地理和全局推理配置文件在这些 API 中均可正常使用。
- **配置文件激增。** 每个 AIP 只绑定一个特定模型，这意味着每一种模型、团队和标签集的组合都需要单独的配置文件。随着新模型版本发布，配置文件数量会成倍增长。AWS 建议使用 Projects 以获得灵活性，将 AIP 标记到团队或成本中心层级而非逐用户层级，并将 AIP 与 IAM 主体归因（用于用户级账单）或请求元数据（用于逐提示词的令牌计数）结合使用。

### 成本归因的最佳实践

要在众多团队之间做到准确的内部分摊，需要将每种机制与正确的问题相匹配，并集中执行标记：

- **选择正确的信号。** 使用 IAM 主体归因来获取账单上按用户或按团队划分的金额；在 `bedrock-runtime` 上使用 AIP，或在 `bedrock-mantle` 上使用 Projects 和 Workspaces，来获取按应用划分的金额；使用逐请求元数据标记配合模型调用日志，来获取逐提示词的令牌计数。将原生账单标签与调用日志元数据结合使用，并定期将基于日志的费率估算与 CUR 进行对账。
- **设计低基数标签。** 将资源标签和 IAM 主体标签保留给稳定、受控词汇的键，例如 `team`、`environment`（`production`、`staging`、`development`）、`feature`、`application` 或 `costCenter`。将会话 ID、追踪 ID 或实验 ID 等高基数值仅放入 `requestMetadata`，以免占用过多的成本分配标签空间。
- **在共享网关中强制执行标签。** 由于 `requestMetadata` 和会话标签都是可选的，而 Bedrock 也从不拒绝未加标签的调用，因此应将其注入共享客户端封装或 LLM 网关内部。使用 SCP 或 IAM 策略锁定对 Bedrock 的直接访问，确保所有流量都经过网关。如果网关通过 `RoleSessionName` 或会话标签为每个用户或租户重新担任 IAM 角色，请在会话有效期内缓存 STS 凭证，以避免触及 AWS STS 速率配额。
- **保护敏感数据并遵守限制。** 切勿将 PII（例如电子邮件地址）、凭证或受监管的数据放入 `requestMetadata`（其内容会进入调用日志）或会话标签（其内容会出现在 CUR 2.0 中）；应改用经哈希处理的内部用户 ID。请遵守以下限制：每个请求的 `requestMetadata` 最多 16 个条目（每个键和值最多 256 个字符），IAM 主体上最多 50 个标签。

### 预配吞吐量与按需容量

预配吞吐量以模型单元（MU）为单位预留专用的模型容量，每个 MU 为所选模型保证特定的每分钟输入令牌数和每分钟输出令牌数吞吐率。您将按模型、MU 数量和承诺期限按小时计费：

- **无承诺。** 可随时删除预配吞吐量，但按最高的小时费率计费。
- **1 个月或 6 个月。** 在承诺期限结束之前无法删除，且小时折扣逐步增大。

计费会持续进行，直到删除预配吞吐量资源为止。基础模型的容量保证可选择是否使用预配吞吐量，与之不同，自定义模型必须使用预配吞吐量才能运行推理（其小时定价与其所基于的基础模型一致）。另请注意，推理配置文件不支持预配吞吐量。从财务角度看，只有在持续且稳定的令牌利用率能让 MU 保持足够繁忙，使打折后的固定小时费用低于等量的按需令牌支出时，预配吞吐量才比按需划算；对于突发性或低占空比的工作负载，闲置的 MU 会造成亏损。

### 借助 Bedrock 服务层级优化成本与可用性

Amazon Bedrock 提供四种服务层级，可通过可选的请求参数 `service_tier`（在 `Converse` 中为 `serviceTier`）进行控制：

- **预留层级（Reserved Tier）。** 为关键任务工作负载预留独立的优先容量，目标可用性为 99.5%，对节流零容忍；按 1 个月或 3 个月承诺，以每 1K TPM 按月计费（最低 100,000 个输入 TPM 和 10,000 个输出 TPM；如需注册或删除，请联系您的 AWS 客户团队）。超出预留上限的流量会自动溢出至标准层级。启用提示词缓存时，可通过将 CloudWatch 的 `InputTokenCount` 与 `CacheWriteInputTokens` 相加，来确定预留的输入 TPM 规模。
- **优先层级（Priority Tier）。** 提供最快的响应时间，价格高于标准按需价格，无需提前预留，并且其请求优先于标准层级和 Flex 层级。
- **标准层级（Standard Tier，`default`）。** 提供稳定的日常性能；当省略 `service_tier` 或将其设为 `"default"` 时，即使用此层级处理请求。
- **Flex 层级。** 为能够容忍较长处理时间的工作负载提供价格折扣，例如模型评估、文档摘要以及异步智能体工作流。

使用 `priority`、`default` 和 `flex` 的请求共享您模型的按需配额，而 `reserved` 容量则拥有独立的分配。API 响应、CloudTrail 事件以及 CloudWatch 指标（`ModelId`、`ServiceTier` 和 `ResolvedServiceTier`）会显示每个请求实际由哪个层级处理。

## 实践运作方式

集中式网关封装通过指定带标签的应用推理配置文件 ARN，在 `bedrock-runtime` 上统一执行团队归因；同时为请求附加低基数与高基数的 `requestMetadata`（不含 PII），并按工作负载类别选择 `serviceTier`：

```python
import boto3

AIP_ARN = "arn:aws:bedrock:us-east-1:111122223333:inference-profile/my-team-profile"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def invoke_governed(prompt_text, team_name, trace_id, workload_priority="default"):
    # Valid serviceTier values: reserved, priority, default, flex
    response = bedrock_runtime.converse(
        modelId=AIP_ARN,
        messages=[{"role": "user", "content": [{"text": prompt_text}]}],
        serviceTier={"type": workload_priority},
        requestMetadata={
            "team": team_name,
            "environment": "production",
            "trace_id": trace_id,
        },
    )
    return {
        "text": response["output"]["message"]["content"][0]["text"],
        "usage": response["usage"],
        "served_tier": response.get("serviceTier"),
    }


summary = invoke_governed(
    prompt_text="Summarize quarterly compliance ticket trends.",
    team_name="risk-analytics",
    trace_id="trace-88412",
    workload_priority="flex",
)
print(summary["usage"], summary["served_tier"])
```

应用推理配置文件会将每个团队每日的账单金额输送至 Cost Explorer 和 CUR 2.0，而 `requestMetadata` 则将 `trace_id` 发送至调用日志，用于逐次调用的调试和成本建模，同时又不会污染 Cost Explorer 的标签基数。

### 对比 Bedrock 的容量与成本归因选项

| 选项 | 计费与承诺 | 配额行为 | 最适合的场景 |
|---|---|---|---|
| 标准层级（`default`） | 按令牌付费，无承诺 | 共享按需配额 | 日常交互与常规任务 |
| Flex 层级（`flex`） | 令牌单价有折扣，无承诺 | 共享按需配额 | 可容忍延迟的摘要、评估、智能体 |
| 优先层级（`priority`） | 令牌单价溢价，无承诺 | 共享按需配额 | 需要最高优先级的面向客户的突发流量 |
| 预留层级（`reserved`） | 按每 1K TPM 按月计费，1 或 3 个月 | 独立预留；溢出至标准层级 | 需要 99.5% 可用性目标的关键任务应用 |
| 预配吞吐量 | 按每个模型单元按小时计费，无 / 1 / 6 个月承诺 | 专用的固定 MU 容量 | 持续高利用率流量或自定义模型 |

:::predict 团队的月度报告显示，启用成本分配标签后成本突然增加，但该标签是昨天才启用的，报告涵盖的是上个月。团队应预期该标签会重新归类之前的费用吗？
不会。标签启用不会追溯生效，而且最多可能需要 24 小时才会显示在 Cost Explorer 和 CUR 中。保留之前周期的数据，确认标签已启用，并在报告延迟过后评估带标签的用量，再判断成本情况。
:::

:::warning 常见误区
- **向 `Responses` 或 `Chat Completions` 传入应用推理配置文件 ARN。** 两种 API 在任一端点上都会以 HTTP 400 拒绝 AIP；请改用 `bedrock-mantle` 上的 Projects 或 IAM 主体归因。
- **激活成本分配标签后，等待历史成本显示。** 标签激活从不具备追溯效力，并且需要最多 24 小时才会出现在 Cost Explorer 和 CUR 中。
- **将用户邮箱或高基数的追踪 ID 放入资源标签或会话标签。** 邮箱地址会将 PII 泄露到 CUR 2.0 和调用日志中，而高基数标签会降低账单分析的效率；应使用哈希 ID，并将追踪 ID 保留在 `requestMetadata` 中。
- **启用提示词缓存时低估了预留层级的 TPM 规模。** 由于令牌配额的消耗同时包括 `InputTokenCount` 和 `CacheWriteInputTokens`，在确定预留规模之前，必须将这两项 CloudWatch 指标相加。
- **以为预配吞吐量可以与跨区域推理配置文件配合使用。** 推理配置文件不支持预配吞吐量，且预配吞吐量会一直按小时计费，直到明确删除为止。
:::

:::exam-lens 考试重点
- 区分应用推理配置文件（用于 `InvokeModel` 和 `Converse` 的、针对特定模型的成本分配标签，按日计入 CUR 和 Cost Explorer 的金额粒度）与 `requestMetadata`（调用日志中的逐次调用令牌粒度，上限 16 个键）。
- 掌握网关归因的最佳实践：在受 SCP 或 IAM 控制保护的共享封装中强制执行标签，并为每位用户缓存 STS 承担角色凭证，以避免 STS 节流。
- 比较预配吞吐量（按小时计费的 MU、无 / 1 / 6 个月承诺、自定义模型必须使用）与预留服务层级（按月计费的 TPM、最低 100K 输入 / 10K 输出、1 或 3 个月承诺、自动溢出至标准层级）。
- 理解 `service_tier` 的选项（`reserved`、`priority`、`default`、`flex`），以及 CloudWatch 中的 `ResolvedServiceTier` 如何跟踪实际执行的层级。
:::

## 总结

- 应用推理配置文件为 `InvokeModel` 和 `Converse` 的单区域或跨区域模型附加成本分配标签，并将按日汇总的金额输送至 Cost Explorer 和 CUR 2.0。
- 有效的治理方式，是将低基数的账单标签与在共享封装或网关中集中注入的高基数 `requestMetadata` 相结合，且不包含 PII。
- 预配吞吐量为稳定的工作负载和自定义模型保证模型单元容量，并按小时计费直至删除。
- 服务层级让工作负载在共享按需配额上以价格换取优先级（`priority`、`default`、`flex`），或预留专用 TPM（`reserved`）并自动溢出至标准层级。
