---
id: aip-l-1.5
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.5
lang: zh-hans
title: 分块策略、解析选项与 Titan Text Embeddings V2
summary: 在 Amazon Bedrock Knowledge Bases 中选择文档解析与分块策略，并确定 Amazon Titan Text Embeddings V2 的维度大小。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases
  checked: 2026-12-06
  expect:
  - Hierarchical chunking
  - Semantic chunking
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-advanced-parsing.html
  title: Parsing options for your data source
  checked: 2026-12-06
  expect:
  - default parser
  - Bedrock Data Automation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/titan-embedding-models.html
  title: Amazon Titan Text Embeddings models
  checked: 2026-12-06
  expect:
  - amazon.titan-embed-text-v2:0
  - Requests Per Minute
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
一支工程团队基于 40,000 份财务披露文件、包含复杂图表的技术手册，以及产品规格表格，构建了一个 Amazon Bedrock 知识库。用户发现了两类检索故障：表格行被切分到不同的块中，导致模型遗漏关键数据；并且随着数百万段文本被编入索引，向量存储的占用迅速增长。在扩展到生产环境之前，您需要选择合适的解析器，选用能够保留表格和上下文的分块策略，并选择在检索准确率与存储成本之间取得平衡的 Amazon Titan Text Embeddings V2 维度。
:::

## 核心知识

### 解析选项与成本权衡

解析会在分块之前从源文件中提取原始内容。Amazon Bedrock Knowledge Bases 提供三种解析器：

- **Amazon Bedrock 默认解析器。** 仅从 `.txt`、`.md`、`.html`、`.doc`/`.docx`、`.xls`/`.xlsx` 和 `.pdf` 文件中提取文本，且不产生使用费用。但它会遗漏图表、插图和示意图等视觉元素。
- **Amazon Bedrock Data Automation（BDA）解析器。** 一种完全托管的多模态解析器，可从 `.pdf`、`.jpeg` 和 `.png` 文件中提取插图、图表、表格和图像，并将提取的视觉内容存储到 S3 目标位置，以便用于生成回答或来源归属。它无需自定义提示工程，并按处理的文档页数或图像数量计费。
- **基础模型解析器。** 使用基础模型提取多模态内容，并允许您自定义提取提示词。它按处理的输入和输出词元计费，并对数据源中所有文件的**总文件大小强制限制为 100 GB**。

PDF 有一条关键的成本规则：如果您选择 Bedrock Data Automation 或基础模型作为解析器，该解析器将处理数据源中的**所有 `.pdf` 文件**，包括纯文本 PDF，因此您的账户将需为整个 PDF 语料库支付 BDA 页面费用或 FM 词元费用。

### 标准分块、层次分块与语义分块

文本文档在解析之后，会在嵌入之前被切分为块（而由 Nova 多模态嵌入处理的音频、视频和图像文件，则会在模型层面以 1 至 30 秒的间隔进行分块，默认为 5 秒；若使用 BDA，则会先转换为转录稿和场景摘要）。Bedrock 提供五种文本分块选项：

- **默认分块。** 将文本切分为约 **300 个词元**的块，同时尊重句子边界。
- **固定大小分块。** 允许您配置每个块的最大词元数以及相邻块之间的重叠百分比。对于已解析的内容（来自高级解析器或 HTML），Bedrock 会尊重页面或章节等逻辑边界，即使词元上限更大，也不会跨越这些边界进行合并。
- **不分块。** 将每个完整文件视为一个块（对于大型语料库，需要预先拆分文档）。选择不分块会禁用引用中的页码，并阻止按 `x-amz-bedrock-kb-document-page-number` 进行过滤。
- **层次分块。** 将文本组织为两级的父子结构，可设置父块的最大词元数、子块的最大词元数，以及相邻父块和相邻子块之间的绝对重叠词元数。检索时会搜索精确的小型子块，然后将匹配到的子块替换为范围更广的父块。由于多个子块匹配可能合并为同一个父块，返回的结果数可能少于 `numberOfResults`。若使用 S3 向量存储桶，不建议使用层次分块，因为组合配置超过 8,000 个词元时可能触及向量元数据大小限制。
- **语义分块。** 使用基础模型按含义对句子进行分组（会根据数据量增加 FM 使用成本）。您可以调整三个超参数：**最大词元数**（每个块的上限，同时尊重句子边界）、**缓冲区大小**（为嵌入比较而合并的周围句子数，其中 `1` 表示评估 3 个句子；较大的缓冲区能捕获更多上下文，但也可能引入噪声），以及**断点百分位阈值**（阈值越高，需要越大的差异才会切分，从而产生数量更少、体积更大的块）。

