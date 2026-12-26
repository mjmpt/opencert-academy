---
id: aip-l-1.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.5
lang: zh-hans
title: 借助 Amazon Bedrock Knowledge Bases、重排序器和工具提升检索质量
summary: 在 Retrieve、RetrieveAndGenerate、GenerateQuery 和 AgenticRetrieveStream 之间做出选择，借助重排序和元数据过滤器调优结果，并将检索作为模型工具公开。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - optional metadata filters
  - customer-managed knowledge bases
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - override the default ranking
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank-use.html
  title: Use a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - list of RerankResult objects
  - inlineDocumentSource field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
  title: Use a tool to complete an Amazon Bedrock model response
  checked: 2026-12-06
  expect:
  - Client-side tool use
  - Server-side tool use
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
一支企业工程团队运行着一个支持助手，其后端是 Amazon Bedrock Knowledge Bases，涵盖产品手册、发布说明以及一个内部结构化分析数据存储。在试点测试期间，支持工程师报告了三种故障模式。第一，多部分的故障排查问题，如果系统不将问题拆分为更小的查找，就会遗漏相关段落。第二，当知识库返回大量候选块时，无关段落会挤占提示词，增加词元成本和延迟，却仍然遗漏回答问题所需的确切章节。第三，用户有时会询问特定的产品版本，而较旧版本的块会泄漏到生成的回答中。团队必须决定每种工作负载适用哪个知识库检索 API，是否应用重排序模型和元数据过滤器，以及是否将检索封装在模型工具接口之后，而不是单一的固定调用。
:::

## 核心知识

### 选择知识库检索操作

Amazon Bedrock Knowledge Bases 提供四种主要查询操作，选择哪一种取决于您的应用需要对编排、格式化和结构化数据转换拥有多大程度的控制。

- **`Retrieve`** 以数组形式返回数据源中与查询最相关的源块或图像。由于它在生成之前即停止，您可以检查分数、应用自定义过滤或提示格式化、合并来自多个源的块，或将结果传递给您自己的推理流水线。
- **`RetrieveAndGenerate`** 将 `Retrieve` 与 `InvokeModel` 操作结合，在一次调用中运行完整的检索增强生成工作流。它返回带有指向特定源块引用的自然语言回答。当数据源包含视觉元素时，模型可以吸收这些图像中的信息，并为其提供来源归属。如果知识库连接到结构化数据存储，`RetrieveAndGenerate` 还会在底层调用 `GenerateQuery`。
- **`GenerateQuery`** 将自然语言用户查询转换为适用于结构化数据存储的查询。当您希望在运行前检查、验证或记录生成的查询，或者当应用需要针对底层存储执行自定义授权时，可直接使用它。
- **`AgenticRetrieveStream`** 面向 Amazon Bedrock 托管式知识库上复杂的多部分问题。它使用基础模型将复杂查询分解为子查询，从知识库中迭代检索相关信息，并评估检索结果集是否充分。它会返回去重后的源块，以及用于可观测性的跟踪事件。

AWS 推荐使用 Amazon Bedrock 托管式知识库，以获得优化的检索准确率和托管式体验。请注意，客户自管知识库与托管式知识库的测试行为有所不同；例如，`AgenticRetrieveStream` 仅可用于托管式知识库。

|| 操作 | 输入处理 | 返回输出 | 最佳适用场景 |
||---|---|---|---|
|| `Retrieve` | 针对知识库的单个查询 | 相关块或图像的数组 | 自定义提示、外部模型或检索后处理 |
|| `RetrieveAndGenerate` | 单个查询；若为结构化数据则调用 `GenerateQuery` | 带有块和图像引用的生成文本 | 以最少的应用代码实现标准的端到端 RAG |
|| `GenerateQuery` | 自然语言用户问题 | 结构化存储查询 | 对结构化数据进行直接检查或自定义执行 |
|| `AgenticRetrieveStream` | 被分解为子查询的复杂查询 | 去重后的源块，加上跟踪事件 | 托管式知识库上的多跳查找 |

### 借助重排序模型提升相关性

默认的向量检索会使用后端存储提供的相似度分数对候选块进行排序，这可能会把主题相近但并无帮助的段落排在确切答案之前。Amazon Bedrock 中的**重排序模型**经过训练，能够识别用户查询与候选文本文档之间的相关性信号，然后根据计算出的相关性分数对这些文档重新排序。

重排序同时解决了生产系统中的质量与经济性问题：

