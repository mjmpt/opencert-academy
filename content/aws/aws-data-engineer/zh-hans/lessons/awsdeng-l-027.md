---
id: awsdeng-l-027
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-4
lang: zh-hans
title: 为数据平台活动构建审计跟踪
summary: 选择并连接 AWS 日志记录服务，使调查人员能够追踪账户操作、数据访问和应用程序事件。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What Is AWS CloudTrail?
  checked: '2026-12-13'
  expect:
  - Actions taken by a user, role, or an AWS service are recorded as events
  - Trails capture a record of AWS activities
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: '2026-12-13'
  expect:
  - Lake Formation permissions are enforced using granular controls at the column, row, and cell-levels across AWS analytics and machine learning
    services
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
一家区域零售商发现，在导出作业失败前不久，一个陌生角色查询了敏感销售表。安全团队需要查明发出请求的身份、发生了哪些 AWS API 更改，以及应用程序在故障期间记录了什么。你的任务是设计一条实用的审计跟踪和查询路径，为后续审查保留足够的上下文。
:::

## 需要了解的内容

### 将日志来源与事件相匹配

AWS CloudTrail 将 AWS 账户中的活动记录为事件。事件记录可以标识主体、操作、时间、来源和受影响的资源，具体取决于事件类型是否提供这些详细信息。控制台操作、AWS CLI 调用、SDK 调用和服务 API 调用都可能出现在记录中。因此，当调查人员询问是谁更改了跟踪、修改了策略、启动了作业或调用了服务 API 时，CloudTrail 是合适的起点。

CloudTrail 提供了多种保留和处理事件的方式。事件历史记录提供近期管理事件的区域性可搜索视图，适用于快速调查，但不是长期集中式存档。跟踪会将选定事件传送到 S3 存储桶，也可以将其传送到 CloudWatch Logs 或 EventBridge。多账户组织可以使用组织跟踪，将账户活动收集到中央安全账户。CloudTrail Lake 将选定事件存储在事件数据存储中，并支持类似 SQL 的查询，用于审计和安全分析。保留期限和事件选择必须符合调查与合规要求。

不要将所有日志来源视为可以互换。CloudTrail 用于回答有关 AWS API 活动的问题。应用程序日志用于解释应用程序级决策、验证失败以及 API 事件可能不包含的业务标识符。CloudWatch Logs 是用于存储和查询应用程序及服务日志的目标和服务。通过受支持的分析服务访问受管控数据的尝试，可以由 Lake Formation 访问事件提供有用的证据。对于表查询，如果调查既需要访问决策，也需要查询上下文，请收集相关的 CloudTrail Lake Formation 活动以及查询引擎的应用程序或审计记录。

### 保留范围适当的证据

审计设计应从调查人员必须回答的问题开始。确定相关的账户、区域、资源和事件类别。管理事件描述控制平面操作，例如更改配置或启动作业。数据事件可以捕获针对受支持数据资源的操作，例如选定后记录 S3 对象级活动。数据事件并不自动等同于所有可能的读取或查询日志。请确认事件来源和选择器涵盖了正在调查的行为。

集中存储有助于避免某个工作负载所有者成为其自身证据的唯一保管人。将跟踪传送到由安全团队控制的 S3 存储桶，并配置适当的加密以及严格的写入和删除权限。将配置日志记录的权限与管理存档的权限分开。只有在策略负责人明确规定证据必须保留多久后，才添加生命周期和保留控制。保留设置属于运营和法律要求，不应根据存储便利性猜测。

CloudTrail 日志文件完整性验证可以通过验证摘要文件，帮助检测已传送日志文件是否遭到修改或删除。它无法阻止获授权的管理员更改日志记录架构的所有部分，也不能证明选中了正确的事件。保护跟踪配置，监控对配置的更改，并定期验证传送情况和覆盖范围。跟踪状态显示成功，本身并不能证明事件选择器包含审计人员所需的操作。

### 关联身份与记录

只有组织能够解释主体身份时，事件才有用。角色名称应体现其工作负载或管理用途；如果身份提供商和角色承担流程支持，则角色会话应保留可追踪的身份上下文。在应用程序日志中使用请求或作业标识符，以便调查人员将 API 事件与管道运行关联起来。使用一致且机器可读的时间戳格式，并保留账户、区域、资源和环境字段。

避免在应用程序日志中记录凭证、访问令牌或不必要的个人数据。审计系统本身也可能成为敏感数据存储。限制能够查询审计系统的人员，记录对存档的访问，并在调查目标不需要完整负载时进行脱敏或最小化处理。不要仅仅为了方便故障排除，就将完整数据记录复制到错误消息中。

| 需求 | 适用的来源或功能 | 需要记住的限制 |
|---|---|---|
| 识别 AWS API 调用和主体 | CloudTrail 事件 | 事件覆盖范围取决于事件类别和选择器 |
| 保留跟踪文件以供独立分析 | CloudTrail 跟踪到 S3 | 需要配置存储桶安全性、保留期限和完整性验证 |
| 搜索托管的事件集合 | CloudTrail Lake | 根据调查需求选择事件存储和保留期限 |
| 诊断应用程序决策 | CloudWatch Logs 中的应用程序日志 | 应用程序必须输出安全且有用的上下文 |
| 审查受管控的数据湖访问 | 通过 CloudTrail 记录的 Lake Formation 审计活动 | 必要时结合查询或作业上下文 |

## 实际工作方式

