---
id: awsdop-l-014
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-2
lang: zh-hans
title: 使用 Organizations 和 StackSets 推出账户基线
summary: 将账户治理与受控的 StackSet 部署相结合，以便在 AWS 组织中配置一致的控制措施。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts (AWS CloudFormation)
  checked: '2026-12-13'
  expect:
  - service-managed permissions
  - automatic deployments to accounts
  - operation preferences
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions
  - maximum available permissions
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What is AWS Control Tower (AWS Control Tower)
  checked: '2026-12-13'
  expect:
  - set up and govern an AWS multi-account environment
  - Account Factory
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
一家全国性物流公司在多个区域中为开发、暂存和生产环境分别设置了 AWS 账户。每个新账户都必须获得日志记录存储桶策略、基线警报和已批准的配置规则，同时由中央团队限制违反组织策略的操作。团队需要可重复的账户接入流程和安全的推出控制，无需手动重建每个基线。
:::

## 需要了解的内容

### 账户生命周期和防护机制

AWS 账户是一个隔离和管理边界，但创建账户不会自动实施所有工作负载控制。AWS Organizations 允许组织对成员账户进行分组和治理。服务控制策略（SCP）定义受影响账户中身份可用的最大权限。SCP 本身不会向身份授予权限。用户或角色仍需要适用的身份策略，其他权限控制也可能进一步缩小最终权限范围。

使用 SCP 设置组织范围的防护机制，例如阻止使用未获批准的服务，或限制在受治理区域之外执行操作。在广泛附加策略之前，先针对必需的操作测试该策略。SCP 可能影响组织管理结构和成员账户中的工作负载，因此推出时应包含小范围测试和恢复路径。不要将拒绝规则视为最小权限角色策略的替代品。角色策略说明允许执行哪些工作；SCP 则限定这些工作可执行的范围。

AWS Control Tower 通过组织着陆区提供设置和治理多账户环境的方式。Account Factory 可在该受治理环境中自动配置账户。账户创建流程应确立预期的组织位置和基线流程。但这并不能免除验证账户特定的所有权、网络连接、委派管理、工作负载访问权限或合规证据的需要。在假设现有账户与新配置的账户遵循相同生命周期之前，请确认现有账户如何注册和治理。

### 跨账户和区域的 StackSets

CloudFormation StackSets 可将 CloudFormation 堆栈部署扩展到指定的 AWS 账户和区域。StackSet 保存模板和部署配置，而堆栈实例表示部署到目标账户和区域组合中的实例。这适用于重复部署基线，例如配置记录器、监控角色或必需的操作参数。它集中管理推出过程，无需操作员手动创建每个堆栈。

使用服务托管权限时，StackSets 可与 AWS Organizations 集成，以便部署到组织账户。在配置自动部署后，此模型可自动部署到添加至所选组织单位的账户。自我管理权限使用由组织配置和维护的管理员角色与执行角色。选择符合组织集成和信任设计的权限模型。部署机制不会使不安全的模板变得安全，仅有组织成员资格也不能确保每个目标账户都已准备就绪。

StackSet 操作首选项控制推出行为，包括可并发执行堆栈操作的账户数量，以及故障对操作的影响。当模板涉及共享服务，或基线变更可能干扰工作负载时，区域顺序和并发数都很重要。先从有限的目标集开始，观察堆栈事件，并在确认变更后扩大范围。即使操作在其他位置继续进行，StackSet 也可能报告个别堆栈实例失败，因此要检查每个账户和区域的状态。

### 将控制措施组合起来

安全的账户接入路径包含不同层次。Account Factory 或经批准的 Organizations 工作流负责创建或注册账户。组织位置会应用预期的 SCP 防护机制。StackSets 将可重复使用的基础设施控制部署到所选账户和区域。账户角色和身份策略仅向管理员授予所需任务的权限。监控会检查预期资源和设置是否持续存在。

这些层次解决不同的问题。SCP 限制最大权限。StackSets 分发资源。Control Tower 协调受治理的账户环境。配置或审计服务可在部署后检查设置。将这些职责分开有助于更轻松地诊断故障。例如，账户可能处于 SCP 边界内，但由于 StackSet 部署失败而缺少日志记录资源。反过来，日志记录角色可能已经存在，但过于宽泛的角色策略仍可能违反预期的访问设计。

### 比较

| 功能 | 主要用途 | 操作证据 |
|---|---|---|
| AWS Control Tower Account Factory | 在受治理的着陆区中配置账户 | 账户配置和组织位置 |
| AWS Organizations SCP | 限定受影响账户的最大权限 | 策略附加情况和评估后的授权行为 |
| CloudFormation StackSets | 将模板部署到各账户和区域 | 堆栈实例和操作状态 |
| AWS Config 或其他审计控制 | 根据规则评估资源配置 | 合规性评估结果和历史记录 |

## 实际工作方式

物流平台团队在版本控制中定义基线模板。模板仅创建账户所需的资源，例如 AWS Config 规则，或具有狭窄信任策略的运维角色。中央管理员在测试组织单位中验证模板。他们确认目标服务在每个选定区域中均可用，并且已按要求配置执行角色或服务托管权限。

