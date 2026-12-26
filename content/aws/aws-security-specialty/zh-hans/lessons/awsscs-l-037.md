---
id: awsscs-l-037
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: zh-hans
title: 使用 StackSets 部署账户基线
summary: 使用支持 Organizations 的 StackSets，在账户加入或变更组织单元时一致地部署经批准的安全基线。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-orgs-associate-stackset-with-org.html
  title: Create CloudFormation StackSets with service-managed permissions
  checked: '2026-12-13'
  expect:
  - StackSet can target your entire organization
  - StackSet can target your entire organization
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts
  checked: '2026-12-13'
  expect:
  - With service-managed permissions, you can deploy stack instances to accounts managed by AWS Organizations
  - automatic deployments to accounts that you add to your organization in the future
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief 场景
一家医疗软件公司在 AWS Organizations 中设有独立的生产、开发和安全账户。审计人员发现，部分账户缺少标准配置记录器和事件联系参数。平台团队需要向现有成员账户部署经批准的基线，并确保新建账户也能获得该基线，而不必依赖工程师记住检查清单。
:::

## 需要了解的内容

### StackSet 模型

AWS CloudFormation StackSets 可将堆栈扩展到多个账户和区域。StackSet 包含一个模板和部署设置。每个堆栈实例都代表该 StackSet 部署到一个目标账户和区域。此模型适用于需要集中管理相同基线，同时让应用团队继续控制各自堆栈的情况。

对于 AWS Organizations 中的账户，服务托管权限允许 CloudFormation 创建并使用所需的服务角色。CloudFormation StackSets 与 Organizations 之间必须启用可信访问。组织必须启用所有功能；仅有整合账单并不足够。管理账户管理员负责激活可信访问。启用后，管理账户和已注册的委派管理员均可创建和管理服务托管式 StackSets。

服务托管权限的范围受组织边界限制。StackSet 可以面向整个组织或所选组织单元（OU），而目标父 OU 包含其子 OU。账户筛选条件可进一步缩小目标范围。即使管理账户属于该组织本身，也不能将其作为服务托管式 StackSets 的部署目标。组织外的账户也无法作为目标。此边界有助于将组织结构纳入部署设计。

### 选择部署目标

当成员关系代表稳定的策略边界时，例如生产账户，应使用 OU。面向整个组织的目标适用于真正普遍适用的基线，但也可能增加管理例外的难度。如果安全资源不应出现在沙盒 OU 中，应选择适当的 OU 作为目标，而不是依赖操作人员在部署后排除账户。

自动部署可以在账户加入目标组织或 OU 时添加 StackSet 实例。根据 StackSet 的自动部署设置，它也可以处理账户在 OU 之间的移动。应将其视为生命周期自动化，而不是测试模板或定义安全移除行为的替代方案。删除堆栈实例可能会删除该堆栈管理的资源。如果基线拥有持久性资源，请检查保留和删除策略，并分阶段更改目标范围。

委派管理可将日常 StackSet 操作与管理账户分开。这并非仅限于特定 OU 的权限：AWS 文档说明，委派管理员可以向组织中的任何账户部署，管理账户也无法将其限制在特定 OU 或 StackSet 操作范围内。仅向严格受控的平台账户授予委派管理权限，并通过 IAM 权限、审核和监控管理其操作人员。

### 基线内容和所有权

基线应包含所有权明确的资源。例如，安全运营、配置收集和组织范围日志目标所用的标准 IAM 角色。不要仅因部署方便，就把特定于应用的资源放入同一个 StackSet。由多个团队共同负责生命周期，会让故障和资源移除更难处理。

使用服务托管权限的 StackSets 有明确的模板限制。它们不支持嵌套堆栈，也不支持包含宏或转换的模板。采用现有模板前应检查这些限制。如果模板需要不受支持的功能，应对其进行简化或拆分，或者采用其他部署模型，并充分了解其运营权衡。

## 实际工作方式

公司首先将账户划分到各个 OU，并在源代码控制中批准基线模板。安全团队在非生产 OU 中测试模板。Organizations 管理账户中的管理员通过 CloudFormation StackSets 激活可信访问。随后，平台团队创建一个使用服务托管权限的 StackSet，仅选择生产和开发 OU，并选择需要部署基线的区域。

例如，模板可以创建一个供中央安全账户使用的 IAM 角色。其信任策略必须指定获准的中央主体，并将角色权限限制在预期的读取或响应任务范围内。模板审核既要检查资源配置，也要检查部署目标。错误的信任策略若复制到所有账户，会造成整个账户群的暴露，因此变更流程应将模板审核和部署范围审核作为两项独立控制。

批准首次部署前，应为每项资源定义所有权边界。StackSets 通过堆栈实例跟踪资源，因此直接修改由中央管理的资源可能被覆盖，或造成漂移，需要在下一次更新时解决。应告知账户团队哪些资源由中央管理，并提供变更申请渠道。对于紧急修改，应记录原因，然后有计划地协调模板与堆栈实例。此运营约定可减少事件响应期间的意外，也能让后续审计更容易开展。

