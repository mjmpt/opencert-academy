---
id: awsscs-l-002
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: zh-hans
title: 将安全调查结果路由到可执行的工作流
summary: 使用 EventBridge 规则和目标，将 GuardDuty 调查结果发送给响应人员，同时保留有用的上下文和留存数据。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Aggregate security and monitoring events
  - Create metrics, alerts, and dashboards to detect anomalous data and events
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
  - create an EventBridge rule and a target for GuardDuty
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-bus.html
  title: Amazon EventBridge event bus (AWS)
  checked: '2026-12-13'
  expect:
  - EventBridge then evaluates the event against each rule defined for that event bus
  - EventBridge then sends the event to the targets specified for that rule.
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
某支付平台的安全团队在多个账户控制台中收到 GuardDuty 调查结果，但值班工程师只能看到没有受影响资源链接的电子邮件摘要。响应期间，分析人员发现，一条自动抑制的调查结果从未进入通知工作流。团队必须集中路由选定事件、保留调查数据，并明确抑制对工作流意味着什么。
:::

## 需要了解的内容

### EventBridge 是路由层

GuardDuty 会自动将调查结果作为事件发布到 Amazon EventBridge。EventBridge 会根据事件总线上的规则评估传入事件。匹配的规则会将事件发送到一个或多个已配置的目标。目标可以包括 Amazon SNS、Lambda 和 Kinesis 等服务。规则模式用于选择相关字段，而目标决定接下来会发生什么。

这种分离在运维上很重要。检测器可以生成调查结果，但错误或范围过窄的规则可能会阻止结果发送给响应人员。相反，范围过广的规则可能会造成告警疲劳。应将检测、匹配、目标权限和人工响应视为不同的检查点。规则匹配成功并不能证明目标已接受事件，也不能证明合适的人员已采取行动。

GuardDuty 调查结果使用一个 EventBridge 事件，其 `source` 为 `aws.guardduty`，`detail-type` 为 `GuardDuty Finding`。事件包含账户、区域、事件标识符和调查结果详情。根据稳定的外层字段和选定的详情值进行匹配，通常比试图在一条规则中编码所有可能的威胁子类型更清晰。即使通知消息经过缩短，也要确保调查人员可以访问原始事件上下文。

### 调查结果、聚合和抑制

GuardDuty 会为每项调查结果创建一个带有唯一调查结果 ID 的 EventBridge 事件。同一调查结果类型之后再次出现时，可能会进行聚合。新的唯一调查结果会近乎实时地发送。后续出现的情况会根据通知频率进行分组，管理员可将频率设为 15 分钟、一小时或默认的六小时。这会影响重复通知，不会改变首次出现新调查结果时的行为。

GuardDuty 会将调查结果存储 90 天。如果调查或合规需求要求更长的留存时间，请将调查结果事件发送到 Amazon S3 等存储平台。留存决策应与访问控制、生命周期策略和事件证据要求保持一致。通知收件箱不是证据档案库。

手动归档的调查结果与被抑制规则抑制的调查结果，在 EventBridge 传递方面行为不同。GuardDuty 文档指出，抑制规则自动归档的调查结果不会发送到 EventBridge，包括抑制后再次出现的情况。因此，抑制规则可能会将事件从下游工作流中移除。只有在预期且已记录这一结果时才使用抑制。如果团队需要保留记录用于趋势分析，应验证是否有其他受支持的导出方式或视图能够满足需求。

### 根据响应需求选择目标

SNS 可以将通知分发给多个订阅者。Lambda 可以丰富事件，或通过受控集成创建工单。Kinesis 可以为下游处理提供数据。每增加一个组件，都会引入权限、重试行为、运维责任和故障模式。请选择满足响应和审计要求的最简单路径。

对于人工通知，应包含足够的分诊上下文：账户、区域、严重性、调查结果类型、资源标识符，以及指向源记录的链接或引用。避免在电子邮件中放入机密或不必要的个人数据。对于自动修复，应要求事件模式范围狭窄、操作范围明确，并制定恢复计划。除非组织已明确批准自动化，否则高影响操作通常应要求人工审核。

| 设计选择 | 适用场景 | 依赖之前需检查 |
|---|---|---|
| EventBridge 到 SNS | 通知响应小组或已订阅的端点 | 主题策略、订阅确认、接收方责任归属 |
| EventBridge 到 Lambda | 丰富事件、去重或创建工单 | 执行角色、错误、幂等性和源事件留存 |
| EventBridge 到流或存储工作流 | 长期分析或下游处理 | 传递监控、分区、留存和访问控制 |
| 仅使用 GuardDuty 控制台 | 小型团队直接审查 | 审查频率、账户可见性和升级覆盖范围 |

## 实际工作方式

该支付平台希望针对生产账户中的高严重性 GuardDuty 调查结果发送通知。安全账户负责接收规则和 SNS 主题。首先，团队验证相关 GuardDuty 管理员账户和成员账户事件流已配置。接下来，团队创建一个事件模式，将范围限制为 GuardDuty 调查结果事件和预定的严重性阈值。具体严重性数值应根据组织已记录的响应策略确定，而不是不加区分地复制到每个环境中。

