---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: zh-hans
title: "AWS 分析服务：Kinesis、Glue、Athena、Redshift、EMR 与 AWS Quick"
summary: "从采集流式数据到编目、查询、数仓与仪表板的分析链路，以及如何在 Athena、Redshift、EMR 和 OpenSearch 之间做出选择。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保险数据湖与车联网遥测流水线
保险公司在 Amazon S3 中存有六年期的 CSV 与 Parquet 理赔文件，业务经理若不等待开发排期一周便无法查询。与此同时，40,000 辆投保车辆每隔数秒上传驾驶遥测数据，要求分钟级安全告警；财务部则需要月度区域成本仪表板。串联 AWS 五阶段分析链路即可优雅解决实时流与无服务器 SQL 报表需求。
:::

## AWS 分析链路如何从原始事件流向仪表板

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "从实时车辆遥测与 S3 数据湖到 SQL 查询和 AWS Quick Sight 仪表板",
  "caption": "Kinesis 与 Data Firehose 将实时数据流写入 S3，AWS Glue 编目并将 CSV 转换为 Parquet，Amazon Athena 在 S3 上执行无服务器 SQL，AWS Quick Sight 渲染管理层仪表板。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "kin", "role": "实时流", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "数据湖", "label": "Amazon S3" },
    { "id": "glue", "role": "编目与 ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "无服务器 SQL", "label": "Amazon Athena" },
    { "id": "qs", "role": "BI 仪表板", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "投递数据流" },
    { "from": "s3", "to": "glue", "label": "爬取并转 Parquet" },
    { "from": "glue", "to": "ath", "label": "Data Catalog 表" },
    { "from": "ath", "to": "qs", "label": "可视化报表" }
  ],
  "steps": [
    {
      "label": "1. 采集并实时响应数据流（Kinesis + Data Firehose）",
      "note": "Amazon Kinesis Data Streams 接收 40,000 辆车的实时读数供 Lambda 在数秒内标记急刹，Amazon Data Firehose 则持续将原始流投递到 Amazon S3。",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "分钟内告警", "s3": "原始数据湖落盘" },
      "badge": "数据到达时需实时处理请选择 Kinesis"
    },
    {
      "label": "2. 推断表结构并转换为 Parquet（AWS Glue）",
      "note": "无服务器 AWS Glue Crawlers 推断表结构写入 Glue Data Catalog，夜间 Glue ETL 作业将庞大的 CSV 转为压缩分区 Parquet。",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> 分区 Parquet" },
      "badge": "Parquet + 分区大幅降低后续 SQL 扫描成本"
    },
    {
      "label": "3. 直接在 S3 上运行按查询付费 SQL（Amazon Athena）",
      "note": "Amazon Athena 基于 Glue Data Catalog 直接对 S3 执行标准 SQL，无需管理服务器或加载数据，仅按扫描 TB 计费。",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "按查询付费 SQL" },
      "badge": "高并发重型 BI 数仓请选择 Amazon Redshift"
    },
    {
      "label": "4. 共享浏览器 BI 仪表板（AWS Quick Sight）",
      "note": "AWS Quick Sight 直连 Athena、Redshift 或 S3，财务经理无需编写 SQL 或访问原始存储桶即可浏览区域成本图。",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "财务仪表板在线" },
      "badge": "无需把原始数据导到电子表格即可可视化答案"
    }
  ]
}
```

## 在 AWS 分析与查询服务之间选择

| 分析需求 | AWS 服务 | 关键考试区分点 |
|---|---|---|
| **实时流式采集与处理** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | 亚秒级流告警（Kinesis）与托管流投递至 S3/Redshift/OpenSearch（Firehose） |
| **无服务器 ETL 与元数据 Data Catalog** | **AWS Glue** | Crawler 推断模式写入 **Data Catalog**；无服务器 **ETL** 将 CSV 转为 Parquet |
| **直接在 S3 上执行即席无服务器 SQL** | **Amazon Athena** | 零服务器、零加载；**按查询扫描数据量计费** |
| **PB 级列式数据仓库** | **Amazon Redshift**（含 Redshift Serverless） | 跨大型结构化表的高并发复杂分析 SQL 报表 |
| **托管 Apache Spark / Hadoop 大数据** | **Amazon EMR** | 开源大数据处理框架（Spark、Hadoop、Hive） |
| **全文检索与应用日志分析** | **Amazon OpenSearch Service** | 搜索引擎与交互式运维日志仪表板 |
| **商业智能（BI）仪表板** | **AWS Quick Sight** | 无服务器浏览器仪表板与 AI 辅助 BI 分析 |

```sql
-- 无服务器 Amazon Athena 查询，仅扫描 S3 中 2026 年的 Parquet 分区
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict 先预测再查看：分析师每周需对已在 Amazon S3 中的 Parquet 文件运行十次零服务器即席 SQL 查询；另一团队每日在 50 TB 结构化数仓表上运行重型高并发 BI 报表。请分别为两个团队匹配 AWS 服务。
**1. Amazon Athena** 用于直接在 S3 上运行偶尔发生的无服务器按查询付费 SQL。**2. Amazon Redshift** 用于重型、高并发的结构化数据仓库分析。
:::

