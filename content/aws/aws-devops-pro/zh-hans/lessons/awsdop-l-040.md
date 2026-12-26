---
id: awsdop-l-040
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-3
lang: zh-hans
title: 将安全发现和审计轨迹纳入运营流程
summary: 将安全发现和审计轨迹纳入运营流程。涵盖审计覆盖范围、发现项和调查工作流。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: 'Content Domain 6: Security and Compliance'
  checked: '2026-12-13'
  expect:
  - Implement security monitoring and auditing solutions
  - Analyzing logs, metrics, and security findings
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - create an EventBridge rule for GuardDuty findings
  - automatically archived with Suppression rules
- url: https://docs.aws.amazon.com/guardduty/latest/ug/findings_suppression-rule.html
  title: Suppression rules in GuardDuty
  checked: '2026-12-13'
  expect:
  - not sent to AWS Security Hub CSPM
  - Suppressed findings are not sent to AWS Security Hub CSPM, Amazon Simple Storage Service, Amazon Detective, or Amazon EventBridge
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
  title: AWS Config terminology and concepts
  checked: '2026-12-13'
  expect:
  - read-only view into the source accounts
  - read-only view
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
某区域支付平台在一次部署更改 IAM 策略并暴露管理端点后，反复收到安全发现。值班团队在多个账户中看到警报，却无法判断哪些需要采取行动；与此同时，审计人员需要配置和 API 历史记录作为证据。本课将把发现项纳入受控工作流，保留有效信号、关联证据并限制响应权限。
:::

## 需要了解的内容

### 构建具有明确阶段的事件路径

安全事件工作流分为四个阶段：收集、检测、路由以及调查或响应。CloudTrail 提供 API 审计事件。GuardDuty 评估受支持的活动并生成发现项。EventBridge 匹配这些发现项并将其转发到目标。工单队列或通知渠道为人工调查提供明确的责任归属。每个阶段都应能够独立观测到。未收到警报可能是因为没有发现项、规则不匹配、目标权限不足或交付失败；这些问题需要采用不同的修复方法。

### 精确匹配 GuardDuty 事件

GuardDuty 会将服务事件直接发送到 EventBridge。事件模式可以匹配来源 `aws.guardduty` 以及诸如 `GuardDuty Finding` 这样的详细信息类型。如果响应方式不同，规则应限定为预期的发现类型或严重性范围，但不应在无人负责审查的情况下丢弃不匹配的事件。首先使用通知或案例目标。使用示例事件测试规则，并检查交付的载荷。保留发现 ID、账户、区域、类型、资源和时间戳，使案例能够追溯到原始检测结果。

### 路由前不要抑制信号

GuardDuty 抑制规则会自动归档匹配的发现项。被抑制的发现项不会发送到 EventBridge 和其他若干下游服务。因此，如果组织依赖 EventBridge 发送通知，抑制规则就不只是显示偏好。添加抑制规则前，应识别相关使用方，并确定是否有任何使用方需要该事件。对已知的预期行为采用精确条件，记录负责人以及到期日或审查日期，并在规则变更后测试事件路径。将抑制规则变更作为与安全相关的配置进行监控。

### 将发现项与 CloudTrail 关联

如果发现项指向暴露的密钥或意外的 API 使用情况，请在 CloudTrail 中搜索相关身份和时间范围。CloudTrail 事件历史记录适用于查看某个区域内近期的管理事件；而跟踪会持续向其配置的目标交付事件。检查主体、可用时的来源地址、事件源、事件名称、请求参数和响应详细信息。不要假定单个发现项就能指出采取的所有操作。搜索前后相关事件，并记录时区和事件 ID。如果未为相关资源选择数据事件，审计记录可能不会包含对象级活动。

### 从 AWS Config 添加资源状态

Config 历史记录可以显示资源随时间变化的配置，以及该配置是否符合某条规则。集中聚合有助于审计人员审查多个账户和区域，但它只是只读的汇总视图。它不能修复资源，也不能在源账户中部署缺失的规则。应使用源账户的部署机制来配置记录器和规则。在此案例中，将发现项发生时的策略或端点状态与之前的配置项进行比较。这能为响应人员提供变更内容的背景信息，而 CloudTrail 可帮助识别负责该变更的 API 请求。

### 谨慎设置警报阈值和责任归属

严重性有助于初步路由，但严重性标签并不等于完整的风险评估。在工单系统层添加环境标签、服务所有者等业务背景信息。根据影响和置信度定义响应目标。高优先级发现项可以通知安全值班人员；较低优先级的发现项可以进入队列，等待定期审查。不要默默丢弃低优先级类别。定期抽查这些发现项，并与已确认的事件进行比较。用于消除噪声的抑制筛选条件应有证据支持，并在工作负载行为变化时进行审查。

## 实际工作方式

### 设置安全的自动化边界

