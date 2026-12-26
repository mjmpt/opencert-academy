---
id: aip-l-4.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: zh-hans
title: 检索与向量搜索性能：OpenSearch 容量规划、k-NN 调优与重排序
summary: 在 Amazon Bedrock 知识库检索与重排序的同时，调优 Amazon OpenSearch Service 的 k-NN 内存与查询，在相关性、延迟和成本之间取得平衡。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html
  title: Sizing Amazon OpenSearch Service domains
  checked: 2026-12-06
  expect:
  - Calculating storage requirements
  - Choosing instance types and testing
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn.memory.circuit_breaker.limit statistic
  - KNNGraphMemoryUsage metric on each data node
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - decrease cost and latency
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
一个平台团队支持一款内部工程助手，它构建于 Amazon Bedrock 知识库之上，并使用 Amazon OpenSearch Service 作为向量存储。随着文档语料库不断增长，支持工单反映出两种相反的故障。第一，搜索查询有时会漏掉相关章节，因此团队提高了向量查询中的 `k` 值，以便将更多候选内容纳入提示词。这增加了输入令牌数，提高了基础模型（FM）的延迟，而且偏离主题的段落仍然会出现在上下文窗口的靠前位置。第二，在早高峰流量高峰期间，OpenSearch 数据节点出现了明显的延迟飙升。您需要诊断检索路径，调整 OpenSearch 域的容量配置和 k-NN 查询行为，并判断添加重排序模型能否同时提升回答质量和端到端效率。
:::

## 核心知识

### 为向量工作负载规划 OpenSearch 域容量

Amazon OpenSearch Service 域的容量规划并没有单一的计算公式。AWS 的容量规划指南从基于存储需求、OpenSearch 工作原理和服务行为得出的合理初始估算开始，并将该估算视为最关键步骤的起点：使用具有代表性的工作负载对域进行测试并监控其性能。在规划域容量时，您需要评估存储需求、选择分片数量、选定实例类型，并在运行负载测试之前配置推荐的 CloudWatch 告警。

对于向量搜索工作负载，每个数据节点的内存与磁盘容量同样重要，因为 k-NN 图结构在查询期间驻留在内存中。OpenSearch Service 会将实例内存的一半分配给 Java 堆，堆的最大容量上限为 32 GiB。默认情况下，k-NN 插件最多可以使用剩余内存一半的 50% 来存放向量图。例如，一个内存为 32 GiB 的实例类型，会将 16 GiB 分配给 Java 堆，并留出 16 GiB 在堆外，这可容纳 8 GiB 的 k-NN 图（`32 * 0.5 * 0.5`）。如果图内存用量超出该预算，搜索性能就会下降。

要监控这一边界，请同时观察每个数据节点上的 `KNNGraphMemoryUsage` CloudWatch 指标、`knn.memory.circuit_breaker.limit` 统计信息以及可用的实例内存。OpenSearch 通过 `_cluster/settings` API 暴露 k-NN 调优设置，但在托管的 OpenSearch Service 上，您无法修改 `knn.memory.circuit_breaker.enabled` 或 `knn.circuit_breaker.triggered`。对于在 OpenSearch 2.x 或更高版本上创建的 k-NN 索引，若域运行的是 2.17 或更高版本，您还可以将其迁移到 UltraWarm 或冷存储，以降低不太活跃向量的热存储成本。温（warm）k-NN 索引会阻止清除缓存和预热 API 的使用；首次查询时，OpenSearch 会从 Amazon S3 将图文件下载到内存中，并在 TTL 到期后自动将其驱逐。

### 配置 k-NN 索引与查询行为

在 Amazon OpenSearch Service 中，k 近邻（k-NN）搜索使用欧几里得距离或余弦相似度，在向量空间中查找最接近的向量。要在索引上启用向量搜索，请在索引设置中将 `index.knn` 设为 `true`，并定义一个或多个字段，其数据类型为 `knn_vector`，且必须指定 `dimension` 参数。每个 `knn_vector` 字段支持最多 10,000 个与所配置维度相匹配的浮点数列表，您可以使用 `_bulk` API 加载向量。

查询结构会直接影响结果数量和集群的工作量。在 `_search` 请求中，`knn` 查询子句指定目标 `vector` 和 `k`，`k` 决定要查找多少个最近邻，最大值为 10,000。但是，您还必须在搜索请求中设置顶层的 `size` 选项。如果省略 `size`，OpenSearch 会为每个分片和每个段分别返回 `k` 条结果，而不是为整个查询返回 `k` 条结果，从而使负载体积和后续处理量膨胀。

过滤与批处理也会改变查询在高负载下的表现：

