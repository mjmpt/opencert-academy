---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: zh-hans
title: "高性能数据库选择：引擎、关系型与非关系型及专用选项"
summary: "根据数据模型、访问模式和新鲜度要求选择数据库，并验证代表性查询的成本。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 游戏上线混合了四种数据库工作负载
一款手机游戏需要按玩家 ID 查询档案、维护已购道具的库存账本、显示排行榜，并生成夜间留存报告。初始原型将这些内容都放在一个 MySQL 实例中。报告扫描大量数据，在晚间高峰拖慢档案请求。架构工单要求为每条流程设计适当数据模型并进行性能验证。
:::

## 先写清楚读写契约

描述应用在请求数据前已知的信息。档案查询已知玩家 ID，只读取一个项目。排行榜查询前一百名分数，并能容忍短暂更新延迟。购买需要将订单和库存变更一起记录。留存报告会扫描事件历史、分组记录并连接多个数据集。每种操作的请求形式和一致性要求不同。把一种操作的 schema 直接复制到其他系统，可能让新的读写路径成本过高或难以验证。

| 操作 | 候选方案 | 评估理由 |
|---|---|---|
| 通过稳定标识获取或更新单个玩家 | DynamoDB | 直接读取项目，并可将流量分布到大量玩家键 |
| 记录购买并对账相关库存 | Amazon RDS 或 Amazon Aurora | 关系 schema、join、约束和事务语义 |
| 在内存中快速读写分数排名 | ElastiCache 兼容引擎或 MemoryDB | 判断需要额外缓存还是需要耐久的主内存数据库 |
| 扫描并汇总留存历史 | Redshift，或采用 Athena 和 S3 的分析设计 | 分析工作可与档案和购买路径独立运行 |

Amazon RDS 提供托管关系型引擎。依据应用兼容性、SQL 功能和迁移要求选择引擎。Aurora 提供兼容 MySQL 和 PostgreSQL 的引擎，以及分布式集群卷。支持的集群最大卷容量取决于引擎版本。AWS 当前文档对兼容版本列出最高 256 TiB，对其他版本列出包括 128 TiB 在内的较低限制。规划时要用准确引擎版本核实扩展和大小限制。若读取必须反映刚提交的购买，应使用集群 writer。

排行榜可使用有序集合保存分数并执行排名操作。检查两名玩家同分和更新重复到达时的行为。决定排行榜是否可从持久保存的对局结果重建。可重建的排名可以放在缓存后面；若有状态服务将内存数据结构作为主数据库，则需设计耐久性。Amazon MemoryDB 兼容 Valkey 和 Redis OSS。将所选引擎及命令版本与应用客户端对照，并使用有代表性的排名查询进行基准测试。

专用数据存储可直接表达其他访问模式。Amazon Neptune 适用于关系遍历。Amazon DocumentDB 适用于经功能兼容性评估后支持的 MongoDB 兼容文档工作负载。Amazon OpenSearch Service 适用于搜索和日志分析。时间戳指标可评估时序存储。Amazon Timestream for LiveAnalytics 于 2025 年 6 月停止接受新客户，新部署应检查可用的时序方案。

## 使用有代表性的 DynamoDB 键测量读取容量

围绕服务已知的键设计档案表。若分区键为 `playerId`，一次请求即可获取该玩家项目。若表还使用 sort key，`GetItem` 必须同时提供两部分。若支持人员需要按其他键列出许多玩家，应建立合适查询路径，并将其成本和写入影响纳入设计。不要让某个繁忙日的所有事件都集中到一把键上。不同键值较多，只有真实流量确实分散时才有帮助。

[AWS CLI DynamoDB GetItem 示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) 会获取一个项目并报告消耗的读取容量。下面的只读改编假设已有训练表，字符串分区键为 `playerId`，且没有 sort key。替换表名、测试玩家 ID 和 Region。示例计算使用实测大小在 4 KB 到 8 KB 之间的可丢弃档案项目。

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

[DynamoDB 读写指南](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) 按 4 KB 单位计算读取。6 KB 项目向上取整为两个单位。此例中强一致读消耗两个单位，同一项目的最终一致读消耗一个，等效大小的事务读消耗四个。预置模式下，每秒约 500 次此类强一致读取需要 1,000 个读取容量单位。表其他部分和索引的流量也需要容量。只读命令投影实际消耗量，不会打印档案内容。

当到达模式难以预测时，按需容量较方便，但仍受配额和扩展行为约束，应测试预期突发并监控限流和请求延迟。预置模式可为稳定需求定义容量并使用 Auto Scaling。两种模式都应建模项目大小分布、峰值吞吐量及索引写放大。只用小型档案进行的负载测试，不能代表含大型库存属性的生产表。

对于库存设计，要比较加载含全部历史项目的玩家档案，与通过一个键只获取当前装备的成本。如果限制检查和大多数游戏界面只需要当前装备，可将其与已归档装饰品分开放在不同项目中。使用实际序列化属性大小测量。检查玩家数据是否能留在第一个读取单位边界内，以及新增道具后会怎样。跨项目变更仍需保留事务或验证规则。

## 通过事务和分析检查服务边界

演练期间创建合成支付和库存变更，按照约定的事务契约验证应用是否一起记录两者。使用合适的一致性设置检查档案读取。将同一对局结果执行两次，确认排行榜遵循预期更新策略。使用一组已知的小型事件运行留存查询，再测试接近生产规模的数据。记录解析和拒绝的记录数，以及报告截止时间，以便独立验证数据库和分析行为。

要将重新设计的应用与旧原型比较，应在同一受控玩家流量下运行留存报告，分别测量报告耗时和档案请求延迟。改变档案数据库规格前，检查共享摄取依赖是否已饱和。即使部分输入迟到，也要确认隔离的夜间报告使用了预期购买和玩家历史。

若点查询目标是微秒级延迟，应先测量可重复且能容忍最终一致性的读取比例，再考虑加速器。缓存未命中或强一致读仍可能访问底层 DynamoDB 表。比较完整混合负载与缓存请求。如果某个项目随时间变大，且访问模型支持，可分离档案路径很少使用的数据，让重复读取保持较小。

:::exam-lens 根据访问模式和正确性要求决策
应用所需事务和 join 使用关系型存储，设计好的键访问使用 DynamoDB，大规模扫描使用分析引擎。不同负载形态可以用不同表示处理同一事件历史。将请求速率换算成容量前，检查一致性和项目大小。
:::
