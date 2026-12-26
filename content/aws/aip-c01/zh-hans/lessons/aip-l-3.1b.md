---
id: aip-l-3.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.1
lang: zh-hans
title: 基础验证、自动推理检查、ApplyGuardrail 与提示词注入防御
summary: 如何在 Amazon Bedrock 中结合上下文基础验证、自动推理形式化验证、解耦的 ApplyGuardrail API、输入标记以及提示词注入防御。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Use contextual grounding check to filter hallucinations in responses
  checked: 2026-12-06
  expect:
  - contextual grounding checks
  - grounding threshold and relevance threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-automated-reasoning-checks.html
  title: What are Automated Reasoning checks in Amazon Bedrock Guardrails?
  checked: 2026-12-06
  expect:
  - Automated Reasoning checks
  - operate in detect mode only
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html
  title: Use the ApplyGuardrail API in your application
  checked: 2026-12-06
  expect:
  - ApplyGuardrail API
  - decoupled from foundational models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-injection.html
  title: Prompt injection security
  checked: 2026-12-06
  expect:
  - application-level security concern
  - default pre-processing prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - working draft
  - by using streamProcessingMode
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
一家零售银行团队在 Amazon Bedrock 上运行一个客户助手，该助手由一条检索管道提供支持，用于查询费用表和贷款资格文件。在投产前的安全评审中，发现了三个阻碍上线的问题。第一，模型偶尔会陈述检索段落中并不存在的费用减免，或者在客户询问国际电汇费用时，引用了准确但属于国内转账的手续费。第二，一个内部房贷资格微服务调用了 Amazon Bedrock 之外的第三方模型，从而完全绕过了 Bedrock Guardrails。第三，红队测试发现，隐藏在用户提供的账户备注中的多轮提示词注入尝试。团队需要决定上下文基础验证应在何处适用，何时自动推理检查是更好的选择，如何通过 `ApplyGuardrail` 独立地应用安全防护措施，如何将可信的参考段落与不可信的用户文本分开标记，以及如何在推广护栏版本之前测试变更。
:::

## 核心知识

### 上下文基础验证与安全防护层级

当您的应用程序同时提供参考来源和用户查询时，上下文基础验证可以检测并过滤模型响应中的幻觉。Amazon Bedrock Guardrails 会在每个响应上评估两个不同的维度：

- **基础性（Grounding）**：检查响应是否基于所提供的来源在事实上准确。响应中引入的、来源中不存在的任何新断言都会降低基础性分数。
- **相关性（Relevance）**：检查响应是否真正回答了用户的查询。从来源中逐字复制、但回答的是另一个问题的句子，即使有基础性，也会得到较低的相关性分数。

两项检查都会生成数值分数，您需要在 `0` 至 `0.99` 之间配置基础性阈值和相关性阈值。将阈值设置为 `1` 是无效的，因为这会阻止所有内容。得分低于任一已配置阈值的响应会被检测为幻觉；当 `action` 设置为 `BLOCK` 时将被拦截，当 `action` 设置为 `NONE` 时则仅被标记而不拦截。提高阈值可以降低幻觉输出到达用户的可能性，但代价是会过滤掉更多边界性的措辞。

您可以在 `contextualGroundingPolicyConfig` 内的 `tierConfig` 中选择两个安全防护层级之一：

- **Classic 层级**（省略 `tierConfig` 时的默认值）：以英语、法语和西班牙语评估严格的基础性。来源中未明确陈述的任何措辞（包括合理的推断和会话性的填充语）都会降低基础性分数。它适用于严格的摘要、改述和问答。
- **Standard 层级**：支持包含推理或会话式措辞的响应，并且当等价答案以不同方式表述时，能产生更一致的分数。Standard 层级支持与 Standard 层级内容过滤器相同的语言，需要通过 `crossRegionConfig`（`guardrailProfileIdentifier`）进行跨区域推理，并且仅在部分区域可用（在不受支持的区域调用会返回 `ValidationException`）。对于在 Standard 层级上的会话式和推理类工作负载，基础性和相关性的起始阈值设为 `0.7` 效果良好。