- **后过滤可能减少结果数量。** 当您将 `knn` 查询与 `post_filter` 子句结合使用时，OpenSearch 会先检索 `k` 个最近邻，再应用过滤器，因此响应返回的文档数可能少于 `k`。
- **批量搜索可减少请求开销。** 在处理高查询量时，`_msearch` API 可以在一次 HTTP 调用中接受多个 JSON 搜索请求，并允许为每个子请求指定 `search_type`（例如 `dfs_query_then_fetch`）等选项，同时保持性能。

### 选择知识库检索操作

Amazon Bedrock 知识库提供四种用于查询企业数据的 API 操作，每种操作适用于不同的控制粒度和延迟预算：

- **`Retrieve`** 以数组形式返回您数据中最相关的源片段或图像。由于它将检索与 `InvokeModel` 解耦，您可以在构建最终的 FM 提示词之前，在应用中检查、过滤、转换或重排序这些片段。
- **`RetrieveAndGenerate`** 在一次托管调用中将 `Retrieve` 与 `InvokeModel` 结合起来，返回带有指向具体源片段引用的自然语言回答。如果数据源包含视觉元素，模型可以融入这些图像中的信息，并附上来源归因。
- **`GenerateQuery`** 将用户的自然语言问题转换为适用于结构化数据存储的查询。
- **`AgenticRetrieveStream`** 使用 FM 将复杂查询分解为子查询，从知识库中迭代检索信息，评估证据是否充分，并在输出去重后的源片段的同时流式返回用于可观测性的跟踪事件。

对于简单的单轮查询，`RetrieveAndGenerate` 可以最大限度地减少应用的粘合代码。当您需要自定义提示词组装、严格的令牌预算或与外部工具集成时，直接调用 `Retrieve` 可让您控制有多少片段进入生成模型。对于多跳问题（单次向量搜索会遗漏一半答案），`AgenticRetrieveStream` 以额外的编排延迟和模型调用为代价，换取更高的检索完整性以及内置的跟踪可见性。

### 平衡检索数量、上下文大小与重排序

向 FM 提示词中发送更多检索片段，会增加输入令牌消耗和生成延迟；但若过度削减 `k`，则可能遗漏回答问题的那一段。对于文本数据，重排序可以化解这一矛盾。Amazon Bedrock 中的重排序模型会计算用户查询与候选文档列表之间的相关性分数，然后根据这些计算出的信号对列表重新排序。

通过在生成之前对候选内容进行过滤和重新排序，重排序模型使您能够检索数量更少、相关性更高的结果，放入生成模型的 FM 提示词中。向生成模型提供更小、更干净的段落集合，既能降低生成成本和生成延迟，又能提高回答的切题程度和准确性。在评估重排序模型时，请牢记三项运营约束：

- **仅限文本数据。** Amazon Bedrock 重排序仅支持文本数据，因此图像片段必须另行处理。
- **直接 API 与知识库集成。** 您可以直接调用 `Rerank` 操作，传入重排序模型、用户查询和文档列表；也可以在 `Retrieve` 或 `RetrieveAndGenerate` 中（或在控制台测试中）挂载重排序模型，以覆盖知识库默认的排序结果。
- **增加的重排序成本与步骤。** 重排序模型会按 Amazon Bedrock 定价产生其自身的调用费用，并为检索流水线增加一个打分步骤；因此，只有当生成令牌和错误回答的减少量超过重排序费用时，重排序才划算。

| 方案 | 主要优势 | 延迟与成本权衡 | 最适合的场景 |
|---|---|---|---|
| OpenSearch `knn` 并显式指定 `size` | 限制跨分片返回的命中总数 | 避免按分片和按段的结果膨胀 | 直接的 OpenSearch 向量查询 |
| OpenSearch `_msearch` | 在一次调用中批量处理多个 k-NN 查询 | 减少每次请求的网络开销 | 高吞吐量的并发搜索 |
| 知识库 `Retrieve`（无重排序） | 编排开销最低 | 若 `k` 保持较大，生成令牌会更多 | 对延迟敏感的简单查询 |
| 带重排序模型的 `Retrieve` 或 `RetrieveAndGenerate` | 按查询相关性对文本片段重新排序 | 增加重排序成本，减少生成令牌 | 需要紧凑上下文的模糊查询 |
| `AgenticRetrieveStream` | 迭代地分解复杂查询 | 多次 FM 与检索步骤 | 需要跟踪事件的多部分问题 |

## 实践运作方式

工程团队首先检查每个 OpenSearch 数据节点上的 `KNNGraphMemoryUsage`，以确认图内存保持在 50% 的非堆内存预算之内（在 `32 GiB` 节点上为 `8 GiB`）。接着，他们审核自定义检索层所使用的 OpenSearch 搜索请求。此前，开发人员省略了 `size` 并传入了 `post_filter`，这导致多分片索引之间的结果数量不一致。以下是修正后的 OpenSearch k-NN 搜索负载：

