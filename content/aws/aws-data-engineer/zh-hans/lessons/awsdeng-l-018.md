---
id: awsdeng-l-018
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-1
lang: zh-hans
title: 使用 Step Functions 协调 ETL 作业
summary: 使用 Step Functions 服务集成按顺序运行 Glue 作业，并使编排状态可观察。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-glue.html
  title: Start an AWS Glue job with Step Functions
  checked: '2026-12-13'
  expect:
  - The Run a Job (.sync) integration pattern is available
  - glue:GetJobRun
- url: https://docs.aws.amazon.com/step-functions/latest/dg/service-integration-iam-templates.html
  title: IAM policies for integrated services
  checked: '2026-12-13'
  expect:
  - Additional permissions for tasks using .sync
  - glue:GetJobRun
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
一家物流公司有一个每日流水线，用于验证清单、运行 Glue 转换，并检查输出是否达到行数阈值。目前，Lambda 函数会启动作业，并使用自定义重试代码轮询其状态。团队希望获得明确的工作流状态、易读的失败信息，以及可控的验证流程。
:::

## 需要了解的内容

### 选择编排边界

AWS Step Functions 协调任务状态和状态转换。AWS Glue 执行 ETL 工作。这样的边界让每项服务都能完成其预定工作：状态机决定接下来运行什么，而 Glue 作业读取并转换数据。优化的 Glue 集成支持 StartJobRun 和 Run a Job .sync 模式。使用 .sync 时，任务会等待 Glue 运行完成后，工作流才会继续。请求响应集成可以在启动作业后返回，但如果后续工作依赖作业完成，状态机就必须单独建模状态检查。

### 了解同步作业任务

Glue 集成使用 StartJobRun API。在 Step Functions 定义中，优化集成的资源 ARN 以 glue:startJobRun.sync 结尾。Step Functions 中的参数使用 PascalCase，例如 JobName，即使底层服务 API 使用其他命名约定也是如此。集成响应通常包含 JobRunID，优化集成还会返回 JobName。使用已部署的命名 Glue 作业，并仅传入本次执行所需的运行专用参数。

### 授予监控权限

同步任务需要权限来启动 Glue 运行，并了解其是否已完成。Step Functions 文档指出，glue:GetJobRun 和 glue:GetJobRuns 是与监控相关的权限，集成也可能需要 BatchStopJobRun。执行角色缺少状态权限时，任务可能无法判断运行是否完成。检查生成的策略，并在工作流支持的范围内尽可能缩小权限范围。不要未经检查资源范围和账户部署模型，就照搬宽泛的示例策略。

### 建模决策和失败

状态机可以在任务后分支、重试特定错误，或将失败路由到捕获路径。重试应有次数上限，并根据失败类型确定。临时容量问题可能适合延迟后重试，而无效输入通常需要隔离并由操作人员审核。避免对所有错误采用相同的重试方式。任务超时是工作流控制措施，并不能证明 Glue 作业已停止。在设计超时恢复流程前，先检查下游执行和取消行为。让工作流记录包含源清单或分区，以便操作人员追踪运行。

### 谨慎处理工作流输入

传递稳定标识符和参数，而不要将大型数据集嵌入状态输入。将文件存储在 S3 中，并传递存储桶、键、日期和作业参数。在启动高成本任务前，验证外部事件字段是否存在且符合预期。在日志和输出元数据中包含运行标识符。这样，操作人员就能在 Step Functions 执行详情、Glue 运行历史记录和输出清单中使用共同的搜索键，同时避免将成功的状态转换误认为业务正确性已得到验证。

## 实际运行方式

### 执行序列示例

物流工作流接收清单位置和批次日期。第一个状态验证清单是否存在，以及它是否位于已批准的前缀内。随后，Glue 任务启动转换并等待其完成。下一个状态检查作业写入的精简验证结果。验证成功后继续发布；行数不符合要求时则进入隔离流程并发出警报。捕获路径会记录失败类别和执行标识符。使用类似此摘录的作业任务，并由部署提供实际作业名称和输入参数。角色需要启动和监控权限。在较低环境中，有意测试无效输入、作业失败和可重试的服务错误。确认执行图报告了相关状态，并确认执行超时后，不会有未被察觉的 Glue 运行继续在后台运行。执行数据中仅存储标识符和状态摘要；批量数据保留在 S3 中。

### 同步 Glue 任务

