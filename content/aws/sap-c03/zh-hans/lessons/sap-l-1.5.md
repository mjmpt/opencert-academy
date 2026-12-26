---
id: sap-l-1.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: zh-hans
title: 按访问模式选择存储与数据库服务
summary: S3 是对象，EBS 是块，EFS 与 FSx 是共享文件。 RDS 与 Aurora 服务关系工作负载，DynamoDB 大规模服务键访问。 专用存储存在于搜索、图、文档和仓库。 副本滞后和分区热点是设计约束，不是意外。 题干中的访问模式决定服务，而不是熟悉程度。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
  title: What is Amazon Elastic File System (AWS)
  checked: 2026-12-10
  expect:
  - elastic file system
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
一个平台支持产品目录、用户会话、夜间报表、一个遗留文件共享和带混合读的面向客户 API。当前设计把一切放在一个关系实例和一台大文件服务器上。报表拖慢 API，文件锁阻塞剪辑人员，会话读取成本过高。您需要由访问模式而不是熟悉程度驱动的服务选择。
:::

## 核心知识

### 按接口和共享模型划分存储服务

Amazon S3 以 HTTP API 存储对象，可扩展到极大容量，并提供从频繁访问到归档层、检索成本和延迟各异的存储类。它适合备份、媒体、数据湖和静态内容，且没有 POSIX 文件语义，因此需要文件锁和目录操作的应用不应直接放那里。Amazon EBS 提供一次附加到一个实例的块卷，用于需要块设备的启动卷和数据库。Amazon EFS 提供以 NFS 供许多实例挂载同一文件系统一个共享弹性文件系统，适合应用文件共享和内容管理。Amazon FSx 为 Windows、Lustre 高性能计算和 NetApp ONTAP 工作负载提供托管文件系统，各有其特定协议需求。

接口和共享所决定的，比容量更多。块卷不能仅因共享方便就由许多实例共享。跨区共享文件系统适合在迁移期间仍需要共享文件的无状态层。对象存储适合按键以整体对象写入和读取的数据。生命周期和版本也不同：S3 版本管理和生命周期规则管理对象代际和存储类迁移，文件系统则依赖具体服务的快照和复制功能。考试期待考生阅读题干中的访问模式，例如许多实例、POSIX 锁或整体对象检索，并把它匹配到原生支持它的接口。

### 按查询和一致性模型划分数据库服务

Amazon RDS 为 MySQL、PostgreSQL、MariaDB、Oracle 和 SQL Server 提供托管关系数据库，带 Multi AZ 可用性部署和读扩展的只读副本。Amazon Aurora 是兼容 MySQL 和 PostgreSQL、带分布式存储层的关系服务，复制快、存储自动增长，适合需要比单个 RDS 实例更多规模的高可用关系工作负载。Amazon DynamoDB 是无服务器键值和文档数据库，按主键访问条目，规模任意，可选全球表和流，适合会话存储、按标识的产品查询和事件表。Amazon ElastiCache 提供托管 Redis 或 Memcached 内存存储，在较慢源之前实现亚毫秒读取和会话缓存。

在核心三者之外，专业考试期待知晓专用存储：DocumentDB 服务 MongoDB 兼容文档工作负载，Neptune 服务图关系，Amazon OpenSearch Service 服务全文搜索和日志分析，Amazon Redshift 服务分析查询的列式仓库。选择问题总是题干所述主导访问模式：键查询、带事务的关系连接、全文搜索、图遍历、列扫描或缓存查询。把每种模式强行放一个关系实例，会重现场景故障：报表扫描与同一计算资源上的事务读竞争。分离运营和分析存储，并缓存热点读，是第一个设计动作。

### 选择带来的性能行为

每种服务都有设计必须尊重的特征性能行为。DynamoDB 性能取决于分区键分布，避免热点分区，并使预置或按需容量匹配流量形态。RDS 和 Aurora 用副本读扩提高读取吞吐，但副本异步更新，因此读写一致模式应落在主库。ElastiCache 只有当工作集装得进内存且应用能优雅处理缓存未命中时才有帮助。S3 请求率和前缀行为在极高操作数时重要，S3 前的 CloudFront 缓存对合适内容可把重复读取完全从源站移除。

延迟预算和服务类型一样决定放置。应用层同区旁的缓存，比跨区数据库调用答得更快。同 Region 只读副本服务报表，无需跨 Region 搬数据。全球 API 的跨 Region 读取，可能需要全球表或区域复制存储，并明确接受一致性。成本遵循同样选择：预置容量为闲置吞吐付费，按需容量在高稳态速率下按请求收费，内存存储无论查询与否都按节点小时收费。专业答案量化访问模式，写明它在当前服务上造成的瓶颈，并选择能消除该瓶颈的服务行为。

