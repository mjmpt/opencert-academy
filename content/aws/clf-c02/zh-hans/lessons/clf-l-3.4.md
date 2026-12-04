---
id: clf-l-3.4
exam: clf-c02
lang: zh-hans
title: "AWS 上的数据库服务：RDS、Aurora、DynamoDB 与专用引擎"
summary: "自管数据库与托管数据库的对比、关系型与 NoSQL 的区别、缓存、图或文档场景应选哪种专用引擎，以及 AWS DMS 如何以极短停机时间迁移数据库。"
---

## 场景

一家旅游预订公司在自有数据中心的两台服务器上运行 Oracle。数据库团队每季度要花两天时间打补丁和检查备份，去年一块故障硬盘还引发了六小时宕机。新的移动应用需要一个购物车存储，要求在任意规模下（包括秒杀活动期间）都能在几毫秒内响应。反欺诈团队则希望找出共享银行卡、设备和地址的关联账户团伙。数据负责人收到一张工单：“为每项需求推荐一款数据库，并提出将 Oracle 迁移上云且停机时间少于一小时的方案。”

## 核心知识

### 自管还是托管

在 AWS 上运行数据库有两种方式。

| 方式 | 您管理的内容 | AWS 管理的内容 | 何时选择 |
|---|---|---|---|
| **在 Amazon EC2 上运行数据库** | 引擎安装、补丁、备份、复制、故障转移、操作系统 | 硬件、虚拟化管理程序 | 非常见引擎或版本、需要操作系统级访问权限 |
| **托管数据库服务** | 模式、数据、用户、性能调优及自定义设置 | 预置、补丁、备份、故障转移、硬件 | 绝大多数工作负载，以消除日常运维负担 |

每季度耗费整个周末的补丁与备份检查，正是托管服务能够消除的重复工作。

### 关系型数据库：Amazon RDS

**关系型数据库**以包含行和列的表存储数据，强制维护表间关系，并使用 SQL 查询。**Amazon Relational Database Service (Amazon RDS)** 以托管服务方式运行关系型引擎，支持 MySQL、PostgreSQL、MariaDB、Oracle、Microsoft SQL Server 和 IBM Db2。RDS 自动处理：

- **自动备份**（支持时间点恢复）以及手动快照。
- 在您选定的维护窗口内执行**补丁更新**。
- **Multi-AZ 部署**：在另一个 Availability Zone 中维护备用实例并支持自动故障转移。
- **只读副本（Read replicas）**：承接读取流量以减轻主库压力的副本。

### Amazon Aurora

**Amazon Aurora** 是 AWS 为云原生环境打造的关系型数据库引擎，兼容 **MySQL** 和 **PostgreSQL**。其存储层跨多个 Availability Zones 分布并自动扩展。**Aurora Serverless** 可随需求自动调节容量。当您需要 MySQL 或 PostgreSQL 兼容性，同时希望获得比标准 RDS 引擎更高的性能与可用性时，请选择 Aurora。

### NoSQL：Amazon DynamoDB

**NoSQL** 数据库以键值对或文档等灵活格式存储数据，并支持水平扩展。**Amazon DynamoDB** 是一款面向键值和文档数据的**无服务器 NoSQL** 数据库。您只需创建表并指定主键，无需管理服务器或实例规格。它在任意规模下都能提供个位数毫秒级性能。**按需（On-demand）**容量按请求计费，**全局表（global tables）**可跨 Region 复制数据。购物车场景非常适合 DynamoDB。

### 专用数据库

| 需求 | 服务 | 说明 |
|---|---|---|
| 内存缓存、会话存储 | **Amazon ElastiCache** | 支持 Valkey、Redis OSS 或 Memcached；在数据库前端提供微秒级读取 |
| 持久化内存数据库 | **Amazon MemoryDB** | 兼容 Valkey 与 Redis OSS，同时具备数据持久性 |
| 图关系查询 | **Amazon Neptune** | 反欺诈团伙识别、社交网络、推荐图谱 |
| 兼容 MongoDB 的 JSON 文档 | **Amazon DocumentDB** | 使用 MongoDB 驱动的文档工作负载 |
| 用于分析的数据仓库 | **Amazon Redshift** | 大规模分析查询，将在分析课程中介绍 |

### 关系型与 NoSQL 对比

