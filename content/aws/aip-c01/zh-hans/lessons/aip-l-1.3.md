---
id: aip-l-1.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: zh-hans
title: 在数据进入模型之前进行验证：Glue Data Quality、Data Wrangler 与 CloudWatch
summary: 借助 AWS Glue Data Quality 的 DQDL 规则、SageMaker Data Wrangler 洞察、自定义 Lambda 检查以及 CloudWatch 自定义指标，构建摄取前的数据验证工作流。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
  title: AWS Glue Data Quality
  checked: 2026-12-06
  expect:
  - Data Quality Definition Language
  - AWS Glue Data Catalog
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
  title: Prepare ML Data with Amazon SageMaker Data Wrangler
  checked: 2026-12-06
  expect:
  - Data Insights and Quality Report
  - built-in data visualization tools
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (PutMetricData / EMF)
  checked: 2026-12-06
  expect:
  - PutMetricData API
  - High-resolution metrics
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
一支零售分析团队将每日合作伙伴的产品数据源和已编目的 Amazon S3 表格输入到 Amazon Bedrock 检索与摘要流水线中。上周，某合作伙伴将价格列改为文本字符串，并发送了重复的产品描述以及数千行空白记录。由于当时不存在摄取前的验证关卡，这些损坏的记录进入了流水线，扭曲了下游摘要，并且在无效输入上浪费了基础模型的推理词元。现在的设计评审要求：对静态与传输中的数据进行自动化检查，对新数据源进行交互式分析，并建立运维指标，在不良数据到达模型之前提醒值班工程师。
:::

## 核心知识

### 为什么要在模型使用数据之前验证数据

基础模型和检索流水线会放大上游的数据缺陷。缺失值、意外空值、过时的合作伙伴文件以及模式漂移，都会降低提示词输出的质量，并污染向量索引。根据 AIP-C01 考试指南的任务 1.3，数据验证结合了托管规则引擎、可视化分析工具、自定义 AWS Lambda 检查，以及 Amazon CloudWatch 自定义指标，以便在执行嵌入或推理之前发现缺陷。

可靠的验证架构将两类关注点区分开来。首先，治理团队按计划持续监控已在目录中注册的表格。其次，摄取流水线在数据传输过程中检查记录，并在写入已整理的存储之前隔离不良行。为每个阶段选择合适的服务，可以避免编写重复的自定义代码，同时保持延迟和成本的可预测性。

### AWS Glue Data Quality 与 DQDL

AWS Glue Data Quality 是一项基于开源 DeeQu 框架构建的托管式无服务器服务。您使用数据质量定义语言（DQDL）编写规则，这是一种领域特定语言，用于评估完整性、新鲜度和引用完整性等特征。每条规则都会返回布尔结果，AWS Glue 会计算总体数据质量分数，即规则集中通过规则所占的百分比。单个规则集最多可包含 2,000 条规则和 65 KB 的文本，并且 AWS Glue 每个账户最多保留 100,000 条统计信息，保留期限最长两年，且无需额外存储费用。

DQDL 支持超过 25 种开箱即用的规则类型，以及若干面向生产流水线的高级功能：

- **关键字与过滤。** DQDL 支持 `NULL`、`BLANKS`、`WHITESPACES_ONLY`、`NOT` 运算符、在评估规则前用于过滤行的 `where` 子句、在大型 SQL 表达式中复用值的常量，以及面向利益相关方报告的规则标签。
- **文件质量规则。** `FileFreshness`、`FileSize`、`FileUniqueness` 和 `FileMatch` 等规则会在记录解析运行之前验证传入的文件。
- **动态规则与机器学习异常检测。** 动态规则会将当前指标与历史趋势进行比较，例如 `RowCount > avg(last(10))`。分析器会长期收集统计信息，使机器学习算法无需静态阈值即可发现意外变化的相关观察结果。

AWS Glue Data Quality 提供两个入口，各有不同的权衡：

- **AWS Glue Data Catalog 的数据质量。** 可评估 Amazon S3、Amazon Redshift、兼容的 JDBC 数据源、Apache Iceberg、Apache Hudi、Delta Lake、S3 Tables 以及 Amazon Athena 视图。它支持规则推荐（包括 BASIC 模式，以及由 Amazon Bedrock 驱动、使用采样行和元数据的 ADVANCED 模式），并支持目录级或数据库级的评估配置，可自动覆盖新添加的表。不过，它不支持自动扩缩、AWS Glue Flex，也无法识别未通过检查的具体记录。
- **AWS Glue ETL 作业的数据质量。** 在不良数据写入已整理存储之前，于 AWS Glue Studio 可视化流水线或 ETL 脚本中主动运行。它支持自动扩缩、AWS Glue Flex、用于增量检查的 AWS Glue 书签，以及行级故障识别，使流水线能够隔离失败的记录。

两个入口都可与 Amazon EventBridge、Amazon CloudWatch 和 Amazon S3 集成，并可将规则、分析、分布、行级和观察结果写入数据目录中的 Apache Iceberg 表。两者都受到一项结构性约束：数据质量规则无法直接评估嵌套结构或列表类型，因此您必须先将嵌套结构展平。

