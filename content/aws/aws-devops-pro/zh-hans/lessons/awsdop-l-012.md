---
id: awsdop-l-012
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-2
lang: zh-hans
title: 大规模自动化安全账户接入
summary: 结合 Organizations、Control Tower、IAM、SCP 和 StackSets 接入账户并分发经过审核的基线。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: DOP-C02 Domain 2 task statements
  checked: '2026-12-13'
  expect:
  - Deploy automation to create, onboard, and secure AWS accounts
  - Applying IAM solutions for multi-account
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts
  checked: '2026-12-13'
  expect:
  - service-managed permissions
  - automatic deployments to accounts
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What Is AWS Control Tower?
  checked: '2026-12-13'
  expect:
  - set up and govern an AWS multi-account environment
  - Account Factory
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions
  - maximum available permissions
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
一家软件公司收购了三个业务部门，每个部门都有现存的 AWS 账户和不同的运营实践。中央云团队必须以一致方式接入新账户，在两个区域应用基线控制措施，并避免向自动化流程授予广泛且永久的访问权限。设计必须区分账户治理与向账户部署资源。
:::

## 需要了解的内容

### 组织和账户生命周期

AWS Organizations 将账户归入一个组织和组织单位 (OU)。管理账户拥有该组织，应专用于组织级任务。委派管理允许受支持的服务使用指定的成员账户进行服务管理。结构良好的组织会根据需要将工作负载或环境分开，以改善策略、账单或运营边界。

AWS Control Tower 可以使用集成服务建立和治理多账户登录区。Account Factory 提供标准化的账户预置工作流程，而控制措施则提供预防性、侦测性或主动式治理。Control Tower 是一个编排层，不能取代对 Organizations、IAM、日志记录和服务配置的理解。现有账户可能需要先注册并修正问题，才能符合登录区基线。

创建账户和接入账户是两个独立阶段。创建账户会建立 AWS 账户。接入账户则会将其关联到预期的组织结构、应用基线控制措施、配置访问权限和日志记录，并确认账户已准备好运行工作负载。通过明确的责任归属和记录状态来自动化此流程，以便重试。对于部分完成的工作流程，应根据观察到的状态继续执行，而不是创建重复账户或假定每个步骤都已成功。

### 策略、角色和部署权限

服务控制策略 (SCP) 为成员账户主体设置权限边界。它们不会授予权限。IAM 角色策略或其他适用的权限策略仍必须允许该操作，而且有效权限受所有适用控制措施的约束。SCP 不会影响 Organizations 管理账户中的主体，因此应限制在该账户中执行常规工作负载操作。

跨账户自动化应在目标账户中担任一个信任策略和权限范围都受到严格限制的角色。中央部署身份需要有权担任该角色，而目标角色的信任关系必须允许预期主体。使用临时角色会话，并按用途或环境区分部署角色。组织范围的角色虽然方便，但会扩大流水线凭证遭到泄露时的影响。

### 使用 StackSets 进行区域推出

CloudFormation StackSets 会将通用模板部署到所选账户和区域中的堆栈。服务托管权限与 AWS Organizations 集成，并可自动部署到加入组织的账户。自行管理的权限依赖操作员在管理员账户和目标账户中配置的角色；如果建立了所需的信任关系，也可用于组织以外的账户。

StackSet 具有区域性。操作员必须了解 StackSet 定义所在的区域。堆栈实例代表目标账户和区域的组合。操作首选项控制推出行为，包括并发数、故障容忍度和区域顺序。安全的推出应从有限的目标集开始，观察故障和运行状况，然后再扩大范围。自动部署适用于标准化基线，但必须结合模板审核、OU 目标选择和经过测试的故障处理。

| 需求 | 适用机制 | 该机制本身不会执行的操作 |
|---|---|---|
| 组织和治理账户 | AWS Organizations | 配置每项工作负载资源 |
| 预置标准化账户 | Control Tower Account Factory | 证明每个现有账户都符合要求 |
| 设置最大权限边界 | SCP | 授予 IAM 主体权限 |
| 部署共享区域资源 | CloudFormation StackSets | 保证每个目标堆栈都成功 |
| 配置目标账户部署身份 | 跨账户 IAM 角色 | 免除对中央账户和目标账户信任关系的审核 |

## 实际运作方式

公司首先将账户划分到安全、基础设施和工作负载等 OU 中。团队试行 Control Tower 基线，并确定需要注册的现有账户。预置工作流程会记录账户元数据、负责人、环境和所需区域。流程会创建或选择账户，将其放入获批的 OU，配置访问权限，并检查是否已启用所需日志记录和控制措施，然后才将接入标记为完成。

要在成员账户中部署资源基线，团队会在 Organizations 中为 CloudFormation StackSets 启用可信访问，并使用服务托管权限。团队将目标设为一个试点 OU 和少数几个区域。模板经过审核并进行版本管理。团队会监控 StackSet 操作，并在扩大目标覆盖范围之前调查失败的堆栈实例。只有在了解账户放置规则和基线行为后，才会为之后加入的账户启用自动部署。

部署角色与 SCP 并非同一机制。角色信任策略规定哪些主体可以担任该角色。角色权限策略规定该会话可以执行哪些操作。SCP 限制成员账户主体可用操作的最大范围。例如，中央策略可以禁止使用未经批准的区域，而部署角色则授予基线所需的 CloudFormation 权限。两种控制都必须允许预期操作。

