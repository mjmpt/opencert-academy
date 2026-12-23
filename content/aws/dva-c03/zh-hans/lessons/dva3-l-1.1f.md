---
id: dva3-l-1.1f
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: 使用 Amazon Kinesis Data Streams 处理流式数据
summary: 分片、分区键、生产者与消费者、限流与热分片，以及数据流与队列的差异。
sources:
- url: https://docs.aws.amazon.com/streams/latest/dev/key-concepts.html
  title: Amazon Kinesis Data Streams terminology and concepts
  checked: 2026-12-13
  expect:
  - shard
  - partition key
  - sequence number
- url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
  title: Quotas and limits (Amazon Kinesis Data Streams)
  checked: 2026-12-13
  expect:
  - 1 mb
  - 2 mb
  - 1,000 records
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams?
  checked: 2026-12-13
  expect:
  - kinesis data streams
---

:::brief 点击流峰值压垮了单个 Kinesis 分片
一家车队追踪公司每隔几秒就会从 20,000 辆卡车接收一次 GPS 位置。仪表板必须以几秒内的延迟展示实时位置，计费作业在一小时后需要同一份数据，而异常检测器希望在修复缺陷后重放昨天的数据。队列只会把每条消息交给一个消费者然后将其删除。团队需要一个数据流：有序的记录集合，且允许多个消费者独立读取并支持重放。您将使用 Amazon Kinesis Data Streams。
:::

## 建模 Kinesis 分片、分区键、保留期与顺序保证

### 流、分片与记录

Amazon Kinesis Data Streams 是一项托管服务，用于按顺序摄取和处理实时数据记录。基本概念包括：

- **数据记录（Data record）**：数据的基本单位，由**分区键（Partition key）**、**序列号（Sequence number）**和数据二进制块组成。
- **流（Stream）**：一组分片的集合。
- **分片（Shard）**：唯一标识的记录序列，也是容量的基本单元。流的处理能力取决于它拥有的分片数量。
- **分区键（Partition key）**：您在写入时选择的字符串。Kinesis 对其进行哈希计算，以决定由哪个分片接收该记录。具有相同分区键的记录会进入同一个分片，从而保证它们的顺序。
- **序列号（Sequence number）**：由 Kinesis 分配给分片内的每条记录，随时间递增。

顺序保证仅限于单个分片内，即按分区键有序。跨分片不存在全局顺序。

### 容量与配额

在预置模式下，每个分片支持每秒最高 1 MB 且每秒最高 1,000 条记录的写入，以及所有共享该吞吐量的消费者合计每秒最高 2 MB 的读取。单条记录的数据大小存在上限（当前值请参见限制页面）。数据保留期默认为 24 小时，最长可延长至 365 天。落后的消费者只要在保留窗口内追上进度，依然可以继续读取。

有两种**容量模式（Capacity modes）**：

| 模式 | 扩展方式 | 适用场景 |
|---|---|---|
| **预置模式（Provisioned）** | 您自行选择分片数量并通过重新分片调整 | 流量可预测、需要精细控制成本 |
| **按需模式（On-demand）** | Kinesis 自动扩缩容量 | 流量不可预测或存在突发峰值、无需容量规划 |

### 生产者

生产者使用 `PutRecord`（单条）或 `PutRecords`（每次调用最多 500 条）写入记录。**Kinesis Producer Library (KPL)** 通过批处理和重试提供高吞吐量，**Kinesis Agent** 用于发送日志文件，其他 AWS 服务也可以直接向流写入数据。`PutRecords` 可能会**部分失败**：响应中包含 `FailedRecordCount` 以及每条记录的错误信息，您必须仅针对失败记录进行重试。

如果生产者超出单个分片的限制，就会收到 `ProvisionedThroughputExceededException`。原因要么是分片总数太少，要么更常见的是**热分片（Hot shard）**：大量记录共享同一个分区键（或少数几个键），导致一个分片承担了几乎所有流量，而其他分片却处于空闲状态。解决方法是选择**高基数的分区键**（例如卡车 ID 而不是车队 ID），使记录均匀分布，并配合退避策略重试。

### 消费者

读取方式包括：

- **Lambda 事件源映射**：最简单的方式。Lambda 轮询每个分片，并以一批记录调用您的函数（参见 Lambda 流处理课程）。
- **Kinesis Client Library (KCL)**：适用于自定义应用程序的库，负责在工作进程间分配分片、在 DynamoDB 表中通过**检查点（Checkpoints）**追踪读取进度，并处理重新分片。
- **直接调用 API**：使用 `GetRecords` 和**分片迭代器（Shard iterator）**指定起始位置：`TRIM_HORIZON`（最旧的记录）、`LATEST`（仅新记录）、`AT_TIMESTAMP` 或 `AT_SEQUENCE_NUMBER`。
- **增强型扇出（Enhanced fan-out）**：每个注册的消费者通过推送交付获得专属的每分片每秒 2 MB 吞吐量，使多个消费者不再争抢共享的读取吞吐量。

读取操作不会删除任何数据。每个消费者维护自己的位置（检查点）。这是流与队列的核心区别。

### Kinesis Data Streams 与 SQS 对比