### Amazon SageMaker Data Wrangler

AWS Glue Data Quality 在数据湖和 ETL 作业中强制执行可重复的规则，而数据科学家和机器学习工程师在接入新数据集时，通常需要交互式探索。Amazon SageMaker Data Wrangler（可在 Amazon SageMaker Studio Classic 1.3.0 或更高版本中配合 JupyterLab 3 使用，并已集成到带有自然语言界面的 Amazon SageMaker Canvas 中）提供端到端的可视化流程，并可通过 Python 扩展，用于导入、转换、特征化和分析表格与文本数据集。

Data Wrangler 可连接 Amazon S3、Amazon Athena、Amazon Redshift、Snowflake 和 Databricks。在数据流内部，您可以对字符串、向量和数值应用标准转换，或对文本及日期/时间字段进行特征化。其 **Generate Data Insights** 功能会自动生成“数据洞察与质量报告”，用于验证数据质量并检测异常。内置的数据可视化工具（包括散点图和直方图）与目标泄漏分析以及快速建模相结合，使您能够在训练或微调之前发现相关或损坏的特征。完成的数据流可导出到 Amazon S3 存储桶、Amazon SageMaker Pipelines、Amazon SageMaker Feature Store，或导出为独立的 Python 脚本。

### 自定义 Lambda 检查与 CloudWatch 自定义指标

托管的目录和 ETL 检查无法覆盖每一种特定于应用的约束，例如验证上游 Webhook 的 JSON 负载结构，或在调用 Bedrock 之前检查提示词模板占位符。正如考试指南技能 1.3.1 所述，团队会将自定义 AWS Lambda 验证函数与 Amazon CloudWatch 自定义指标配对使用，后者通过 `PutMetricData` API 或 AWS CLI 发布（对于新的实现，AWS 还建议评估 OpenTelemetry）。

CloudWatch 自定义指标按命名空间、指标名称以及最多 30 个键值维度来组织测量数据。您可以在两种分辨率之间选择：

- **标准分辨率。** 粒度为一分钟，与默认 AWS 服务指标一致。
- **高分辨率指标。** 粒度为一秒，可按 1、5、10、30 秒或 60 秒的整数倍周期进行检索，并可选择 10 秒或 30 秒的高分辨率告警。由于每次 `PutMetricData` 调用都会计费，高分辨率发布和高分辨率告警都会增加成本。

当 Lambda 验证器检查高频批次时，若要减少 API 费用，可在本地聚合数据点，并使用 `--statistic-values`（`Sum`、`Minimum`、`Maximum`、`SampleCount`）在一次调用中发送统计值集。请记住，除非 `SampleCount` 为 1 或 `Minimum` 等于 `Maximum`，否则 CloudWatch 需要原始数据点才能计算百分位数。对于由告警监控的间歇性流水线，应在空闲期间发布 `0`，使告警能够区分健康的零缺陷时段与故障的作业。最后，请注意传播延迟：新指标最多需要 2 分钟才能出现在 `get-metric-statistics` 中，最多需要 15 分钟才能出现在 `list-metrics` 中；并且只有当您的代码停止调用 `PutMetricData` 时，CloudWatch 才会停止接收自定义指标。

## 实践运作方式

零售分析团队运行一个带有 DQDL 规则的 AWS Glue ETL 作业，用于隔离格式错误的合作伙伴记录；并对流式 Webhook 记录使用 Lambda 验证器，将缺陷计数发布到 CloudWatch。在通过 AWS CLI 发布和查询维度时，请注意 `put-metric-data`（使用 `MyName=MyValue`）与 `get-metric-statistics`（使用 `Name=MyName,Value=MyValue`）之间的语法差异：

```bash
# Publish a single validation defect count with two dimensions
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --unit Count \
  --value 4 \
  --dimensions Pipeline=PartnerFeed,Dataset=Products

# Publish an aggregated 1-minute statistic set to reduce PutMetricData API calls
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name DataQualityScore \
  --statistic-values Sum=380,Minimum=92,Maximum=98,SampleCount=4 \
  --timestamp 2026-10-14T12:00:00.000Z

# Query aggregated statistics back from CloudWatch
aws cloudwatch get-metric-statistics \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --dimensions Name=Pipeline,Value=PartnerFeed Name=Dataset,Value=Products \
  --start-time 2026-10-14T11:00:00Z \
  --end-time 2026-10-14T13:00:00Z \
  --statistics Sum Maximum Average SampleCount \
  --period 60
```

在该设计中，Glue ETL 作业负责处理批量文件，并将失败的记录路由到隔离前缀；Data Wrangler 在接入之前分析新合作伙伴的模式；而 Lambda 加 CloudWatch 则会在缺陷计数激增或心跳中断时，在数分钟内提醒团队。

### 选择数据验证工具