由于 Standard 层级和 Classic 层级对相同文本的评分方式不同，如果您切换层级，务必根据您的数据集重新测试阈值。请注意一个 API 细节：`UpdateGuardrail` 会替换整个策略配置，因此在更新时若省略 `tierConfig`，会在不知不觉中将 Standard 层级的护栏重置为 `CLASSIC`。

在设计上下文基础验证时，还需注意三项运行限制。最大输入长度为：基础来源 100,000 个字符、查询 1,000 个字符、响应 5,000 个字符。在一个请求中，多个 `grounding_source` 块（或多个 `query` 块）会被合并，并作为整体进行评估，而不是逐块评估。对于相关性，只要任何单个片段相关，整个响应就会被视为相关；因此在流式 API 上，不相关的响应可能会先流式传输给调用方，直到整个响应流式传输完毕后才被标记为不相关。

### 用于策略验证的自动推理检查

上下文基础验证用于检查文本是否忠实于检索到的段落，而**自动推理检查**则使用数学形式逻辑，依据您从结构化文档中提取的明确策略规则，来验证自然语言陈述。它并不像内容过滤器或拒绝主题那样充当二元的模式匹配闸门，自动推理检查仅以检测模式运行：它们会返回结构化的发现结果，引用为某一结论提供依据的确切策略规则和变量赋值，在响应不完整时突出显示未言明的假设，或证明某一陈述在数学上与您的规则相矛盾。您的应用程序会检查这些发现结果，以决定是否提供该答案、要求模型根据反馈重写，还是向用户请求澄清。

实施自动推理遵循一个四阶段生命周期：

1. **创建策略**：上传结构化的源文档（最多 5 MB 和 50,000 个字符；更大的策略必须拆分后再合并）。自动推理通过 `StartAutomatedReasoningPolicyBuildWorkflow` 提取形式逻辑规则和变量，并生成一份保真度报告，其中的覆盖率和准确率分数可追溯到源语句。
2. **测试与优化**：通过 `StartAutomatedReasoningPolicyTestWorkflow` 使用生成的场景和问答测试来验证规则。该工作流会使用多个基础模型将自然语言转换为逻辑表示。
3. **部署**：保存一个不可变的策略版本，并将其附加到护栏上（可借助 CloudFormation 或 CI/CD 自动化完成）。
4. **集成**：在运行时使用来自 `Converse`、`InvokeModel` 或 `ApplyGuardrail` 响应中的发现结果。

在生产环境中依赖自动推理检查之前，请先了解其边界。它目前仅支持英语（美国），不支持流式 API，也不提供提示词注入防护和离题检测，因此必须将其与内容过滤器和主题策略搭配使用。它要求纯文本自然语言：如果提交内容的任何部分包含 Base64、十六进制转义或百分号编码，整个载荷都可能无法被评估。验证延迟会随策略变量的数量增加而增长，过于复杂的规则或非线性算术（例如指数或无理数）可能会超时或返回 `TOO_COMPLEX`。`VALID` 发现结果仅对您所定义的策略变量所捕获的事实有效。

自动推理操作（`StartAutomatedReasoningPolicyBuildWorkflow`、`StartAutomatedReasoningPolicyTestWorkflow` 以及运行时验证）会自动在源起地理边界（美国、欧盟或澳大利亚）内使用跨区域推理，无需额外配置，从而使客户数据保持在该数据驻留边界之内。

### 基础验证与护栏机制对比