| | Kinesis Data Streams | SQS |
|---|---|---|
| 模型 | 供消费者读取的有序日志 | 消费者处理后即删除的消息队列 |
| 消费者 | 多个独立消费者读取同一份数据 | 每条消息由单个消费者处理 |
| 重放 | 支持，在保留期内可重放 | 不支持，处理后即删除 |
| 顺序性 | 按分片有序（分区键） | FIFO 队列按消息组有序 |
| 扩展单位 | 分片（或按需模式） | 自动扩展 |

相关服务：**Amazon Data Firehose** 几乎无需编写代码即可将流式数据投递到 S3、Redshift、OpenSearch 等目标；**Amazon Managed Service for Apache Flink** 则用于对流数据运行实时分析。

**假设严格一次处理。** 生产者重试可能写入重复记录，消费者故障后也可能重新读取记录。请确保处理逻辑具备幂等性。

## 扩展分片吞吐并防止热点分区键

使用 AWS CLI v2 创建一个包含两个分片的流并写入一条记录：

```bash
aws kinesis create-stream --stream-name truck-gps --shard-count 2

aws kinesis put-record --stream-name truck-gps \
  --partition-key truck-0417 \
  --data "$(echo '{"lat":59.33,"lon":18.06}' | base64)"
```

或者使用按需模式：

```bash
aws kinesis create-stream --stream-name truck-gps \
  --stream-mode-details StreamMode=ON_DEMAND
```

一个支持批处理并处理部分失败的 Python 生产者：

```python
import json, time, boto3

kinesis = boto3.client("kinesis")

def send(positions):
    records = [{"Data": json.dumps(p).encode(), "PartitionKey": p["truckId"]}
               for p in positions]
    delay = 0.1
    while records:
        resp = kinesis.put_records(StreamName="truck-gps", Records=records)
        if resp["FailedRecordCount"] == 0:
            return
        # keep only the failed records, in the same order
        records = [r for r, res in zip(records, resp["Records"]) if "ErrorCode" in res]
        time.sleep(delay)
        delay = min(delay * 2, 3)
```

分区键设为 `truckId`：20,000 个不同的键均匀分布到所有分片，且每辆卡车的位置点保持有序。如果团队当时使用 `"fleet-1"` 作为分区键，单个分片就会吸收所有流量并触发限流。

仪表板消费者是一个配置了事件源映射的 Lambda 函数。计费作业使用第二个消费者。异常检测器从 `TRIM_HORIZON` 或 `AT_TIMESTAMP` 开始读取，以重放昨天的数据。三者互不干扰。如果仪表板消费者处理较慢，增强型扇出可为其提供独立的读取吞吐量，避免拖慢其他消费者。

当某个批次中包含导致消费者失败的毒丸记录时，流消费者可能会**阻塞在该分片上**，因为它会按顺序不断重试同一批次，直到成功或记录过期。Lambda 允许您通过最大记录存活时间、重试次数、出错时拆分批次以及失败目标配置来限制这种影响（详见 Lambda 相关课程）。

:::predict 多个分析应用需要回放过去 24 小时的有序点击事件。SQS 与 Kinesis Data Streams 哪个更合适？
Amazon Kinesis Data Streams 更合适，它按分区键保持顺序并支持多消费者回放保留记录。
:::

:::warning 避免使用将写入集中到单分片的静态分区键
- **低基数分区键。** 会导致单个热分片、触发限流并造成其他分片容量闲置。请选择拥有大量且分布均匀取值的键。
- **期望跨分片全局有序。** 顺序仅在分片内保证。如果多个实体间需要保证顺序，请为每个排序域使用同一个键。
- **忽略 `FailedRecordCount`。** `PutRecords` 调用本身返回成功时，其中部分记录可能已失败。请仅重试失败的记录。
- **在适合 SQS 的场景使用 Kinesis。** 如果您只需要将每条消息交给一个工作进程并在处理后删除，队列会更简单且成本更低。
- **放任消费者滞后超过保留期。** 记录默认在 24 小时后过期。请延长保留期或修复消费者处理瓶颈。
- **多个消费者共享读取吞吐量。** 它们会平分每个分片每秒 2 MB 的额度。当消费者超过一两个时，请启用增强型扇出。
:::

:::exam-lens 在可回放流场景下对比 Kinesis Data Streams 与 SQS
- 当需要有序记录、多个独立消费者或数据重放时，选择流而不是队列。
- 将 `ProvisionedThroughputExceededException` 诊断为热分片或分片不足，并通过优化分区键、增加分片或切换为按需模式来解决。
- 使用分片迭代器类型从正确位置开始读取，并为独立吞吐需求启用增强型扇出。
- 正确处理 `PutRecords` 中的部分失败。
- 匹配对应服务：Data Firehose 用于投递到存储，Flink 用于流分析，Lambda 用于轻量级处理。

核心要点：

- 流由一组分片组成。具有相同分区键的记录会按顺序进入同一个分片。
- 在预置模式下，每个分片支持每秒 1 MB 和 1,000 条记录的写入，以及每秒 2 MB 的读取。保留期默认 24 小时，最长 365 天。
- 预置模式需要分片规划，按需模式会自动为您扩缩容。
- 消费者各自维护读取位置并支持重放。增强型扇出为每个消费者提供专属吞吐量。
- 使用高基数分区键，并仅重试 `PutRecords` 中失败的记录。
:::