某些发现项支持范围有限的响应，但自动遏制可能导致服务中断或破坏证据。设计仅包含所需操作的响应角色，并将其调用权限限制在可信事件路径内。采取操作前验证目标账户和资源。如果运行手册允许，优先使用可逆变更，例如附加临时隔离控制。记录发现 ID 和操作前状态。对于影响范围广、归因不确定或涉及删除数据的操作，要求人工批准。在非生产账户中，使用有代表性的事件载荷进行测试，包括格式错误和重复交付的情况。

### 路由示例

安全团队希望每当 GuardDuty 在生产环境中生成发现项时都创建一个案例。团队创建一条 EventBridge 规则，用于匹配 GuardDuty 直接发送的发现事件，然后将其发送到一个通知函数；该函数会验证必需字段并创建案例。该函数不会修改工作负载。由单独的、经过批准的运行手册处理遏制操作，且必须先由响应人员确认资源和范围。以下模式展示了事件匹配方式；目标和权限在 EventBridge 规则中配置，而不是嵌入此模式中。

### 验证证据链

每次测试时，都应在非生产账户中生成或使用供应商提供的示例发现项，确认 EventBridge 匹配了该事件，并检查目标交付结果。确认案例包含正确的账户、区域、发现 ID 和资源。然后测试调查路径：打开发现项，查询 CloudTrail 中相关的 API 活动，并在适用时检索 Config 历史记录。确认调查人员可以读取证据，但不能更改跟踪设置或删除归档对象。将测试记录与监控变更一并保留，以便审计人员确认完整链路正常工作。

### 保持流水线的可审计性

监控流水线本身也是可以被更改或禁用的基础设施。使用 CloudTrail 审计对跟踪、事件规则、目标权限和抑制设置的变更。使用 Config 规则或等效控制来检测基线资源是否缺失或被更改。在可行时，将高风险流水线变更路由到独立的通知路径。保护证据归档，并将其管理职责与工作负载运维分开。将配置保存在经过审查的基础设施代码中，同时也要验证已部署状态，因为部署成功并不能证明所有账户和区域都已覆盖。

### 为每种信号选择合适的服务

CloudTrail 回答记录了什么 API 请求以及由谁发起。AWS Config 回答记录了什么配置以及该配置是否符合规则。GuardDuty 识别受支持的可疑模式并生成发现项。EventBridge 路由服务事件；它不会像威胁检测引擎那样分析原始日志。CloudWatch Logs 可以接收跟踪事件，并支持搜索和指标筛选器。考试场景通常会描述预期结果，例如集中审计、异常活动警报或配置合规性。将该结果对应到相应服务，然后考虑交付、权限和证据保留。

### 使用证据关闭发现项

响应人员记录发现项处置结果、受影响资源、相关事件 ID、配置历史记录、已采取的操作和剩余的不确定性后，案例即可关闭。如果凭证已暴露，应记录经批准的轮换或撤销操作，并验证后续使用已停止。如果已修正公开访问设置，应验证当前状态并保留之前的配置证据。只有在完成根本原因审查后，才更新检测或路由。这样可以加快后续调查，并为审计人员提供一份可复现的记录，说明团队观察到的情况和所做的变更。

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"]
}
```

## 对比

| 响应阶段 | 证据或控制 | 要记录的决策 |
| --- | --- | --- |
| 检测 | GuardDuty 发现项和严重性 | 事件是否达到团队的分流阈值 |
| 路由 | EventBridge 规则和目标交付结果 | 哪个队列或响应人员负责此案例 |
| 调查 | CloudTrail 事件和 Config 历史记录 | 已确认哪些活动和资源变更 |
| 遏制 | 经批准的运行手册和范围受限的响应角色 | 采取了什么可逆操作以及由谁授权 |

:::predict 广泛抑制后，案例队列中不再显示某个调查发现，但它仍被归档。应检查什么？
检查抑制规则是否匹配该发现。被抑制的发现不会到达 EventBridge；修改规则前先审查使用者。
:::

:::warning 常见问题
- 根据未经验证的发现项自动隔离资源。应先确认账户、区域、资源和影响。
- 将监控角色用于遏制操作。只授予响应自动化运行手册所需的操作权限。
- 将严重性视为完整的业务优先级。在分流时添加工作负载负责人和暴露情况的背景信息。
- 关闭案例时未保存事件标识符和调查查询。保留足够详细的信息，以便另一名响应人员重现结论。
- 只测试成功的事件交付。在非生产测试中纳入重复和格式错误的载荷。
:::

:::exam-lens 考试重点
- 通过 EventBridge 将 GuardDuty 发现项路由到有明确负责人的通知或案例目标。
- 在分流过程中保留账户、区域、发现项、资源和时间戳标识符。
- 在修复前，将发现项与 CloudTrail 活动和 AWS Config 历史记录关联。
- 限定自动响应权限，并要求对影响范围广或不可逆的操作进行审批。
:::

## 总结

- 发现项会启动调查，但不能证明完整事件的全部情况。
- 事件路由、案例责任归属和响应权限需要分别进行控制。
- 遏制前应验证身份和资源背景信息。
- 确保调查证据可复现，并记录剩余的不确定性。
