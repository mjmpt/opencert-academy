---
id: aip-l-1.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.4
lang: zh-hans
title: Amazon Bedrock Knowledge Bases 检索所用的向量存储
summary: 为 Amazon Bedrock Knowledge Bases 选择并配置向量、关系型、企业搜索和图后端。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - Managed Knowledge Base
  - Agentic Retrieval
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-it-works.html
  title: How Amazon Bedrock knowledge bases work
  checked: 2026-12-06
  expect:
  - Vector embeddings
  - floating-point vectors
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn_vector
  - KNNGraphMemoryUsage
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Using Aurora PostgreSQL as a Knowledge Base for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - bedrock_integration
  - vector_cosine_ops
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - structured data stores
  - GenerateQuery
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - re-ingesting data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-graphs.html
  title: Build a knowledge base with Amazon Neptune Analytics graphs
  checked: 2026-12-06
  expect:
  - GraphRAG
  - Amazon Neptune Analytics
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
一次企业架构评审涵盖了一个面向全公司的新问答助手。工程团队的数据分布在多处：政策 PDF 存放在 Amazon S3 中，客户指标存放在关系型数据仓库中，已有一个 Amazon Aurora PostgreSQL 集群，一套成熟的 Amazon Kendra 搜索部署，以及数千份充满交叉引用服务名称和根本原因的事件复盘报告。您不应强迫每个数据集都放入同一个通用向量索引，而需要为 Amazon Bedrock Knowledge Bases 选择合适的架构，并干净地配置每个后端。
:::

## 核心知识

### 托管式与客户自管式知识库，以及向量基础

Amazon Bedrock Knowledge Bases 实现了检索增强生成（RAG），无需团队自行构建定制的摄取和检索编排。在摄取阶段，非结构化文件会被转换为文本、切分为块、转换为**向量嵌入**，并在保留源映射的同时写入向量索引。当嵌入模型和向量存储都支持二进制向量时，嵌入可以使用**浮点向量**（`float32`，每个维度 32 位）以获得更高精度，或使用**二进制向量**（每个维度 1 位）以降低存储成本。在运行时，用户查询使用同一模型进行嵌入，与已存储的向量进行比较，并可选择附带引用注入提示词中。

Bedrock 提供两种部署模式：

- **Amazon Bedrock 托管式知识库。** AWS 负责摄取、索引、存储自动扩缩和检索基础设施。它提供仅限托管模式的功能：针对 Amazon S3、SharePoint、Confluence、Google Drive、OneDrive 和网络爬虫的内置连接器；在检索时强制执行的文档级访问控制列表（网络爬虫除外）；覆盖 PDF、PPTX、DOCX、视觉内容、音频和视频的智能解析；用于多跳查询分解和迭代充分性检查的代理式检索；以及与 AgentCore Gateway（将知识库暴露为 MCP 工具）和 AgentCore Observability 的原生集成。
- **客户自管式知识库。** 您需要自行配置和管理向量存储（例如 OpenSearch Serverless、Amazon Aurora 或 Amazon Neptune），并直接控制解析、索引和存储设置。在客户自管模式下，第三方 SaaS 连接器、文档级权限以及原生的 AgentCore Gateway 集成均不可用。

### Amazon OpenSearch Service k-NN

在 Amazon OpenSearch Service 上运行托管式或客户自管式 OpenSearch 向量搜索时，k 近邻（`k-NN`）插件使用欧几里得距离或余弦相似度查找最近邻。要在索引上启用 k-NN，请设置 `"index.knn": true`，并声明一个或多个类型为 `knn_vector` 的字段，同时指定必需的 `dimension`（每个列表最多支持 10,000 个浮点数）。

在查询时，传入一个 `knn` 查询，并指定 `vector` 和 `k`（最大为 10,000），同时务必包含顶层的 `size` 参数；若省略 `size`，则每个分片和段返回 `k` 个命中结果，而非总共 `k` 个命中结果。将 `knn` 与 `post_filter` 结合使用时，可能返回少于 `k` 个结果。对于高吞吐量工作负载，可使用 `_msearch` 在一个请求中批量发送多个向量查询。