## 实践运作方式

按模式拆分环境：目录文档和会话进 DynamoDB，报表进副本或仓库，文件进 EFS，档案进 S3。命令块创建将按键持有会话和目录查询的 DynamoDB 表。

```bash
aws dynamodb create-table --table-name sessions --attribute-definitions AttributeName=sessionId,AttributeType=S --key-schema AttributeName=sessionId,KeyType=HASH --billing-mode PAY_PER_REQUEST --region us-east-1
```

步骤 1：记录每数据集的主导访问模式：主键查询、关系事务、文件共享、全文搜索、分析扫描，或亚毫秒缓存读。此清单而非厂商偏好驱动服务映射。

步骤 2：把会话和按键目录查询移到键按查询模式设计的 DynamoDB 表，下游处理必须对变更做出反应而不必轮询时启用流。

步骤 3：把共享文件工作负载移到应用层挂载的 EFS，把冷工件经生命周期规则分层进 S3 存储类。块语义需要处把启动卷和数据库卷保留在 EBS。

步骤 4：把报表读取从事务主库移到只读副本或仓库副本，并在剩余热点关系读取前放 ElastiCache，测试回数据库的未命中路径。

### 对比

| 工作负载模式 | 合适服务 | 契合为何重要 |
| --- | --- | --- |
| 整体对象、媒体、备份、档案 | 带存储类的 Amazon S3 | 对象 API、规模和生命周期成本层 |
| 许多实例的共享文件 | 按协议的 Amazon EFS 或 FSx | 并发挂载和文件语义 |
| 关系事务和连接 | RDS 或 Aurora | 带托管可用性选项的 ACID 行为 |
| 任意规模键值查询 | DynamoDB | 按主键无服务器访问条目 |
| 全文搜索和日志分析 | OpenSearch Service | 关系扫描无法匹配的倒排索引搜索 |

### 案例复盘：将事务路径与各类支撑模式分别规划

平台的症状表明，服务选型迎合的是基础设施便利，而不是访问行为。先做简要盘点：会话读取需要基于键的低延迟路径；目录 API 需要事务型权威数据源；编辑人员需要共享文件语义；报告需要分析型扫描；旧文件共享则需要迁移或兼容性决策。只有先定义键设计、过期时间以及会话不存在时的处理方式，才迁移会话数据。关系一致性和联接不可或缺时，将事务保留在 RDS 或 Aurora 上；避免在 API 高峰期间把报告扫描也压到同一个主库上。只读副本或数据仓库副本可以服务报告，同时要记录业务对数据新鲜度的要求。EFS 或合适的 FSx 选项可用来解决并发文件访问，方式不同于 S3 对象存储；生命周期分层可以降低已完成制品的成本，但应在方案中说明取回特性。仅在测得热点读取后添加 ElastiCache，并测试缓存未命中时回退到数据库的路径。迁移后按访问模式检查 API 延迟、锁争用、副本延迟、缓存命中率和成本。

:::predict 报告扫描拖慢客户 API，文件锁让编辑人员停滞，会话查询也给关系型主库带来负担；架构审核应提出怎样的服务映射？
按访问模式拆分：关系型事务保留在 RDS 或 Aurora 上，通过只读副本或数据仓库副本处理报告，使用 EFS 或合适的 FSx 服务支持共享文件，并采用专为此设计的 DynamoDB 模式存储基于键的会话。只有测得热点读取后才考虑 ElastiCache，并验证缓存未命中时的处理路径。
:::

:::warning 常见误区
- 团队熟悉 SQL，就把每种访问模式强行放一个关系实例。
- 把需要锁和目录语义的文件直接存为 S3 对象。
- 把一个 EBS 卷挂到许多实例并期待共享文件行为。
- 需要主库的读写一致流却从异步副本读取。
- 设计 DynamoDB 键时不考虑真实流量形态下的热点分区。
:::

:::exam-lens 考试重点
- 按接口、共享模型和生命周期行为匹配存储。
- 按主导查询模式匹配数据库：键、关系、搜索、图或扫描。
- 把分析读与事务主库分离。
- 尊重服务性能行为，例如副本滞后和分区分布。
- 在应用附近缓存热点读，并测试缓存未命中路径。
:::

## 总结

- S3 是对象，EBS 是块，EFS 与 FSx 是共享文件。
- RDS 与 Aurora 服务关系工作负载，DynamoDB 大规模服务键访问。
- 专用存储存在于搜索、图、文档和仓库。
- 副本滞后和分区热点是设计约束，不是意外。
- 题干中的访问模式决定服务，而不是熟悉程度。
