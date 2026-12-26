---
id: awsdop-l-039
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-3
lang: zh-hans
title: 跨账户安全监控
summary: 跨账户安全监控。涵盖审计覆盖范围、安全发现和调查工作流。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: 'Content Domain 6: Security and Compliance'
  checked: '2026-12-13'
  expect:
  - Implement security monitoring and auditing solutions
  - Configuring alerting based on unexpected or anomalous security events
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts
  checked: '2026-12-13'
  expect:
  - same Amazon S3 bucket, CloudWatch Logs, and Amazon EventBridge
  - uniform event logging strategy for your organization
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
  title: AWS Config terminology and concepts
  checked: '2026-12-13'
  expect:
  - An aggregator collects AWS Config configuration and compliance data
  - Aggregators provide a read-only view
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-enabling.html
  title: Enabling log file integrity validation for CloudTrail
  checked: '2026-12-13'
  expect:
  - starts delivering digest files
  - CloudTrail starts delivering digest files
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
一家医疗软件公司已从四个 AWS 账户扩展到三十个。在一次审计中，响应人员发现每个账户保留 API 活动记录的方式各不相同，而且一个生产环境区域没有经过集中审查的跟踪记录。安全负责人需要能够覆盖账户变更的证据，以及一条从检测到调查的实用路径。本课将构建一种监控设计，明确责任归属、覆盖检查和响应证据。
:::

## 你需要了解的内容

### 从证据必须回答的问题入手

安全监控结合了操作记录、资源状态记录和可疑行为检测。这些来源回答不同的问题。CloudTrail 记录 AWS API 活动，包括谁发出了请求、请求何时发生以及哪个服务接收了请求。AWS Config 记录配置项，并根据规则评估资源状态。GuardDuty 分析受支持的信号并生成安全发现。这些服务不能相互替代。有效的调查通常会将它们结合起来：安全发现指出受影响的资源，CloudTrail 显示相关 API 活动，Config 则显示其设置何时发生变化。

### 集中收集 CloudTrail，同时保留账户上下文

组织跟踪记录可以将管理账户和成员账户中的事件发送到同一个目标位置。多区域跟踪记录涵盖分区中已启用的区域，但需要留意选择加入的区域和账户注册情况。集中发送可降低各应用团队悄悄采用不同保留策略或事件设置的可能性。使用安全或审计角色控制日志存档，并将其与工作负载管理员分开。在部署过程中验证存储桶策略、加密权限、传送状态和访问日志记录。跟踪记录虽然存在但无法传送，并不构成审计覆盖。

### 有针对性地选择事件覆盖范围

管理事件描述控制平面操作。读取和写入选择器会影响所记录的管理事件。数据事件描述资源级操作，例如对象访问，并需单独选择；若没有明确用例就启用所有高容量数据事件，可能会增加数据摄取和存储成本。也可以为受支持的来源选择网络活动事件。针对每个工作负载定义所需证据，记录排除项，并在引入新服务或数据存储后审查选择器。覆盖矩阵可列出账户、区域、事件类别、目标位置、负责人和上次成功传送检查。

### 保留证据并使其可搜索

CloudTrail 可以将日志文件传送到 S3，也可以将选定事件发送到 CloudWatch Logs。S3 支持持久保留和生命周期管理；CloudWatch Logs 支持查询和告警工作流。启用完整性验证后，CloudTrail 会传送摘要文件。验证是单独的操作：仅启用摘要文件传送并不能证明某个文件完好无损。在审计或调查期间使用 AWS CLI 验证工作流，并将验证输出与案件记录一同保留。保护存档，避免操作人员日常删除，并测试调查角色能否检索证据，而不授予其修改跟踪记录的权限。

### 使用 Config 获取状态和合规性上下文

AWS Config 记录配置变更，并根据托管规则或自定义规则评估资源。聚合器提供来自授权源账户和区域的配置及合规性数据只读视图。它不能将规则部署到这些来源中。这一区别对多账户设计很重要：使用组织范围部署或账户自动化来部署规则，并使用聚合器进行集中审查。检测公开访问或缺少加密的规则会报告配置状况，但不能确定是谁进行了更改。应将合规性时间线与 CloudTrail 配合使用。

### 将安全发现视为线索，而非定论

GuardDuty 可识别受支持的威胁和异常活动，并提供包含受影响资源和支持详情的安全发现。可以将安全发现发送到 EventBridge，由规则将其路由到通知主题、案件系统或受控自动化流程。创建案件时，应保留安全发现 JSON 及其标识符。在执行遏制操作之前，先验证资源、账户、区域、时间戳和周边活动。自动操作应具有范围明确、可撤销的影响，并留有审计记录。抑制规则会减少告警流量，因此范围过大的抑制可能会使下游 EventBridge 使用者无法收到有用的安全发现。

### 将检测与修复分开

检测规则应生成有用的信号和足够的上下文，以便响应人员决定采取何种措施。只有在问题条件和安全响应范围明确时，才适合自动修复。例如，经过批准的运行手册可以在发生高置信度事件后隔离测试实例，而生产角色变更可能需要人工批准。将响应角色与监控角色分开。记录原始状态、采取的操作、触发操作的安全发现和结果。这样的分离可防止检测管道悄然变成未经审查的权限路径。

## 实际工作方式

### 跨时间线调查

围绕安全发现发生的时间建立时间线，而不只是围绕告警到达的时刻。事件传送和分析都是异步的。按受影响的身份、资源、事件源和相近的事件名称搜索 CloudTrail。如果跟踪记录发送到 CloudWatch Logs，Logs Insights 可以缩小事件范围；如果证据存储在 S3 中，则可以使用查询工具分析存档记录。按账户、区域、资源标识符和时间范围进行关联。说明每项结论由哪个来源支持，并记录数据缺口，不要将数据缺失视为未发生任何活动的证明。

