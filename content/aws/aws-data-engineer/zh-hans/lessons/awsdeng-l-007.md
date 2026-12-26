---
id: awsdeng-l-007
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-4
lang: zh-hans
title: 为数据事件编写可靠的 Python 处理程序
summary: 解析事件记录、验证输入，并确保 Python 数据摄取处理程序可以安全重试。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - Apply programming concepts.
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-handler.html
  title: Defining Lambda function handlers in Python
  checked: '2026-12-13'
  expect:
  - 'handler function Parameters: event: Dict containing the Lambda function event data context'
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
  title: Using Lambda with Amazon S3
  checked: '2026-12-13'
  expect:
  - Amazon S3 can send an event to a Lambda Event Function when an object is created or deleted.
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
一家媒体公司在 S3 暂存存储桶中接收合作伙伴导出文件。一个小型 Lambda 函数会验证每个新对象，并将一条记录写入处理队列。假设每个事件都只有一条记录的处理程序，在收到批量通知时会失败；未处理的重复事件则可能将同一对象重复加入队列。团队需要能够验证事件结构，并将重复投递视为正常情况的代码。
:::

## 你需要了解的内容

### 处理程序契约

Python Lambda 处理程序会接收一个事件对象和一个上下文对象。事件描述此次调用，上下文提供调用元数据。事件的结构取决于调用服务。S3 通知包含一组记录，每条记录都携带对象和存储桶信息。不要把每个事件都当作只有一个 `key` 字段的自定义字典。

读取服务的事件结构，验证必需字段，并明确拒绝不受支持的结构。格式错误的记录应产生有用的错误信息，但不要记录敏感的负载内容。S3 事件记录中的对象键经过 URL 编码。使用这些键前，请按照事件格式对其解码。将存储桶和解码后的键作为一对保留；仅凭键无法保证全局唯一。

处理程序应保持精简。它可以验证元数据并分派工作，而 Glue 作业或其他适用的处理器可以处理大型文件。Lambda 调用时长和内存受配置限制，因此将大型数据集全部载入内存可能不是理想设计。在可行的情况下，应以流式方式处理数据，或委托其他服务处理。考试目标要求你在数据工程场景中运用编程概念，包括选择安全的事件输入处理方式。

### 使事件处理具备幂等性

事件驱动系统可能会重复投递事件，或重试失败的调用。设计处理操作，确保相同的逻辑输入不会产生多个独立结果。一个简单的幂等键可以组合存储桶、对象键，以及启用版本控制时的版本标识符。使用条件写入或等效的原子操作，将该键存入持久化去重机制。本地 Python 集合并不足够，因为不同的 Lambda 执行环境之间无法共享可靠的内存。

如果函数只负责将工作放入队列，应考虑下游是否可以接受重复消息。如果不能接受，应在分派前去重，或使消费者也具备幂等性。成功响应应表示预期的持久化操作已经完成。如果在持久化工作前就返回成功，运行时随后关闭时可能会丢失数据。反过来，如果已执行外部副作用，却在确认调用前失败，该副作用可能会重复执行。因此，幂等边界必须涵盖持久化操作，而不能只涵盖解析过程。

### 验证、记录日志并有意处理失败

在分派前，验证记录所指向的存储桶是否获准，以及前缀是否符合预期。对于配置无效或输入格式错误的情况，应使用清晰的异常。不要捕获所有异常后返回看似成功的响应；这会让调用服务和监控系统无法发现错误。也不要记录完整的客户记录、签名 URL 或机密信息。记录安全标识符和关联值，以便运维人员查找相关处理尝试。

Lambda 函数的执行角色控制其对 AWS 资源的访问权限。将权限限制在函数所需的存储桶和下游资源范围内。应用程序代码中不应包含访问密钥。应根据配置值的敏感程度，将其存放在获准的环境配置或托管式机密机制中。最小权限原则可以限制实现错误或意外事件造成的影响。