|| 工具或模式 | 最适合的场景 | 主要优势 | 主要限制 |
||---|---|---|---|
|| Glue Data Quality（Data Catalog） | 对已编目的表和 Athena 视图进行持续治理 | 规则推荐、目录/数据库监控、EventBridge 告警 | 不支持自动扩缩、不支持 Glue Flex，无法识别失败的行 |
|| Glue Data Quality（ETL 作业） | 在存储之前对数据管道进行主动验证 | 识别失败的记录、自动扩缩、Glue Flex、Glue 书签 | 不支持规则推荐，不支持目录级配置 |
|| SageMaker Data Wrangler | 对新数据集进行交互式分析和特征准备 | 数据洞察与质量报告、可视化、目标泄漏分析 | 交互式工作流，需要 Studio Classic 1.3.0+ 或 Canvas |
|| 自定义 Lambda + CloudWatch `PutMetricData` | 特定于应用的检查以及亚分钟级的运维告警 | 自定义逻辑、最多 30 个维度、1 秒高分辨率指标 | 需要维护自定义代码，每次 `PutMetricData` 调用均计费 |

:::predict 夜间目录批处理通过了作业状态检查，但必需的产品标识符规则报告有 7% 的行失败。团队应发布这批数据吗？
不应发布。标识符规则失败意味着无法可靠地将受影响记录与产品关联。暂停这批数据，检查规则结果，将修复工作分配给数据负责人，并且只有在修正后的数据符合约定契约后才发布。
:::

验证工作流应区分数据批次不合格和测量机制故障。先定义数据契约，包括必需列、可接受范围、允许为空的字段，以及规则失败时的处理措施。Glue Data Quality 规则可以表达检查条件并生成结果，Data Wrangler insights 可以帮助分析人员检查分布并发现异常模式。如果不知道预期修正值，任何一步都不应悄悄改写数据。将异常交给负责人，并保留足够上下文以便重现决策。

针对生产数据摄取计划选择与业务后果相符的阈值。缺少标识符可能需要阻止整批数据，因为下游记录无法匹配。数值分布的轻微变化可能只需评审，不必完全停止。为操作员需要关注的情况发布自定义 CloudWatch 指标，例如被拒记录或延迟到达，并定义告警响应。作业状态为绿色，不能代替数据质量结果检查。将验证报告与输入批次和代码版本一并保存，以便后续调查确认哪些记录获准进入以及原因。

:::warning 常见误区
- **直接在嵌套 JSON 上运行 Glue Data Quality。** DQDL 规则无法评估嵌套或列表类型的字段，因此应先在 ETL 中展平嵌套结构，再检查规则。
- **在需要行级隔离时使用 Data Catalog 检查。** 只有 Glue ETL 数据质量能够识别单条失败的记录；Data Catalog 检查会为表打分，但无法隔离不良行。
- **在需要百分位告警时发布统计值集。** 使用 `--statistic-values` 聚合可以节省 API 调用，但除非 `SampleCount` 为 1 或 `Minimum` 等于 `Maximum`，否则 CloudWatch 无法计算百分位数。
- **在周期性健康指标中省略零值。** 如果验证器在干净运行期间不发出任何指标，检查数据缺失的告警就会误报；应显式发布 `0`。
- **在各 CLI 命令中使用错误的维度语法。** `put-metric-data` 使用 `Key=Value` 格式，而 `get-metric-statistics` 和 `put-metric-alarm` 要求使用 `Name=Key,Value=Value` 格式，并且查询必须提供该指标定义的全部维度。
:::

:::exam-lens 考试重点
- 了解何时为 Data Catalog 选择 Glue Data Quality（治理、规则推荐、目录级监控），何时为 Glue ETL 作业选择它（主动过滤、识别失败记录、自动扩缩、Glue Flex）。
- 了解 DQDL 的功能：动态规则（如 `RowCount > avg(last(10))`）、基于机器学习的异常检测、文件规则（`FileFreshness`、`FileSize`）、`where` 子句，以及 2,000 条规则 / 65 KB 的规则集上限。
- 了解 SageMaker Data Wrangler 在生成数据洞察与质量报告、检测目标泄漏，以及将数据流导出到 S3、SageMaker Pipelines、Feature Store 或 Python 脚本方面的作用。
- 了解 CloudWatch 自定义指标的权衡：标准（1 分钟）与高分辨率（1 秒）粒度、用于百分位数的统计值集与原始数据点，以及最多 30 个维度。
:::

## 总结

- 在数据到达基础模型之前进行验证，以防止幻觉、词元浪费以及向量索引污染。
- AWS Glue Data Quality 以无服务器方式评估 DQDL 规则，既可用于对 Data Catalog 中的静态数据进行评估，也可用于 Glue ETL 作业中的传输中数据；ETL 模式还会增加行级故障识别功能。
- SageMaker Data Wrangler（及其 Canvas 集成）在数据集准备期间提供交互式的数据洞察与质量报告、可视化以及目标泄漏检查。
- 自定义 Lambda 验证器使用 `PutMetricData`（或 OpenTelemetry）将运维指标发布到 CloudWatch，并在指标分辨率、统计值集聚合与 API 成本之间取得平衡。
