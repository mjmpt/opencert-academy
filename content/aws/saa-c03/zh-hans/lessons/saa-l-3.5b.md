---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: zh-hans
title: "数据湖、转换与分析：S3、Glue、Lake Formation、Athena、EMR 与 AWS Quick Sight"
summary: "在 Athena 中转换测试数据集、比较查询结果，并验证不同分析用户能够读取的数据。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 营销团队需要销售总额，但不能查看客户邮箱
一家零售商将门店和网站交易数据写入 S3。分析师扫描一年的 CSV 文件生成每日仪表板。营销团队需要按门店统计总额，财务团队需要交易明细以便对账。变更工单要求减少扫描数据量、保留原始导入，并证明营销团队无法从共享数据路径读取不需要的客户详情。
:::

## 定义保留的输入和分析输出

原始 S3 位置保存收到的文件。另建整理后的位置存放标准化记录，再设单独的消费层存放汇总数据或受限视图。模式错误或转换失败后，团队可用原始副本重新处理。仅允许适当的人员和作业使用原始数据。将源模式、位置和分区注册到 AWS Glue Data Catalog。Crawler 可以推断定义，但团队仍应根据预期类型测试模式变化。例如，带前导零的标识符可能被错误推断为数字。验证有代表性的值转换后仍保持原样。

Parquet 等列式格式按列组织数据。根据格式和存储布局，只查询部分列时，读取的数据可能比按行存储的 CSV 少。按日分区且查询筛选分区键时，可以跳过其他日期的数据。查询整年数据仍需读取更大的范围。不要为每笔交易创建一个文件，大量极小对象会增加规划和文件访问开销。应使用真实文件大小和常用查询条件测量性能。

| 分析任务 | AWS 选项 | 检查内容 |
|---|---|---|
| 编目 S3 文件并创建可重复的转换作业 | AWS Glue Data Catalog 和 AWS Glue 作业 | 模式、分区注册、作业结果和输出验证 |
| 直接对 S3 数据偶尔运行 SQL | Amazon Athena | 扫描字节数、分区筛选、workgroup 和查询结果 |
| 执行重复的并发分析报表 | Amazon Redshift 或 Redshift Serverless | 查询性能、并发负载及所选配置的费用 |
| 执行自定义 Spark 或 Hive 转换 | Amazon EMR 或 EMR Serverless | 支持的运行时、资源用量和输出正确性 |
| 控制对已编目数据湖的访问 | 适用时使用 AWS Lake Formation | 每种身份、列、行以及底层 S3 位置的访问权限 |
| 展示分析仪表板 | AWS Quick Sight | 数据集权限、查看者访问和刷新时间 |

## 改编厂商的 Athena CTAS 格式示例

Athena 指南的 [CTAS 格式与压缩示例](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) 使用 Snappy 压缩将派生表写为 Parquet。以下改编从假设的原始销售表选取一天数据，并投影训练导出所需的部分字段。源模式将 `sale_day` 定义为字符串分区列，将 `gross_amount` 定义为小数。执行前必须存在训练数据库 `curated` 和原始表 `raw.sales_csv`。真实 sandbox 中应使用权限适当的 Athena workgroup 和测试身份。该命令会新建目录表并将派生数据写入 S3。

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

此示例省略 `external_location`，以适配强制指定查询结果位置的 workgroup。Athena 会根据配置的查询结果位置推导新表位置。如果 workgroup 允许调用者指定 CTAS 目标，应使用空前缀。Athena 不会覆盖已存在的非空 `external_location` 中的数据。失败操作可能留下文件，因此要检查目标位置，或使用独立表名和干净路径重试。输出应与原始文件分开，并确保结果位置遵守团队的访问和保留规则。

使用相同筛选条件比较行数和总金额。使用已知输入样本，其中包括一笔金额为零的订单和一笔更正后的交易。比较时精确核对小数值。CTAS 成功后，可改编下面的只读 SELECT 语句。

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

记录转换前后等价查询的 Athena 扫描字节数和耗时。不能只拿全年原始数据扫描与整理后单日查询比较，并据此认定格式改进。先用相同数据筛选条件和投影列进行比较，再测量分区裁剪带来的额外效果。仪表板也可以读取预聚合销售总额，这既会改变查询工作量，也会改变报表数据的新鲜度。记录汇总刷新时间，以及截止时间后有输入到达时的处理方式。

假设训练样本中，门店 S-05 有两笔交易，总额为 125.00，第三笔已更正为 0.00，门店 S-09 还有一笔交易。即使某笔交易被分到了错误门店，两个门店合计仍可能正确。按门店比较行数和小数总额，检查一个已知订单 ID，并查看模式变更记录。如果源文件缺失，应将该差异与转换错误分开记录。这样分析师就能依据可复现证据决定发布报表还是等待缺失数据。

## 在数据可读的位置实施访问控制

Lake Formation 可利用 Glue Data Catalog 元数据，为受支持的服务和访问路径实施细粒度权限。按需注册数据源，并仅授予所需的表、列或数据筛选器权限。如果团队正在迁移现有 IAM 配置，还要检查混合访问模式。仍需检查原始 S3 位置和 Athena 查询结果存储桶的权限，否则用户可能绕过受治理的查询路径直接读取文件。

财务和营销检查应使用不同测试身份，并采用团队实际拥有的角色。财务身份可查询所需交易数据。营销身份可查询整理后的总额，尝试执行获批范围外的操作时应收到拒绝结果。验证被拒绝的原始查询没有生成测试身份能够访问的新输出。使用合成客户记录，并且训练导出不包含受保护列。记录测试身份可在语义层查询什么，以及可直接访问哪些 S3 前缀。

AWS Quick Sight 是 AWS Quick 的商业智能功能，早期资料使用名称 Amazon QuickSight。仪表板应设置数据集和查看者权限，并验证所选共享与数据配置支持的访问控制。检查获准的财务查看者和营销查看者看到的行，并确认仪表板来源遵循相同的数据边界。使用导入数据集时，应将刷新延迟与源查询性能分开测量。

在验收记录中保留分析师预期的读取操作。例如，财务可确认一个订单 ID 并核对每日总金额，营销则按门店比较销售笔数。将仪表板刷新时间与 Athena 执行时间一并记录。这样使用者便能将数字对应到特定的获准数据快照。

:::exam-lens 让服务承担数据湖中的适当职责
使用 Glue 编目和转换数据，使用 Athena 查询受支持的数据源；分析负载适合数仓时再使用 Redshift。Lake Formation 可管理受支持的已编目数据路径权限。只有在同时比较查询成本和访问结果后，才能认为数据湖变更完成。
:::
