---
id: saa-l-3.3
exam: saa-c03
lang: zh-hans
title: "选择高性能数据库：引擎、关系型与非关系型及专用数据库选项"
summary: "选择契合数据模型与访问模式的数据库类型、服务与引擎。"
---

## 场景

一家移动游戏公司正在开发三项新功能：玩家档案与背包（每秒数百万次按玩家 ID 的查找，要求个位数毫秒级延迟）、持续更新并供所有玩家读取的排行榜，以及每天夜间关联数十亿条事件以分析留存趋势的报表作业。团队提议用一个大型 MySQL 数据库承载全部功能。您需要为每项需求匹配合适的数据存储与引擎。

## 核心知识

### 从访问模式出发

数据库选型取决于应用程序提出的问题类型。请评估以下维度：

- **数据模型**：带关系和关联的表、文档、键值、图、时间序列、宽列。
- **访问模式**：读密集型还是写密集型、点查还是复杂查询、OLTP（大量小型事务）还是 OLAP（大型分析扫描）。
- **一致性与事务**：强一致性、跨行或跨表的 ACID 事务。
- **规模与延迟**：数据量、每秒请求数、全球分布需求。
- **运维模型**：托管、无服务器、与现有引擎的兼容性。

### 关系型数据库：Amazon RDS 与 Aurora

**Amazon RDS** 托管 MySQL、MariaDB、PostgreSQL、Oracle Database、SQL Server 和 Db2：涵盖置备、打补丁、备份、Multi-AZ 与只读副本。您需要选择实例类与存储（gp3、io2 等）。**Amazon Aurora** 是兼容 MySQL 和 PostgreSQL 的 AWS 云原生关系型引擎。它将数据存储在可按分段自动增长（受支持的版本最高 256 TiB，限制取决于引擎版本）的分布式集群卷中，根据 AWS 的数据，其吞吐量可达标准 MySQL 和 PostgreSQL 的数倍。Aurora 还提供快速副本提升、Aurora 副本、Global Database、Serverless v2 以及面向 I/O 密集型工作负载的 Aurora I/O-Optimized。请将关系型数据库用于结构化数据、多表关联与事务处理。

**引擎选型**：在 MySQL 与 PostgreSQL 之间选择通常取决于现有技术栈与功能需求（PostgreSQL 拥有更丰富的数据类型和扩展，例如 PostGIS）。选择 Oracle 和 SQL Server 则是出于应用程序兼容性或软件许可考量。对于**同构迁移**（相同引擎，例如 Oracle 迁移到 RDS for Oracle），可使用原生工具或 AWS DMS。对于**异构迁移**（Oracle 迁移到 Aurora PostgreSQL），请使用 AWS Schema Conversion Tool 或 DMS Schema Conversion 配合 DMS 来迁移数据。

### 非关系型数据库：DynamoDB

DynamoDB 是一种无服务器键值与文档数据库，在任意规模下均可提供个位数毫秒级延迟，并具备自动多 AZ 复制能力。数据按**分区键**（及可选排序键）组织。使用主键进行查询时效率极高。请围绕访问模式而非实体来设计表结构，并通过选择高基数的键来避免热点分区。核心特性包括：**容量模式**（按需模式，按请求计费，适合不可预测流量；预置模式配合自动扩展，适合可预测流量）、全局二级索引、本地二级索引、**事务**、TTL、Streams、global tables、提供微秒级读取的 **DAX** 以及时间点恢复。DynamoDB 不适合即席关联查询和复杂分析。

### 其他专用数据库

| 需求 | 服务 |
|---|---|
| 内存缓存、排行榜、会话存储、亚毫秒级延迟 | Amazon ElastiCache（Redis OSS 或 Valkey、Memcached）、Amazon MemoryDB（持久的 Redis 兼容主数据库） |
| 面向结构化数据的分析与数据仓库 | Amazon Redshift（列式存储、大规模并行处理、Redshift Serverless、用于查询 S3 的 Spectrum） |
| 兼容 MongoDB 的文档存储 | Amazon DocumentDB |
| 宽列存储，兼容 Cassandra | Amazon Keyspaces |
| 图关系查询 | Amazon Neptune |
| 时间序列（IoT、监控指标） | Amazon Timestream for InfluxDB。Timestream for LiveAnalytics 仅供现有客户使用。 |
| 搜索与日志分析 | Amazon OpenSearch Service |