团队使用服务托管权限配置 StackSet，并选择应接收基线的组织单位。团队仅针对预期的账户生命周期启用自动部署，然后设置保守的操作首选项。包含少量非生产账户的金丝雀组织单位用于首次推出。操作员在添加生产组织单位之前，会检查操作状态和每个堆栈实例，包括失败项。之后更新模板时，也应遵循相同的审核和分阶段推出流程。

账户接入检查清单会单独附加已批准的 SCP 集。安全团队验证这些策略是否限定了最大权限，同时没有阻止必需的配置和恢复工作。管理员使用预期角色测试有代表性的允许和拒绝操作。团队还会验证账户的身份策略是否授予安装和维护基线所需的操作权限。如果必需的操作被拒绝，应一并审核防护机制和角色策略，而不是盲目移除控制措施。

简化的推出记录可以记录预期的控制措施：

```text
账户申请已批准
  -> 在正确的组织单位中配置或纳管账户
  -> 确认组织防护措施和所需身份角色
  -> 将基线 StackSet 部署到选定区域
  -> 审查每个目标堆栈实例及其状态
  -> 在工作负载交接前确认审计证据
```

这是一系列检查，并非单个 AWS 命令。具体 API 和控制台路径取决于由 Control Tower 还是单独的 Organizations 流程负责账户创建。记录这一职责归属，避免操作员通过不受治理的路径配置账户。将 StackSet 模板修订版本、操作标识符、目标列表、例外情况和完成结果记录在变更记录中。

如果新账户未收到基线，请先验证组织位置、StackSet 目标配置、权限模型和操作历史记录。检查自动部署是否适用于该组织单位，以及是否选择了相关区域。如果堆栈实例失败，应先根据其事件和权限进行诊断，然后再重试。不要认为账户创建成功就意味着所有 StackSet 资源均已成功部署。

:::predict 一个 StackSet 基线面向三个区域中的新生产 OU，首次试点操作在一个区域失败，其他区域成功。团队应扩大发布范围吗？
暂停扩展并检查失败的账户和区域实例。确认操作状态、目标角色访问权限、区域特定的服务限制和模板输入。修复原因期间，保持试点范围和已批准策略不变，然后重试并验证每个所需账户和区域的基线。多数成功并不能证明发布已完成，也不能证明可以安全跳过失败的批次。
:::
```oca-lab
{
  "id": "awsdop-014-stackset-branch",
  "type": "branch",
  "title": "控制区域基线发布",
  "start": "pilot-result",
  "nodes": {
    "pilot-result": {
      "prompt": "试点 StackSet 操作在两个区域成功，在第三个区域对一个账户失败。操作员下一步应做什么？",
      "choices": [
        {
          "label": "因为大多数实例成功，所以添加所有生产账户。",
          "verdict": "avoid",
          "outcome": "同一未解决故障可能扩散到整个生产 OU。",
          "explain": "部分成功并不能证明完整目标范围已就绪。"
        },
        {
          "label": "暂停发布并检查失败的账户和区域实例。",
          "verdict": "best",
          "outcome": "部署仍限制在已知的试点范围内。",
          "explain": "该故障可能揭示会影响后续账户的权限或区域限制。",
          "next": "scope-decision"
        }
      ]
    },
    "scope-decision": {
      "prompt": "失败实例缺少已批准的目标角色权限。修正角色后，合理的发布决策是什么？",
      "choices": [
        {
          "label": "重试试点，验证所有必需区域，然后按经过审查的批次扩展。",
          "verdict": "best",
          "outcome": "只有在基线覆盖经过验证并记录变更后才扩展。",
          "explain": "小批次能在故障影响整个组织之前使其显现。"
        },
        {
          "label": "提高并发度并忽略失败实例。",
          "verdict": "avoid",
          "outcome": "缺失的基线仍未解决，同时更多账户暴露于发布变更。",
          "explain": "并发度无法修复目标角色权限问题。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **将 SCP 当作允许策略。** 它只限定权限；身份策略和其他控制仍决定访问权限。
- **假设每个新成员账户都会自动继承已部署的资源。** 请验证 StackSet 目标和自动部署设置。
- **混用自我管理权限和服务托管权限。** 选择符合角色设计和 Organizations 集成要求的模型。
- **一次性向所有账户部署基线。** 先在有限的组织单位中测试并检查操作状态。
- **将 StackSet 操作状态成功视为所有实例均正常的证明。** 请检查账户和区域的结果。
- **假设 Account Factory 会取代访问设计。** 请分别验证角色信任、身份策略、网络、日志记录和工作负载所有权。
:::

:::exam-lens 考试重点
- 区分账户配置、权限防护和资源部署的职责。
- 说明 SCP 为什么不会向角色授予权限。
- 在需要与组织集成部署时，选择 StackSets 服务托管权限。
- 有意使用自动部署和操作首选项进行组织范围的推出。
- 在多账户操作后验证目标堆栈实例和失败项。
:::

## 总结

- 将账户创建和组织位置治理纳入接入流程。
- SCP 限定最大权限，但不会授予访问权限。
- StackSets 可跨账户和区域分发 CloudFormation 模板。
- 服务托管权限可将 StackSets 与 AWS Organizations 集成。
- 分阶段推出和逐个实例检查可在工作负载移交前发现故障。