零售商的平台团队收到一项审计请求，涉及三个账户和两个区域。他们在委派的日志记录账户中创建或验证组织跟踪，确认所需的管理事件，并为数据湖的 S3 位置选择相关数据事件。他们将跟踪文件传送到专用 S3 存储桶。存储桶策略允许 CloudTrail 传送服务写入，并允许安全团队读取，同时禁止普通数据工程师删除存档。团队启用日志文件完整性验证，并与记录负责人共同记录所需的保留期限。

为持续开展跨账户调查，团队使用 CloudTrail Lake 事件数据存储。他们选择包含相关账户和事件类别的选择器，然后针对该角色和时间范围运行有针对性的查询。以下展示的是一种示例查询结构。字段是否可用取决于所选事件数据存储的架构，因此使用前应根据该存储验证列名：

```sql
SELECT eventTime, eventSource, eventName, userIdentity, resources
FROM event_data_store
WHERE eventSource = 'lakeformation.amazonaws.com'
  AND eventTime >= '2026-12-13 09:00:00'
  AND eventTime <  '2026-12-13 10:00:00'
ORDER BY eventTime;
```

调查人员使用查询结果识别主体和操作，然后检查相应的查询引擎记录，以查找作业 ID 和表名。分析团队会审查 Lake Formation 授权和该角色的 IAM 权限，以了解访问为何获准或遭到拒绝。他们通过时间戳和标识符进行关联，而不会假定 CloudTrail 事件包含 SQL 语句或所有应用程序字段。

管道所有者会另外检查应用程序的 CloudWatch Logs 日志流，以查看失败的导出作业。每条记录都包含 UTC 时间戳、管道运行标识符、组件、严重性和简明错误代码。记录中不包含客户行数据和凭证。结构化记录示例如下：

```json
{
  "timestamp": "2026-12-13T09:34:11Z",
  "run_id": "daily-sales-20261213-01",
  "component": "export-validator",
  "severity": "ERROR",
  "error_code": "SCHEMA_MISMATCH",
  "table": "curated_sales"
}
```

团队会在事件记录中关联 CloudTrail 事件、Lake Formation 访问记录和管道运行。他们记录查询时间范围、账户、区域、主体和来源日志位置。如果未找到某个事件，他们会使用受控的非敏感操作测试配置、确认选择器覆盖范围，并验证事件是否已传送。他们不会仅仅因为某个控制台视图没有返回匹配项，就推断没有发生任何活动。

:::predict 报表查询中出现了一个不熟悉的角色。多个获批作业共用该角色。什么证据可以将查询关联到某一次具体运行？
关联角色会话、查询标识符、时间戳和作业执行记录。得出结论前检查时区和账户。仅凭共享角色名称无法确定发起查询的工作负载。
:::

```oca-lab
{
  "id": "awsdeng-027-review",
  "type": "branch",
  "title": "重建一次报表运行",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "两个作业在同一小时内使用了该角色。只有一个执行日志包含查询 ID。审查人员应先检查哪条记录？",
      "choices": [
        {
          "label": "将查询归给最先启动的作业。",
          "verdict": "avoid",
          "outcome": "归属判断依赖于计划启动顺序。",
          "explain": "两个作业都可能在重叠时段发出查询。"
        },
        {
          "label": "将查询 ID 与会话和执行时间进行匹配。",
          "verdict": "best",
          "outcome": "审查从具体关联证据入手。",
          "explain": "匹配标识符比处于同一小时内更能作为证据。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "查询已有记录。另一个导出操作没有匹配的运行记录。审查人员应如何结案？",
      "choices": [
        {
          "label": "记录已核实的查询，并单独调查导出操作。",
          "verdict": "best",
          "outcome": "尚未解决的操作仍保持可见。",
          "explain": "匹配查询无法说明另一个操作。"
        },
        {
          "label": "将该角色执行的所有操作都标记为已解释。",
          "verdict": "avoid",
          "outcome": "导出操作将失去审查轨迹。",
          "explain": "角色复用时，每个有争议的操作都需要各自的证据。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **只依赖事件历史记录。** 它适用于查看近期事件，但不是完整的长期存档。请配置跟踪传送或事件数据存储，以满足保留要求。
- **记录管理事件，却期望获得对象级证据。** 请检查是否为相关资源和账户选中了相应的数据事件。
- **假定 CloudTrail 包含应用程序详情。** 添加安全的结构化应用程序日志，并使用作业或请求标识符进行关联。
- **让工作负载管理员控制其日志的唯一副本。** 将存档放在由单独账户管理的位置，并限制删除权限。
- **将跟踪状态正常视为覆盖范围的证明。** 检查选择器、目标位置、权限和近期传送证据。
- **将完整负载写入日志。** 仅记录必要的上下文，并避免在常规诊断中记录凭证和敏感数据。
:::

:::exam-lens 考试重点
- 选择 CloudTrail 来跟踪 AWS API 活动，并识别主体、操作和资源。
- 根据保留和分析需求区分事件历史记录、跟踪和 CloudTrail Lake。
- 使用 CloudWatch Logs 记录应用程序日志，不要用它代替账户 API 历史记录。
- 了解数据事件和管理事件的覆盖范围为何不同。
- 当调查既需要授权上下文又需要处理详情时，将 Lake Formation 访问审计与工作负载日志结合使用。
:::

## 总结

- CloudTrail 记录 AWS 账户活动，并支持运营、风险和合规审查。
- 跟踪会将选定事件传送到 S3 和可选的分析目标。
- CloudTrail Lake 集中存储选定事件，以便保留和查询。
- 应用程序日志提供 API 记录可能不包含的业务和作业上下文。
- 日志覆盖范围、存档安全性和保留期限需要明确的责任归属和验证。
- 通过关联标识符，同时尽量减少日志中的敏感内容，使审计记录保持实用。
