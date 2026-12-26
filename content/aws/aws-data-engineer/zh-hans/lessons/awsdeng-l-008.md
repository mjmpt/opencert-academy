---
id: awsdeng-l-008
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-4
lang: zh-hans
title: 使用 Python SDK 分页和有界处理
summary: 完整检索大型结果集，并通过明确的检查点和故障处理来处理结果。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - 'Task 1.4: Apply programming concepts.'
- url: https://docs.aws.amazon.com/boto3/latest/guide/paginators.html
  title: Paginators in Boto3
  checked: '2026-12-13'
  expect:
  - Paginators are a feature of boto3 that act as an abstraction over the process of iterating over an entire result set of a truncated API operation.
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-retries.html
  title: Understanding retry behavior in Lambda Event Functions
  checked: '2026-12-13'
  expect:
  - retry behavior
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
某数据平台团队编写了一项 Python 维护任务，用于列出数千个客户前缀下的对象，并安排修复缺失分区。第一个版本只调用一次 AWS API，并报告任务运行正常，但会悄无声息地忽略第一页响应之后的项目。任务中途超时后，手动重新运行会重复进行部分修复。团队需要完整分页、有界工作量和检查点策略。
:::

## 需要了解的内容

### API 响应可能会分页

许多 AWS API 会限制单次响应返回的记录数。响应中可能包含一个延续令牌，表示还有更多结果。只读取第一页响应的代码，在小型测试数据上可能看起来正确，但随着生产数据量增长就会失效。对于受支持的操作，Boto3 分页器会提供一个遍历各页的迭代器。请查阅服务和操作文档，确认是否支持分页器以及可用的分页配置。

分页器负责处理延续机制，但不会决定哪些记录可以安全修复、如何处理限流，或何时工作完成。调用方仍应验证每个项目，并以有用的粒度记录进度，例如客户前缀或分区日期。如果可以增量处理结果集，应避免将所有页面收集到一个巨大的 Python 列表中。通过有界循环流式处理各页，可以限制内存使用量，并更容易观察进度。

### 限制并发和副作用

异步 API 客户端或线程池可以提高吞吐量，但无界并发可能耗尽内存、超出服务配额或加剧限流。应从顺序处理或较小的明确并发限制开始。在提高并发之前，先测量延迟和错误率。确保每项修复操作都具有幂等性，例如检查目标分区是否已完成，并使用稳定的键记录修复请求。

检查点应表示其之前的工作已达到持久且经过验证的状态。在完成某一页之前保存页面令牌，崩溃后可能会跳过记录。只有在所有副作用完成后才保存令牌，则可能导致该页中的记录被重新处理。只有在重复工作具有幂等性时，这才是安全的。稳健的设计通常会记录各个项目的处理结果，并将分页用作检索机制，而非处理进度的唯一事实来源。

### 区分应用程序重试和事件重试

SDK 可以根据客户端配置重试某些服务请求。应用程序也可能重试失败的项目，而 Lambda 或其他事件源也可能重试一次调用。这些重试层可能相互叠加。服务端的请求可能已经成功，但响应丢失，导致调用方无法确定副作用是否发生。使用幂等操作、服务支持的条件写入或去重记录，让重试安全进行。

不要将每种错误都视为暂时性错误。访问被拒绝、参数无效和记录格式错误都需要修正，而不是反复调用。对错误进行分类，限制重试次数，并输出包含足够调查信息的失败记录。对于耗时较长的扫描，应将工作拆分为符合运行时限制且可恢复的单元，并使用持久化进度记录。不要只依赖超时来控制任务规模。

| 技术 | 用途 | 限制 |
|---|---|---|
| Boto3 分页器 | 遍历受支持的 API 结果页 | 本身不会为业务处理设置检查点 |
| 小型有界批次 | 限制内存和并发请求 | 需要有意识地设置吞吐量 |
| 幂等键 | 使重复副作用安全地趋于一致 | 必须持久化存储并进行原子检查 |
| 持久化检查点 | 中断后恢复 | 只能在工作单元经过验证后写入 |

## 实际工作方式

维护任务会为支持分页的操作使用分页器，然后一次处理一页。示例使用一个说明性的 API 操作，重点展示迭代模式。具体的分页器名称和响应键必须与所选客户端操作相匹配。

```python
import boto3


def scan_prefixes(client, bucket, checkpoint_store):
    paginator = client.get_paginator("list_objects_v2")
    page_iterator = paginator.paginate(
        Bucket=bucket,
        Prefix="customer-data/",
        PaginationConfig={"PageSize": 500},
    )

    for page in page_iterator:
        for item in page.get("Contents", []):
            key = item["Key"]
            if not needs_repair(key):
                continue
            repair_partition_idempotently(key)
        checkpoint_store.record_completed_page(bucket, page.get("NextContinuationToken"))


s3 = boto3.client("s3")
```

