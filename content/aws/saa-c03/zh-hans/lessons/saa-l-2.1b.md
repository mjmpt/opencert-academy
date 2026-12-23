---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hans
title: "无服务器架构: Lambda、Fargate、API Gateway 与 Step Functions"
summary: "将请求处理与异步媒体处理分开，并在 Step Functions 工作流中验证重试行为。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 上传速度超过了工作进程的处理能力
一个小型媒体团队接受照片上传。一次活动后，后端在生成缩略图和扫描图像时发生超时。团队希望用户能看到持久化的上传记录及待处理状态，并在处理完成后查看结果。系统必须能够处理重复请求并检查失败作业，而无需维护 Web 服务器集群。
:::

## 决定浏览器何时可以离开

用户请求上传权限，使用返回的预签名 URL 将对象发送到 S3，然后向 API 查询处理状态。使用稳定的上传 ID 持久存储状态。服务可以确认存储完成，同时显示处理仍在进行中。工作进程可以消费上传通知或队列中的作业，并使用该 ID 避免创建多条公开记录。在超时后启动另一个作业之前，工作进程可以先检查哪些步骤已被记录。

对于包含 JWT 授权方和 Lambda 集成的简单状态 API，请使用 Amazon API Gateway HTTP API。如果需求包括带 API 密钥的 API Gateway 使用计划、托管 API 缓存或仅 REST API 提供的功能，请选择 REST API。API 密钥用于在使用计划中识别客户端，而授权方控制访问权限。如果应用需要双向连接以推送实时进度更新，请使用 WebSocket API。如果不需要持久连接，轮询状态端点是另一种选择。

规划客户端在何处感知背压。API Gateway 可以对传入请求限流。收到 HTTP 429 的调用方可以等待并有限重试。队列提供了一个单独位置来保存已接受的工作，直到工作进程就绪。让团队随时可见队列等待时长与失败指标。上传 API 的成功响应并不能证明队列中的扫描已经取得进展。

## 为突发与长时运行工作设定边界

| 工作 | AWS 选项 | 设计边界 |
|---|---|---|
| 在数秒内调整缩略图大小 | Lambda | 根据实测工作量选择内存、超时和并发 |
| 转码可能耗时 100 分钟的批次 | 搭配 ECS 的 Fargate 任务 | 规划 CPU 与内存并观察任务完成情况 |
| 等待多个步骤并记录失败 | Step Functions | 选择工作流类型并定义任务重试与捕获行为 |
| 下游服务饱和时暂存作业 | SQS | 跟踪积压情况并使工作进程可安全重复执行 |

按需 Lambda Event Function 调用最长可运行 30 分钟。Lambda Managed Instances 也支持同步调用最长 30 分钟，以及符合条件的异步与事件源映射调用最长 90 分钟。Amazon MQ 与 Amazon DocumentDB 事件源映射是 90 分钟限制的例外。对于按需函数，配置的内存同时决定 CPU 分配。请先在培训环境中测试更大内存设置，然后对比相同输入集合的执行时长和计算成本后再作决定。临时存储可在处理期间保存中间文件。将最终记录和派生对象持久写入存储，以免执行环境替换时丢失应用状态。

Lambda 预留并发（reserved concurrency）既为函数保留账户并发额度的一部分，也限制该函数的最大并发执行数。在测量出合适的并发水平后，可用它保护数据库或其他依赖。预置并发（provisioned concurrency）会提前初始化执行环境以满足可预测的启动需求，并产生容量费用。如果 API 需要快速返回照片状态而缩略图任务呈突发到达，可将其拆分为具有不同并发设置的独立函数。配置预留前请确认账户与区域配额。

Fargate 为 Amazon ECS 等服务中的容器提供算力。团队提供镜像和任务需求（如 CPU 与内存），AWS 负责运维底层算力。连续运行 100 分钟的转码作业可作为 ECS 任务运行，因为它超过了上述单个 Event Function 的最长调用时长。将应用日志与作业状态保存在容器之外。明确调用方如何获知 Fargate 任务已停止、中间结果如何写入，以及哪些失败作业允许重试。

## 调整厂商的有界重试示例

AWS Step Functions 指南包含一个 [带 MaxDelaySeconds 的 Retry 示例](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) 和一个 [优化的 Lambda 调用示例](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html)。将这些模式组合到一个 JSONPath 示例工作流中。示例函数名与上传工作流仅作演示。请在部署前为真实工作流授予调用其特定 Lambda 函数的权限，并核实函数的响应契约。

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

如果 Lambda 每次都对调用限流，则重试前的等待时间依次为 2 秒、4 秒和 5 秒。重试预算为初次调用之后的额外 3 次尝试。重试耗尽后，Catch 块会将错误输出保存到对象形输入的 `scanError` 字段，并将控制转移到 `ProcessingFailed`。函数成功响应会结束此示例。在完整系统中，应将成功结果连接到决定如何处理扫描结果并设置相应状态的步骤。永远无法通过校验的损坏图像与临时限流不同。对永久性失败增加重试只会消耗时间而无法恢复作业。

若要在不创建状态机的情况下检查定义，请将 JSON 保存为 `photo-scan.asl.json`，并使用 [文档化的验证命令](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html)。请在沙盒中使用已配置的 AWS CLI v2 凭证及其区域。

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

检查结果和诊断消息。`OK` 结果仍可能包含警告。语法验证成功不会测试执行角色、真实函数或其响应。在隔离练习中测试成功结果和受控临时失败。确认同一上传的重复事件不会发布多条记录。在每个步骤中沿用同一上传 ID，以便重试能识别已完成的操作。

使用已知培训对象并记录 API 接受上传的时间、首个工作流任务启动的时间以及应用显示最终状态的时间。在故障练习中保留输入上传 ID、错误名称和尝试时间。这能让运维人员将队列积压缓慢与工作流启动后的重试延迟区分开来。如果运维人员重放作业，请复用其 ID 并确保能识别已完成的缩略图或元数据记录。例如，缩略图可以使用基于输入对象版本和所选尺寸的键。请核实当用户上传了替换图片时，重试不会覆盖较新的输出。

该示例在任务级捕获可处理的错误。在将 `States.ALL` 用作通用回退之前，请查看文档化的错误匹配规则。为未写入最终应用状态即终止的执行设置告警。

## 围绕业务流程选择工作流类型

Step Functions Standard 提供持久执行历史，支持最长一年的工作流，并可等待人工审查等活动。Standard 工作流执行具有 exactly-once 语义，而配置的重试可能会有意再次调用任务。请设计能识别重复工作的外部操作。Express 工作流最长运行 5 分钟。异步 Express 提供 at-least-once 执行，同步 Express 提供 at-most-once 执行。切换工作流类型前应单独检查它们的重试、日志与集成要求。请根据最大时长、集成模式及重复执行的业务影响来选择工作流类型。

:::exam-lens 将处理、编排与准入对应到各自需求
下游工作继续运行时，请求可以先返回。Lambda 函数执行任务，Step Functions 协调步骤，队列缓冲工作。无法满足 Lambda 时间限制的作业需要支持其运行时间的执行环境。当问题要求可靠重试时，请核实重复执行会对已写入数据造成什么影响。
:::