- **更高的相关性与准确率。** 在 `Retrieve` 或 `RetrieveAndGenerate` 中应用重排序模型，或在 AWS 管理控制台中进行测试时应用，都会覆盖 Amazon Bedrock Knowledge Bases 确定的默认排序。
- **更低的生成成本与延迟。** 由于经过重排序的前几名结果更加准确，您可以向生成最终回答的基础模型传递更少的块，从而减少输入词元数量并降低响应延迟。
- **文本数据的约束。** Amazon Bedrock 中的重排序模型仅适用于文本数据。如果您的检索流水线严重依赖原始图像进行视觉定位，那么重排序仅适用于文本文档。

您可以通过两种方式使用重排序器：在 `Retrieve` 或 `RetrieveAndGenerate` 中直接附加重排序配置（或在控制台的“配置”窗格的“重排序”下设置），或者通过 Agents for Amazon Bedrock 运行时端点直接调用 **`Rerank`** API。当您将来自 `Retrieve` 的段落与外部数据库或搜索引擎的结果合并，并希望在生成之前获得统一的相关性排序时，直接调用 `Rerank` 非常有用。

### 使用元数据过滤与在测试中验证检索

检索质量下降，往往不是因为嵌入模型误解了问题，而是因为索引中包含了来自错误租户、产品版本或文档状态的块。在 Amazon Bedrock 中测试知识库时，您可以提供**可选的元数据过滤器**，以限制数据源中哪些文档有资格被检索。在有过滤器和无过滤器的情况下分别测试，可以判断回答质量差是源于陈旧或跨领域的文档，还是源于薄弱的查询措辞。

在将知识库部署到应用或挂载到代理之前，应将检索与生成分开评估。首先运行 `Retrieve`，以确认预期的块出现在返回数组的顶部；然后切换重排序模型，比较重新排序后的块；最后测试 `RetrieveAndGenerate`（或托管式知识库上的 `AgenticRetrieveStream`），以确认引用和跟踪事件与预期的来源一致。请确保 Amazon Bedrock Knowledge Bases 服务角色具有调用所选重排序模型的权限；如果缺少权限，您可以直接在控制台中更新服务角色。

### 通过模型工具调用公开检索

为每个用户轮次硬编码一次 `RetrieveAndGenerate` 调用，即使是对于问候语或后续澄清，也会强制进行知识库查找，并阻止模型制定有针对性的查询。通过将检索公开为**工具**，模型可以决定何时需要查找，并构造搜索查询参数。在 Amazon Bedrock 中，模型并不会自行执行工具；您需要随消息一同提供工具定义，然后由您的应用或 Amazon Bedrock 执行该工具，并将结果回传以生成最终回答。

根据 API 和模型系列的不同，Amazon Bedrock 支持三种工具调用模式：

- **客户端工具调用。** 您的应用代码接收模型发出的工具调用请求，执行检索调用（例如 `Retrieve` 或 `Rerank`），并将结果回传。这适用于 Responses、Chat Completions、Converse 和 `InvokeModel` API，并适合大多数自定义 RAG 工作流。
- **服务端工具调用。** 目前在 Responses API 上可用，Amazon Bedrock 会代表模型调用已注册的 AWS Lambda 函数或 AgentCore Gateway。当您希望在无需在客户端应用代码中编排工具调用的情况下实现集中、安全的工具执行时，请选择此模式。
- **Anthropic Claude 工具调用。** 使用 Anthropic 定义的工具类型（`computer_*`、`bash_*`、`text_editor_*`、`memory_*`），以及 `bedrock-runtime` 或 `bedrock-mantle` 上的 Anthropic Messages API 格式，用于专门的计算机使用、代码执行、文件编辑、持久化记忆或细粒度的工具流式传输。

当您需要模型在工具执行的同时或之后返回经过验证的 JSON 时，工具调用还可以与结构化输出配合使用。

## 实践运作方式

为了将候选检索与最终上下文组装解耦，支持团队调用 `Retrieve`（或从多个来源拉取文档），并将候选文本块传递给 `bedrock-agent-runtime` 上的 `Rerank` 操作。`Rerank` 请求需要三个字段：`queries`（一个数组，其中包含一个 `RerankQuery` 对象，其 `type` 设置为 `TEXT`，查询内容位于 `textQuery` 中）、`sources`（一个 `RerankSource` 对象数组，其 `type` 设置为 `INLINE`，每个文档位于 `inlineDocumentSource` 中），以及 `rerankingConfiguration`（包含模型 ARN 和 `numberOfResults`）。每个 `RerankDocument` 既可以在 `textDocument` 中提供 `TEXT` 字符串，也可以在 `jsonDocument` 中提供 `JSON` 对象。

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

