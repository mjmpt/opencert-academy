---
id: aip-l-2.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: zh-hans
title: 连接企业数据源与 CloudFormation 部署
summary: 将 Amazon Bedrock 知识库建立在非结构化文档、结构化 SQL 存储和 Amazon Kendra GenAI 索引之上，并使用 AWS CloudFormation 部署资源。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
  title: Turning data into a knowledge base
  checked: 2026-12-06
  expect:
  - Amazon Redshift query engine
  - Amazon S3 Vectors
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - GenerateQuery API operation
  - structured data store
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - Amazon Bedrock Managed Knowledge Base
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - multiple AWS accounts and Regions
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
一个零售分析团队正在推出一款企业助手，它必须能够回答来自 SharePoint 和 Amazon S3 中 PDF 与架构图的政策问题，汇总存储在 Amazon Redshift 和 AWS Glue Data Catalog 中的季度收入表，并复用已在 Amazon Kendra 中建立索引的现有企业语料库。管理层还要求，每个知识库和 Bedrock 项目都必须在开发、预发布和生产账户之间一致地部署，且无需手动编辑控制台。您必须设计数据连接架构，并通过 AWS CloudFormation 实现部署自动化。
:::

## 核心知识

### 非结构化数据源、多模态摄取与向量存储

Amazon Bedrock 知识库可连接非结构化数据（文本、Markdown、HTML、PDF，以及包含表格、图表和示意图的多模态文件），支持七种数据源类型：**Amazon S3**、**Confluence**、**自定义**、**Google Drive**、**Microsoft OneDrive**、**Microsoft SharePoint** 和 **Web Crawler**。

在**摄取**过程中，Bedrock 会解析每个文件，将内容切分为按令牌定义的块，将文本和视觉元素转换为向量嵌入（在为图像与文本一起建立索引时，可使用 Amazon Titan Multimodal Embeddings G1 或 Cohere Embed v3 等多模态嵌入模型），然后将这些向量写入向量存储。支持的向量存储包括：

- **OpenSearch Serverless** 和 **Amazon OpenSearch Service 托管集群**
- **Amazon Neptune** 和 **Amazon Aurora（RDS）**
- **Pinecone**、**Redis Enterprise Cloud** 和 **MongoDB Atlas**
- **Amazon S3 Vectors**

当文档发生变化时，同步数据源即可摄取新增、修改和删除的内容；或者在受支持的数据源上使用直接摄取和直接删除，无需运行完整同步即可应用更新。（课程 `aip-l-1.4` 和课程 `aip-l-1.4b` 详细讲解了向量存储的取舍、元数据过滤以及增量同步机制。）

### 结构化数据存储与自然语言转 SQL

具有预定义架构的表格数据无需切分或转换为向量嵌入。相反，Amazon Bedrock 知识库通过 **Amazon Redshift 查询引擎**直接连接到 **Amazon Redshift** 或 **AWS Glue Data Catalog（AWS Lake Formation）**。

在查询时，Bedrock 会分析查询模式、查询历史和架构元数据，将自然语言问题转换为 SQL 查询，检索相关行，并生成有依据的答案。在查询之前，您必须配置查询引擎、设置所需的权限，并将**结构化数据存储**与知识库同步。

Bedrock 为结构化数据存储提供三种运行时操作：

- **`Retrieve`。** 在内部将自然语言提示词转换为 SQL，并返回检索到的表格摘录。
- **`RetrieveAndGenerate`。** 将提示词转换为 SQL，检索匹配的记录，并生成自然语言回复。
- **`GenerateQuery` API 操作。** 独立地将自然语言翻译为 SQL，而不执行检索，使您的工作流能够在下游系统中检查、审计或运行生成的 SQL。

当用户提示词中明确指出特定的列和排序意图时，查询的精确度会显著提高（例如，指明 `"Total Purchased Amount To Date"` 并说明要求 `"highest"`，而不是使用含糊的表述）。

### Amazon Kendra GenAI 索引集成