这段简略代码假设存在用于验证键和持久化进度的辅助函数。在使用延续令牌作为重启点之前，请验证该操作的令牌语义，并且仅在该页中的所有记录都处理完毕后才设置检查点。如果在处理过程中途发生异常，重新运行该页可能会重复之前的修复。因此，`repair_partition_idempotently` 必须能够检测分区是否已完成，或通过原子条件操作写入。

在生产环境中，应针对存储桶、工作单元、页数和结果添加结构化日志。不要记录完整对象内容。跟踪已检查、已跳过、已修复和失败项目的数量；当失败数超过约定阈值，或扫描未能在规定的完成时限内结束时发出警报。使用足以产生多页的数据集进行测试，并在某一页的处理过程中注入故障，以验证重启行为不会丢失或损坏工作。

在支持的情况下，`PageSize` 配置是一个请求提示。服务可能返回更少的项目。正确的代码会继续使用分页器，而不会假定每页的结果数量固定。同样，延续令牌是不透明的。应通过受支持的分页器接口传递该令牌，不要自行构造或编辑它。如果任务分布在多个工作进程中，应分配互不重叠的前缀或分区，以避免两个工作进程同时修复同一单元。

最后，应独立验证结果。将预期的分区集合与标记为完成的集合进行比较，并抽查修复后的输出。API 调用没有异常返回，并不能证明业务目标已经实现。一个有意义的成功条件是：每个符合条件的工作单元都有已记录的结果，失败项清晰可见且可以重新处理。

:::predict 一个 Python 任务按页列出前缀。进程在写入半页后停止，但已保存的检查点指向下一页。重启时会漏掉什么？
它可能跳过尚未写入的那一半。只有在页面内容已可靠处理后才推进检查点，或者维护可靠的已完成项目记录。还要测试最后一次写入与检查点更新之间发生故障的情况。此时同一页可能再次返回，因此重复处理必须安全。
:::

```oca-lab
{
  "id": "awsdeng-008-review",
  "type": "branch",
  "title": "恢复分页扫描",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "作业还剩两秒，且还有一个完整页面可用。它无法安全处理完该页。应保存什么？",
      "choices": [
        {
          "label": "保存新页面之后的位置。",
          "verdict": "avoid",
          "outcome": "下一次运行可能跳过待处理对象。",
          "explain": "检查点会错误地表示工作已经完成。"
        },
        {
          "label": "保留最后一个已确认的续传位置。",
          "verdict": "best",
          "outcome": "下一次运行可以获取尚未处理的页面。",
          "explain": "获取页面并不等于提交其内容。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "重试时发现目标端已有记录的对象。应根据什么决定是否再次写入？",
      "choices": [
        {
          "label": "第一次匹配时就丢弃整个页面。",
          "verdict": "avoid",
          "outcome": "尚未写入的项目可能丢失。",
          "explain": "一个匹配项只能证明该项已完成。"
        },
        {
          "label": "将每个不可变项目标识与已提交结果逐一比较。",
          "verdict": "best",
          "outcome": "可以逐项识别已完成项目。",
          "explain": "部分处理过的页面包含多种状态。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **只读取一次响应。** 对于受支持的操作，请使用分页器或显式延续循环。
- **假定请求的页面大小有保证。** 持续迭代，直至分页器耗尽。
- **将所有结果保留在内存中。** 使用有界工作集处理每一页。
- **在副作用完成前设置检查点。** 仅在工作单元持久化后记录进度。
- **无限重试非暂时性错误。** 对失败进行分类并限制重试次数。
- **未经测量就提高并发。** 监控限流、延迟、内存和下游容量。
:::

:::exam-lens 考试重点
- 识别被截断的 API 结果，并使用分页处理完整结果集。
- 当数据量超过内存或运行时限制时，保持处理有界。
- 将分页进度与持久化的业务完成状态分开。
- 设计可安全重试的幂等工作，并区分暂时性错误和永久性错误。
- 通过计数和下游数据检查验证结果。
:::

## 总结

- 单次 API 响应可能不代表完整结果集。
- Boto3 分页器可简化受支持的延续模式。
- 增量处理各页，并为经过验证的工作单元设置检查点。
- 使用持久化幂等机制和有界错误处理，确保重试安全。
- 测量并发情况，并验证处理后的数据，而不只是 API 调用。