| 问题 | 关系型（RDS、Aurora） | NoSQL（DynamoDB） |
|---|---|---|
| 数据结构 | 固定模式、关联表 | 灵活数据项、按键访问 |
| 查询方式 | 复杂连接与即席 SQL | 已知的按键访问模式 |
| 扩展方式 | 以垂直扩展为主，辅以只读副本 | 水平扩展，几乎无上限 |
| 典型用途 | 订单、财务、ERP | 购物车、会话、用户画像、游戏状态 |

### 迁移数据库：AWS DMS

**AWS Database Migration Service (AWS DMS)** 将数据从源数据库迁移到 AWS 上的目标数据库。迁移期间源数据库保持可用，且 DMS 可持续复制增量变更直到切换，从而大幅缩短停机时间。它既支持**同构**迁移（Oracle 到 Oracle），也支持**异构**迁移（Oracle 到 Aurora PostgreSQL）。对于异构迁移，**AWS Schema Conversion Tool** 和 DMS Schema Conversion 可用于转换数据库模式和代码对象。

## 实践运作方式

数据负责人编写了如下方案建议。

```text
Need                          Service                       Reason
Booking database (Oracle)     Amazon RDS for Oracle,        Same engine, patching and
                              Multi-AZ                      backups handled, standby in 2nd AZ
Shopping cart                 Amazon DynamoDB, on-demand    Milliseconds at any scale,
                                                            no servers, pay per request
Session and search cache      Amazon ElastiCache (Valkey)   Microsecond reads for hot data
Fraud rings                   Amazon Neptune                Graph queries across shared
                                                            cards, devices and addresses
Migration                     AWS DMS, full load plus       Source stays live, cutover in
                              ongoing replication           a short change window
```

### Oracle 切换计划

1. 创建启用 Multi-AZ 的 RDS for Oracle 实例，设置备份保留期以及避开预订高峰的维护窗口。
2. 创建 DMS 复制实例、源和目标端点，以及包含**全量加载加变更数据捕获（CDC）**的迁移任务。
3. 在旧服务器继续处理预订的同时完成全量加载，随后 DMS 持续应用增量变更。
4. 在变更窗口内停止对源库写入，等待 DMS 应用完最后一批变更，将应用指向 RDS 端点并进行验证。
5. 将旧服务器设为只读并保留一周作为回退保障。

### 团队仍需自主决定的配置项

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

该命令展示了托管服务仍要求您决定的内容：引擎、规格、存储容量、Multi-AZ、备份保留期和加密。主密码托管在 AWS Secrets Manager 中，而不会直接出现在命令行里。

## 常见误区

- **为了省钱在 EC2 上自建数据库却忽略人力成本。** 补丁、备份和故障转移都是实打实的工作量；RDS 会为您承担这些工作。
- **混淆 Multi-AZ 与只读副本。** Multi-AZ 用于提供带自动故障转移的高可用性。只读副本用于扩展读取性能。
- **用 DynamoDB 处理复杂多表连接和即席报表。** NoSQL 适合已知的按键访问模式；关系型数据库才适合复杂查询。
- **以为 Aurora 是一种全新的 SQL 方言。** 它兼容 MySQL 和 PostgreSQL。
- **把 ElastiCache 当作主数据源。** 它是缓存层；权威数据仍应保存在数据库中。

## 考试重点

- 说明在 EC2 上自建数据库与托管数据库服务的区别。
- 为关系型需求选择 RDS 或 Aurora，为无服务器 NoSQL 需求选择 DynamoDB。
- 将专用需求准确匹配到 ElastiCache、MemoryDB、Neptune 和 DocumentDB。
- 掌握 Multi-AZ 与只读副本各自提供的能力。
- 识别 AWS DMS 用于以极低停机时间迁移数据库，包括跨引擎异构迁移。

## 总结

- 托管数据库将预置、补丁、备份和故障转移工作从团队中剥离。
- RDS 支持 MySQL、PostgreSQL、MariaDB、Oracle、SQL Server 和 Db2；Aurora 是 AWS 兼容 MySQL 与 PostgreSQL 的云原生引擎。
- DynamoDB 是无服务器 NoSQL 数据库，在任意规模下均提供个位数毫秒级性能。
- ElastiCache 负责缓存，Neptune 负责图关系，DocumentDB 负责兼容 MongoDB 的文档数据。
- AWS DMS 可在源库保持在线的情况下完成数据库迁移。