|| 机制 | 评估方法 | 流式支持 | 默认操作 | 主要用例 |
||---|---|---|---|---|---|
|| 上下文基础验证 | 针对来源和查询的基础性与相关性分数 | 是（相关性在结束时检查） | `BLOCK` 或 `NONE` | 针对检索到的片段过滤 RAG 幻觉 |
|| 自动推理检查 | 针对提取的策略规则进行形式数学逻辑验证 | 否（仅限完整文本） | 仅检测模式（结构化发现） | 金融、人力资源或医疗中可审计的规则合规 |
|| `ApplyGuardrail` API | 在不调用模型的情况下运行已配置的护栏策略 | 不适用（直接检查） | 返回 `GUARDRAIL_INTERVENED` 或 `NONE` | 检索前的输入检查以及 Bedrock 之外的第三方模型 |
|| 输入标记与限定符 | 为 `grounding_source`、`query` 和 `guard_content` 片段添加标签 | 是（`Invoke*` 和 `Converse*`） | 限定每个块由哪些策略检查 | 防止对可信 RAG 上下文产生误报 |

### 使用 ApplyGuardrail API 解耦验证

`ApplyGuardrail` API 可以在不调用基础模型的情况下，针对您预先配置的 Amazon Bedrock Guardrails 评估任何文本。由于它与基础模型解耦，因此可以解决两个架构问题。第一，在 RAG 管道中，您可以将 `source` 设置为 `INPUT` 来调用 `ApplyGuardrail`，从而在为向量检索或基础模型生成付出延迟和成本之前，拦截不允许的主题、提示词攻击或 PII。第二，您可以将 `source` 设置为 `OUTPUT`，从而对 Amazon Bedrock 之外托管的模型的输出实施统一的组织级护栏。

每个 `ApplyGuardrail` 请求都需要指定 `guardrailIdentifier`、`guardrailVersion`、`source`（`INPUT` 或 `OUTPUT`）以及 `content` 块。响应会返回 `action`（`GUARDRAIL_INTERVENED` 或 `NONE`）、`outputs`（当为 `NONE` 时为空，经匿名化处理时为已遮蔽的文本，被拦截时为已配置的拦截消息）、`assessments` 以及 `usage` 单元。请注意，上下文基础验证需要模型响应，因此它只评估 `OUTPUT` 检查，而不评估 `INPUT` 提示词。默认情况下，`ApplyGuardrail`（以及 `Invoke*` 或 `Converse*` 中的追踪）只会报告触发了违规的策略。在 `ApplyGuardrail` 中将 `outputScope` 设置为 `FULL`（或在 `Invoke*` 和 `Converse*` 中将 `trace` 设置为已启用的完整选项），即可在调试时包含未被检测到的策略分数，但词语过滤器和正则规则除外。

### 输入标记与内容限定符

在 RAG 应用程序中，检索到的文档通常包含敏感词汇或指令，它们应当作为参考材料使用，而不应触发针对用户输入设计的词语过滤器或内容过滤器。Amazon Bedrock 根据 API 系列提供两种机制：

- **Invoke API（`InvokeModel`、`InvokeModelWithResponseStream`）**：使用 XML 风格的标签包裹各个片段，并在 `amazon-bedrock-guardrailConfig` 中设置匹配的 `tagSuffix`。使用 `<amazon-bedrock-guardrails-groundingSource_xyz>`、`<amazon-bedrock-guardrails-query_xyz>` 和 `<amazon-bedrock-guardrails-guardContent_xyz>`（将 `xyz` 替换为您的 `tagSuffix`）。如果没有 `guardContent` 标签，其他策略会跳过系统提示词并评估消息；如果有 `guardContent` 标签，其他策略则只评估 `guardContent` 内部的内容，并跳过未标记的文本、`groundingSource` 和 `query`，除非它们嵌套在 `guardContent` 之内。
- **Converse API 与 `ApplyGuardrail`**：在 `guardContent`（对于 `Converse`）或 `content`（对于 `ApplyGuardrail`）内的每个文本块上分配 `qualifiers`。标记为 `["grounding_source"]` 或 `["query"]` 的块仅由上下文基础验证进行评估，并被内容、主题、词语、敏感信息和提示词攻击过滤器跳过。标记为 `["guard_content"]` 或未设置限定符的块，则由上下文基础验证（作为响应）和所有其他策略共同评估。若要让基础来源或查询也接受其他策略的评估，请同时提供两个限定符，例如 `["grounding_source", "guard_content"]`。

