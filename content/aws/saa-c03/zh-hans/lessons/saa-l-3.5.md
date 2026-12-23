---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: zh-hans
title: "流式数据摄取：Kinesis、Firehose、MSK、分片规划与消费方"
summary: "根据延迟、重放和消费方要求选择摄取服务，并按记录数和字节数验证容量。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 每分钟开始时，电表读数会压垮数据库
两百万只电表每分钟发送读数。公司需要在几秒内发出告警，并保留耐久副本供后续分析。现在每个请求都会连接关系数据库。大量设备同时上报时，工作进程会变慢。工单要求建立相互独立的告警和归档消费者，支持重放遗漏工作，并同时按记录数和数据量评估容量。
:::

## 确定由谁读取事件以及何时需要处理

批处理可以接受每日导出并处理完整文件。流处理需要在事件到达时采取行动。应分别定义告警时限和归档目标。告警可能需要在数秒内检查每条读数；如果分析师能够等待缓冲，S3 交付作业则可将多个事件写入较大的对象。保存设备 ID、事件 ID 和设备记录时间，帮助消费者识别重复记录并处理迟到事件。

| 需求 | 服务或模式 | 验证内容 |
|---|---|---|
| 多个消费者需要独立重放和检查点 | Kinesis Data Streams 或 Amazon MSK | 每个消费者可在配置的保留期内恢复处理 |
| 现有生产者和消费者使用 Kafka API | Amazon MSK | 消息键、主题和分区规划、消费者组行为及客户端兼容性 |
| 将缓冲后的流数据交付到 S3 | Amazon Data Firehose | 交付时间、格式转换结果和失败记录 |
| 将读数与阈值连接并计算滚动窗口 | Managed Service for Apache Flink 等流处理消费者 | 迟到和重复读数的输出以及窗口迟到规则 |
| 将一项工作分配给多个工作进程之一 | Amazon SQS | 确认处理和可安全重复的工作逻辑 |

Kinesis Data Streams 会在保留期内保存数据，供独立消费者读取。检查消费者是共享读取吞吐量，还是使用具有单独吞吐量和费用的增强型扇出。Amazon MSK 为现有应用保留 Kafka 协议和生态。消费者组 offset 是其重放模型的一部分。Amazon Data Firehose 提供到受支持目标的托管交付，并可转换或转换受支持的数据格式。若应用消费者需要独立重放，应保留流或另一个权威来源。Firehose 的交付缓冲时序与直接读取流的低延迟消费者不同。

## 同时计算吞吐量限制并验证分布

若每分钟均匀提交 200 万条记录，相当于每秒约 33,333 条。每条 500 字节时，数据率约为每秒 1,670 万字节。在预置模式下，每个 shard 的写入上限为每秒 1,000 条记录或每秒 1 MB。记录数限制要求至少 34 个 shard，尽管按十进制单位计算，只有字节率时约需 17 个 shard。这只是下限，还未为峰值、重试或分区键分布不均留容量。如果分钟开始时的记录速率达到平均值两倍，且数据量按比例增长，仅记录数限制就需要估算 67 个 shard。

使用设备 ID 作为分区键可提供大量不同键值，但仍要检查实际流量分布。单个高频设备仍可能给某个 shard 带来过多负载。需要相关处理的事件可使用相同标识；同时记录事件时间或设备内序列值，以便消费者识别乱序到达。AWS 文档说明单条 Kinesis 数据负载最高可达 10 MiB，并将大型记录支持描述为突发容量。应根据实际持续写入限制和记录大小分布，决定如何承载较大的样本。按需容量改变了容量管理方式，但仍需考虑配额、热点键和预期增长。

测量容量时，记录平均速率和最大短时峰值。一个平均每秒收集 33,333 条读数的服务，在设备时间边界一致时仍可能收到大批同步数据。如果设备群能够容忍错开上报时间，就将其错开并比较峰值。为恢复积压的消费者保留一些容量。分别记录写入限流和最旧未处理读数的年龄，避免增加写入容量掩盖告警应用处理缓慢的问题。