### 确认覆盖持续有效

监控必须包括对监控系统本身的检查。针对跟踪记录日志中断、传送错误、跟踪记录配置意外变更以及 Config 记录缺口设置告警。定期在受控账户中创建无害事件并进行测试，确认其到达存档和下游告警路径。新账户和区域加入时，应在注册流程中进行审查。中央仪表板应显示覆盖状态，而不只是事件数量。当账户退出组织或启用某个区域时，应更新覆盖清单并验证相应数据流。

### 让调查交接可重复执行

事件记录应包含来源安全发现、受影响的账户和区域、资源标识符、UTC 时间戳、CloudTrail 事件 ID、Config 资源历史记录，以及不可变证据的链接。记录使用的查询和筛选条件，以便其他响应人员重现结果。将已观察到的事实与假设区分开。如果未启用数据事件，应明确说明。这条说明会告知响应团队存在的不确定性，并帮助负责人决定是否更改事件选择器。通过跟踪纠正性控制措施，并为任何遥测缺口指定负责人，完成后续跟进。

### 对证据实施最低权限控制

集中监控会产生敏感数据。事件记录可能包含身份和资源详情；如果应用设计不当，应用日志还可能包含客户数据。仅允许经批准的角色读取存档，并分别设置跟踪记录管理、证据检索和下游分析权限。使用符合组织策略的加密和保留设置。测试调查角色的访问权限，并验证普通工作负载角色无法删除或重写存档证据。避免在应用日志消息中放入凭证或密钥。监控质量既包括可见性，也包括记录保护。

### 将服务与目标对应起来

目标要求你实施安全监控和审计解决方案。在场景中，判断需求是记录 API 操作、评估资源状态、检测可疑活动，还是通知响应人员。CloudTrail、Config 和 GuardDuty 分别解决问题的不同部分。组织跟踪记录和 Config 聚合器支持多账户可见性，但仍需验证其传送和权限边界。EventBridge 用于路由检测结果，而日志分析支持调查。优秀的设计会说明每个来源观察什么、证据保留在哪里、谁可以查询，以及如何验证告警。

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"]
}
```

## 对比

| 服务或功能 | 主要证据 | 运维用途 |
| --- | --- | --- |
| CloudTrail | AWS API 活动 | 将请求归因到相应主体并保留审计事件 |
| AWS Config | 资源配置和合规性 | 审查状态变更和规则评估结果 |
| GuardDuty | 基于受支持信号生成的安全发现 | 优先调查可疑活动 |
| EventBridge | 匹配的服务事件 | 将安全发现路由到案件系统或通知目标 |

:::predict 跟踪证据覆盖 29 个已列出的 30 个账户，并漏掉一个生产区域。覆盖完整吗？
不完整。验证缺失账户和区域的配置与交付，并保留一个无害的测试事件。
:::
```oca-lab
{
  "id": "awsdop-39-branch-01",
  "type": "branch",
  "title": "检查 CloudTrail 覆盖范围",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "预期跟踪覆盖 30 个账户和所有生产区域，但交付证据只覆盖 29 个。下一步是什么？",
      "choices": [
        {
          "label": "找出缺失的账户和区域，验证交付并运行无害的覆盖检查。",
          "verdict": "best",
          "outcome": "该缺口变成可测试的工作项。",
          "explain": "将观测到的交付与库存进行比较，并验证缺失路径。",
          "next": "second"
        },
        {
          "label": "因为大多数账户都在交付，所以标记跟踪已完成。",
          "verdict": "avoid",
          "outcome": "未验证账户的证据仍不完整。",
          "explain": "每个必需账户和区域都需要证据。"
        }
      ]
    },
    "second": {
      "prompt": "在缺失区域生成一个只读管理事件。什么能证明预期跟踪已交付该事件？",
      "choices": [
        {
          "label": "在配置的目标位置查找匹配的事件 ID、账户和区域。",
          "verdict": "best",
          "outcome": "团队验证了之前缺失的交付路径。",
          "explain": "事件身份将受控操作与必需目标位置的记录关联起来。"
        },
        {
          "label": "使用同一账户中另一个区域的成功交付记录。",
          "verdict": "avoid",
          "outcome": "区域覆盖缺口仍未关闭。",
          "explain": "另一个区域的证据无法证明特定测试事件已到达存储位置。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- 将无法传送的跟踪记录视为覆盖完整。验证状态和目标位置权限。
- 假设多区域跟踪记录会自动包含所有选择加入的区域。检查账户的区域启用情况。
- 将 Config 聚合误认为能够部署规则或更改源资源。应单独部署控制措施。
- 在未检查下游 EventBridge 使用者的情况下抑制某类安全发现。抑制可能会停止传送。
- 将摘要文件传送视为文件已验证的证明。运行验证流程并保留其结果。
:::

:::exam-lens 考试重点
- 使用 CloudTrail 记录 API 活动，使用 Config 记录资源状态，使用 GuardDuty 获取受支持的威胁安全发现。
- 设计组织范围的收集方案，并明确检查账户、区域、事件选择器和目标位置。
- 使用 EventBridge 路由安全发现，并保留足够的标识符供响应人员调查。
- 将安全发现与 API 事件和配置历史记录关联起来，并记录遥测缺口。
:::

## 总结

- 集中审计需要验证传送情况并控制保留。
- 不同服务回答不同的调查问题。
- 告警路由需要测试、明确负责人和安全的响应边界。
- 抑制规则和事件选择会影响下游可见性。
- 保留证据，并在每次调查中记录限制。
