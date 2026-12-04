---
id: saa-l-3.5b
exam: saa-c03
lang: zh-hans
title: "数据湖、转换与分析：S3、Glue、Lake Formation、Athena、EMR 与 QuickSight"
summary: "构建并保护数据湖，在不同格式之间转换数据，并选择查询和可视化服务。"
---

## 场景

一家零售连锁企业希望将来自门店、网站和 CRM 的销售数据集中到一个地方。如今，分析师需要将 CSV 导出文件复制到笔记本电脑上。在 S3 中查询一年份的 CSV 数据需要数分钟且成本高昂。合规团队要求财务数据仅对财务组可见，且营销部门不能看到客户电子邮件地址。您需要设计一个包含转换层、查询层和可视化层的数据湖。

## 核心知识

### 数据湖构建模块

**数据湖**以原始格式在任意规模下存储原始数据和处理后的数据（通常在 Amazon S3 中），并使用独立的服务来进行编目、转换、治理、查询和可视化。典型的数据湖分层包括：原始区（落地区）、清洗或整理区（统一格式）以及消费区（用于报表的聚合数据）。S3 提供持久性、低成本、多种存储类别和事件通知功能。按列（例如日期）对数据进行分区，如 `s3://lake/sales/year=2026/month=11/`，这样查询只需扫描所需的数据。

### 数据格式

数据格式直接影响成本和速度。**CSV** 和 **JSON** 面向行存储，易于阅读但扫描速度慢。**Apache Parquet** 和 **ORC** 是**列式**压缩格式，允许查询仅读取所需的列，从而大幅减少扫描字节数和成本。将 CSV 转换为带压缩和分区的 Parquet 是标准的优化手段。Avro 适用于基于行的流式传输和模式演进。Apache Iceberg 等表格式在 S3 之上增加了 ACID 事务、模式演进和时间旅行功能。

### AWS Glue

Glue 是一项无服务器数据集成服务。其组件包括：

- **Glue Data Catalog**：一个集中式元数据存储库（数据库、表、模式、分区），可供 Athena、Redshift Spectrum、EMR 和 Lake Formation 使用。
- **爬虫程序（Crawler）**：扫描 S3 或数据库中的数据，推断模式并创建或更新目录表。
- **ETL 作业**：用于提取、转换和加载的 Spark（Python 或 Scala）或 Python shell 作业。Glue Studio 和 Glue DataBrew 提供可视化和无代码的数据准备功能。作业书签（job bookmark）会跟踪已处理的数据，使作业仅读取新增数据。
- **工作流与触发器**，以及 **Glue Data Quality** 规则。

使用 Glue 进行无服务器 ETL 和编目；当您需要更精细地控制 Spark、Hive 和 Presto 框架以及自定义集群时，请使用 EMR。

### Amazon Athena

Athena 使用 Glue Data Catalog，无需服务器即可直接在 S3 中的数据上运行标准 SQL。您按扫描的数据量付费，因此使用 Parquet、压缩和分区能显著降低成本。它支持针对其他数据源的联合查询、用于成本控制的工作组（workgroup）以及用于转换格式的 CTAS（CREATE TABLE AS SELECT）。对于数据湖上的临时性、偶发查询，请选择 Athena。

### Amazon Redshift

Redshift 是一款列式、大规模并行处理的数据仓库，适合快速执行复杂 SQL 并支持大量并发用户，具备用于无服务器运行的 Redshift Serverless、用于查询 S3 数据的 **Spectrum** 以及物化视图。对于重复性、对性能要求严苛的分析与 BI，请选择 Redshift。Athena 适合临时性和低频查询，而 Redshift 适合高负载、高频且高并发的报表场景。

### AWS Lake Formation

Lake Formation 用于构建和保护数据湖。它注册 S3 位置，并通过集中式授权模型提供**细粒度权限**（数据库、表、列、行和单元格级别），而无需为每个团队编写复杂的 S3 和 IAM 策略。它支持基于标签的访问控制和跨账户共享，并针对 Athena、Redshift Spectrum、EMR 和 Glue 强制执行权限。数据筛选器可向营销团队隐藏客户电子邮件等敏感列。