| 编码选择 | 更佳模式 | 降低的风险 |
|---|---|---|
| 事件解析 | 验证必需字段并支持文档规定的记录列表 | 处理有效批量事件时崩溃或静默遗漏 |
| 重复处理 | 围绕副作用使用持久化幂等键 | 队列消息或写入操作重复 |
| 错误处理 | 抛出或报告需要重试或调查的失败 | 错误地报告成功并丢失工作 |
| 数据传输 | 将对象引用传递给处理服务 | 内存占用过高以及调用负载过大 |

## 实际工作方式

处理程序可以遍历 S3 记录并提取安全元数据。此示例未实现去重存储；生产代码应确保检查和记录操作具有原子性。它也省略了队列客户端的详细信息，以便聚焦于事件契约。

```python
from urllib.parse import unquote_plus


def lambda_handler(event, context):
    records = event.get("Records")
    if not isinstance(records, list) or not records:
        raise ValueError("Expected one or more S3 records")

    work_items = []
    for record in records:
        try:
            bucket = record["s3"]["bucket"]["name"]
            encoded_key = record["s3"]["object"]["key"]
        except (KeyError, TypeError) as exc:
            raise ValueError("Malformed S3 record") from exc

        key = unquote_plus(encoded_key)
        if bucket != "partner-landing" or not key.startswith("incoming/"):
            raise ValueError("Object outside approved intake location")

        work_items.append({"bucket": bucket, "key": key})

    # Persist or dispatch each item with a durable idempotency key.
    return {"accepted": len(work_items)}
```

该函数会先验证所有记录，再报告已接受。在实际实现中，应决定批次是否必须全有或全无，或者在一条记录格式错误时是否仍可处理有效记录。调用源的重试语义很重要：如果整个批次失败，有效记录可能会再次被提交。持久化的逐记录幂等键可以使这种重放易于处理。对于 S3 对象通知，应在可用时考虑对象版本信息，因为新对象版本与同一版本的重复通知代表不同的工作。

使用一条记录、多条记录、缺失字段、包含空格的编码键、意外的存储桶以及重复事件进行测试。确认函数会拒绝未经授权的前缀，为重复投递只创建一个持久化工作项，并且不会将敏感对象内容写入日志。监控错误和限流情况，将其作为运维信号；同时对未处理对象的存留时间设置告警，确保已接受的事件不会在停滞的下游队列中消失。

:::predict 合作方使用昨天的对象键上传了一份更正文件。处理程序因该键已标记为完成而忽略了它。团队应如何区分重试和新交付？
与合作方定义交付标识。如果存储桶保留版本，则使用存储桶、键和对象版本标识确切输入。否则要求使用每次更正都会变化的不可变交付引用。只有在持久化输出可用后才记录完成状态。通过连续发送两次原始通知，再发送一份键相同的更正文件来测试。前两次通知应只产生一个结果。更正文件应进入双方约定的替换流程，并记录它取代了哪个先前结果。
:::

:::warning 常见问题
- **假设事件只有一条记录。** 遍历文档规定的列表，并测试多记录输入。
- **直接使用经过编码的 S3 键。** 查找对象前，应先解码事件键。
- **使用进程内存去重。** 使用具有原子幂等操作的持久化存储。
- **捕获所有错误并返回成功。** 让可重试或需要处理的失败清晰可见。
- **将整个大型文件读入内存。** 将对象引用传递给专为该工作负载设计的服务。
- **记录完整事件。** 仅记录安全标识符和关联数据。
:::

:::exam-lens 考试重点
- 使代码假设与事件源的文档化架构一致。
- 在触发下游处理前验证输入。
- 使用持久化幂等性应对重试和重复事件。
- 将大型数据处理与轻量级事件协调分开。
- 使用执行角色和安全日志保护数据访问。
:::

## 总结

- Lambda 会接收事件和上下文，但事件结构取决于来源。
- 验证记录、解码对象键，并检查允许的位置。
- 将重复投递视为预期情况，并保护持久化副作用。
- 当文件过大而不适合内存处理时，让处理程序专注于协调工作。
- 清晰地报告失败，并且只记录安全的运维元数据。
