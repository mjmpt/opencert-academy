---
id: saa-l-3.5
exam: saa-c03
lang: zh-hans
title: "数据摄取与流处理：Kinesis、Firehose、MSK 与摄取模式"
summary: "根据频率、数据量、顺序性和消费方选择流处理与摄取服务，并保护摄取入口的安全。"
---

## 场景

一家智能计量公司每分钟从两百万台设备采集读数。分析团队希望在数秒内看到仪表盘更新，将每条记录的副本保存到 S3 以便后续分析，并在读数超出范围时触发告警。当前的架构将每条读数直接写入关系型数据库，在高峰负载下难以为继。您受命设计数据摄取层。

## 核心知识

### 摄取模式

根据数据的频率、体量以及所需的时效性选择摄取模式：

| 模式 | 频率 | 示例 | 服务 |
|---|---|---|---|
| 批处理 | 周期性（每小时、每天） | 数据库导出、日志、文件投放 | DataSync、Transfer Family、S3 上传、Glue、DMS |
| 微批或准实时 | 秒级到分钟级 | 写入数据湖的点击流 | Data Firehose |
| 流式（实时） | 持续、亚秒级 | IoT 遥测、欺诈检测、日志 | Kinesis Data Streams、MSK |
| 变更数据捕获（CDC） | 持续 | 数据库复制 | DMS、DynamoDB Streams |

摄取安全措施：对生产方进行身份验证（IAM、Cognito、用于 IoT 的 X.509 证书），使用 KMS 进行传输中和静态加密，通过 VPC 终端节点和资源策略限制访问入口，并对生产方和消费方应用最小权限原则。

### Amazon Kinesis Data Streams

Kinesis Data Streams 负责摄取并存储有序记录以支持重放。在预置模式下，流由**分片（shard）**组成，每个分片支持最高每秒 1 MB 或每秒 1,000 条记录的写入，以及最高每秒 2 MB 的读取。按需模式可自动扩展分片。**分区键（partition key）**决定数据落入哪个分片，具有相同分区键的记录保持顺序。默认保留期为 24 小时，最长可扩展至 365 天。消费方可通过 Kinesis Client Library、Lambda 事件源映射或**增强型扇出（enhanced fan-out）**读取数据，增强型扇出可为每个消费方提供专用的读取吞吐量。当您需要实时处理、重放、多个独立消费方和自定义逻辑时，请选择此服务。

### Amazon Data Firehose

Firehose（原名 Kinesis Data Firehose）是一项全托管的传输服务。它按大小或时间缓冲传入数据，可选地通过 Lambda 进行转换，转换格式（将 JSON 转为 Parquet 或 ORC），进行压缩，并将其传输到 S3、Redshift、OpenSearch Service、Splunk、Apache Iceberg 表以及 HTTP 终端节点。无需管理分片，传输为准实时（带有秒级至分钟级的缓冲）。它适合将流数据落盘到数据湖，但不支持重放或自定义消费方。

### Amazon MSK（托管 Apache Kafka 服务）

Amazon MSK 运行 Apache Kafka 集群（预置模式或无服务器模式）。当您已在使用 Kafka API、连接器和工具，或者需要大量主题和具有 Kafka 语义的消费组时，请选择它。MSK Connect 可运行 Kafka Connect 连接器。Kinesis 更易于运维，而 MSK 提供更好的兼容性。

### Amazon Managed Service for Apache Flink（托管 Apache Flink 服务）

Flink 使用 SQL 或 Java、Python 处理数据流，以计算窗口聚合、关联和异常检测。它从 Kinesis 或 MSK 读取数据，并将结果写入 S3、Kinesis、OpenSearch 或数据库。

### 服务对比

| 需求 | 选择 |
|---|---|
| 实时自定义处理、重放、多个消费方 | Kinesis Data Streams |
| 零代码将流数据加载到 S3 或 Redshift | Data Firehose |
| 现有的 Kafka 应用 | Amazon MSK |
| 面向流数据的窗口分析 | Managed Service for Apache Flink |
| 解耦的工作队列，无需跨消费方保序 | SQS |
| 需要协议支持和规则引擎的 IoT 设备 | AWS IoT Core |

### 容量评估

估算吞吐量：每秒记录数乘以单条记录大小。对于智能电表集群，200 万台设备每分钟发送一条 500 字节的读数，约为每秒 33,333 条记录，吞吐量约为每秒 16.7 MB。 采用预置模式时，每个分片每秒 1,000 条记录的上限要求至少配置 34 个分片。按每秒 1 MB 的数据量上限计算只需要 17 个分片，但必须同时满足两个限制。为峰值和分区键分布不均留出余量。按需模式下也要检查配额和热点键。 监控 `WriteProvisionedThroughputExceeded` 和 `GetRecords.IteratorAgeMilliseconds` 以察觉延迟积压。

## 实践运作方式

面向该计量公司的设计方案：

1. 设备通过 AWS IoT Core 发布数据。IoT 规则将每条读数写入一个 Kinesis 数据流（按需模式），以设备 ID 作为分区键。
2. 一个 Lambda 消费方（或 Flink 应用程序）评估阈值并向 SNS 发布告警。
3. Data Firehose 作为消费方从同一数据流读取数据，以 5 分钟缓冲将按日期分区的 Parquet 文件传输到 S3。
4. 仪表盘读取 Flink 写入 OpenSearch Service 或 DynamoDB 的聚合结果。
5. 所有生产方和消费方均使用遵循最小权限原则的 IAM 角色。数据流使用客户托管的 KMS 密钥加密。接口 VPC 终端节点确保消费方流量保持私有。

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Firehose 传输流配置摘要：源为 Kinesis 数据流，使用 Glue 表结构将记录格式转换为 Parquet，目标 S3 前缀为 `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`，缓冲区为 128 MB 或 300 秒，采用 Snappy 压缩。

选择摄取服务时，还需根据预期体量估算成本：Kinesis Data Streams 按分片或按需吞吐量计费，Firehose 按摄取和处理的数据量计费，而 MSK 按代理实例和存储计费。使用真实数据进行小规模概念验证比凭空估算更准确。

## 常见误区

- **将每个事件直接写入数据库**：应使用流或队列吸收峰值流量。
- **分区键选择不当**：低基数键会导致热点分片和限流。
- **在需要重放或自定义消费方时使用 Firehose**：应改用 Data Streams。
- **预置分片容量不足**：需考虑峰值和键分布不均，或改用按需模式。
- **忽视消费方延迟**：关注迭代器年龄（iterator age）。消费过慢会导致数据在保留期过期后丢失。
- **开放未受保护的摄取终端节点**：必须强制执行身份验证和加密。

## 考试重点

- 根据延迟、重放和消费方需求，选择 Kinesis Data Streams、Firehose、MSK 或 SQS 进行摄取。
- 根据吞吐量确定流容量并选择合适的分区键。
- 选择正确的摄取模式：批处理、微批或流式处理。
- 使用 IAM、KMS 和 VPC 终端节点保护摄取安全。
- 设计既能将数据落盘到数据湖又能支持实时告警的流式架构。

## 总结

- 根据频率和体量选择摄取模式。
- Kinesis Data Streams 存储有序记录，支持重放和多个消费方。
- Firehose 支持数据转换与格式转换，并将流数据直接传输到 S3、Redshift 等目标。
- MSK 提供托管 Kafka，Flink 用于处理流数据。
- 根据每秒记录数和记录大小确定分片数量，并使用高基数分区键。
- 保障生产方、消费方和终端节点的安全。