### Amazon EMR

EMR 在集群或无服务器环境中大规模运行 Spark、Hive、Presto 等框架。对于大规模自定义处理、机器学习数据准备以及需要调优框架参数的场景，请选择 EMR。使用瞬态集群（transient cluster）可以节省成本。

### 可视化：Amazon Quick Suite 与 QuickSight

Amazon Quick（考试指南中的名称；其商业智能功能由 Amazon QuickSight 发展而来）提供仪表盘、嵌入式分析和自然语言查询，数据源支持 Athena、Redshift、S3、RDS 等。**SPICE** 是用于加速仪表盘响应的内存引擎。行级安全性可限制每位查看者所能看到的数据。备考时请注意在文档中核对最新名称与功能。

### 服务选型

| 需求 | 服务 |
|---|---|
| 元数据目录和无服务器 ETL | Glue |
| 对 S3 数据执行临时 SQL 查询 | Athena |
| 高负载重复性 BI 查询、表连接、多用户并发 | Redshift |
| 大规模自定义 Spark、Hive、Presto | EMR |
| 数据湖的集中式权限管理 | Lake Formation |
| 仪表盘与报表 | Quick (QuickSight) |
| 搜索与日志分析 | OpenSearch Service |

## 实践运作方式

面向该零售连锁企业的设计方案：

1. 通过 Firehose、DMS 和 DataSync 将原始 CSV 落地到 `s3://retail-lake/raw/sales/`，启用 SSE-KMS 加密并开启“阻止公共访问”。
2. 运行 Glue 爬虫程序注册原始表，然后运行 Glue ETL 作业将 CSV 转换为按分区组织的 Parquet 格式，存入 `curated/sales/`。
3. 在 Lake Formation 中注册 S3 位置。向财务组授予财务表的访问权限，并为营销组配置排除 `email` 列的数据筛选器。
4. 分析师通过配置了单次查询扫描上限的 Athena 工作组执行查询。管理层仪表盘通过 Quick 连接到 Athena 或 Redshift Spectrum。
5. 使用 S3 生命周期规则在 90 天后将原始数据迁移到成本更低的存储类别。

使用 Athena 执行 CTAS 以转换格式：

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

成本对比：查询 1 TB 的 CSV 会扫描 1 TB 数据。转换为 Parquet 并仅从二十列中选取三列、筛选十二个月中的某一个月后，扫描量可能远低于原数据量的 1%。

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## 常见误区

- **将数据保留为 CSV 格式**：应转换为带压缩和分区的 Parquet。
- **过度分区**：数百万个微小分区会拖慢查询速度。请按查询常用的筛选列进行分区。
- **为每个团队维护一套存储桶策略来管理访问**：应使用 Lake Formation 进行列级和行级控制。
- **每次查询都在大型存储桶上运行爬虫程序**：请定期调度运行，并在适当时使用分区投影（partition projection）。
- **在低频查询场景下使用 Redshift**：Athena 在空闲时不产生费用。
- **忘记保护数据湖安全**：务必启用加密、阻止公共访问、记录访问日志并遵循最小权限原则。

## 考试重点

- 使用 S3、Glue Data Catalog、Lake Formation 和 Athena 构建数据湖。
- 使用 Glue 或 Athena CTAS 在不同格式之间（例如从 CSV 到 Parquet）转换数据。
- 根据作业需求在 Athena、Redshift、EMR 或 Glue 之间做出选择。
- 使用列级和行级权限保护数据湖。
- 选择合适的可视化方案，并通过行级安全性保护数据展示。

## 总结

- 数据湖将原始数据和整理后的数据保存在 S3 中，并使用独立服务处理各项任务。
- 列式压缩格式和分区能够显著降低查询成本与耗时。
- Glue 负责编目和转换；Athena 无服务器地查询 S3；Redshift 支撑高负载 BI。
- Lake Formation 集中管理细粒度权限。
- EMR 适用于大规模自定义数据处理。
- Quick (QuickSight) 提供仪表盘，并支持面向查看者的行级安全性。
