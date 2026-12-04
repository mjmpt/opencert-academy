---
id: clf-l-3.7b
exam: clf-c02
lang: zh-hans
title: "AWS 上的分析服务：Kinesis、Glue、Athena、Redshift、EMR 与 Amazon Quick"
summary: "从流式数据采集到编目、查询、数据仓库与仪表板的完整分析链路，以及如何在 Athena、Redshift、EMR 与 OpenSearch 之间选型。"
---

## 场景

同一家保险公司在 Amazon S3 中以 CSV 和 Parquet 文件格式存有数年的理赔数据。除开发团队外没人能查询这些数据，因此经理们每次要报表都得等上一周。车联网团队还从 40,000 辆投保车辆的设备中收集驾驶数据（每辆车每隔几秒上报一条读数），希望在一分钟内识别危险驾驶行为。财务团队则希望拥有一份按地区展示理赔成本的月度仪表板。分析负责人收到一张工单：“让 S3 数据支持 SQL 查询、实时处理车辆数据，并为财务提供仪表板，且无需自建数据中心。”

## 核心知识

### 分析链路

大多数分析架构都遵循相同的步骤。每项 AWS 服务覆盖其中一个或两个环节。

| 步骤 | 问题 | 服务 |
|---|---|---|
| **采集（Collect）** | 数据如何到达，批量还是流式？ | Amazon Kinesis、Amazon Data Firehose、AWS DataSync |
| **存储（Store）** | 数据存放在哪里？ | Amazon S3（数据湖）、Amazon Redshift |
| **编目与转换（Catalog and transform）** | 数据里有什么，如何清洗？ | AWS Glue |
| **查询与处理（Query and process）** | 如何对数据提问并计算？ | Amazon Athena、Amazon Redshift、Amazon EMR、Amazon OpenSearch Service |
| **可视化（Visualize）** | 业务人员如何直观看到结果？ | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** 实时采集和处理大规模数据记录流。生产者（例如车载设备）将记录写入流；消费者（例如 Lambda 函数或分析应用）在数秒内读取并响应。**Amazon Data Firehose**（原名 Kinesis Data Firehose）只需极少配置即可将流式数据加载到 S3、Redshift 或 OpenSearch 等目标。当数据必须在到达时立即处理（而不是数小时后）时，请使用 Kinesis。

### AWS Glue

**AWS Glue** 是一款无服务器数据集成服务，核心组成包括：

- **爬虫（Crawlers）**：扫描 S3 及其他存储中的数据并自动推断模式。
- **AWS Glue Data Catalog**：存储表定义，使 Athena 和 Redshift 等服务了解文件内容。
- **ETL 作业**：提取、转换并加载数据，例如将 CSV 转为 Parquet 或关联两个数据源。

Glue 通常是让数据湖变得可用的第一步。

### Amazon Athena

**Amazon Athena** 是无服务器交互式查询服务，可直接在 Amazon S3 中的数据上运行标准 SQL。无需加载数据，也无需管理服务器。费用按每次查询扫描的数据量计算，因此采用 Parquet 等压缩列式格式以及对数据分区可显著降低成本。Athena 非常适合数据湖上的即席查询。

### Amazon Redshift

**Amazon Redshift** 是托管的 PB 级数据仓库。它以针对大数据集复杂分析查询优化的列式格式存储数据，支持众多用户并发运行报表。**Redshift Serverless** 省去了规划集群规格的工作。当您需要在结构化数据上高频运行复杂报表且重视查询性能时，请选择 Redshift。

### Amazon EMR 与 Amazon OpenSearch Service

- **Amazon EMR** 以托管服务方式运行 Apache Spark 和 Apache Hadoop 等大数据框架，适用于大规模数据处理和机器学习准备。
- **Amazon OpenSearch Service** 提供搜索与日志分析能力，常用于应用日志和全文检索。

### Amazon Quick

