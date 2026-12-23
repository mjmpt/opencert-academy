---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hans
title: "威胁检测与治理: GuardDuty、Macie、Inspector、Security Hub CSPM、Config 与 CloudTrail"
summary: "将各项 AWS 安全服务与其产生的证据相对应，并使用培训发现结果验证从检测到审查的工作流。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 安全队列中存在针对同一账户的多条发现
一家零售商收到了一条威胁检测发现、一条镜像漏洞发现，以及一份指出某个 S3 存储桶包含敏感数据的报告。审计人员还询问是谁修改了一个 security group。响应工单必须明确指出每条信号由哪项服务生成、受影响资源的所有者是谁，以及团队将如何核实问题已解决。
:::

## 根据问题选择证据来源

| 问题 | 服务 | 证据 |
|---|---|---|
| 是否存在需要威胁调查的活动？ | Amazon GuardDuty | 包含服务、资源和事件上下文的威胁检测发现 |
| 哪个受支持的工作负载存在软件漏洞或意外暴露？ | Amazon Inspector | 针对受支持的 EC2 实例、ECR 镜像或 Lambda 函数的发现 |
| S3 资产中哪里可能包含敏感数据？ | Amazon Macie | 发现结果或敏感数据发现 |
| 当前资源配置是否符合已批准规则？ | AWS Config | 受支持已记录资源的配置与合规历史记录 |
| 是谁发出了已记录的 API 或账户请求？ | AWS CloudTrail | 包含身份、时间和已记录 API 详情的事件 |
| 如何在一个地方审查已配置的发现与安全控制？ | AWS Security Hub CSPM | 已配置账户与区域的集中发现及控制结果 |

GuardDuty 使用基础数据源，包括 CloudTrail 管理事件、与 EC2 关联的 VPC 流日志以及 DNS 日志。保护计划可以增加其他相关数据源的覆盖范围。请确认团队负责的账户和区域的启用情况与覆盖范围。发现结果是供防御人员审查的带上下文信号，其本身并不能证明业务影响或指明正确修复措施。在决定事件所需操作前，将发现时间戳与已批准变更、受影响账户及所涉角色会话进行比对。

Inspector 扫描受支持的工作负载，并报告覆盖范围内的软件问题或暴露情况。应对存在漏洞的镜像时，应核实实际部署的是哪个摘要（digest），基于合适的新基础镜像重建，并核实新的已部署摘要及重新扫描状态。仅修复注册表中的镜像标签不会替换已在运行旧镜像层的任务。如果某问题已有记录但暂无可行修复，请按组织审查流程上报，并将受影响工作负载与报告服务分开记录。

Macie 可以使用自动发现或配置的发现作业来发现 S3 中的敏感数据。确认搜索范围以及是否应用了采样。培训请使用合成数据，并检查发现是否已送达受访问控制的审查队列。避免在调查笔记中记录真实个人数据。发现结果可以引导检查哪些主体拥有访问权限，以及存储桶、分类和保留所有者能否安全定位对象，但不会自动决定每个涉及的数据集应由哪个业务组查看。

## 从源账户和区域检索培训发现结果

[AWS CLI GuardDuty 示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html)可检索现有发现的详情。下面的调整版本仅显示其 ID、类别、严重性和最后更新时间。它假设沙盒中已存在检测器和已批准的培训发现。请在正确区域替换该沙盒的检测器 ID 和发现 ID。该命令只读取发现，不改变其状态。

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

记录源服务、发现 ID、所属账户、区域和时间戳。如果启用了集中集成，请与中心系统的副本进行对比。验证审查工作流会为预期发现创建一个事件，并在再次收到该发现时在同一事件上记录更新。重复事件可能是现有发现的后续状态。请按需使用源标识符去重，并保留足够上下文以区分影响同一资源的不同事件。

测试工单如何分配所有者。例如，ECR 发现归属应用部署所有者，而数据分类发现归属数据所有者和云安全团队。共享的高严重性发现应及时进入约定好的事件流程。记录所有者在解决时必须捕获的证据，例如新的部署标识符和有效的重新扫描结果，或已修正的访问策略及来自预期客户端的验证。分配工单与证明恢复是两个不同步骤。

## 对比变更、当前状态与策略预期

使用 CloudTrail 识别修改了 security group 的已记录活动并核实身份与时间。使用 AWS Config 查看受支持资源在变更前后的已记录配置，以及对照预期规则的合规性。检查记录与投递设置。某些对象级操作需要收集数据事件，因此在假设跟踪应包含某次数据访问之前先核实相关事件覆盖范围。如果事件缺失，请依据记录设置与投递状态评估现有证据。

Security Hub CSPM 评估已配置的安全标准，并可聚合来自受支持服务以及已启用账户和区域的发现。集中审查简化了所有者分配，但原始检测服务在查看细节时仍然有用。在报告全组织覆盖之前，将成员账户和区域与预期清单对比，并评估源服务被禁用或未配置的情况。在每个重要覆盖分段中抽样一条合成发现，验证其通过已配置集成的传播情况。同时确认通知和事件标题中不含敏感个人数据。

:::exam-lens 根据所需证据选择服务
威胁检测使用 GuardDuty，受支持工作负载发现使用 Inspector，S3 敏感数据使用 Macie，已记录配置使用 Config，已记录活动使用 CloudTrail。使用 Security Hub CSPM 审查已配置控制和聚合发现。核实是哪个账户、区域和保护计划产生了证据。
:::

## 携带证据与归属交接发现结果

响应人员应记录发现 ARN、检测器区域、源账户、类型、资源和事件时间窗口。将原始工作负载标识符保存在受限事件记录中。演练使用已批准的测试发现。指派一名负责人保留遥测数据，并指派一名应用所有者验证预期工作负载行为。他们可以将发现窗口与部署时间线对比，判断资源活动是否符合预期。

假设相邻工作负载在同一小时内发生了一次计划内的 security group 变更。从 CloudTrail 检索相关 API 事件，并将其资源 ID 和时间戳与 GuardDuty 资源进行比对。随后查询 AWS Config 历史记录以查看当时该 security group 的状态。这可以确定两次变更是否涉及同一工作负载。如果无法建立关联，请将这一低置信度观察保留在时间线中，避免仅凭该证据关闭工单。

在安全团队队列和受影响账户两边同时审查关闭状态。已完成的工单应包含修复状态、后续检查证据，以及负责调查任何剩余告警的明确所有者。