已经运营 **Amazon Kendra GenAI 索引** 的组织，可以将其直接作为 Amazon Bedrock 中的知识库数据源进行关联。这使多个 Bedrock 应用程序能够共享现有的企业索引内容，而无需重建索引或重新摄取文档，将 Kendra 的高精度检索与 Bedrock 的生成式编排和工具相结合。不过，对于希望获得优化的检索精度并采用完全托管体验的新部署，AWS 明确建议改用 **Amazon Bedrock Managed Knowledge Base**。

### 借助 AWS CloudFormation 实现可重复部署

为避免各环境之间出现配置漂移，请使用声明式的 AWS CloudFormation 模板对生成式 AI 技术栈进行建模，并在**多个 AWS 账户和区域**中预置相同的资源。Amazon Bedrock 将资源类型组织在两个 **CloudFormation 命名空间**下：

- **`AWS::Bedrock`。** 控制平面资源，包括 Amazon Bedrock 代理、知识库、流、护栏和提示词。
- **`AWS::BedrockMantle`。** 在 `bedrock-mantle` 推理端点上运行的项目。

使用 CloudFormation 模板可以与 API Gateway 资源和数据存储等其他 AWS 基础设施一起实现可重复的发布。

## 实践运作方式

对于零售助手的结构化分析存储，工程团队基于 `bedrock-agent-runtime` 构建了一个轻量的 Python `boto3` 分发器，它可在三种模式之间进行选择：直接返回答案（`retrieve_and_generate`）、获取原始表格摘录（`retrieve`），或生成独立的 SQL（`generate_query`），以供下游治理审核：

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")


def dispatch_structured_query(mode: str, payload: dict) -> dict:
    operations = {
        "sql_only": client.generate_query,
        "retrieve_only": client.retrieve,
        "answer": client.retrieve_and_generate,
    }
    if mode not in operations:
        raise ValueError(f"Unsupported mode: {mode}")
    return operations[mode](**payload)


if __name__ == "__main__":
    print("Dispatcher initialized for:", client.meta.endpoint_url)