### 提示词注入防御与护栏测试

根据 AWS 责任共担模型，AWS 负责保障 Bedrock 服务和基础设施的安全，而客户则需要对应用程序层面的安全负责，包括防止提示词注入。AWS 将提示词注入与数据库工作负载中的 SQL 注入相类比，并推荐四项应用程序实践：在将用户输入发送到 Bedrock API 之前进行验证和清理；避免原始字符串拼接，转而采用结构化参数化和最小权限原则；定期进行渗透测试和 DAST；并保持 Bedrock SDK 为最新版本。

在使用 Amazon Bedrock Guardrails 和 Agents 进行构建时，还应叠加三项额外控制：在您的护栏上启用提示词攻击内容过滤器；启用代理的默认预处理提示词（这是一个轻量级的基础模型分类步骤，您可以使用自定义 AWS Lambda 响应解析器对其进行自定义或扩展）；并在系统提示词中清晰定义允许的范围，以适用于那些区分系统角色和用户角色的较新模型。

在创建用于生产的不可变数字护栏版本之前，请使用可变的 `DRAFT` 工作草稿，通过控制台测试窗口或 Text Playground 进行迭代测试。在 `InvokeModel` 或 `InvokeModelWithResponseStream` 中，请在 JSON 请求体（`Content-Type: application/json`）中的 `amazon-bedrock-guardrailConfig` 旁边传递 `X-Amzn-Bedrock-GuardrailIdentifier`、`X-Amzn-Bedrock-GuardrailVersion` 和 `X-Amzn-Bedrock-Trace: ENABLED` 标头。当标头启用了护栏时若省略 `amazon-bedrock-guardrailConfig`，或当护栏被禁用时仍包含该配置，都会触发验证错误。在 `InvokeModelWithResponseStream` 上，`streamProcessingMode` 用于选择 `SYNCHRONOUS` 或 `ASYNCHRONOUS` 护栏评估方式，并且追踪信息只会出现在最后一个数据块中。

## 实践运作方式

以下 Python `boto3` 示例使用 `ApplyGuardrail`，根据 Standard 层级的上下文基础护栏，检查由外部微服务模型生成的响应。它使用 `qualifiers` 将检索到的费用表、用户的问题以及候选响应区分开来，启用 `outputScope="FULL"`，即使响应通过检查，也能检查其基础性和相关性分数，并打印评估结果：

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")

source_text = (
    "Checking account monthly maintenance fee is $10. "
    "Domestic transfers have no charge. "
    "International wire transfers carry a 1% transaction fee."
)
user_query = "What is the fee for an international wire transfer?"
candidate_response = "International wire transfers carry a 1% transaction fee."

response = client.apply_guardrail(
    guardrailIdentifier="my-guardrail-id",
    guardrailVersion="1",
    source="OUTPUT",
    outputScope="FULL",
    content=[
        {
            "text": {
                "text": source_text,
                "qualifiers": ["grounding_source"],
            }
        },
        {
            "text": {
                "text": user_query,
                "qualifiers": ["query"],
            }
        },
        {
            "text": {
                "text": candidate_response,
                "qualifiers": ["guard_content"],
            }
        },
    ],
)

print("Action:", response["action"])
for assessment in response.get("assessments", []):
    cg = assessment.get("contextualGroundingPolicy", {})
    for f in cg.get("filters", []):
        print(f["type"], "score=", f["score"], "threshold=", f["threshold"], "action=", f["action"])