安全的部署应分阶段进行：

1. 验证模板语法和安全设计，包括 IAM 策略范围及资源删除行为。
2. 部署到专用测试 OU，并检查每个目标区域中的堆栈实例状态。
3. 使用测试角色会话确认最终资源和预期的中央访问权限。
4. 扩大到有限的生产 OU，监控故障；运营团队接受结果后，再添加其他 OU。
5. 只有在确定账户进入或离开目标 OU 时的处理方式后，才启用自动部署。

如果实例失败，不要立即扩大权限或重试整个组织。应查明原因是模板错误、区域选择、账户限制，还是账户级冲突。在模板或部署计划中解决原因后，再对有限目标重试。将 StackSet 操作记录与变更请求一同保留，以便响应人员确认准确的模板版本以及受影响的账户和区域组合。

| 部署方式 | 权限设置 | 目标边界 | 账户生命周期 |
|---|---|---|---|
| 服务托管式 StackSet | 可信访问和 AWS 托管角色 | 组织内的 OU 或账户 | 可自动部署到符合条件的新账户 |
| 自行管理式 StackSet | 团队创建管理角色和执行角色 | 已配置角色和信任关系的账户 | 团队负责维护角色设置和目标选择 |
| 每账户手动堆栈 | 本地凭证和权限 | 单独选择的账户 | 新账户需要单独操作 |

:::predict 多个现有成员账户缺少获批的配置记录器和事件联系人参数。哪种部署方法能同时覆盖当前账户和未来账户？
使用 StackSet 部署到获批的组织单元以覆盖现有成员账户，并为新账户配置自动部署，然后验证实例状态和资源是否存在。
:::

```oca-lab
{
  "id": "awsscs-037-stackset-branch",
  "type": "branch",
  "title": "部署账户基线",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "现有生产账户缺少获批的记录器。平台团队部署前应检查 StackSets 的哪种目标范围？",
      "choices": [
        {
          "label": "以获批的生产组织单元为目标，并验证账户覆盖范围。",
          "verdict": "best",
          "outcome": "基线范围限定为预期的工作负载账户。",
          "explain": "按 OU 指定目标可明确部署账户范围。",
          "next": "newaccounts"
        },
        {
          "label": "不检查排除项就将所有组织单元设为目标。",
          "verdict": "avoid",
          "outcome": "资源可能会被部署到非预期账户。",
          "explain": "广泛指定目标前，先确认管理账户和专用账户的处理方式。"
        }
      ]
    },
    "newaccounts": {
      "prompt": "当前成员账户已显示基线。团队应如何覆盖未来账户？",
      "choices": [
        {
          "label": "启用受支持的自动部署，并验证新的 StackSet 实例。",
          "verdict": "best",
          "outcome": "新的适用范围内账户会收到获批的基线工作流。",
          "explain": "自动部署可覆盖初次推广后创建的账户。"
        },
        {
          "label": "依赖账户负责人记住手动检查清单。",
          "verdict": "avoid",
          "outcome": "覆盖情况取决于非正式步骤。",
          "explain": "可重复的部署流程能提供更有力的证据。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **习惯性地将整个组织设为目标。** 首先确定哪些 OU 应拥有该资源，以及是否有意排除管理账户。
- **误以为委派管理员受 OU 限制。** AWS 授予其面向整个组织的广泛部署能力；应相应保护委派账户。
- **忘记可信访问的前提条件。** 确认 Organizations 已启用所有功能模式，并由获授权的管理账户管理员激活访问权限。
- **认为自动部署没有风险。** 账户移动和移除可能会改变堆栈实例。启用前应定义资源保留和删除行为。
- **重复使用不受支持的模板功能。** 服务托管式 StackSets 不支持嵌套堆栈、宏或转换。应尽早测试实际模板路径。
- **混淆中央所有权和应用所有权。** 将基线资源保持为可分离状态，避免 StackSet 更新意外管理其他团队拥有的工作负载。
:::

:::exam-lens 考试重点
- 需要向 AWS Organizations 管理的账户集中部署时，选择服务托管权限。
- 区分组织和 OU 目标与跨组织部署。
- 理解可信访问和委派管理员的权限范围。
- 考虑账户加入目标 OU 或在目标 OU 之间移动时的自动部署行为。
- 选择 StackSets 前，识别模板功能限制。
:::

## 总结

- StackSets 根据中央定义，在多个账户和区域创建并管理堆栈实例。
- 服务托管权限依赖与 AWS Organizations 的可信访问。
- OU 目标可体现安全边界，而委派管理员仍拥有面向整个组织的广泛部署权限。
- 自动部署支持新账户，但需要周密规划生命周期和删除行为。
- 扩大基线部署范围前，应分别测试模板和部署范围。