response = client.rerank(
    queries=[
        {
            "type": "TEXT",
            "textQuery": {"text": "How do I reset gateway timeout settings?"}
        }
    ],
    sources=[
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 notes: gateway timeout defaults to 30 seconds and can be updated in settings."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 overview: added regional failover support for edge nodes."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Appendix: resetting device network interfaces removes cached routes."
                }
            }
        }
    ],
    rerankingConfiguration={
        "type": "BEDROCK_RERANKING_MODEL",
        "bedrockRerankingConfiguration": {
            "modelConfiguration": {
                "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/cohere.rerank-v3-5:0"
            },
            "numberOfResults": 2
        }
    }
)

for result in response["results"]:
    print(f"Index: {result['index']}, Score: {result['relevanceScore']}")
```

响应会在 `results` 中返回一个 `RerankResult` 对象列表，每个对象包含 `document`、`relevanceScore` 以及与输入 `sources` 数组匹配的从零开始计数的 `index`。如果结果跨越多页，请在后续调用中传入返回的 `nextToken`。通过将 `numberOfResults` 设置为 `2`，团队在构造生成提示词之前就丢弃了第三个段落。

:::predict 支持请求询问版本 4.2 的超时设置，但首次检索结果包含通用网络附录和较早的版本说明；生成答案前，团队应先做什么调整？
使用带有版本 4.2 元数据筛选条件的 `Retrieve`，检查候选文本块，然后对文本结果重新排序，只保留最相关的段落。证据表明存在两个独立的检索问题：无关附录排名靠前，而且其他版本的文档也符合条件。筛选可限定哪些内容符合条件，重新排序则会调整符合条件的文本顺序。调用生成之前，团队应比较返回的文本块，避免精炼的答案掩盖检索缺陷。如果问题包含多个相互依赖的部分，可在托管知识库上测试 `AgenticRetrieveStream` 并检查其子查询跟踪记录。重排序器无法验证版本元数据，也不能替代检索测试。
:::

:::warning 常见误区
- **在未先检查检索的情况下评估生成质量。** 如果 `Retrieve` 从未返回正确的块，调整生成提示词无法消除幻觉。在测试 `RetrieveAndGenerate` 之前，务必先用代表性查询和可选的元数据过滤器测试 `Retrieve`。
- **将非文本块发送给重排序模型。** 重排序仅支持文本数据；传入不受支持的二进制或图像载荷会导致失败，或绕过视觉相关性信号。
- **遗漏重排序模型的服务角色权限。** 在知识库查询中添加重排序器，要求知识库服务角色对该重排序模型 ARN 具有调用权限。
- **在需要自定义编排时使用 `RetrieveAndGenerate`。** 由于 `RetrieveAndGenerate` 将检索与 `InvokeModel` 耦合在一起，当您需要自定义评分、多存储合并或条件查找时，应改用 `Retrieve` 加客户端或服务端工具调用。
- **假定 `AgenticRetrieveStream` 适用于客户自管知识库。** 使用 `AgenticRetrieveStream` 进行的子查询分解和迭代充分性检查适用于托管式知识库，而非所有客户自管配置。
:::

:::exam-lens 考试重点
- 准确掌握 `Retrieve`（为自定义流水线返回块或图像）、`RetrieveAndGenerate`（带引用和图像归属的完整 RAG）、`GenerateQuery`（自然语言到结构化存储查询）和 `AgenticRetrieveStream`（托管式知识库上的查询分解与迭代检索）之间的界限。
- 理解为何重排序模型能降低下游 FM 成本和延迟：更高的 top-k 精度使您可以向提示词传递更少的块。
- 掌握 `Rerank` 请求的三个必需字段（`queries`、`sources`、`rerankingConfiguration`）、`TEXT` 与 `JSON` 类型的 `RerankDocument`，以及返回的 `RerankResult` 字段（`document`、`relevanceScore`、`index`，以及用于分页的 `nextToken`）。
- 区分客户端工具调用（应用在 Responses、Chat Completions、Converse 和 `InvokeModel` 之上执行工具）与服务端工具调用（Bedrock 在 Responses API 上调用 Lambda 函数或 AgentCore Gateway）。
:::

## 总结

- `Retrieve` 将检索与生成解耦，而 `RetrieveAndGenerate` 则将 `Retrieve`、`GenerateQuery`（用于结构化存储）和 `InvokeModel` 结合起来，并附带引用。
- `AgenticRetrieveStream` 在托管式知识库上将复杂查询分解为子查询，并以流式方式返回去重后的源块以及跟踪事件。
- 重排序模型按相关性分数对文本候选项重新排序，覆盖知识库的默认排序，并缩减提示词的规模。
- 可选的元数据过滤器可在知识库测试和运行时查询中缩小符合条件的源文档范围。
- 模型工具调用让 FM 能够按需触发检索，可通过客户端执行，或通过服务端 Lambda 和 AgentCore Gateway 执行。