```json
{
  "size": 5,
  "query": {
    "knn": {
      "embedding_vector": {
        "vector": [0.12, -0.04, 0.31, 0.08],
        "k": 20
      }
    }
  },
  "post_filter": {
    "range": {
      "doc_year": {
        "gte": 2024,
        "lte": 2026
      }
    }
  }
}
```

在此配置中，`k` 设为 `20`，以便在 `post_filter` 将结果缩小至 2024 至 2026 年发布的文档之前，为查询提供足够的候选近邻；而 `"size": 5` 则确保集群在所有分片和段中最多返回五条命中结果，而不是每个分片返回 `20` 条。

对于其知识库流水线，团队从将 15 个原始片段直接发送给生成 FM，改为在 `Retrieve` 中挂载重排序模型（标准问答路线则使用 `RetrieveAndGenerate`）。由于重排序模型会将文本片段与用户查询进行打分，并覆盖默认的排序结果，应用只需将得分最高的少数段落传入生成提示词。对于跨越多份文档的复杂分析型查询，团队会将请求路由至 `AgenticRetrieveStream`，使 FM 将问题分解为子查询，并返回带有跟踪事件的去重片段。最后，他们针对 OpenSearch 域重新运行具有代表性的负载测试，以确认 `KNNGraphMemoryUsage` 保持稳定，并且端到端响应延迟有所降低。

:::predict OpenSearch 向量搜索返回的段落远多于预期，因为请求设置了 `k`，却省略了顶层 `size`；随后生成器提示变长，延迟也上升。团队应先更改什么？
设置明确的顶层 `size`，以限制返回结果总数；然后使用有代表性的查询调整 `k`，并检查 `post_filter` 是否减少了最终结果数量。这样可以区分候选项检索与发送到下游的段落数量。
:::

:::warning 常见误区
- **在 OpenSearch `knn` 查询中省略 `size`。** 若没有 `size`，OpenSearch 会按分片和按段各返回 `k` 条结果，而不是总计 `k` 条，这会淹没下游提示词并浪费网络带宽。
- **超出 k-NN 图内存预算。** 若让 `KNNGraphMemoryUsage` 超过非堆内存的 50%，会引发内存压力并降低搜索延迟；应将其与 `knn.memory.circuit_breaker.limit` 进行对比监控。
- **在存在 `post_filter` 时期望获得 `k` 条结果。** 由于 `post_filter` 在最近邻选择之后运行，严格的元数据条件可能会使返回列表少于 `k` 条。
- **将非文本片段发送给重排序模型。** Amazon Bedrock 重排序模型仅适用于文本数据；包含图像片段的多模态知识库无法依靠重排序来处理图像。
- **在初始 OpenSearch 容量规划之后跳过负载测试。** 存储估算只是基线；若不以具有代表性的查询并发进行测试，分片和内存瓶颈会一直隐藏到生产环境中才暴露出来。
:::

:::exam-lens 考试重点
- 掌握 OpenSearch Service 的 k-NN 内存划分：实例内存的一半分配给 Java 堆（最大 32 GiB），而默认情况下 k-NN 可使用剩余一半内存的 50%。
- 记住为什么 OpenSearch `knn` 查询中同时需要 `k` 和 `size`，`post_filter` 如何减少命中数量，以及何时对高查询量场景使用 `_msearch`。
- 区分 Amazon Bedrock 知识库中的 `Retrieve`、`RetrieveAndGenerate`、`GenerateQuery` 和 `AgenticRetrieveStream`。
- 理解何时添加 Bedrock 重排序模型可以在增加一次重排序调用的同时，降低整体 FM 成本和延迟，并注意其仅限文本的约束。
:::

## 总结

- OpenSearch 域的初始容量规划会估算存储、分片和实例类型，随后通过具有代表性的工作负载测试和 CloudWatch 监控加以验证。
- OpenSearch 中的 k-NN 搜索要求启用 `index.knn`、为 `knn_vector` 字段指定 `dimension`、在 `k` 之外显式设置 `size`，并要将 `KNNGraphMemoryUsage` 与 `knn.memory.circuit_breaker.limit` 进行对照跟踪。
- Amazon Bedrock 知识库中，`Retrieve` 适用于自定义流水线，`RetrieveAndGenerate` 适用于带引用的托管 RAG，`GenerateQuery` 适用于结构化存储，而 `AgenticRetrieveStream` 则适用于迭代式分解。
- Amazon Bedrock 中的重排序模型通过 `Rerank`、`Retrieve` 或 `RetrieveAndGenerate` 按查询相关性对文本片段重新排序，从而让您向 FM 传入更少的片段，以降低生成成本和延迟。