可将代表性的事件模式作为 JSON 进行审查：

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": {
    "severity": { "numeric": [">=", 7] }
  }
}
```

团队使用安全样本或专用测试账户测试规则。团队检查规则匹配情况、目标调用、SNS 主题策略和订阅者确认。随后验证消息是否包含源账户和区域。如果 Lambda 目标会创建工单，处理程序会将调查结果 ID 用作幂等键，这样重复传递就不会生成大量重复工单。

规则负责人还要定义传递失败时的处理方式。EventBridge 目标权限必须允许调用，并且目标错误需要有可观测的处理路径。告警传递失败本身也应生成运维信号。更改后应检查规则指标和目标配置。在运行手册中保留一个测试调查结果标识符及预期结果，但不要假定样本事件能测试每个下游集成细节。

对于数据留存，安全团队决定是否将完整调查结果事件导出到受控访问且生命周期已记录的 S3 存储桶。这样，分析人员就能独立于较短的 GuardDuty 调查结果留存期限搜索保留的数据。导出路径应记录失败情况，并保留足够的元数据，以便将归档记录与实时调查结果关联起来。

最后，团队与服务负责人一起审查抑制规则。对于已知的无害测试资源，某条规则可能合理，但其范围应严格限定，并定期审查。如果风险发生变化，应移除或修改抑制规则。设计记录应说明抑制是否会有意阻止 EventBridge 通知，以免响应人员将无通知误认为没有活动。

### 路由审查：查明消失的事件

使用一个调查发现标识符作为追踪键。将其来源账户和区域、调查发现类型及严重性与 EventBridge 规则模式进行比较，然后检查它是否匹配以及调用了哪个目标。另一个调查发现曾到达某个目标，并不能证明此事件也走了相同路径。将抑制视为有意的路由决策来审查：确认事件只是从通知中隐藏，还是也从响应队列中移除，并记录谁有权抑制以及如何审计此操作。分析人员需要指向受影响资源的链接，以及足够的来源信息来开始分类处理。调整规则后，重放或生成安全且有代表性的事件，并确认中央记录和预期的值班通知都已收到。不要不考虑事件量和负责人就扩大所有规则，把所有调查发现都转发出去；经过选择的路由应保留有意义的信号，同时仍能调查被抑制的记录。

:::predict 多个 GuardDuty 调查发现已出现在各账户控制台中，但一个被抑制的调查发现没有触发通知。响应负责人在更改抑制设置前应核实什么？
沿着路由规则和目标追踪该调查发现，并确认抑制是否有意将其排除在后续工作流之外。明确说明抑制的含义，在需要时保留调查发现以供调查，并通过中央通知路径测试一个有代表性的所选事件，确保其中仍包含受影响资源的链接。
:::
```oca-lab
{
  "id": "awsscs-002-finding-route-suppression",
  "type": "branch",
  "title": "沿中央路由追踪被抑制的调查发现",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "GuardDuty 自动抑制了一条调查发现，因此值班工程师没有收到通知。响应人员首先应检查什么？",
      "choices": [
        {
          "label": "沿 EventBridge 模式、抑制决策和目标调用记录追踪该调查发现 ID。",
          "verdict": "best",
          "outcome": "团队可以判断该事件是被排除、未能匹配，还是在投递时失败。",
          "explain": "通知缺失可能发生在多个环节。追踪一条调查发现及其事件记录，可以在更改规则前分清这些情况。",
          "next": "semantics"
        },
        {
          "label": "停用所有抑制规则，并将所有调查发现转发到同一个电子邮件目标。",
          "verdict": "avoid",
          "outcome": "通知量可能增加，而原有路由故障仍未查明。",
          "explain": "全面移除抑制规则无法说明这条调查发现在哪个环节脱离了处理路径，还可能让响应人员不堪重负。应先追踪所选事件。"
        }
      ]
    },
    "semantics": {
      "prompt": "规则有意抑制低优先级调查发现的电子邮件通知。安全负责人应确认什么？",
      "choices": [
        {
          "label": "确认在需要时仍可查阅该调查发现以便调查，并准确记录抑制会跳过哪些后续操作。",
          "verdict": "best",
          "outcome": "分析人员可以区分通知筛选与底层调查记录丢失。",
          "explain": "必须明确抑制在工作流中的含义并保留审计记录。通知路径保持安静，不应悄然删除团队所需的证据。"
        },
        {
          "label": "把抑制视为调查发现无害的证明，并删除其记录。",
          "verdict": "avoid",
          "outcome": "团队之后将无法审查该调查发现及其受影响资源。",
          "explain": "抑制是一种路由选择，不是威胁判定。应根据响应和保留要求保存记录。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **创建规则却不配置目标。** 仅有模式不会通知或处理任何人。
- **假定规则能看到所有可能的调查结果。** 抑制规则可能会阻止自动归档的调查结果到达 EventBridge。
- **将通知视为持久证据。** 对于超出服务留存期限后仍需保留的调查结果，应明确规划留存方式。
- **对自动更改使用宽泛模式。** 启用修复前，应缩小匹配范围并限制权限。
- **忽略重复事件频率。** 解读安静时段是否意味着事件已解决前，应了解聚合机制。
- **只测试检测器。** 应测试规则匹配、目标权限、订阅者接收情况和响应人员交接。
:::

:::exam-lens 考试重点
- 区分事件生成、EventBridge 路由和目标处理。
- 选择能够捕获所需安全调查结果的事件模式。
- 了解 GuardDuty 抑制规则对事件传递的影响。
- 根据通知、自动化和留存需求选择目标。
- 检查聚合频率和下游故障可见性。
:::

## 总结

- GuardDuty 会将调查结果发送到 EventBridge，由规则将匹配的事件路由到目标。
- 检测器正常工作并不保证通知成功或响应到位。
- 抑制可能会阻止调查结果进入下游 EventBridge 工作流。
- 需要更长留存时间时，应使用明确的存储方案。
- 测试整个路由，包括目标权限和人工责任归属。
