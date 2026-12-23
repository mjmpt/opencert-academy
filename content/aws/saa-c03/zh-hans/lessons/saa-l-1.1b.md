---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hans
title: "角色、STS 与跨账户访问: 基于角色的访问控制"
summary: "配置跨账户角色信任，限定所生成临时会话的范围，并使用经授权的测试角色验证访问权限。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 报告运行器需要跨两个账户访问
一家媒体公司在运维账户中使用工作负载角色运行报告。整理后的月度报告存放在单独的财务账户中。团队需要让运行器读取已批准的报告，并将原始数据和上传操作排除在授权之外。安全团队还询问如何将运行器的活动与运维账户中持有无关角色的员工活动区分开来。
:::

## 分别定义进入角色与后续访问

IAM 角色包含定义谁或什么可以担任该角色的信任策略。其权限策略用于决定生成的会话可以执行哪些操作。由 AWS Security Token Service 签发的临时凭证代表所担任的角色会话。底层应用程序应使用受支持的凭证提供商来获取并续期临时凭证。员工可以通过身份联合获取临时角色会话。工作负载则从运行它们的服务获得合适的角色，例如 EC2 实例配置文件、ECS 任务角色或 Lambda 执行角色。

对于通过角色进行的跨账户访问，源账户会授权调用方对目标角色调用 `sts:AssumeRole`。目标角色的信任策略允许源主体在满足条件的情况下担任该角色。调用成功后，AWS 会评估使用该目标角色会话发起的访问尝试。信任策略本身不会授予数据访问权限。请审查角色权限、资源策略、服务要求以及适用的账户控制。

| 问题 | 需要检查的配置 | 演练观察结果 |
|---|---|---|
| 运维运行器能否启动财务角色会话？ | 允许担任特定财务角色的源权限以及目标信任 | 调用返回预期的角色会话身份 |
| 该财务会话能否读取已批准的 S3 对象？ | 目标角色请求的操作和资源范围，以及适用的资源规则 | 已知的培训报告可以成功打开 |
| 会话能否读取未批准的培训报告或上传报告？ | 最小权限限制和资源侧控制 | 服务拒绝超出范围的请求 |
| 不在已批准执行者组中的员工能否使用相同路径？ | 员工实际角色对应的源端和目标端配置 | 担任角色的尝试被拒绝 |

STS 会随临时访问凭证返回会话令牌和过期时间。应用程序需要所有必需字段以及在过期前续期的计划。请勿将临时凭证写入支持日志和截图。如果一个角色会话再担任另一个角色，CLI 和 API 的角色链会将下一个会话限制为一小时。可能持续更长时间的工作需要经批准的刷新机制或另一条指定的凭证路径。

## 调整厂商的受信任角色示例

[AWS 跨账户委派教程](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html)描述了源执行者担任目标账户中的角色以访问 S3。此示例仅信任源账户中一个具名工作负载角色。账户 ID 和角色名称均为占位符。信任策略属于目标角色。必须由单独的目标权限策略来允许具体的已批准对象读取。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

请让所属账户团队为其 `ReportRunnerTraining` 角色授予对目标角色 ARN 调用 `sts:AssumeRole` 的权限。将目标账户中的权限绑定到合成报告，然后根据任务设置角色的最大会话持续时间。当请求只指定单一自动化角色时，避免向整个团队授予宽泛信任。为便于溯源，请在 CloudTrail 中查看源事件和目标会话身份。使用一致的会话名称或受支持的源身份方案，可帮助运维人员将活动关联到触发作业。

在经授权的双账户沙盒中，使用源配置文件运行 [STS assume-role 命令](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html)。该示例请求一个短会话并仅打印其角色标识符。这只是角色担任检查，独立于资源操作测试。如果角色已在经批准的 AWS CLI 凭证配置文件中配置，请使用该配置文件执行资源检查，而不要显示或手动复制临时凭证。

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

测试资源前，请使用目标角色配置文件运行 `aws sts get-caller-identity`，核实账户和角色会话 ARN。随后使用同一配置文件读取一个已批准的培训对象，并尝试范围外的读取或写入。仅成功担任角色并不能证明对象读取已获授权。即使策略正确，凭证续期问题也可能导致作业停止。请包含一次第一个短会话结束后的测试，确认工作负载遵循预期的续期路径。

## 将第三方访问和角色传递限定在任务范围内

当第三方服务代表多个客户担任客户角色时，请使用 AWS external ID 设计，并为每段客户关系分配唯一值。针对提供商预期的信任主体和 external ID 配置信任策略。该值用于在信任检查中识别关系。应将 IAM 身份验证和范围受限的角色权限视为保护数据的控制措施。请让提供商使用分配的 ID 完成一次成功的培训测试，并在沙盒中验证缺少必需 ID 时访问被拒绝。下线时，移除信任条目并检查任何独立的资源权限。

向 AWS 服务传递角色是另一项操作。部署角色可能需要 `iam:PassRole` 权限来为 Lambda 函数选择执行角色。在受支持的情况下，将该权限限定到已批准的角色 ARN 和目标 AWS 服务。Lambda 服务会依据其信任策略担任执行角色。部署函数的人员不需要在自己的会话中拥有函数执行权限。请在部署审查中包含已批准的执行角色 ARN 和接收服务。

:::exam-lens 跟踪每次交接中的主体
检查谁可以担任角色、AWS 创建了哪个会话以及该会话可以执行哪些操作。对于第三方委派，在信任端验证预期的 external ID。对于服务部署，明确部署者可以传递的角色以及将使用该角色的服务。
:::

## 一起审查调用方与目标端

在演练期间，源账户运维人员会在尝试切换角色前检查当前活动身份。目标团队拥有信任策略并确认调用方 ARN。记录担任角色调用返回的 ARN，然后使用已配置为担任该角色的已批准培训配置文件进行单独的只读目标检查。返回的角色 ARN 证明信任路径生效。对象读取证明随后针对该对象的 AWS API 授权生效。请独立审查这两项结果。

使用目标账户从未批准的角色安排第二次演练。预期结果是担任角色失败。将预期的拒绝与成功的测试和部署决定一并保留。如果外部厂商轮换到新的 AWS 角色，请通过审批流程更新信任条件并重复两项测试。合同结束时，移除信任条目并同时检查授予该厂商的任何持续性资源策略权限。仅更改角色信任会让其他已批准的访问路径处于未审查状态。
