---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: zh-hans
title: "AWS 上的数据库：RDS、Aurora、DynamoDB 与专用数据库引擎"
summary: "自管与托管数据库对比、关系型与 NoSQL 对比、缓存/图/文档各自对应的专用引擎，以及 AWS DMS 如何以极短停机时间迁移数据库。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 旅游预订平台数据库现代化
一家旅游预订平台在两台本地服务器上运行 Oracle，DBA 每季度要花两天打补丁和测试备份，去年一块磁盘故障还导致六小时宕机。与此同时，移动团队需要能在任意规模下以个位数毫秒响应的闪购购物车，反欺诈分析师需要查询共享银行卡与设备的关联关系网络。将每类访问模式匹配到 AWS **专用托管数据库**与 **AWS DMS**，即可告别季度补丁周末并将切换停机控制在 1 小时内。
:::

## EC2 自管数据库对比 AWS 托管数据库服务

仅当需要操作系统级访问或不支持的旧引擎时，才适合直接在 **Amazon EC2** 上运行数据库，因为 OS/引擎补丁、备份、复制与故障转移仍需客户自理。迁往 **AWS 托管数据库**则可将配置、硬件、补丁、自动备份和 Multi-AZ 故障转移交给 AWS，团队专注于模式设计、查询、加密与安全。

## AWS 专用数据库决策矩阵

| 工作负载 / 访问模式 | AWS 数据库服务 | 核心考试要点 |
|---|---|---|
| **托管关系型 SQL（6 大引擎）** | **Amazon RDS** | 支持 **MySQL、PostgreSQL、MariaDB、Oracle、Microsoft SQL Server、IBM Db2**；**Multi-AZ** = 高可用与自动故障转移；**Read Replicas** = 扩展读性能 |
| **云原生规模化 MySQL / PostgreSQL** | **Amazon Aurora** | 专为云打造；兼容 **MySQL** 和 **PostgreSQL**；跨多 AZ 自动扩容分布式存储；**Aurora Serverless** 自动扩缩计算 |
| **任意规模无服务器键值 / NoSQL** | **Amazon DynamoDB** | **无服务器 NoSQL**，任意规模**个位数毫秒**延迟；按需请求计费；**Global Tables** 支持跨 Region 复制 |
| **微秒级内存缓存** | **Amazon ElastiCache** | 托管 **Valkey**、Redis OSS 或 Memcached 缓存层（非权威主数据库） |
| **持久内存 Redis/Valkey 数据库** | **Amazon MemoryDB** | 兼容 Valkey / Redis OSS 且具备完整 Multi-AZ **持久性**的内存数据库 |
| **高度关联的图查询** | **Amazon Neptune** | 面向欺诈团伙、社交网络和知识图谱的托管**图数据库** |
| **兼容 MongoDB 的 JSON 文档** | **Amazon DocumentDB** | 支持 **MongoDB** 驱动的托管 JSON 文档数据库 |
| **PB 级分析数据仓库** | **Amazon Redshift** | 面向重型 BI 报表的列式 OLAP 数据仓库 |

## 使用 AWS Database Migration Service (AWS DMS) 降低停机时间

**AWS DMS** 在**源数据库保持在线并继续接收流量**的同时将其复制到 AWS（全量加载 + 持续变更数据捕获 CDC）。DMS 支持**同构**迁移（Oracle -> RDS Oracle）和**异构**迁移（Oracle -> Aurora PostgreSQL，需配合 **AWS Schema Conversion Tool / DMS Schema Conversion** 转换模式和存储过程）。

```bash
# 读取单个训练数据库实例的配置，此为只读请求。
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## 将故障转移保护与读取容量分开

标准 RDS Multi-AZ 数据库实例在另一个 Availability Zone 维护同步备用实例用于可用性与自动故障转移，**不能**作为读端点分担报表查询。Read Replica 采用异步复制来承载只读查询，数据可能略微滞后于主库。RDS Multi-AZ DB Cluster 则是另一种包含一个主写节点和两个可读故障转移节点的部署类型。

上述 CLI 输出表明实例在仿真 fixture 中处于可用状态、开启了 Multi-AZ 且不公开访问，但并不代表已实测过故障转移或查询延迟达标。`ledger-train` 与 `abcexample` 均为合成演示值。

## 将引擎迁移当作变更管理而非简单拷贝

运行中的 DMS 任务本身不能证明目标架构或应用已就绪。异构迁移（Oracle -> Aurora PostgreSQL）需提前使用 Schema Conversion Tool 转换并重点审查存储过程、数据类型与特有 SQL 语法。切换前请盘点表规模与依赖，在 CDC 追平后比对行数与业务读写，并约定最大复制延迟和最终冻结写入窗口。切忌在切换失败时让部分客户端写新库、部分写旧库，以免数据分叉。

```text
旅游预订平台数据库映射：
- 核心预订（Oracle） -> Amazon RDS for Oracle Multi-AZ（通过 AWS DMS 在线迁移）
- 闪购购物车         -> Amazon DynamoDB（按需无服务器 NoSQL）
- 热门会话与搜索缓存 -> Amazon ElastiCache (Valkey)
- 欺诈团伙识别       -> Amazon Neptune（图数据库）
```

:::predict 先预测再查看：一个 **Amazon RDS** 应用需要（1）某个 Availability Zone 故障时自动故障转移，以及（2）额外容量以承受 5 倍只读报表查询高峰且不压垮主库。哪两项不同的 RDS 功能可解决这两个需求？
**1. RDS Multi-AZ** 在另一个 Availability Zone 提供同步备用节点，用于**高可用性与自动故障转移**。**2. RDS Read Replicas** 通过异步复制分担并扩展**读密集型流量**。
:::

:::warning 数据库常见考试陷阱
- **混淆 RDS Multi-AZ 与 Read Replicas**：Multi-AZ = 可用性/故障转移；Read Replicas = 读扩展。
- **为复杂即席 SQL 连接查询选择 DynamoDB**：多表复杂 join 属于关系型 **RDS** 或 **Aurora**；**DynamoDB** 擅长大规模按键访问模式。
- **把 ElastiCache 当作持久化主数据库**：ElastiCache 是易失性缓存；需要持久化 Valkey/Redis 存储请选择 **MemoryDB**。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.4）检查点
- 快速匹配所有引擎：**RDS**（MySQL、PostgreSQL、MariaDB、Oracle、SQL Server、**Db2**）、**Aurora**（云原生 MySQL/PostgreSQL）、**DynamoDB**（无服务器 NoSQL、个位数 ms）、**ElastiCache**（Valkey/Redis/Memcached 缓存）、**MemoryDB**（持久内存）、**Neptune**（图）和 **DocumentDB**（兼容 MongoDB 的 JSON）。
- 区分 **Multi-AZ**（自动故障转移）与 **Read Replicas**（读扩展）。
- 最小停机迁移同构或异构数据库请选择 **AWS DMS**（跨引擎迁移时配合 **Schema Conversion Tool**）。
:::