```

如果 `candidate_response` 改为 `"Domestic transfers have no charge"`，由于该事实存在于 `source_text` 中，基础性分数仍会很高，但相关性分数会降至阈值以下，`action` 将返回 `GUARDRAIL_INTERVENED`。由于 `outputScope` 设置为 `FULL`，即使对于通过检查的响应，您的应用程序也能获得精确的分数，从而可以在生产环境中收紧 `0.7` 这一阈值之前，先离线调整阈值。

:::predict 证据：当自动生成响应的依据相关性过低时，必须拦截该响应，且审查者需要评分数据来调整阈值。哪种评估设置可以支持这一决策？
使用带有相关性阈值的上下文依据检查，并配置输出范围以返回分析所需的评分信息。测试已知依据充分和依据薄弱的示例，确认拦截行为，并使用记录的评分在加强生产环境执行前校准阈值。
:::

:::warning 常见误区
- **单独使用 `Automated Reasoning` 而不配合其他策略**：自动推理检查无法检测提示词注入或离题响应，并且会忽略 Base64 或十六进制编码的混淆内容；应始终将其与内容过滤器和主题策略结合使用。
- **期望自动推理能够拦截或支持流式传输**：自动推理检查仅以检测模式运行，且不支持流式 API，因此您的应用程序必须在完整响应上检查发现结果，并自行处理重写或拦截。
- **在 `UpdateGuardrail` 中省略 `tierConfig`**：更新 Standard 层级的上下文基础护栏时若不重新提交 `tierConfig`，护栏会被重置为 `CLASSIC`，从而改变会话式响应的评分行为。
- **流式上下文基础相关性带来的意外**：只要任一片段回答了查询，相关性即被满足；因此在流式端点上，不相关的响应可能在最终检查将其标记之前已完整流式传输给用户。
- **在 `InvokeModel` 标头中遗漏 `amazon-bedrock-guardrailConfig`**：通过 `X-Amzn-Bedrock-GuardrailIdentifier` 启用护栏，却没有在 JSON 请求体中提供匹配的 `amazon-bedrock-guardrailConfig`（或发送了非 `application/json` 的内容类型），会导致错误。
:::

:::exam-lens 考试重点
- 了解**基础性**（由 `grounding_source` 在事实上支持）与**相关性**（回答 `query`）的区别、`0` 至 `0.99` 的阈值范围，以及 Classic 与 Standard 层级之间的权衡（Standard 支持会话式和推理类内容，并要求配置 `crossRegionConfig`）。
- 了解何时应选择**自动推理检查**而非上下文基础验证：针对明确领域规则的形式逻辑验证，并提供可审计的发现结果；仅检测模式，仅支持英语（美国），不支持流式传输，也不提供提示词注入或编码文本的防护。
- 了解 **`ApplyGuardrail`** 如何将护栏执行与 Bedrock 基础模型调用解耦（`source` 为 `INPUT` 与 `OUTPUT` 的区别，以及用于调试的 `outputScope="FULL"`）。
- 了解 **`qualifiers`**（`grounding_source`、`query`、`guard_content`）和 **`tagSuffix`** XML 标签如何控制每个块由哪些策略进行评估。
- 了解根据责任共担模型，提示词注入属于客户应用程序层面的责任，可通过输入验证、参数化提示词、护栏提示词攻击过滤器以及代理预处理提示词加以缓解。
:::

## 总结

- 上下文基础验证会根据参考来源和用户查询，对响应的基础性和相关性（`0` 至 `0.99`）进行评分。
- Standard 层级支持会话式和推理类答案，并要求进行跨区域推理；而 Classic 层级默认适用严格的基础性检查。
- 自动推理检查仅以检测模式，针对带版本的形式逻辑策略，对纯文本英语（美国）响应进行数学验证。
- `ApplyGuardrail` 无需调用 Bedrock 基础模型即可运行护栏检查，支持检索前的输入验证以及第三方模型。
- 输入标记（`tagSuffix`）和 `qualifiers` 可将基础来源和查询与无关过滤器隔离开，除非同时包含 `guard_content`。
- 通过输入清理、限定范围的系统提示词、代理预处理提示词以及经过测试的护栏版本相结合，纵深防御提示词注入。
