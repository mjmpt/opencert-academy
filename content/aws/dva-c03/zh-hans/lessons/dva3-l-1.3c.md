---
id: dva3-l-1.3c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: zh-hans
title: DynamoDB 容量、TTL、流与事务
summary: 按需容量与预置容量、读写容量单位数学计算、限流、生存时间（TTL）、DynamoDB Streams 以及事务。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
  title: DynamoDB capacity modes
  checked: 2026-12-13
  expect:
  - on-demand
  - provisioned
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - strongly consistent read request of an item up to 4 kb
  - transactional
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
  title: Using time to live (TTL) in DynamoDB
  checked: 2026-12-13
  expect:
  - time to live
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
  title: Change data capture with DynamoDB Streams
  checked: 2026-12-13
  expect:
  - stream
  - 24 hours
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
  title: Working with transactions in DynamoDB
  checked: 2026-12-13
  expect:
  - transactwriteitems
---

:::brief 闪购活动触发 DynamoDB ProvisionedThroughputExceededException
财务团队即将推出一个限时抢购网站。DynamoDB 表在数天内几乎没有流量，随后会在十分钟内达到每秒 20,000 次写入。会话必须在 30 分钟后自动过期，审计服务需要近乎实时地获取对该表的所有更改，并且资金转账必须同时借记一个账户并贷记另一个账户，或者什么都不做。您需要选择容量模式并正确使用 TTL、流和事务。
:::

## 管理 DynamoDB 容量模式、TTL、流与事务

### 容量模式

| | 按需模式 (On-demand) | 预置模式 (Provisioned) |
|---|---|---|
| 您指定的参数 | 无 | 每秒读取容量单位 (RCU) 和写入容量单位 (WCU) |
| 扩展方式 | 瞬时适应流量，最高可达表限制 | 手动或使用 Application Auto Scaling |
| 计费方式 | 按请求计费（读写请求单位）| 按您设置的容量按小时计费 |
| 适用场景 | 未知或流量突发、新表 | 流量稳定且可预测、通过预留容量实现最低成本 |

您可以在这两种模式之间切换表（切换频率有限制）。表的默认配额为每个表每秒 40,000 个读取和 40,000 个写入单位，该配额可以调高。

### 容量单位数学计算（考试高频考点）

根据读写文档：

- **1 RCU** = 每秒一次强一致性读取，项目大小**最高 4 KB**；或者每秒两次最终一致性读取，大小最高 4 KB；或者事务性读取的**一半**（一次事务性读取每 4 KB 消耗 2 RCU）。
- **1 WCU** = 每秒一次写入，项目大小**最高 1 KB**。一次事务性写入每 1 KB 消耗 2 WCU。
- 项目大小会**向上取整**：读取按 4 KB 的倍数向上取整，写入按 1 KB 的倍数向上取整。

计算示例：

1. 每秒读取 10 个项目，每个 6 KB，**强一致性**。每次读取向上取整为 8 KB，即 2 RCU。总计 10 x 2 = **20 RCU**。
2. 同样的读取，**最终一致性**：上述的一半，即 **10 RCU**。
3. 每秒写入 5 个项目，每个 2.5 KB。向上取整为 3 KB，意味着每个消耗 3 WCU。总计 5 x 3 = **15 WCU**。
4. 在**事务**中进行相同的写入：翻倍，即 **30 WCU**。
5. 返回 10 个项目（总计 40.8 KB）的 `Query` 操作被计为单次操作：总大小向上取整为 44 KB，强一致性为 11 个单位，最终一致性为 5.5 个单位。

`UpdateItem` 消耗的容量取决于修改前后项目大小较大者，即使您只更改了一个属性。失败的条件写入仍会消耗写入容量。

### 限流与热分区

当请求超过容量（预置模式）或分区的每秒限制时，DynamoDB 会返回 `ProvisionedThroughputExceededException`（HTTP 400），或者对于按需表，在超出表限制时返回限流错误。SDK 会自动进行指数退避重试。持续限流意味着：增加容量、启用自动扩展、切换到按需模式，或修复热键。突发容量只能吸收短暂的流量高峰。

### 生存时间 (TTL)

**TTL** 可自动删除项目，且不消耗写入容量。您选择一个属性，该属性以**秒为单位的 Unix 纪元时间戳**（数字类型）保存过期时间。时间过后，DynamoDB 会在后台删除项目，通常在过期后几天内。它**不会**在精确的秒数时发生，因此已过期的项目在删除之前仍会出现在读取中。如果精确度至关重要，请在查询中过滤它们（`expiresAt > :now`）。TTL 删除会出现在 DynamoDB Streams 中（标记为由服务执行），这使您能够对其进行归档。

### DynamoDB Streams

**Stream** 是项目级别更改（插入、修改、删除）的有序日志，保留 **24 小时**。您可以选择每个记录显示的内容：`KEYS_ONLY`、`NEW_IMAGE`、`OLD_IMAGE` 或 `NEW_AND_OLD_IMAGES`。记录是**按项目**排序的。消费者包括 Lambda（事件源映射）和 Kinesis Client Library。典型用途：审计跟踪、复制到搜索 (OpenSearch)、缓存失效、在插入时发送欢迎电子邮件以及聚合计数器。**Global tables** 使用相同的理念跨区域复制。对于更长时间的保留或更多消费者，DynamoDB 还可以将更改流式传输到 Kinesis Data Streams。

