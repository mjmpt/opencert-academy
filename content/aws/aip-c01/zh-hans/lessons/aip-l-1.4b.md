---
id: aip-l-1.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.4
lang: zh-hans
title: 元数据框架与保持知识库内容最新
summary: 准备文档和 CSV 元数据，管理 S3 对象元数据，同步数据源，并借助 AWS Lambda 自定义摄取流程。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/annotations-overview.html
  title: "Annotating your objects"
  checked: 2026-12-27
  expect: ["1 MiB", "1,000 annotations"]
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-metadata.html
  title: Include metadata in a data source to improve knowledge base query
  checked: 2026-12-06
  expect:
  - RECORD_BASED_STRUCTURE_METADATA
  - fieldsToInclude
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingMetadata.html
  title: Working with object metadata
  checked: 2026-12-06
  expect:
  - user-defined metadata
  - S3 Metadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
  title: Turning data into a knowledge base
  checked: 2026-12-06
  expect:
  - direct ingestion
  - vector store
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-custom-transformation.html
  title: Use a custom transformation Lambda function to define how your data is ingested
  checked: 2026-12-06
  expect:
  - customTransformationConfiguration
  - chunk-level metadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build.html
  title: Build a knowledge base with vector stores
  checked: 2026-12-06
  expect:
  - Sync your data
  - resync the changes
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
一家房地产门户在 Amazon S3 中存储的数千个房源列表 CSV 导出文件和社区 PDF 指南之上，运行着一个 Amazon Bedrock 知识库。代理人反馈，价格查询会返回前几个月已售出的房源，并且无法按城市筛选房源。与此同时，工程团队注意到，每当只有几十个文件发生变化时，完整的摄取同步就耗时过长；而定制的 PDF 章节也缺少用于筛选的章节级标签。您需要为对象和文档元数据建立结构，简化更新流程，并在摄取过程中注入块级属性。
:::

## 核心知识

### S3 对象元数据与 S3 Metadata 表

在文档到达知识库之前，Amazon S3 除了提供系统定义的属性（`Last-Modified`、`ETag`、`x-amz-version-id` 以及加密标头）之外，还提供三种自定义对象元数据机制：

- **用户定义的元数据。** 在 `PUT` 或 `POST` 上传时，使用 `x-amz-meta-` 前缀附加的键值对。键会以小写形式存储；用户定义的元数据在 8 KB 的 PUT 请求标头中限制为 2 KB；上传后若要修改值，必须复制对象。使用 `HeadObject` 可在不下载对象正文的情况下读取元数据。
- **对象标签。** 每个对象最多 10 个可变键值对，用于组织文件，并驱动 IAM 策略、存储桶策略、S3 生命周期规则和成本分配报告。
- **注释。** 每个对象版本最多可附加 1,000 条注释。每条注释是命名的 UTF-8 文本载荷，最大 1 MiB（例如分类结果或 AI 生成的摘要），可在上传后附加、列出或删除，而无需修改底层对象。

要在大型存储桶中清点和查询元数据，**S3 Metadata** 会自动将系统定义的元数据、自定义元数据（标签、用户定义的标头）以及对象更新/删除事件元数据捕获到 S3 表存储桶中的只读、托管 Apache Iceberg 元数据表中，并可通过 Amazon Athena、Amazon Redshift 和 AWS Quick 进行查询。要查询注释，请单独启用注释表。

### 用于 CSV 和非结构化文档的知识库元数据文件

在 Amazon Bedrock 知识库内部，元数据属性可以缩小搜索范围并提高查询精度。知识库支持四种元数据数据类型（`STRING`、`NUMBER`、`BOOLEAN`、`STRING_LIST`），并使用 Amazon S3 中的两种文件模式：

