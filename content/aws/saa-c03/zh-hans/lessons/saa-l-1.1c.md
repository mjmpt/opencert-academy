---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hans
title: "多账户安全: Organizations、SCP、Control Tower、Identity Center 与联合身份"
summary: "将账户防护栏与用户访问分开，并沿 AWS Organizations 层级验证继承的控制。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 两个收购来的 AWS 账户必须遵循生产防护栏
一家公司收购了一项使用两个 AWS 账户的服务。生产资源必须纳入现有的日志记录和访问设计。开发人员需要在专用沙盒中获得更广泛的实验权限。审计人员询问如何判断某项限制是否继承自组织单位、正确的工程师是否拥有账户访问权限，以及某次部署是被阻止还是仅被标记。
:::

## 定义账户边界与职责

AWS Organizations 将账户分组到组织单位（OU）中。先根据共享需求进行分组，例如生产和沙盒。账户用于分隔资源所有权，并为许多服务配额和权限创建边界。OU 将账户分组以便进行统一策略管理。当组织需要不同运维人员和更强隔离时，请为日志归档和审计等职责保留单独账户。确定账户创建、策略变更和委派管理在何处执行。

当团队需要托管式 landing zone 设置和可重复的账户纳管时，请使用 AWS Control Tower。Account Factory 支持标准化账户置备。在团队接收账户之前，定义必须存在哪些基线资源、授权角色和日志设置。纳管现有账户时，将其现有资源和配置与 landing zone 要求进行对比并核实兼容性。在移动前记录精确的 OU 和防护栏。某些应用依赖在某个 OU 中允许但在另一个 OU 中受限的权限，因此请先测试其已记录的路径。

| 问题 | 机制 | 证据 |
|---|---|---|
| 该成员账户中受覆盖的主体最多可以尝试什么操作？ | Service control policy | 直接和继承的 SCP 以及使用预期主体验证的请求 |
| 受覆盖的组织资源上仍可能拥有哪些权限？ | Resource control policy | 支持的服务范围和资源侧防护栏 |
| 哪些员工可以使用分配的角色启动账户会话？ | IAM Identity Center permission set 与分配 | 组成员资格、账户分配以及预期的成功登录 |
| 通过模板置备的受支持资源能否在创建前通过基线检查？ | Control Tower 主动控制 | 所测试模板的 CloudFormation 置备结果 |
| 已部署的资源是否符合规则？ | 检测控制 | 带有已记录响应所有者的发现或合规结果 |

## 将防护栏与实际授权分开

SCP 限制成员账户中受影响主体的最大可能权限。它本身不授予这些权限。例如，Identity Center permission set 可以授予描述 EC2 实例的权限，而 OU 策略可以约束超出已批准部署设计的操作。Organizations 管理账户中的用户和角色不受 SCP 影响。请使用成员账户中严格限定范围的练习身份来测试防护栏，并将管理账户保留给必需的组织工作。

RCP 为组织内受支持的资源设置最大可用权限。RCP 是用于访问资源侧的另一类策略。依赖 RCP 之前，请检查当前支持的服务列表。RCP 本身不会向工程师授予访问权限。请将资源授权变更与授予权限的 IAM 策略及适用的账户级控制一起审查。从宽泛资源范围复制的策略可能会影响原变更工单未列出的应用。先从沙盒 OU 开始，测试已批准的应用路径和被拒绝的请求。

IAM Identity Center permission set 是用于访问已分配 AWS 账户的可复用策略集合。使用相关的 permission set 将特定业务组分配到目标账户。对于此次收购，应将运维团队预期的生产读取权限与沙盒部署权限分开分配。成功的单点登录仅证明身份提供商允许该用户通过。请确认分配的会话适用于目标账户，且另一账户在分配范围之外。对照已批准的登录流程检查身份提供商的组同步和 MFA 状态。

## 移动期间检查直接和继承的策略

[Organizations AWS CLI 参考](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples)包含一个检索直接附加到账户的 SCP 的示例。以下只读版本使用示例成员账户 ID，并选择标识符和名称。请在沙盒中通过经授权的组织管理会话运行。

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

直接列表可能为空或仅包含基线策略，而更多限制是通过继承生效的。请检查账户的父 OU 以及直至组织根的每个上级层级。使用 OU 或根 ID 运行相同命令以检查这些层级上的直接附加。阅读每条策略中适用的规则和条件。仅凭附加的策略名称无法证明它允许哪些操作。在变更记录中保留层级结构、直接策略 ID 以及经验证的精确操作。

例如，生产 OU 允许在已批准区域执行只读审计工作流，而沙盒 OU 使用不同的基线。移动收购账户时，请检查哪些父策略会发生变化，然后在该账户内使用经批准的合成部署或读取验证结果。将用户使用的 permission set 与请求记录中的角色会话身份进行比较。如果操作被拒绝，请在审查中同时保留 IAM 权限语句和适用的组织策略引用。不要依赖从管理账户复现来判断成员账户 SCP 是否生效。

## 根据保证要求选择 Control Tower 行为

预防性控制限制选定操作。检测控制可以识别配置违反规则的已部署资源，并为团队提供调查证据。主动控制可以在通过 CloudFormation 置备前检查受支持的资源声明。请确认所选特定控制的实现方式及其覆盖的账户和区域。如果工程师通过其他路径创建资源，面向 CloudFormation 的主动控制本身不会验证该部署路径。

记录账户的首次生产部署，并核实预期的集中日志目标收到其记录。指派一名负责人处理检测结果，以及一名负责人审批临时例外。演练当纳管或 OU 移动意外改变所需权限时，团队如何将账户恢复到先前已批准的状态。标签正确的账户仍可能存在漂移或缺失组分配。以观察到的应用行为和账户控制关闭工单。

:::exam-lens 定位权限授予与组织限制
Organizations 提供层级结构。SCP 和 RCP 在各自支持范围内设置限制，Identity Center 将用户和组分配到 permission set，Control Tower 提供 landing zone 控制。在判断最终访问结果之前，先检查继承的策略路径和实际的账户会话。
:::

## 将移动记录为一次变更

移动前采集账户清单，并记录两条 OU 路径上的策略附加情况。让工作负载所有者执行一次只读生产检查，并在合适的测试账户中运行常规测试部署。应用所有者可以在其他账户走相同路径之前发现新防护栏导致的故障。
