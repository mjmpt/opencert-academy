---
id: awsdeng-l-005
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-3
lang: zh-hans
title: 使用 Step Functions 编排批处理管道
summary: 将提取、转换、验证和发布协调为可观测的工作流阶段。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - 'Task 1.3: Orchestrate data pipelines.'
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is AWS Step Functions?
  checked: '2026-12-13'
  expect:
  - a series of event-driven steps
- url: https://docs.aws.amazon.com/glue/latest/dg/workflows_overview.html
  title: AWS Glue workflows overview
  checked: '2026-12-13'
  expect:
  - The static view indicates the design of the workflow.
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
一家区域零售商每晚都会收到各门店发送的压缩销售文件。一个 Glue 作业会将这些文件转换为分区 Parquet 格式，但分析人员有时会在分区质量检查完成前查询该分区。数据团队需要一个明确的工作流，确保等待每个阶段完成、在失败时停止发布，并保留足够的执行历史以诊断漏传文件的问题。
:::

## 需要了解的内容

### 将工作流建模为状态转换

AWS Step Functions 使用状态机协调任务和控制流。状态可以调用受支持的 AWS 集成、评估选择条件、等待、并行运行工作，或处理错误。工作流定义描述接下来要执行的操作。这样可以明确显示依赖顺序，而不必将其隐藏在启动多个作业并寄希望于它们及时完成的脚本中。

对于这家零售商，一种实用的顺序是：确认对象存在、启动转换、验证输出、更新目录，并将批次标记为就绪。目录更新依赖于验证。如果验证失败，工作流应进入失败路径，并避免写入就绪标记。Glue 作业成功只能说明该作业按照自身执行逻辑已完成，并不能证明结果符合零售商的业务规则。

Step Functions 提供服务集成，因此状态机可以直接调用 AWS 服务。工作流也可以调用 Lambda 来执行简单决策或自定义检查。应将转换工作放在适合其数据量和处理模式的服务中。工作流负责协调工作，不应变成另一个通过状态输入和输出传输大型数据集的数据引擎。

### 选择编排边界

AWS Glue 工作流可以围绕 Glue ETL 活动编排 Glue 作业、爬网程序和触发器。Step Functions 是一项范围更广的工作流服务，用于协调 AWS 服务和控制流。应根据流程边界进行选择。以 Glue 资源为中心的 Glue ETL 链可能适合使用 Glue 工作流。包含传递检查、分支、通知和多个服务集成的流程，可能更适合使用 Step Functions 状态机来梳理。

编排层应传递标识符和少量元数据，例如存储桶、键、批次日期或作业运行标识符，而不应在状态之间传递完整的销售文件。文件保留在持久存储中，每个任务只接收足以定位输入并写入输出的上下文。这样可以使工作流负载保持精简，并降低重试时重复传输数据的可能性。Glue 提供静态和动态工作流视图。静态视图描述设计；动态视图显示近期运行信息，包括作业和爬网程序状态以及错误详情。这一区分有助于操作人员比较预期依赖关系与实际运行情况。静态图可能看起来正确，但某次特定执行可能正在等待触发器，或已在某个节点失败。无论使用哪种编排器，都应针对重要的运行结果发出警报，例如批次未能在截止时间前达到就绪状态，而不只是确认是否接受了启动请求。

### 区分成功与就绪

工作流在技术上可能成功，但数据集在运营层面仍不可用。应定义明确的验证任务，检查预期分区、架构兼容性和业务约束。然后，仅当检查通过后，才让后续状态发布就绪标记或更新目录。这样可以避免使用者将不完整的批次误认为已完成。

对于临时依赖故障等暂时性服务错误，重试是合适的。但重试无法解决无效数据或缺少必需文件的问题。应将永久性错误路由至失败状态，保留批次标识，并通知相关操作人员。如果任务在超时后可能重试，应将其副作用设计为可重复执行，或检测先前是否已完成。