优化集成会等待 Glue 运行完成后才转到下一个状态。使用已部署的作业名称，并仅传递其脚本所需的运行专用参数。

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::glue:startJobRun.sync",
  "Arguments": { "JobName": "transform-daily-claims" },
  "Next": "ValidateOutput"
}
```

### 比较编排模式

| 模式 | 状态机行为 | 适用情况 |
| --- | --- | --- |
| Glue .sync 任务 | 等待作业结果 | 后续状态依赖 ETL 完成 |
| 请求响应 | API 操作启动后返回 | 工作流单独处理状态 |
| Glue 工作流 | 协调 Glue 作业和爬网程序 | 流水线主要是一个 Glue 图 |

### 运行可见性和运维交接

状态机执行会向操作人员展示一系列命名状态和最终结果。按操作为状态命名，例如 ValidateManifest、TransformBatch 和 CheckOutput，而不是使用 Task1 之类的通用标签。这样能提升交接班时执行历史记录的实用性。错误分支应具体到足以区分输入被拒绝和依赖项不可用。状态历史记录应指向精简错误代码或对象键，而详细堆栈跟踪则保留在作业日志中。

部署应将状态机定义与 Glue 作业代码及其作业参数一同进行版本管理。即使转换脚本没有变化，任务资源、重试策略或输入路径的变更也可能改变行为。应一并审核这些变更。在变更计划中，明确列出执行角色、Glue 作业名称、数据前缀和预期输出标记。成功更新状态机并不能验证作业参数是否兼容，也不能验证输出目标是否可写。

对于长时间运行的作业，应制定操作人员流程，同时检查 Step Functions 执行和 Glue 运行。如果执行似乎停滞，应先比较两者的时间戳和状态，再重新启动。在了解第一次运行的输出和取消状态之前，避免启动第二次执行。传递给作业的运行标识符有助于关联日志，并防止两次尝试同时写入同一分区。这些检查让工作流可见性成为恢复工具，而不是只显示绿色或红色的仪表板。

:::predict 工作流启动了转换，并立即发布了前一天的清单。启动请求已成功。什么应控制进入发布阶段？
等待目标运行成功完成，并验证带日期的输出。在各状态转换中传递运行标识。启动请求被接受并不能证明任务已完成。
:::

```oca-lab
{
  "id": "awsdeng-018-review",
  "type": "branch",
  "title": "推进清单工作流",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "转换仍在运行。昨天的输出前缀已存在。工作流应等待什么证据？",
      "choices": [
        {
          "label": "任何非空输出目录。",
          "verdict": "avoid",
          "outcome": "工作流可能会发布昨天的数据。",
          "explain": "除非经过核对，现有文件与当前运行无关。"
        },
        {
          "label": "今天的运行成功完成且生成预期文件。",
          "verdict": "best",
          "outcome": "该决定依据当前执行状态。",
          "explain": "复用的前缀可能包含旧结果。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "转换完成，但验证报告拒绝了一条货件记录。应如何处理？",
      "choices": [
        {
          "label": "根据约定的质量规则暂缓发布。",
          "verdict": "best",
          "outcome": "可以调查被拒绝的货件记录。",
          "explain": "技术完成与业务验收是不同的检查。"
        },
        {
          "label": "因为作业已完成，所以将报告标记为有效。",
          "verdict": "avoid",
          "outcome": "使用者会收到尚未解决的差异。",
          "explain": "作业报告了质量失败。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **后续状态需要作业完成时仍使用非同步任务。** 明确建模完成状态，或使用受支持的 .sync 集成。
- **授予 StartJobRun 权限，却遗漏状态轮询权限。** 检查执行角色是否具有监控操作权限。
- **假设 Step Functions 超时必然会取消 Glue 工作。** 验证下游运行状态并定义清理流程。
- **将确定性数据错误当作临时错误重试。** 将格式错误的输入路由到审核流程。
- **通过工作流状态传递完整记录。** 传递对象引用和少量控制值。
:::

:::exam-lens 考试重点
- 识别优化的 Glue StartJobRun 集成及 .sync 行为。
- 在 Step Functions 服务任务参数中使用 PascalCase 字段。
- 识别监控同步 Glue 作业所需的额外 IAM 权限。
- 将编排决策与 ETL 转换逻辑分开。
:::

## 总结
- 使用 Step Functions 协调工作流状态，由 AWS Glue 执行 ETL；优化的 `glue:startJobRun.sync` 任务会等待作业完成。
- 使用 `JobName` 等 PascalCase 任务参数、已部署的 Glue 作业，以及该次运行所需的参数。
- 为执行角色授予启动和监控作业所需的权限，包括必要的 Glue 状态查询操作和适用的停止操作。
- 根据错误类型设计重试和 Catch 路径；Step Functions 超时并不能证明 Glue 作业已停止。
- 传递对象引用和少量控制值，并使用运行标识关联状态机执行、Glue 运行和输出。