对于包含表格或图表的 Markdown 解析文档（`.md`、高级/FM 解析器，或转换后的 HTML），在任何基于最大词元数的分块策略（默认、固定大小、层次或语义）下，如果完整页面文本或完整表格**不超过 10,000 个字符**，Bedrock 可以将其作为更广泛的上下文附加，同时对共享上下文的命中结果进行去重（这同样可能导致返回的结果数少于 `numberOfResults`）。对于 S3 向量存储桶，请将 `AMAZON_BEDROCK_TEXT` 和 `AMAZON_BEDROCK_METADATA` 配置为不可过滤的元数据键，以容纳该上下文。如果您需要表格内的严格块级匹配，而不是替换为完整表格，请选择不分块，并在自定义转换 Lambda 函数中拆分表格。

### Amazon Titan Text Embeddings V2 与维度规划

`amazon.titan-embed-text-v2:0` 可将文本转换为针对 RAG、文档搜索、重排序和分类优化的 `(1 x n)` 向量。它接受最多 **8,192 个词元**或 **50,000 个字符**的非空字符串（英文平均每个词元 4.7 个字符），支持英语以及 100 多种语言（预览版），不过跨语言查询（例如以韩语建立索引并以德语查询）的结果并不理想。即使有 8,192 个词元的窗口，AWS 仍建议将文档切分为逻辑段落或章节后再用于检索。请注意，Titan Text Embeddings V2 不接受 `maxTokenCount` 或 `topP` 等文本生成推理参数。

有两项运维选择决定了成本、容量和延迟：

- **维度（`1,024`、`512` 或 `256`）。** `1,024` 是默认的输出向量大小，而 `512` 和 `256` 会生成更小的向量。在 OpenSearch k-NN 或 Aurora `pgvector`（`vector(512)` 或 `vector(256)`）等存储中，选择 512 或 256 维可减少向量存储和内存占用，当经过基准测试的检索质量仍保持在目标阈值之内时，可降低基础设施成本。
- **调用模式与限流。** Titan Text Embeddings 支持按需和预置吞吐量，提供**延迟优化的端点调用**（推荐用于实时检索查询）和**吞吐量优化的批处理作业**（用于更快的批量索引）。重要的是，Bedrock 嵌入模型按**每分钟请求数（RPM）**而非每分钟词元数（TPM）进行限流，因此容量规划和配额提升请求都应以 RPM 为目标。

## 实践运作方式

在摄取基准测试期间，团队直接通过 `bedrock-runtime` 调用 `amazon.titan-embed-text-v2:0`，以便在锁定知识库的嵌入配置之前，测量词元数量并验证向量响应：

```python
import json
import boto3
from botocore.exceptions import ClientError

client = boto3.client("bedrock-runtime", region_name="us-east-1")
model_id = "amazon.titan-embed-text-v2:0"

payload = {
    "inputText": "Quarterly revenue increased across cloud infrastructure segments."
}

try:
    response = client.invoke_model(
        modelId=model_id,
        body=json.dumps(payload),
        accept="application/json",
        contentType="application/json",
    )
    result = json.loads(response["body"].read())
    print("Input tokens:", result.get("inputTextTokenCount"))
    print("Embedding length:", len(result.get("embedding", [])))
except ClientError as err:
    print("Invocation failed:", err.response["Error"]["Message"])
```

针对 `amazon.titan-embed-text-v2:0` 使用 `invoke_model`，团队可以在运行完整的批量索引作业之前检查 `inputTextTokenCount` 并验证嵌入维度，然后在目标向量存储中设置与之匹配的 `vector(n)` 列或 `knn_vector` 的 `dimension`。

### 比较分块策略

|| 分块策略 | 粒度与行为 | 额外成本或限制 | 最佳使用场景 |
||---|---|---|---|
|| 默认分块 | 约 300 个词元，尊重句子边界 | 无额外 FM 成本 | 通用的非结构化文本语料库 |
|| 固定大小分块 | 自定义最大词元数和重叠百分比；尊重解析后的边界 | 无额外 FM 成本 | 需要可预测的块预算并带有边界重叠 |
|| 层次分块 | 搜索子块，返回父块 | 两级结构；在 S3 向量存储桶上避免超过 8,000 个词元 | 在精确的向量匹配精度与宽泛上下文之间取得平衡 |
|| 语义分块 | FM 通过缓冲区大小和断点百分位对句子进行分组 | 额外的 FM 成本，随语料库规模增长 | 主题转换十分重要的叙事性文档 |
|| 不分块 | 一个文档即一个块 | 禁用页面引用和页码过滤 | 已预先拆分的文件或自定义 Lambda 分块 |