## 使用训练记录运行厂商批量示例

[AWS CLI Kinesis PutRecords 示例](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) 在一次调用中使用不同分区键发送记录。下面的改编命令使用学习者已在 sandbox 创建的流和两个可丢弃电表事件。替换示例流名称和 Region。原始输入设置让 CLI 将 JSON 容器中的每条记录字符串作为二进制数据发送。

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

[AWS 生产者指南](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) 展示了包含成功和失败记录的批次。下面的模拟输出使用相同响应结构。第一条成功，第二条返回 shard 吞吐量错误。响应顺序使客户端能够将各结果映射到原始输入。

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

按适用退避策略重试失败记录，并保留其事件 ID。重试整个批次可能让先前已接受的记录重复写入。如果客户端丢失整个响应，结果可能不确定，因此消费者应按事件 ID 安全处理重复项。后提交成功的记录可能先于较早记录的重试到达流中。对无法容忍乱序的要求，应采用相应的顺序设计。

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "处理部分成功的 Kinesis 批量写入",
  "prompt": "AWS CLI 示例返回一个序列号和一个吞吐量错误。决定下一步发送什么，以及消费者应如何处理重复记录。",
  "trademark": "Amazon Kinesis 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关联。",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 已成功，E-002 返回吞吐量错误。下一步应发送什么？",
      "choices": [
        {
          "label": "退避后使用相同事件 ID 重试 E-002",
          "verdict": "best",
          "explain": "响应指出了失败记录。重试期间应保持事件 ID 不变。",
          "next": "duplicate"
        },
        {
          "label": "立即重新发送两条事件",
          "verdict": "avoid",
          "explain": "已接受的事件可能再次送达，而且立即重试会增加负载。",
          "next": "response"
        }
      ]
    },
    "duplicate": {
      "prompt": "网络中断后，消费者两次收到 E-002。应如何应用其影响？",
      "choices": [
        {
          "label": "根据持久化处理记录检查 E-002",
          "verdict": "best",
          "explain": "稳定的事件 ID 可让消费者在再次写入结果前识别重复投递。"
        },
        {
          "label": "将第二次投递视为另一条电表读数",
          "verdict": "avoid",
          "explain": "重复投递可能只是原事件重试。应用之前应检查事件 ID。",
          "next": "duplicate"
        }
      ]
    }
  }
}
```

## 在峰值期间观察两条消费者路径

记录被限流的生产者记录、每个告警消费者看到数据的年龄，以及仍待归档的最旧数据。生产者操作成功并不保证两个目标都已处理记录。通过管道发送一段具有已知 ID 的测试窗口。比较越界读数的预期告警结果，并统计归档目标中的预期 ID。将一部分数据从保存的消费者位置重新运行，同时避免重复告警。加入一条晚于预期事件时间窗口的读数，并确认应用按约定处理。

访问权限只开放给所需的生产者和消费者操作。如果目标在上游成功后仍可能拒收记录，应加入耐久事件状态或下游对账。设置保留期和恢复目标，确保团队能在重放窗口内赶上。分别记录告警时间、归档对象时间和重放结果。

训练数据集应包含一条正常读数、一条超出告警阈值的读数和一个重复事件。如果阈值测试只产生一条告警，且归档包含两个不同事件 ID，应确认这些 ID 与预期读数相符。再用一条故意延迟的输入重复测试。记录它会更新已计算的窗口，还是进入单独的迟到记录处理流程。

:::exam-lens 分别验证重放、交付和容量
当消费者需要检查点和重放时使用保留流；需要自动交付到受支持目标时使用 Firehose。预置流需同时根据每秒记录数和每秒字节数计算容量，再检查偏斜和峰值速率。批量写入时应逐条检查结果。
:::
