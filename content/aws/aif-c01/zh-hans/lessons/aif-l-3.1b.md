---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: zh-hans
title: AWS 上的检索增强生成与向量存储
summary: 了解 RAG 如何将基础模型锚定于您自己的文档，Amazon Bedrock Knowledge Bases 如何运行该流水线，以及哪些 AWS 数据库可存储嵌入向量（OpenSearch Service、配备 pgvector 的 Aurora 和 RDS for
  PostgreSQL、Neptune Analytics、S3 Vectors）。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
一家制造企业的现场工程师每天要致电服务台数十次，询问诸如“P-400 型水泵的 M12 螺栓扭矩设置是多少？”之类的问题。答案位于存储在 Amazon S3 中的 9,000 份 PDF 维修手册、技术公告和电子表格中。一个仅使用基础模型的试点聊天机器人给出了看似自信却错误的扭矩值，因为该模型从未见过这些手册。服务总监提交了一个项目工单：“答案必须来源于我们的文档，标明出自哪份文档，并在工程部门发布新公告时保持最新。”
:::

## 核心知识

### 什么是 RAG

**检索增强生成 (RAG)** 将搜索与生成结合起来。当用户提出问题时，系统首先从您自己的数据中**检索**最相关的段落，然后用这些段落**增强**提示词，最后由模型基于这些内容**生成**答案。模型的权重不会改变，其知识在请求时来源于检索到的文本。

RAG 同时解决了三个问题：

- **私有知识**：模型可以根据其从未接受过训练的文档作答。
- **时效性**：更新文档后，下一次回答即可反映最新变化，无需重新训练。
- **可追溯性**：答案可以引用源段落，方便用户核实。

它还能减少幻觉，因为模型被要求仅根据提供的文本作答，尽管这无法完全消除幻觉。

### RAG 流水线

**摄取（提前执行，数据变更时重复）：**

1. 从数据源（例如 S3 存储桶）读取文档。
2. 将文档**解析**为文本（PDF、Word、HTML、表格）。
3. 将文本**分块**为段落。
4. 使用嵌入模型为每个分块创建**嵌入**向量。
5. 将向量、分块文本和元数据存储在**向量存储**中。

**查询（每次请求执行）：**

1. 使用相同的嵌入模型将用户问题转换为嵌入向量。
2. 在向量存储中搜索与问题向量最接近的分块（通常与关键词搜索结合，称为混合搜索）。
3. 可选地按元数据筛选，例如产品型号或文档日期。
4. 将排名靠前的分块放入提示词，并指示模型仅根据这些内容作答。
5. 基础模型 (FM) 生成答案，并附带指向分块的引用。

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** 是一项托管的 RAG 服务。您只需将其指向数据源，选择嵌入模型和向量存储，它便会处理解析、分块、嵌入、存储和检索。应用程序可以调用它仅检索分块，也可以在一次调用中完成检索并生成带引用的答案。分块策略包括固定大小分块、分层分块、语义分块，或者在每个文件本身就是一个段落时选择不分块。业务应用场景包括内部服务台、政策与人力资源助手、客户自助服务以及合同或研究资料搜索。

### AWS 上的向量存储

| 存储 | 简介 | 典型选择原因 |
|---|---|---|
| Amazon OpenSearch Service 和 OpenSearch Serverless | 支持 k-NN 向量搜索和全文搜索的搜索引擎 | 大规模混合关键词和向量搜索；Knowledge Bases 可以为您自动创建索引 |
| Amazon Aurora PostgreSQL | 配备 pgvector 扩展的关系型数据库 | 将向量与关系型数据和 SQL 保存在一起；团队已在运行 PostgreSQL |
| Amazon RDS for PostgreSQL | 同样支持 pgvector 的托管 PostgreSQL | 与 Aurora 思路相同，运行在标准 RDS 上 |
| Amazon Neptune Analytics | 配备向量搜索索引的图分析引擎 | 关系至关重要 (GraphRAG)：零件、组件、供应商 |
| Amazon S3 Vectors | Amazon S3 中的向量存储桶和索引 | 低成本存储大规模向量集，适用于低频查询场景 |

Bedrock Knowledge Bases 还支持部分第三方存储，例如 Pinecone、Redis Enterprise Cloud 和 MongoDB Atlas。

来自 AWS 文档的几个关键事实：存储的向量维度必须与嵌入模型匹配（例如某些文本嵌入模型为 1,024 维）；一个 Neptune Analytics 图只能有一个向量索引，且必须在创建图时一并创建；S3 Vectors 面向查询并不频繁的低成本存储场景。

### RAG 与微调的比较