```

针对零售企业场景，团队实施了一套由三部分组成的数据与部署方案：

1. **非结构化手册与示意图：** 将 SharePoint 和 Amazon S3 数据源连接到由 Amazon S3 Vectors 或 OpenSearch Serverless 支持的知识库，使用多模态嵌入模型，使示意图和文本都可以被搜索，并在数据更新时运行增量摄取或直接摄取。
2. **季度收入表：** 通过 Amazon Redshift 查询引擎，将 Amazon Redshift 和 AWS Glue Data Catalog（通过 AWS Lake Formation 进行治理）连接为结构化数据存储；当分析师希望在执行前审查生成的 SQL 时使用 `GenerateQuery`，而对于对话式摘要则使用 `RetrieveAndGenerate`。
3. **现有企业语料库与部署：** 连接现有的 Amazon Kendra GenAI 索引以立即复用（同时针对新语料库以 Amazon Bedrock Managed Knowledge Base 为目标），并将所有 Bedrock 资源编码到 `AWS::Bedrock` 和 `AWS::BedrockMantle` CloudFormation 模板中，以实现可重复的多账户发布。

### 企业数据源选项对比

|| 数据类别 | 支持的数据源 | 处理机制 | 主要运行时 API |
||---|---|---|---|---|
|| 非结构化与多模态数据 | S3、SharePoint、OneDrive、Google Drive、Confluence、Web Crawler、自定义 | 解析、切分，并嵌入到向量存储（如 OpenSearch Serverless 或 Amazon S3 Vectors） | `Retrieve`、`RetrieveAndGenerate` |
|| 结构化表格数据 | Amazon Redshift、AWS Glue Data Catalog（AWS Lake Formation） | 通过 Amazon Redshift 查询引擎，利用架构元数据和查询历史将其转换为 SQL | `Retrieve`、`RetrieveAndGenerate`、`GenerateQuery` |
|| 现有 Kendra 语料库 | Amazon Kendra GenAI 索引 | 复用现有的 Kendra 索引，无需重新摄取文档 | `Retrieve`、`RetrieveAndGenerate` |

:::predict 人力资源团队需要查询 S3 中的策略文件，而财务团队需要查询已编入目录并支持 SQL 访问的受管表格数据。是否应将两个数据集都复制到向量存储？
不应如此。对非结构化策略文档使用适合的 Knowledge Base 检索路径；对财务查询使用结构化数据集成，通过 Redshift 查询引擎将自然语言转换为 SQL。确认每个数据源都已获授权，并确保答案路径适合其数据形态。如果现有 Kendra GenAI 索引已满足所需应用的要求，也可以复用该索引。
:::

:::warning 常见误区
- **将结构化的 Redshift 表转换为向量块。** 结构化存储通过 Amazon Redshift 查询引擎直接查询表，无需向量嵌入；将表格行向量化会丧失关系型过滤和聚合的精确性。
- **当工作流需要 SQL 语句本身时，却选择 `RetrieveAndGenerate`。** 当下游流程需要在 Bedrock 之外检查、记录或执行 SQL 时，请使用独立的 `GenerateQuery` API 操作。
- **仅为一个新的 Bedrock 应用而构建新的 Kendra GenAI 索引。** 复用现有的 Kendra GenAI 索引可以避免重新摄取，但 AWS 建议新的从零开始的构建使用 Amazon Bedrock Managed Knowledge Base。
- **混淆 `AWS::Bedrock` 与 `AWS::BedrockMantle` CloudFormation 命名空间。** 控制平面的代理、知识库、流、护栏和提示词位于 `AWS::Bedrock` 下，而 `bedrock-mantle` 项目则位于 `AWS::BedrockMantle` 下。
- **在可以使用直接摄取时，仍对 S3 的小幅更新运行完整同步。** 在受支持的数据源上使用直接摄取和直接删除，可以避免缓慢的全语料库重新索引。
:::

:::exam-lens 考试重点
- 了解七种非结构化数据源和八种向量存储选项（包括 Amazon S3 Vectors、OpenSearch Serverless、Aurora RDS 和 Neptune），以及多模态嵌入支持。
- 了解结构化数据存储的集成方式：通过 Amazon Redshift 查询引擎连接 Amazon Redshift 和 AWS Glue Data Catalog（AWS Lake Formation），无需向量嵌入，并理解 `GenerateQuery` 与 `Retrieve`、`RetrieveAndGenerate` 之间的作用差异。
- 了解何时复用 Amazon Kendra GenAI 索引，何时采用 Amazon Bedrock Managed Knowledge Base。
- 了解两个 CloudFormation 命名空间（用于控制平面资源的 `AWS::Bedrock`，以及用于 `bedrock-mantle` 项目的 `AWS::BedrockMantle`），以实现可重复的多账户和多区域部署。
:::

## 总结

- Amazon Bedrock 知识库会从 Amazon S3、SharePoint、Confluence 和 Web Crawler 等数据源摄取非结构化和多模态文档，并将其存入包括 OpenSearch Serverless 和 Amazon S3 Vectors 在内的向量存储。
- 结构化数据存储（Amazon Redshift 和 AWS Glue Data Catalog）通过 Amazon Redshift 查询引擎将自然语言查询转换为 SQL，且无需创建向量嵌入。
- `GenerateQuery` API 独立于检索生成 SQL 查询，而 `Retrieve` 和 `RetrieveAndGenerate` 则分别执行检索或端到端的答案生成。
- 现有的 Amazon Kendra GenAI 索引无需重新摄取即可支持 Bedrock 应用，但新项目建议使用 Amazon Bedrock Managed Knowledge Base。
- 使用 `AWS::Bedrock` 和 `AWS::BedrockMantle` 的 AWS CloudFormation 模板可以在不同账户和区域之间标准化 Bedrock 部署。