内存容量规划对 OpenSearch k-NN 性能至关重要。OpenSearch Service 将实例内存的一半分配给 Java 堆（上限为 32 GiB），而 k-NN 默认最多使用剩余内存的 50%。因此，一个 32 GiB 的节点可容纳 8 GiB 的 k-NN 图（`32 * 0.5 * 0.5`）。请监控每个数据节点上的 `KNNGraphMemoryUsage` CloudWatch 指标，并将其与 `knn.memory.circuit_breaker.limit` 进行比较，因为一旦超出可用图内存，延迟就会下降。在运行 2.17 或更高版本的 OpenSearch 域上，您可以将基于 2.x 或更高版本创建的 k-NN 索引迁移到 UltraWarm 或冷存储中；在这种存储中，图会在首次查询时从 S3 加载，并在 TTL 到期后被逐出（在温索引上，清除缓存和预热 API 会被阻止）。

### 使用 pgvector 的 Amazon Aurora PostgreSQL

已经运营关系型数据库的团队，通常会选择 Amazon Aurora PostgreSQL 数据库集群，将向量与事务数据存放在一起。先决条件包括：Aurora PostgreSQL 集群支持 `pgvector` 0.5.0 或更高版本（所有 Aurora PostgreSQL 16+ 版本、15.4+、14.9+ 和 13.12+），在集群上启用 **RDS Data API**，并且数据库凭证存储在 **AWS Secrets Manager** 中。

在 PostgreSQL 内部，安装 `vector` 扩展（`CREATE EXTENSION IF NOT EXISTS vector;`），创建一个专用模式（例如 `bedrock_integration`），并将权限授予专用登录角色（`bedrock_user`）。创建一个表，包含四个必需列和一个可选的第五列：

- `id`（`uuid PRIMARY KEY`）
- `embedding`（`vector(n)`，大小需与您的嵌入模型匹配，例如 Titan v2 使用 `1024`、`512` 或 `256`，Titan v1.2 使用 `1536`，Cohere Embed 使用 `1024`）
- `chunks`（`text`）
- `metadata`（`json`，用于来源归属和摄取）
- `custom_metadata`（`jsonb`，可选，由 Bedrock 根据元数据文件自动填充，无需手动编写转换代码）

添加一个使用 `vector_cosine_ops` 的 HNSW 索引（在 `pgvector` 0.6.0+ 上建议设置 `ef_construction=256`，以支持并行构建索引），一个针对 `to_tsvector('simple', chunks)` 的 GIN 全文索引，以及一个针对 `custom_metadata` 的 GIN 索引。向 Bedrock 提供集群 ARN、Secrets Manager ARN、数据库名称以及带模式限定的表名。

### 结构化数据存储、Kendra GenAI 索引与 Neptune GraphRAG

并非每个企业知识来源都适合放入扁平的向量表：

- **结构化数据存储。** 对于表格型数据库，Bedrock 直接连接，无需将行转换为向量嵌入。在查询时，`Retrieve` 和 `RetrieveAndGenerate` 会把自然语言问题转换为针对该模式的 SQL 查询；或者，您也可以独立调用 `GenerateQuery`，为自定义工作流返回 SQL。
- **Amazon Kendra GenAI 索引。** 已经在 Amazon Kendra 中为内容建立索引的组织，可以直接将 Amazon Kendra GenAI 索引挂载为 Bedrock 知识库，从而在多个 Bedrock 应用中复用现有企业连接器和高精度检索，无需重建索引或重新摄取文档。
- **Amazon Neptune Analytics（GraphRAG）。** 当答案依赖于分布在多个文档中的多跳实体关系时，标准向量搜索会力不从心。Bedrock GraphRAG 将向量搜索与 Amazon Neptune Analytics 图结合：首先通过向量搜索定位相关块，然后通过图遍历拉取跨来源的相连实体和结构元素（例如章节标题）。GraphRAG 目前仅支持 Amazon S3 数据源（默认每个数据源 1,000 个文件，可调至最多 10,000 个，或划分到 S3 文件夹中），在七个受支持的区域中运行，并会在 Neptune Analytics 上禁用自动扩缩和自定义图构建配置，同时使用所选基础模型进行图构建和上下文增强（应避免使用 Claude 3 Haiku 等旧版模型）。如果将分层分块与 GraphRAG 结合使用，搜索会直接返回子块，而不会替换为父块。务必先删除知识库，再删除 Neptune Analytics 图（或将删除策略设置为 `RETAIN`），以防止失败或残留图费用。