| 编排选项 | 适用场景 | 需要关注的边界 |
|---|---|---|
| Step Functions | 包含分支和明确错误路径的多服务流程 | 保持负载精简，并确保任务副作用可安全重试 |
| Glue 工作流 | 以 Glue 作业、爬网程序和触发器为中心的 ETL 协调 | 如果流程跨越多种服务类型，则使用范围更广的编排器 |
| 单个计划脚本 | 依赖关系有限的小型简单任务 | 随着阶段增加，避免隐藏执行顺序和降低故障可见性 |

## 实际工作方式

团队使用 S3 对象创建事件启动状态机，并传入收到的对象键和预期批次日期。第一个状态会验证该键是否属于预期前缀。随后，一个任务启动 Glue 转换并等待其完成。接下来的验证任务会检查输出清单和记录数。只有验证通过后，流程才会进入目录更新和就绪通知。

一个示例 Amazon States Language 片段可以表达这种控制流。服务集成参数必须与所选集成及作业的实际参数相匹配；此示例重点展示决策结构。

```json
{
  "StartAt": "Transform",
  "States": {
    "Transform": {
      "Type": "Task",
      "Resource": "arn:aws:states:::glue:startJobRun.sync",
      "Parameters": {
        "JobName": "nightly-sales",
        "Arguments": {
          "--source_key.$": "$.key",
          "--batch_date.$": "$.batch_date"
        }
      },
      "Next": "Validate"
    },
    "Validate": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:REGION:ACCOUNT:function:validate-sales",
      "Next": "PublishReady",
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "Failed"}]
    },
    "PublishReady": {"Type": "Task", "End": true},
    "Failed": {"Type": "Fail", "Cause": "Batch validation failed"}
  }
}
```

部署时，将示例 Lambda ARN 替换为实际函数 ARN，并确保状态机角色只能调用所需的 Glue 作业和验证函数。应针对已知的暂时性故障配置工作流重试策略，而不是对每种错误一概重试。为每次运行分配批次标识符，以便与 S3 对象、Glue 运行、验证结果和下游通知关联起来。

启用事件触发器之前，使用有效文件、缺少预期字段的文件、Glue 运行失败以及重复事件来测试工作流。确认无效情况无法到达 `PublishReady`。检查执行历史，查看哪个状态失败，以及传入了哪些经过清理的输入。避免在状态数据中嵌入客户记录或凭证；应改为传递引用和运行元数据。

:::predict 所有计划作业都成功完成，但清单列出的门店比已发布报告多一家。应由什么条件控制发布？
发布前，将预期门店 ID 与已验证的输入和输出进行核对。单独报告缺少的门店。已成功处理收到的文件，并不能证明所有门店都已上报。
:::

:::warning 常见陷阱
- **将转换完成视为数据已通过验证。** 应单独检查数据集契约和业务约束。
- **未等待依赖项就启动下游工作。** 使用能够等待完成的集成，或明确检查状态。
- **重试所有失败。** 对暂时性故障进行重试，并将无效输入路由至终止失败路径。
- **通过状态数据传递大型记录。** 将文件保留在存储中，并传递对象标识符和少量元数据。
- **在目录或质量阶段就绪前发布分区。** 将发布安排在所有必需关卡之后。
- **假设触发器只会传递一次事件。** 使任务能够容忍重复启动，或检测批次是否已处理。
:::

:::exam-lens 考试重点
- 判断何时需要工作流服务来协调存在依赖关系的阶段。
- 区分广泛的服务编排与以 Glue 为中心的 ETL 工作流协调。
- 将验证和发布安排在转换成功之后。
- 根据暂时性故障设置重试行为，并确保重复副作用安全。
- 使用执行历史和运行标识符追踪失败阶段。
:::

## 总结

- 状态机可以明确呈现依赖关系、分支和故障处理。
- 保持编排负载精简，并将数据集留在持久存储中。
- 在更新目录或宣布就绪之前验证输出。
- 根据涉及的服务和控制流选择 Step Functions 或 Glue 工作流。
- 围绕安全且可重复的副作用设计重试和重复事件处理机制。