推出计划可以按以下操作方式表达：

```text
1. 选择已批准的 OU 和试点账户。
2. 确认目标区域和 StackSet 管理员区域。
3. 审查模板版本、参数和所需服务角色。
4. 以保守并发度启动 StackSet 操作。
5. 检查操作状态以及每个失败的堆栈实例。
6. 在试点范围内修复权限、配额或模板原因。
7. 扩展到下一账户批次并记录结果。
```

当新的业务部门申请账户时，工作流程应具备幂等性。它会检查账户是否已存在，确认账户所属的组织和 OU，并将当前基线状态与目标状态进行比较。如果之前的运行已创建账户，但在 StackSet 注册之前失败，重试时应从已知状态继续。不要仅为了触发策略就将未经验证的账户直接放入生产 OU；应先确认继承的 SCP 和控制措施会产生什么影响。

SCP 变更需要分阶段验证。AWS 建议先进行测试，不要将未经审核的 SCP 附加到组织根。创建测试 OU，迁移少量账户，并检查服务使用情况和 CloudTrail 活动。确认所需的部署、日志记录、恢复和支持工作流程仍能正常运行。记录恢复路径，并牢记 SCP 中的允许规则不会创建 IAM 尚未授予的访问权限。

:::predict 入驻工作流创建了账户并将其放入试点 OU，但 StackSet 操作报告某个区域中的实例失败。工作流应将账户标记为就绪吗？
不应。将账户保持为未完成入驻状态。检查失败的堆栈实例及其操作状态，然后检查目标角色权限、区域服务限制和模板参数。修复原因后，对现有账户和已批准 OU 重试部署。只有在预定区域内验证了所需控制、访问、日志记录和基线资源后，才能将入驻标记为完成。
:::
```oca-lab
{
  "id": "awsdop-012-onboard-branch",
  "type": "branch",
  "title": "解决未完成的账户入驻",
  "start": "failure-review",
  "nodes": {
    "failure-review": {
      "prompt": "新账户位于已批准的试点 OU 中，但其 StackSet 实例在第二个区域失败。下一步安全操作是什么？",
      "choices": [
        {
          "label": "检查失败实例及其操作详情。",
          "verdict": "best",
          "outcome": "在确认原因期间，入驻记录保持未完成状态。",
          "explain": "实例失败可能由区域权限、配额或模板问题导致。",
          "next": "retry-check"
        },
        {
          "label": "因为第一个区域成功，所以将账户标记为就绪。",
          "verdict": "avoid",
          "outcome": "就绪记录掩盖了缺失的区域基线。",
          "explain": "工作负载依赖账户之前，账户必须满足已批准的发布范围。"
        }
      ]
    },
    "retry-check": {
      "prompt": "失败原因是缺少目标角色权限，现已更正。团队应如何继续？",
      "choices": [
        {
          "label": "创建另一个账户并放弃失败的实例。",
          "verdict": "avoid",
          "outcome": "组织会多出一个不必要的账户，部署状态也仍未解决。",
          "explain": "权限问题已修复，因此应协调现有入驻流程。"
        },
        {
          "label": "对现有账户重试经审查的 StackSet 操作，并验证两个区域。",
          "verdict": "best",
          "outcome": "记录重试后，同一账户即可完成基线配置。",
          "explain": "根据已观察状态重试可避免重复创建账户，并确认完整范围。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **将 SCP 当作访问授权。** SCP 只限制最大权限；授权仍由 IAM 和资源策略提供。
- **首次 StackSet 操作就针对所有账户和区域。** 先进行试点，检查堆栈实例结果后再扩大范围。
- **认为 Control Tower 会自动使所有旧账户符合要求。** 注册和修正问题是明确的运营工作。
- **混淆角色信任关系和角色权限。** 调用方担任角色的能力，以及目标角色的信任关系和权限，都必须相互匹配。
- **在管理账户中执行常规操作。** 管理账户应专注于组织级管理，并在受支持的情况下使用委派管理。
- **不检查状态就重试创建账户。** 让接入流程具备幂等性，并根据观察到账户和基线状态继续执行。
:::

:::exam-lens 考试重点
- 根据任务涉及账户治理、预置、授权还是资源推出，选择 Organizations、Control Tower、SCP、IAM 角色或 StackSets。
- 说明服务托管 StackSets 如何使用 Organizations，以及自动部署对新添加账户的影响。
- 规划分阶段的多账户和多区域部署，并监控操作。
- 区分权限边界、IAM 授权和角色信任关系。
- 构建可恢复的账户接入流程，以处理部分完成的情况。
:::

## 总结

- Organizations 提供账户层级结构；Control Tower 编排受治理的登录区和账户预置。
- 创建账户、注册账户、部署基线和验证就绪状态是生命周期中的独立步骤。
- SCP 限制成员账户权限，绝不授予权限。
- 跨账户角色需要经过审核的信任关系和范围受限的权限。
- StackSets 使用操作首选项和可观察的堆栈实例，跨账户和区域部署通用模板。
- 在启用广泛的自动覆盖范围之前，先试点并验证每个推出阶段。