## 实践运作方式

为了让现有的 Aurora PostgreSQL 集群适用于 Amazon Bedrock Knowledge Bases，数据库管理员会先使用 RDS 查询编辑器或 `psql` 运行以下 SQL 设置，然后在 Bedrock 中注册集群 ARN 和 Secrets Manager 密钥 ARN：

```sql
CREATE EXTENSION IF NOT EXISTS vector;
SELECT extversion FROM pg_extension WHERE extname = 'vector';

CREATE SCHEMA bedrock_integration;
CREATE ROLE bedrock_user WITH PASSWORD 'ReplaceWithStrongPassword' LOGIN;
GRANT ALL ON SCHEMA bedrock_integration TO bedrock_user;

CREATE TABLE bedrock_integration.bedrock_kb (
  id uuid PRIMARY KEY,
  embedding vector(1024),
  chunks text,
  metadata json,
  custom_metadata jsonb
);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING hnsw (embedding vector_cosine_ops) WITH (ef_construction = 256);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (to_tsvector('simple', chunks));

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (custom_metadata);
```

使用 `vector(1024)` 与 Amazon Titan Text Embeddings V2 的默认维度相匹配，而这三个索引则在同一个 Aurora 集群中分别加速 HNSW 余弦向量搜索、关键词文本匹配以及 JSONB 自定义元数据过滤。

### 比较知识库后端选项

|| 后端选项 | 最适用场景 | 核心机制 | 关键运维要求 |
||---|---|---|---|
|| 托管式知识库 | 借助企业连接器和 ACL 快速交付 | AWS 托管存储、智能解析、代理式检索 | 托管服务限制了对自定义向量基础设施的控制 |
|| OpenSearch Service k-NN | 带过滤器和 `_msearch` 的高规模向量搜索 | 节点内存中的 `knn_vector` 索引和 HNSW 图 | 将 `KNNGraphMemoryUsage` 保持在非堆内存的 50% 以下 |
|| Aurora PostgreSQL（`pgvector`） | 统一采用 PostgreSQL 和 ACID 元数据的团队 | `vector(n)` HNSW `vector_cosine_ops` + GIN 索引 | 需要 `pgvector` 0.5.0+、RDS Data API、Secrets Manager |
|| 结构化数据存储 | 通过自然语言查询的表格型数据库 | 通过 `GenerateQuery` 将自然语言转换为 SQL | 需要数据库模式和查询引擎权限 |
|| Amazon Kendra GenAI 索引 | 复用现有 Kendra 企业搜索投资 | 将 Bedrock 直接连接到现有 Kendra 索引 | 无需重新摄取文档 |
|| Neptune Analytics（GraphRAG） | 跨关联文档的多跳推理 | 向量搜索，随后进行图关系遍历 | 仅限 S3，不支持自动扩缩，须先删除知识库再删除图 |

:::predict 员工搜索找到了当前政策段落，但无权访问受限 HR 文档的用户却能检索到匹配的文本块。语义相关性足以成为返回该内容的依据吗？
不够。检索必须遵守用户授权和已配置的数据边界。修正访问控制和筛选设计，然后分别验证允许访问和受限查询，再依赖 Knowledge Base 的响应。
:::