:::warning 分析服务常见考试陷阱
- **用 Amazon Athena 做亚秒级实时遥测告警**：Athena 查询的是已落盘 S3 对象；实时流事件请选 **Amazon Kinesis Data Streams**。
- **把 AWS Quick 当作数据库**：**AWS Quick Sight** 是构建在 Athena、Redshift 或 S3 之上的 **BI 可视化与仪表板服务**。
- **跳过 Glue ETL / Parquet 转换**：在 Athena 中直接扫描未压缩 CSV 会同时推高延迟和每 TB 扫描费用。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.7 分析）检查点
- 清晰匹配全部七项服务：**Kinesis / Firehose**（实时流）、**AWS Glue**（无服务器 ETL + Data Catalog）、**Athena**（S3 上按扫描付费的无服务器 SQL）、**Redshift**（PB 级列式数仓）、**EMR**（托管 Spark/Hadoop）、**OpenSearch Service**（搜索与日志分析）以及 **AWS Quick Sight**（AWS Quick 平台内的 BI 仪表板）。
:::


## 在不触发新查询的前提下检查 Athena 执行记录

若月度报告扫描了 18 GiB 而非预期的 2 GiB，请先用 `get-query-execution` 读取已完成查询的元数据（不会执行 SQL 也不会再次计费）：

```bash
# 读取已完成训练查询的元数据，不执行 SQL。
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

请重点比对 `ScannedBytes` 与预期分区和日期范围。同时牢记产品命名：**AWS Quick Sight** 是商业智能与仪表板功能，隶属于更广泛的 **AWS Quick** 平台，且既有 API 与集成仍保留 `quicksight` 命名空间。试点验收时请核对账号、月份、币种、成本维度及数据源刷新时间戳。

:::predict 月度仪表板较慢，工程师需确认之前的 Athena 查询是否完成以及扫描了多少源数据。哪条命令属于只读检查？什么操作才会真正产生扫描费用？
使用带已知执行 ID 的 `aws athena get-query-execution` 查看已保存状态与扫描统计，不会执行 SQL。提交或重新运行查询才会处理数据并产生 Athena 查询费用。
:::

:::warning 不要将元数据检查误认为查询测试
成功调用 `get-query-execution` 仅证明调用者可读取该条执行记录，不会重跑 SQL、验证当前表数据或保证新报表扫描相同字节数。
:::

:::exam-lens clf-3.7 目标的分析服务识别
Kinesis Data Streams 支持实时流摄取与处理；Data Firehose 向目标投递流数据；Glue 负责编目与转换；Athena 为常用于 S3 的无服务器 SQL；Redshift 为数据仓库；EMR 运行大数据框架；OpenSearch 支持搜索与运维分析。AWS Quick 是更广泛的平台，AWS Quick Sight 是其中的 BI 与仪表板功能；Athena `GetQueryExecution` 只读元数据，不执行 SQL。
:::
