---
id: sap-l-2.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.1
lang: zh-hans
title: 策略评估、权限边界与服务控制策略深入
summary: 显式拒绝永远胜过任何允许。 边界和 SCP 封顶权限，永不授予权限。 跨账户访问通常两端都需允许。 条件可把匹配的允许变为拒绝。 护栏需要测试和受保护的例外路径。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities (AWS)
  checked: 2026-12-10
  expect:
  - permissions boundaries
  - permissions boundary
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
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
两起事故困扰平台团队。一名带 Allow 策略的开发人员在生产账户仍收到 AccessDenied，一名安全团队成员改了角色策略期待更宽访问却无效果。另有，管理层担心工作负载账户管理员可能停用日志。您需要解释身份策略、资源策略、边界、会话策略和服务控制策略如何组合，并设计封顶账户却不授予访问的护栏。
:::

## 核心知识

### 请求如何评估

AWS 对请求评估每个适用策略。评估从隐式拒绝出发：无任何允许，请求被拒。任何适用策略中的显式拒绝胜过每个允许。同一账户内，受上限约束下，基于身份策略中的允许或点名该主体的基于资源策略中的允许，可满足允许要求。跨账户时，两端一般都必须允许：主体账户的身份策略和资源账户的资源策略，除非资源策略在其自有账户上下文直接点名主体。条件按源 IP、MFA 是否存在、组织 ID、区域、时间和资源标签收窄语句。

上限是取交集而非相加。用户或角色上的权限边界设定基于身份策略可授予的最大权限，即便身份策略允许更多。会话策略进一步收窄临时会话。附加在组织根、组织单元或账户上的服务控制策略，设定该账户内主体可得的最大权限，对多数服务包括账户根用户，并带必须谨慎替换的默认完全 AWS 访问策略。没有哪种上限策略单独授予任何东西。场景中带允许的 AccessDenied，通常是上限、显式拒绝、跨账户调用缺资源端允许，或评估为 false 的条件。

一个有效的诊断模式有助于校正直觉。假设角色会话在沙箱账户有效，在生产以相同身份策略附加却失败。差异几乎从来不在允许语句，因为允许相同。差异活在主体之上的上限里：生产位于带区域限制 SCP 的组织单元之下，或带 Identity Center 权限集添加的边界，而沙箱没有。从组织根向下读评估，再到主体边界，再到身份和资源允许，再到条件，几分钟就定位拒绝层。同一顺序也解释相反情形：会话意外成功，即同一账户基于资源策略允许了动作，尽管身份策略没有，在一个账户内这是正确的，却是跨账户设计中常见的困惑源，那里通常两端都需允许。把哪层产生了每种结果记录进事故工单，把策略调试从猜测转为证据，修复随之只应用于造成拒绝的那层，绝不靠在堆栈别处加宽泛允许。

### 把边界和 SCP 设计为护栏

服务控制策略设计从工作负载账户中绝不能发生的事出发：离开组织、停用强制日志、删除中心跟踪、分离 SCP，或在批准 Region 外创建资源。SCP 在组织范围内拒绝这些动作，而完全运营在护栏内继续。先在沙箱组织单元测试 SCP 影响，因为拒绝所需服务动作的 SCP 会造成无本地覆盖的中断。SCP 在组织管理账户不以同样方式应用，这正是管理账户凭证需要最严保护的原因。

权限边界服务于不同范围：它封顶单个账户内的一个主体。为开发人员创建角色的委派管理员收到只允许在标签资源上做工作负载动作的边界，iam:PermissionsBoundary 条件迫使该边界放到创建角色上。两者合起来，SCP 从组织封顶账户，边界在账户内封顶主体，身份策略授予实际工作。KMS 密钥、S3 存储桶和 SQS 队列等关键资源上的资源策略添加跨账户授予的资源端，并可要求组织条件。考试期待考生正确分层这些，而不是写出越来越大的允许策略。

### 系统地诊断拒绝的访问