选择后端时，先考虑访问模式和运维责任归属。Vector store 通过 embeddings 支持语义检索，但应用仍需要适当的文档访问控制、元数据 filters 和更新方案。Relational store 可能适合结构化记录及保留明确关系的查询。当现有搜索能力和已索引内容符合需求时，enterprise search 可能更合适。若实体之间的联系是问题的核心，graph store 可用于表示相互连接的实体和关系。Knowledge Base 配置应根据数据和查询需求确定，而不是出于对某种存储产品的偏好。

使用有代表性的查询集做出决定。纳入需要匹配相近段落、需要结构化约束以及需要跨记录关系的问题。检查检索到的来源是否相关，并确认权限和元数据 filters 会排除请求者不应看到的材料。分别跟踪摄取新鲜度和检索质量：健康的向量 index 仍可能包含过时文档，而当前文档也可能因切分或索引方式不当，导致难以检索到有用段落。记录所选后端的标准和运维负责人。

:::warning 常见误区
- **在 OpenSearch `knn` 查询中省略 `size`。** 如果没有 `size`，OpenSearch 会为每个分片和段返回 `k` 个邻居，而不是总共 `k` 个结果。
- **相对于 OpenSearch 节点内存而言，k-NN 图过大。** 超出非堆内存的一半（在 32 GiB 节点上为 8 GiB）会导致性能下降，或触发 `knn.memory.circuit_breaker.limit`。
- **在 Aurora PostgreSQL 上忘记 RDS Data API 或 `custom_metadata`。** Bedrock 需要 RDS Data API 和 Secrets Manager 凭证；如果省略 `custom_metadata jsonb`，则在摄取之前，您必须为每个元数据属性添加单独的列。
- **在删除 Neptune Analytics 图之前删除其知识库。** 删除知识库并不会移除底层的图，而如果先删除图，除非将数据源删除策略设置为 `RETAIN`，否则删除可能会失败。
- **在将分层分块与 GraphRAG 结合使用时，期望得到父块。** GraphRAG 返回的是具体的子块，而不会用父块替换它们。
:::

:::exam-lens 考试重点
- 区分托管式知识库的功能（第三方连接器、ACL 权限、智能解析、代理式检索、AgentCore Gateway/Observability）与客户自管式向量存储。
- 了解 Aurora PostgreSQL 的先决条件（`pgvector` 0.5.0+、RDS Data API、Secrets Manager、`bedrock_integration.bedrock_kb` 模式、HNSW `vector_cosine_ops` 和 GIN 索引）。
- 了解 OpenSearch k-NN 的容量规划（`KNNGraphMemoryUsage`、Java 堆上限 32 GiB、剩余内存的 50% 用于图），以及查询规则（`k` 与 `size` 的配合、`post_filter` 的行为）。
- 将特殊后端与需求匹配：结构化 SQL 表使用 `GenerateQuery`，复用现有 Kendra 使用 Kendra GenAI 索引，跨文档多跳关系使用 Neptune Analytics GraphRAG。
:::

## 总结

- Amazon Bedrock Knowledge Bases 自动完成 RAG 的摄取和运行时检索，提供完全托管的基础设施或客户自管的向量存储。
- 当图内存保持在节点内存预算之内，且查询同时指定 `k` 和 `size` 时，OpenSearch Service k-NN 可提供可扩展的向量搜索。
- 基于 `pgvector` 0.5.0+、RDS Data API、Secrets Manager 以及 HNSW 加 GIN 索引的 Aurora PostgreSQL，使关系型团队能够在同一数据库中承载向量和元数据工作负载。
- 结构化数据存储（`GenerateQuery`）、Amazon Kendra GenAI 索引和 Amazon Neptune Analytics GraphRAG 分别应对表格型 SQL、既有企业搜索以及多跳实体推理，而无需将所有数据都强制转换为普通向量。