**Amazon Quick**（原名 Amazon QuickSight）提供商业智能仪表板和 AI 驱动的分析功能。用户连接 Athena、Redshift 或 S3 等数据源，制作可视化图表并在浏览器中共享仪表板。财务人员无需编写 SQL，即可借此查看理赔成本。

### 查询服务选型对比

| 需求 | 选择 | 原因 |
|---|---|---|
| 对 S3 文件进行偶发 SQL 查询 | Athena | 无服务器、按查询付费、无需加载数据 |
| 在大型结构化数据上高频运行复杂报表 | Redshift | 专为分析性能打造的数据仓库 |
| 自定义 Spark 或 Hadoop 处理 | EMR | 托管开源大数据框架 |
| 搜索与日志分析 | OpenSearch Service | 全文检索与日志仪表板 |
| 数秒内响应实时数据 | Kinesis Data Streams | 实时流式处理 |

## 实践运作方式

分析负责人绘制了如下设计方案。

```text
Batch path (claims files)
  S3 bucket claims-lake/raw/        CSV and Parquet, 6 years
  Glue crawler                      creates tables in the Data Catalog
  Glue ETL job (nightly)            CSV to Parquet, partitioned by year/month
  Athena                            SQL for analysts and managers
  Amazon Quick                      finance dashboard, refreshed daily

Streaming path (car telematics)
  Devices                           write readings to Kinesis Data Streams
  Lambda consumer                   flags harsh braking within seconds
  Amazon Data Firehose              delivers all readings to S3 for history
```

### 在 Athena 中执行首次查询

爬虫运行完成后，Data Catalog 中即出现 `claims` 表。分析师打开 Athena 控制台运行：

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena 仅读取 2026 年分区，因此只扫描少量数据，成本极低。经理们当天即可拿到答案。

### 为何第一天不直接上 Redshift

Redshift 非常适合众多用户每天运行大量复杂报表的场景。目前公司每天只有几十次查询，因此 Athena 按查询付费的模式更便宜且无需容量规划。负责人记下了一条复审触发条件：一旦查询量或复杂度增长导致性能不足，再将整理后的数据加载到 Redshift Serverless。

### 财务仪表板

在 Amazon Quick 中，财务分析师将 Athena 设为数据源，选择整理后的理赔表，制作了按地区分布的成本地图和月度趋势折线图。仪表板共享给财务经理，他们无需访问原始数据即可在浏览器中查看。

## 常见误区

- **仅为 S3 文件上的几次即席查询就启用 Redshift。** 这类场景用 Athena 更简单且更省钱。
- **试图用 Athena 实现实时告警。** Athena 查询已存储的数据；Kinesis 才用于处理实时到达的数据流。
- **忘记配置 Data Catalog。** Athena 需要表定义，通常由 Glue 爬虫生成。
- **每次都直接扫描原始 CSV。** 转换为 Parquet 并进行分区能大幅降低查询成本与耗时。
- **把 Amazon Quick 当成数据库。** 它负责可视化数据源中的结果，不能替代数据仓库。

## 考试重点

- 将具体需求匹配到 Kinesis、Glue、Athena、Redshift、EMR、OpenSearch Service 或 Amazon Quick。
- 掌握 Athena 直接在 S3 数据上运行 SQL 并按查询扫描量计费。
- 识别 Glue 是无服务器 ETL 与数据目录服务。
- 区分实时流处理（Kinesis）与批量分析（Athena、Redshift）。
- 识别 Amazon Quick（原名 QuickSight）是商业智能与仪表板服务。

## 总结

- AWS 分析遵循采集、存储、编目、查询和可视化五个环节。
- Kinesis 实时采集并处理流数据；Firehose 将流数据投递至存储目标。
- Glue 负责爬取、编目与转换数据；Athena 无需加载即可用 SQL 查询 S3。
- Redshift 是面向重度分析报表的数据仓库；EMR 运行 Spark 和 Hadoop。
- Amazon Quick 将查询结果转化为共享仪表板。