- **边车 `.metadata.json` 文件。** 对于 Amazon S3 数据源中的任何非结构化文档，配套的 `.metadata.json` 文件可以使用全部受支持的数据类型附加属性，并支持 `includeForEmbedding` 选项。
- **CSV 元数据配置（`fileName.csv.metadata.json`）。** 您无需将表格导出拆分为数千个独立的文本文件和元数据文件，而是上传一个符合 RFC4180 标准、采用 UTF-8 编码的 CSV（第 1 行为标题，空行会被忽略），并同时上传一个 `fileName.csv.metadata.json` 文件。在 `documentStructureConfiguration` 中，将 `type` 设置为 `RECORD_BASED_STRUCTURE_METADATA`，并定义 `recordBasedStructureMetadata`：`contentFields` 用于指定要分块和嵌入的单个列（每个 CSV 的知识库仅支持一个内容列），而 `metadataFieldsSpecification` 则通过 `fieldsToInclude` 或 `fieldsToExclude` 选择列。

配置 CSV 元数据时，请注意三条规则。第一，如果同时省略 `fieldsToInclude` 和 `fieldsToExclude`，则所有非内容列都会成为元数据；如果同一个 `fieldName` 同时出现在两个列表中，Amazon Bedrock 会抛出验证异常。第二，文档级别的 `metadataAttributes` 会静态地应用于 CSV 中的每一行。第三，从 CSV 列中提取的所有元数据值都以 `STRING` 形式存储，而非 `NUMBER` 或 `BOOLEAN`。

### 数据源同步与直接摄取

Bedrock 知识库支持的非结构化数据源包括 Amazon S3、Confluence、Custom、Google Drive、Microsoft OneDrive、Microsoft SharePoint 和网络爬虫，写入的向量存储包括 OpenSearch Serverless、Amazon OpenSearch Service 托管集群、Amazon Neptune、Amazon Aurora（RDS）、Pinecone、Redis Enterprise Cloud、MongoDB Atlas 以及 Amazon S3 Vectors。（相比之下，Amazon Redshift 和配合 AWS Lake Formation 的 AWS Glue Data Catalog 等结构化数据存储会将查询转换为 SQL，而不会对行进行向量化。）

连接数据源之后，运行同步即可执行摄取：解析、分块、嵌入，并将向量写入存储。每当数据源中的文件被添加、修改或删除时，您都必须**重新同步这些变更**，以便更新或移除过时的向量。不过，对于受支持的数据源，Bedrock 支持**直接摄取或删除文件**，因此无需在每次单个文档变化时修改上游存储桶并运行完整同步。

### 自定义转换 Lambda 函数

当原生解析器或文件级别的 `.metadata.json` 文件不足以满足需求时，您可以通过 `vectorIngestionConfiguration.customTransformationConfiguration` 将 AWS Lambda 函数注入摄取过程。您需指定一个 `intermediateStorage` Amazon S3 位置（可选择使用 AWS KMS 密钥加密），以及一个 `transformationLambdaConfiguration.lambdaArn`，并将 `stepToApply` 设置为 `POST_CHUNKING`。

支持两种架构模式：

- **自定义分块。** 在知识库中选择 `no chunking` 策略，使 Bedrock 将解析后的文件写入中间 S3 存储桶（注意，网络连接器提供的是 Markdown 而非 HTML），调用您的 Lambda 按自定义规则切分文本，然后读回分块后的 `contentBatches`。
- **块级元数据增强。** 选择原生分块策略（例如默认分块或固定大小分块），使 Bedrock 在调用 Lambda 之前，先将文档预分块到中间存储桶中。您的函数会在每个 `fileContents` 条目中的 `contentMetadata` 下添加每个块的属性。当块级元数据的键与文件级的 `fileMetadata` 发生冲突时，**块级元数据优先，并覆盖文件级元数据**。

## 实践运作方式

房地产团队将 `properties.csv` 的 CSV 元数据规范与针对社区 PDF 的 `POST_CHUNKING` Lambda 转换配置相结合。以下是 `properties.csv.metadata.json` 文件，它仅嵌入 `description` 列，同时将 `city`、`price` 以及静态的 `source` 属性作为可筛选的元数据公开（排除 `bedrooms`）：