:::predict 搜索测试显示，512 dimensions 达到约定的检索评分，且使用的向量 storage 少于 1,024。对所有文档重新建立索引之前，团队应确认什么？
确认相同的查询集和验收阈值支持该结果，检查目标存储配置的向量 dimension，并验证有代表性的摄取和检索样本。然后在安排完整 reindex 之前，估算该批处理的 RPM 容量。
:::

制定 chunking 决策时，应同时考虑检索任务和源内容布局。对于政策手册，有用的文本块可能需要包含章节标题和附近用于限定规则的内容。对于财务申报文件，表格行及其标签必须能结合起来理解。较小的文本块可以提高匹配的针对性，较大或父级文本块则可以保留上下文。测试检索相关性，并确认评审人员无需猜测省略了什么，就能理解返回的段落。

Embedding dimension 也需要根据测量结果权衡。较小的 vectors 可以降低存储和内存需求，但团队在更改 dimensions 前，应使用相同的有代表性查询集比较检索质量。对于大规模索引任务，应估算请求量并验证 RPM 容量，因为该服务会按每分钟请求数限制嵌入请求。批量索引和实时检索对延迟的需求不同，因此应为每条路径选择合适的调用模式。确保嵌入响应和目标存储使用一致的向量 dimension，然后先验证少量摄取和检索样本，再处理完整语料库。

:::warning 常见误区
- **在混合 PDF 存储桶中启用 BDA 或 FM 解析而不检查成本。** 高级解析器会在数据源中的每个 `.pdf` 上运行，包括免费默认解析器本可以处理的纯文本 PDF。
- **为 Titan Text Embeddings 申请 TPM 配额提升。** Bedrock 上的嵌入模型按每分钟请求数（RPM）限流，而非每分钟词元数（TPM）。
- **在 S3 向量存储桶上使用超过 8,000 个词元的层次分块。** 较大的父块以及附加的 10,000 字符表格上下文，可能超过 S3 向量存储桶的元数据大小限制。
- **在需要页级引用时使用不分块。** 选择不分块会从引用中移除页码，并禁用按 `x-amz-bedrock-kb-document-page-number` 进行过滤。
- **依赖 Titan Text Embeddings V2 进行跨语言检索。** 以一种语言建立文档索引、以另一种语言查询，得到的结果并不理想。
:::

:::exam-lens 考试重点
- 比较三种解析器：默认解析器（免费、仅文本）、Bedrock Data Automation（按页/图像定价，无需提示词自定义）和基础模型（按词元定价、可自定义提示词、总文件上限 100 GB），并注意高级解析器会处理所有 PDF。
- 了解分块的权衡：默认分块（约 300 个词元）、固定大小分块、层次分块（子块搜索、父块返回、绝对重叠词元）、语义分块（`Maximum tokens`、`Buffer size`、`Breakpoint percentile threshold`、额外的 FM 成本），以及不分块的限制。
- 了解 Markdown 表格/图表的更宽泛上下文附加机制（最多 10,000 个字符、返回结果数可能少于 `numberOfResults`，以及 S3 向量存储桶的 `AMAZON_BEDROCK_TEXT` 和 `AMAZON_BEDROCK_METADATA` 键）。
- 了解 `amazon.titan-embed-text-v2:0` 的规格：8,192 个词元 / 50,000 个字符、输出维度 `1,024`（默认）、`512`、`256`，延迟优化端点与批处理作业的区别，以及 RPM 限流。
:::

## 总结

- 对于仅包含免费文本提取的场景，选择默认解析器；对于无需提示词、按页/图像计费的多模态解析，选择 Bedrock Data Automation；对于需要自定义提取提示词且总文件量在 100 GB 限制之内的场景，选择基础模型。
- 为获得可预测的词元规模，选择默认或固定大小分块；为将小型搜索单元与大型父级上下文配对，选择层次分块；为基于含义的边界，选择语义分块；对于预先拆分或自定义 Lambda 流水线，选择不分块。
- 在 Markdown 解析文件的最大词元数策略下，Bedrock 会通过附加整页或整表上下文，保留不超过 10,000 个字符的表格和图表。
- Amazon Titan Text Embeddings V2（`amazon.titan-embed-text-v2:0`）支持 1,024、512 和 256 维，可摄取最多 8,192 个词元，并按每分钟请求数（RPM）限流。