| 问题 | RAG | 微调 |
|---|---|---|
| 模型本身是否改变？ | 否 | 是，权重会更新 |
| 知识更新方式 | 重新同步文档 | 重新训练 |
| 来源引用 | 原生支持 | 不支持 |
| 主要成本 | 嵌入、向量存储、更长的提示词 | 训练作业、模型存储、托管 |
| 最适用于 | 经常变化的事实、私有文档 | 风格、格式、任务行为 |

## 实践运作方式

云团队使用 Bedrock Knowledge Bases 构建了维修手册助手。

```text
知识库：field-service-kb（变更 CHG-6120）

数据源     s3://svc-manuals-prod/（PDF 手册、公告和规格表）
元数据文件  每份文档一个：product_model、doc_type、published_date
解析         使用基础模型解析器处理规格表中的表格
分块         分层结构（父级章节包含较小的子块）
嵌入         文本嵌入模型，1,024 维
向量存储     OpenSearch Serverless 向量集合（快速创建）
同步         每晚执行；工程部门发布公告时也按需同步
检索         混合搜索，取前 6 个文本块，并按用户选择的 product_model 筛选
生成         FM 指令：只能依据来源作答，并引用文档和页码，
                如果来源中没有答案，就说“手册中未找到相关内容”
访问         为应用配置 IAM 角色；S3 存储桶保持私有；使用 KMS 加密
```

### 示例请求

```text
问题：M12 螺栓在泵 P-400 上应采用什么扭矩？
筛选：   product_model = P-400
检索结果：P-400 Service Manual rev 7，第 5.3 节（表 5-2）
           公告 SB-2026-14（表 5-2 对序列号 >= 40000 的设备不再适用）
回答：   序列号低于 40000 时，使用以下手册表 5-2 中的值：
          P-400 Service Manual rev 7。序列号为 40000 或更高时，使用公告 SB-2026-14
          中的更新值。这台泵的序列号是多少？
来源：  [manual rev 7 p.88] [SB-2026-14 p.1]
```

模型同时找到了维修手册和更新后的技术公告，并且询问水泵序列号而非盲目猜测。这正是总监期望的行为。

### 选择向量存储

团队选择了 OpenSearch Serverless，因为混合搜索有助于匹配类似“M12”这样的零件编号（仅靠嵌入向量可能无法准确匹配），并且 Knowledge Bases 可以自动创建向量索引。可靠性团队随后希望查询“哪些水泵与故障型号共用同一密封件？”。针对这类关系查询，他们计划在 Neptune Analytics 上构建第二个知识库。

:::predict 当手册与较新的公告对 P-400 的说明相冲突时，服务台应依据哪项证据？
检索到的段落标明了产品型号、手册修订版、公告标识符，以及公告适用的序列号范围。在给出扭矩值前，先询问泵的序列号。如果低于 40000，则引用手册表格；如果为 40000 或更高，则引用公告。如果检索结果缺少任一来源，或无法确定适用范围，应说明现有段落无法证实该答案，并将工单转交核查来源。此判断依据检索到的元数据和文本，而不是模型的一般记忆。只有当引用支持所述数值且适用于这一确切设备型号时，引用才有用。现场作业人员还应在依赖该资料前，通过知识库同步记录确认文件仍为最新版本。
:::

:::warning 常见误区
- **期望 RAG 改变模型本身。** RAG 在请求时添加上下文，模型权重保持不变。
- **嵌入维度不匹配。** 向量索引维度必须与嵌入模型一致，否则摄取会失败。
- **分块过大或过小。** 过大的分块会稀释相关性并消耗更多 token；过小的分块会丢失上下文。请测试并调整分块策略。
- **缺少“我不知道”指令。** 如果没有此类指令，当检索未找到结果时，模型可能会自行猜测填补空白。
- **忽略访问控制。** 知识库可能会暴露其索引的所有文档。请仅索引用户有权查看的内容，或通过元数据加以筛选。
:::

:::exam-lens 考试重点
- 定义 RAG，并解释它如何将答案锚定于企业数据。
- 描述 Amazon Bedrock Knowledge Bases 及其业务用途。
- 识别 AWS 向量存储：OpenSearch Service、Aurora 和 RDS for PostgreSQL (pgvector)、Neptune Analytics 以及 Knowledge Bases 支持的其他存储。
- 在时效性、引用和成本方面比较 RAG 与微调。
:::

## 总结

- RAG 检索相关段落并将其添加到提示词中，模型据此作答。
- 摄取阶段解析、分块、嵌入并存储文档；查询阶段将问题转换为嵌入向量并进行相似度搜索。
- Bedrock Knowledge Bases 托管整个 RAG 流水线并返回引用来源。
- OpenSearch、配备 pgvector 的 Aurora 或 RDS、Neptune Analytics 以及 S3 Vectors 均可用于存储嵌入向量。
- 针对不断变化或私有的知识使用 RAG，针对行为调整使用微调。