```json
{
  "metadataAttributes": {
    "source": "property_listings_2024"
  },
  "documentStructureConfiguration": {
    "type": "RECORD_BASED_STRUCTURE_METADATA",
    "recordBasedStructureMetadata": {
      "contentFields": [
        {
          "fieldName": "description"
        }
      ],
      "metadataFieldsSpecification": {
        "fieldsToInclude": [
          {
            "fieldName": "city"
          },
          {
            "fieldName": "price"
          }
        ]
      }
    }
  }
}
```

对于社区 PDF 指南，知识库摄取配置会将后处理分块批次路由到自定义 Lambda 函数，该函数读取 `inputFiles`，在 `fileContents` 的 `contentMetadata` 中添加章节标签，并返回 `outputFiles`：

```json
{
  "vectorIngestionConfiguration": {
    "customTransformationConfiguration": {
      "intermediateStorage": {
        "s3Location": {
          "uri": "s3://amzn-s3-demo-bucket/kb-intermediate/"
        }
      },
      "transformations": [
        {
          "transformationFunction": {
            "transformationLambdaConfiguration": {
              "lambdaArn": "arn:aws:lambda:us-east-1:111122223333:function:kb-chunk-metadata"
            }
          },
          "stepToApply": "POST_CHUNKING"
        }
      ]
    },
    "chunkingConfiguration": {
      "chunkingStrategy": "FIXED_SIZE",
      "fixedSizeChunkingConfiguration": {
        "maxTokens": 300,
        "overlapPercentage": 20
      }
    }
  }
}
```

### 比较元数据与摄取自定义机制

|| 机制 | 范围 | 可变性或行为 | 最佳使用场景 |
||---|---|---|---|
|| S3 用户定义元数据（`x-amz-meta-`） | 对象上传标头（最多 2 KB） | 复制对象之前不可变 | 轻量的上传时文件属性 |
|| S3 对象标签和注释 | 最多 10 个标签；1 MiB UTF-8 注释 | 上传后无需复制即可修改 | 访问控制、生命周期、丰富的 AI 输出载荷 |
|| 边车 `.metadata.json` | 单个 S3 文档 | 支持 `STRING`、`NUMBER`、`BOOLEAN`、`STRING_LIST`、`includeForEmbedding` | PDF、HTML 和文本文件的带类型元数据 |
|| `fileName.csv.metadata.json` | 多行 CSV 文件（`RECORD_BASED_STRUCTURE_METADATA`） | 一个 `contentFields` 列；列元数据存储为字符串 | 大型表格列表，无需数千个边车文件 |
|| 自定义转换 Lambda | 经由中间 S3 的 `POST_CHUNKING` 批次 | 自定义分块（`no chunking`）或块级元数据覆盖 | 专门的切分，或每个块的章节级属性 |

:::predict 源文档文件元数据将 department 标记为 Finance，而转换过程将文本块的 department 设为 Legal。元数据 key 冲突时会使用哪个值？
文本块级的值优先，因此检索时该 key 的值为 Legal。修正转换逻辑或使用不同属性，然后在用户依赖筛选结果之前测试其行为。
:::

只有从源数据到检索环节含义一致时，元数据才有用。在生成 sidecar files 或 CSV 元数据之前，先统一字段名、类型和允许值。按地点或文档类别筛选可以缩小检索范围，但错误属性可能会排除有效依据，或纳入不应匹配的材料。使用已知示例测试筛选，并检查纳入和排除的结果。明确源数据变更和 resync 流程的负责人，让用户知道更新后的文档何时可以搜索。

对于 Lambda transformations，应明确输入和输出契约，并确保转换可重复。同一源版本的重试不应产生不同的一组文本块属性。记录诊断失败批次所需的标识符和结果，但不要将敏感文档文本复制到运维日志中。当文本块级元数据使用了文件级也存在的 key 时，已记录的优先规则是采用文本块级的值。如果两者含义不同，应使用不同的 key；如果某个含义本应覆盖另一个，则应有意测试覆盖行为。源数据编辑或删除后，应确认同步或直接文件操作已更新索引表示。