### 匹配场景需求

- 按 ID 查询玩家档案：**DynamoDB**（键值模型、可横向扩展、低延迟），必要时搭配 DAX。
- 排行榜：ElastiCache 或 MemoryDB 中的 Redis **有序集合（sorted set）**，可在内存中实时排名和更新。
- 留存报表：在 S3 数据之上使用 **Redshift** 或 Athena。繁重的分析查询不应在事务型数据库上运行。
- 需要事务与关系完整性的计费和购买记录：**Aurora** 或 RDS。

### 数据库容量规划

对于 RDS 和 Aurora，需选择实例类（vCPU 和内存）、存储类型与 IOPS。预置 IOPS（io2 或 io1）适合持续的高 I/O 负载。Aurora Serverless v2 以 Aurora 容量单位（ACU）衡量容量，并能以小步长自动扩展。对于 DynamoDB，容量按读写**容量单位**（预置模式）或按请求（按需模式）计量。1 个 RCU 为最高 4 KB 的项目提供每秒 1 次强一致性读取，1 个 WCU 为最高 1 KB 的项目提供每秒 1 次写入。最终一致性读取仅消耗一半的 RCU。请按峰值加未来增长进行规划，并启用自动扩展。

## 实践运作方式

为该游戏公司设计架构：

1. 创建名为 `Players` 的 DynamoDB 表，以 `playerId` 作为分区键，上线初期采用按需模式，启用时间点恢复，并为临时项目配置 TTL。
2. 如果档案读取占主导且需要微秒级延迟，则在前端部署 DAX。
3. 为排行榜创建一个 MemoryDB 或 ElastiCache for Redis 集群。使用 `ZADD` 和 `ZREVRANGE` 命令。
4. 通过 Amazon Data Firehose 将游戏事件流式传输到 S3，并使用 Redshift 或 Athena 进行留存分析查询。
5. 将支付数据保留在启用了 Multi-AZ 的 Aurora PostgreSQL 中，并使用读取器终端节点处理必须与事务保持一致的报表。

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

容量计算示例：以强一致性读取一个 6 KB 的项目，每次读取需要 2 个 RCU（6 除以 4 后向上取整）。在每秒 500 次读取的负载下需要 1,000 个 RCU；如果改用最终一致性读取，则只需要 500 个 RCU。

## 常见误区

- **用一个数据库承载所有工作负载。** 事务型、分析型与缓存需求各不相同。
- **像设计关系模式一样建模 DynamoDB。** 请从访问模式出发进行设计。
- **热点分区键。** 例如以日期作为键会导致写入高度集中。请添加后缀或选择分布均匀的键。
- **在 OLTP 数据库上运行分析查询。** 这会拖慢应用程序。请使用 Redshift、Athena 或只读副本。
- **未检查引擎变更就选择迁移工具。** 跨不同引擎迁移需要进行模式转换。
- **计算容量时忽略项目大小。** 较大的项目会成倍消耗容量单位。

## 考试重点

- 在 RDS、Aurora、DynamoDB、ElastiCache、Redshift 及其他专用数据库之间做出选择。
- 确定数据库引擎，包括对比 MySQL 与 PostgreSQL，以及区分同构与异构迁移。
- 规划容量：实例类、预置 IOPS、DynamoDB 容量模式与容量单位。
- 识别数据访问模式：读密集型、写密集型、键值访问、分析型。
- 为波动负载选择无服务器数据库选项。

## 总结

- 应根据数据模型与访问模式选择数据库，而非出于习惯。
- RDS 和 Aurora 服务于关系型工作负载。Aurora 额外提供云原生的扩展性与可用性。
- DynamoDB 是用于在任意规模下提供个位数毫秒级延迟的无服务器键值与文档存储。
- ElastiCache 和 MemoryDB 处理内存级需求。Redshift 处理分析工作负载。
- 同构迁移使用原生工具或 DMS。异构迁移需增加模式转换步骤。
- 通过实例类、IOPS 和容量单位进行容量规划。