### 事务

`TransactWriteItems` 将同一区域和账户中跨项目和表的最多 **100** 个操作（`Put`、`Update`、`Delete`、`ConditionCheck`）组合在一起，并**全部应用或全部不应用**（全有或全无）。`TransactGetItems` 读取一致性快照。它们的成本翻倍（每单位消耗两个读或写单位），因为 DynamoDB 会运行准备阶段和提交阶段。如果条件失败，整个事务将通过 `TransactionCanceledException` 取消，其中列出了每个操作失败的原因。`ClientRequestToken` 使调用在短时间窗口内具有**幂等性**，因此网络错误后的重试不会应用两次。不要在单个条件写入就足够的情况下使用事务。

**读取过期项目并信任它们。** 在代码中检查过期时间。

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "诊断闪购期间的 DynamoDB 限流",
  "prompt": "尽管表级总指标看起来不高，结账写入仍触发 ProvisionedThroughputExceededException。请选择排查路径。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "所有闪购写入共享同一个分区键 (productId=PROMO)。限流原因是什么？",
      "choices": [
        {
          "label": "热点分区键将流量集中到了单个分区上限之上",
          "next": "fix",
          "verdict": "best",
          "outcome": "成功定位了总容量充足情况下的键倾斜问题",
          "explain": "键分布不均即使在总容量较高时也会造成热点分区。"
        },
        {
          "label": "禁用 TTL 以立即释放写入容量",
          "verdict": "avoid",
          "outcome": "TTL 删除属于后台操作，无法解决键倾斜",
          "explain": "TTL 不会消耗预置写入容量单元。"
        }
      ]
    },
    "fix": {
      "prompt": "如何将写入均匀分散到多个分区？",
      "choices": [
        {
          "label": "增加更高基数的键或写分片后缀并跨分片查询",
          "verdict": "best",
          "outcome": "写入负载均匀分布，限流下降",
          "explain": "分散键值消除了单分区瓶颈。"
        },
        {
          "label": "活动期间将 Query 替换为并行 Scan",
          "verdict": "avoid",
          "outcome": "Scan 消耗更多读容量并加剧争用",
          "explain": "Scan 会读取整张表而非定位特定项。"
        }
      ]
    }
  }
}
```

## 诊断热点分区、突发消耗与原子更新

为抢购表选择**按需模式**并在 `expiresAt` 上启用 TTL：

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

写入一个在 30 分钟后过期的会话：

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

审计服务将 Lambda 函数附加到流（请参阅 Lambda 事件源课程），并通过旧镜像和新镜像接收每次更改。

资金转账，全有或全无：

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

如果账户 A-1 的余额少于 250，条件就会失败，两个账户中的任何内容都不会更改，并且调用会引发 `TransactionCanceledException`。

如果改为调整预置表的大小：每秒 400 次 6 KB 项目的强一致性读取需要 400 x 2 = 800 RCU。每秒 100 次 1.5 KB 项目的写入需要 100 x 2 = 200 WCU。添加 Application Auto Scaling 并将目标利用率设置为约 70%，以便容量能够跟随负载变化。

:::predict 什么时候应选择 DynamoDB Transactions 而非单独的 PutItem/UpdateItem？
当多个项必须在 ACID 保证下原子性地同时成功或失败时使用事务。
:::

:::warning 避免依赖 DynamoDB TTL 实现精确到秒的删除
- **忘记将项目大小向上取整。** 1.1 KB 的写入是 2 WCU，4.1 KB 的读取是 2 RCU。
- **将 TTL 用作精确计时器。** 过期可能会有延迟。当准确性重要时，请在时间戳上进行过滤。
- **TTL 使用毫秒。** 属性必须是纪元**秒**，否则项目永远不会过期或过期错误。
- **假设流永久保留数据。** 记录仅保留 24 小时。宕机时间更长的消费者会丢失它们。
- **到处使用事务。** 它们的成本翻倍并且有限制。对于单项目原子性，请使用条件写入。
- **为突发工作负载使用预置容量。** 峰值期间限流，之后造成浪费。请使用按需模式或计划扩展。
:::

:::exam-lens 按需选择 on-demand、provisioned、事务或 Streams
- 根据项目大小、一致性和事务计算 RCU 和 WCU。
- 根据流量模式和成本目标选择按需模式或预置模式。
- 正确使用 TTL（纪元秒、删除非即时）和 DynamoDB Streams（24 小时、视图类型）进行更改处理。
- 选择 `TransactWriteItems` 实现跨项目的全有或全无，并选择 `ClientRequestToken` 实现幂等性。
- 诊断 `ProvisionedThroughputExceededException` 并通过退避、增加容量或重新设计主键来响应。

核心要点：

- 1 RCU 是每秒一次强一致性 4 KB 读取，1 WCU 是每秒一次 1 KB 写入。最终一致性读取成本减半，事务成本翻倍。
- 按需模式适合未知或突发流量，预置模式适合稳定负载并使用自动扩展。
- TTL 免费删除过期项目，但并非即时删除。
- Streams 记录 24 小时内的项目更改，并为 Lambda 和其他消费者提供数据。
- 事务在最多 100 个操作中实现全有或全无。
:::