```oca-lab
{
  "id": "aip14b-branch-01",
  "type": "branch",
  "title": "评审运维决策",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "S3 中的文档已更改，但搜索仍返回旧文本块。负责人应检查什么？",
      "choices": [
        {
          "label": "运行所需的 sync 或受支持的直接更新，然后验证索引结果。",
          "verdict": "best",
          "outcome": "源数据变更后会检查索引。",
          "explain": "源数据编辑不会自动更新 vectors。",
          "next": "second"
        },
        {
          "label": "等待检索自行发现更改。",
          "verdict": "avoid",
          "outcome": "搜索可能继续返回过时内容。",
          "explain": "索引更新需要运行文档规定的摄取操作。"
        }
      ]
    },
    "second": {
      "prompt": "文本块属性与文件级 key 冲突。团队应如何避免筛选结果意外出错？",
      "choices": [
        {
          "label": "假设文件级值始终优先。",
          "verdict": "avoid",
          "outcome": "最终筛选可能使用错误的值。",
          "explain": "文本块元数据的冲突优先规则已有定义。"
        },
        {
          "label": "使用有意区分的 key，或测试文本块覆盖行为。",
          "verdict": "best",
          "outcome": "筛选含义明确且经过验证。",
          "explain": "发生冲突时，文本块级元数据优先。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 `fieldsToInclude` 和 `fieldsToExclude` 中同时列出同一列。** 纳入列表与排除列表之间的任何重叠都会导致 Amazon Bedrock 抛出验证异常，并使摄取失败。
- **期望对 CSV 列元数据进行数值范围比较。** 通过 `RECORD_BASED_STRUCTURE_METADATA` 提取的列会以字符串形式存储；当需要 `NUMBER` 或 `BOOLEAN` 类型时，请使用边车 `.metadata.json` 文件。
- **尝试原地更新 `x-amz-meta-` 标头。** 用户定义的 S3 元数据在上传时即已固定，若要修改则必须复制对象；而 S3 标签和注释在上传后即可修改。
- **假定文件级元数据会覆盖 Lambda 的块元数据。** 在自定义转换中发生键冲突时，块级的 `contentMetadata` 会覆盖 `fileMetadata`。
- **忘记重新同步或直接摄取更新内容。** 修改 S3 中的源对象不会自动更新向量索引；请运行数据源同步，或使用直接文件摄取/删除功能。
:::

:::exam-lens 考试重点
- 掌握 S3 元数据的区别：不可变的 `x-amz-meta-` 用户定义元数据（2 KB 限制）、最多 10 个对象标签、1 MiB 注释，以及用于分析查询的 S3 Metadata Iceberg 表。
- 掌握 `RECORD_BASED_STRUCTURE_METADATA` 的规则：符合 RFC4180 标准的 UTF-8 CSV（带标题行）、单个 `contentFields` 列、`fieldsToInclude` 与 `fieldsToExclude` 的冲突行为，以及 CSV 元数据列以字符串形式存储。
- 了解何时使用直接文件摄取/删除，何时使用完整的数据源同步，以保持向量存储的最新状态。
- 掌握两种 `customTransformationConfiguration`（`POST_CHUNKING`）Lambda 模式：配合 `no chunking` 的自定义分块，与配合原生分块的块级 `contentMetadata` 增强。
:::

## 总结

- Amazon S3 提供 `x-amz-meta-` 用户定义标头、可变的对象标签、1 MiB UTF-8 注释，以及 S3 Metadata Iceberg 表，用于组织和发现源文件。
- Bedrock 知识库通过边车 `.metadata.json` 文件（支持四种带类型格式）或 `fileName.csv.metadata.json`（`RECORD_BASED_STRUCTURE_METADATA`，适用于单内容列 CSV）附加可筛选的元数据。
- 通过同步数据源的新增、修改和删除，或在受支持的数据源上使用直接文件摄取与删除，保持向量存储的准确性。
- 结合中间 S3 存储的 `POST_CHUNKING` 自定义转换 Lambda，可以实现自定义文档切分，或覆盖文件级属性的块级元数据。