被拒请求留下证据。CloudTrail 记录事件、主体、动作和常有的原因上下文。IAM 策略模拟和 Access Analyzer 解释哪条策略起了作用。诊断顺序固定：先查处处显式拒绝，再查路径上每个上限，从组织级 SCP 经主体边界到会话策略，然后查身份端允许，跨账户调用还要查资源端允许，再评估 MFA、源 IP 和组织等条件。跳去添加管理员策略是经典错误动作，因为允许不能覆盖显式拒绝或上限。

SCP 设计还与服务入职互动。新服务和功能可能在测试前被允许名单式 SCP 拒绝。使用 aws:RequestedRegion 的区域限制 SCP 是常见护栏，配上对报告主 Region 的全球服务的例外。拒绝 iam:CreatePolicyVersion 和离开组织动作保护护栏本身。每道护栏需要负责人、测试账户和有文档的紧急路径，因为无受控例外流程的护栏会成为事故瓶颈。专业设计把上限、授予和证据路径一并写明。

## 实践运作方式

把护栏写成拒绝离开组织和篡改中心日志的 SCP，再用模拟测试其影响。命令块模拟受边界限制的主体。

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::1111222233334444:user/boundary-test \
  --action-names organizations:LeaveOrganization,cloudtrail:StopLogging \
  --resource-arns '*'
```

步骤 1：为困惑开发人员映射评估路径：组织 SCP、账户 OU、身份策略、边界和资源策略。记录哪层拒绝，因为修复只属于那层。

步骤 2：起草 SCP，拒绝工作负载 OU 离开组织、分离 SCP、篡改中心 CloudTrail 和未批准 Region。附加到沙箱 OU，在生产附加前运行有代表性工作负载。

步骤 3：为委派管理员和服务关联角色创建路径设权限边界，角色创建策略带 iam:PermissionsBoundary 条件。

步骤 4：移除事故期间添加的宽泛允许，保留精确允许，添加 Access Analyzer 评审和护栏变更的 CloudTrail 告警，使下一次拒绝几分钟内从证据诊断。

### 对比

| 策略层 | 附加对象 | 授予或封顶 |
| --- | --- | --- |
| 基于身份的策略 | 用户、组或角色 | 授予实际工作权限 |
| 基于资源的策略 | 存储桶、队列、密钥或其他资源 | 授予点名主体，支持跨账户访问 |
| 权限边界 | 用户或角色 | 封顶该主体的基于身份授予 |
| 服务控制策略 | 组织、OU 或账户 | 封顶账户范围内全部主体 |
| 会话策略 | 单个临时会话 | 把该会话收窄到角色最大值之下 |

:::predict 部署角色可以向一个制品存储桶写入数据，但其信任策略接受来自整个外部组织的会话。审查时应首先更改什么？
首先将信任策略收紧到预期的工作负载身份和可验证上下文，例如获批的代码库和部署分支，然后在发布前测试生成的角色会话。权限策略已经限制了目标操作，但并未确认哪些外部工作负载可以担任该角色。分别审查两侧：信任策略决定谁能进入，权限策略决定会话能做什么。让角色使用较短的有效期，通过 CloudTrail 记录角色担任和使用情况，并指定策略更改负责人。如果外部系统无法提供所需声明，应记录例外，并采用独立且受限的集成路径，而不要放宽所有部署角色。
:::

:::warning 常见误区
- 为修显式拒绝或边界上限造成的拒绝加 Allow 策略，毫无帮助。
- 把 SCP 或边界当授予，并困惑为何无人能行动。
- 未经沙箱测试把拒绝一切的 SCP 附加到生产，造成中断。
- 忘记跨账户访问存储桶或密钥需要的资源端允许。
- 让工作负载管理员修改约束他们的护栏。
:::

:::exam-lens 考试重点
- 按序走评估：隐式拒绝、显式拒绝、上限，再允许和条件。
- 用 SCP 封顶账户、边界封顶主体，身份策略来授予。
- 多数跨账户调用要求两端都允许。
- 在沙箱 OU 测试 SCP 后再上生产，并保护护栏动作。
- 从 CloudTrail 和模拟证据逐层诊断拒绝。
:::

## 总结

- 显式拒绝永远胜过任何允许。
- 边界和 SCP 封顶权限，永不授予权限。
- 跨账户访问通常两端都需允许。
- 条件可把匹配的允许变为拒绝。
- 护栏需要测试和受保护的例外路径。
