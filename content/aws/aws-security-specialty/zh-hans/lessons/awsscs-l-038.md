---
id: awsscs-l-038
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: zh-hans
title: 在资源发生变更前强制执行部署规则
summary: 结合模板验证与部署时控制，以便及早发现不安全配置，并在强制执行点阻止这些配置。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cloudformation-guard.html
  title: Validate templates with Guard
  checked: '2026-12-13'
  expect:
  - policy-as-code tool
  - policy-as-code tool
- url: https://docs.aws.amazon.com/cloudformation-cli/latest/hooks-userguide/creating-and-managing-hooks.html
  title: Creating and managing CloudFormation Hooks
  checked: '2026-12-13'
  expect:
  - evaluate your CloudFormation resources before allowing stack creation, modification, or deletion
  - Set the Hook mode to either warn users about non-compliance or prevent non-compliant operations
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
某金融服务团队发现，基础设施模板中的加密和公共访问设置不一致。构建流水线会检查语法，但开发人员仍然可以提交有效模板，创建暴露在外的存储资源。安全负责人希望开发期间能快速获得反馈，并设置一项集中控制，即使团队使用不同的流水线，也能评估堆栈操作。
:::

## 需要了解的内容

### 区分反馈与强制执行

安全部署需要在多个环节设置控制。本地检查或 CI 检查可以在靠近作者的位置捕获错误，并在拉取请求中提供有用的说明。CloudFormation 操作边界上的控制会在创建、更新或删除堆栈时评估资源。这些层面针对不同的故障模式：早期检查可以加快修正，而强制执行点则降低对每个团队都采用相同工作流的依赖。

AWS CloudFormation Guard 是一种策略即代码工具。Guard 规则描述必须满足或禁止的配置，并评估 JSON 或 YAML 数据。它可以验证 CloudFormation 模板、变更集以及其他受支持的配置文档。规则可以检查资源是否设置了加密，或网络规则是否避免广泛开放管理端口。Guard 会评估收到的数据；它本身不会调用 AWS API，也不保证部署无法绕过检查。

Guard 可以在编辑器中运行，也可以作为预提交钩子或自动化构建的一部分运行。CI 作业应在违反策略时失败，并将结果展示给审查者。规则需要测试和负责人。如果例外有正当理由，应使用范围严格、经过审查的条件，并设置到期时间或后续处理流程。允许所有资源的宽泛例外会使控制失去意义。

### Guard 与 CloudFormation Hooks

CloudFormation Hooks 会在 CloudFormation 允许创建、修改或删除堆栈之前进行评估。Guard Hook 使用 Guard 规则作为评估逻辑。其他 Hook 选项包括 AWS Control Tower 控制目录中的主动控制、数据保护和业务连续性控制、Lambda Hooks 以及自定义 Hooks。应根据控制来源和运维归属选择机制。

Hooks 可以配置为发出警告，也可以阻止不合规操作。警告模式有助于在强制执行前进行观察和调整，但不会阻止有风险的变更。可以采用审慎的推出方式：先启用警告，审查发现和误报，然后将选定的资源类型切换为阻止模式。强制执行范围很重要：应指定要评估的资源类型、堆栈和操作，并确认 Hook 在策略适用的每个账户和区域中均已启用。

根据配置，Guard Hooks 可以评估资源类型、整个堆栈模板、变更集或 Cloud Control API 资源。它们可以应用于创建、更新和删除操作。因此，它们适用于必须覆盖多个创作流水线的控制。不过，Hook 不能替代 IAM 授权、服务控制策略或运行时监控。它会根据定义的范围和策略评估配置，无法回答有关身份、数据访问或后续配置漂移的所有问题。

### 制定精确且易于维护的规则

规则应以团队可验证的方式表述控制要求。“每个存储桶都必须安全”过于含糊。实用的规则会指出资源类型，以及表达预期控制要求的属性或条件。为可复用的检查使用命名规则，并保持规则足够简单，以便审查。AWS 指出，复杂规则可能难以维护和测试。

应使用合规和不合规示例进行测试。包括边界情况，例如使用客户托管密钥进行加密的资源，或向特定服务主体授予访问权限的存储策略。如果模板可以合法省略某个属性并依赖服务默认值，就不要编写假设该属性始终存在的规则。在定义策略语义之前，先确认 AWS 资源规范和服务行为。

## 实际工作方式

团队为选定的存储资源制定策略，要求使用获批的加密配置。作者在本地运行 Guard，CI 则在合并前使用相同的版本化规则检查模板。流水线会发布机器可读结果，并将策略检查失败设为必需检查。规则测试包括一个合规示例，以及加密缺失、设置较弱和有效例外等情况。

此外，云安全团队会在生产账户中为相关资源类型配置 Guard Hook。团队先以警告模式运行并衡量发现结果。团队会检查每条警告、修复模板，并缩小任何必要例外的范围。达到推出标准后，Hook 会切换到阻止模式。如果堆栈操作未通过 Hook，运维人员会根据 Hook 结果和部署事件进行调查，不会通过第二条路径部署来绕过控制。

代表性规则可以表达如下意图。确切的 Guard 语法取决于资源属性和规则版本，因此使用前应通过已安装的 Guard CLI 验证规则，并测试模板：

```guard
let storage = Resources.*[ Type == "AWS::S3::Bucket" ]

rule storage_requires_encryption when %storage !empty {
    %storage.Properties.BucketEncryption exists
}
```

这项简单检查仅断言加密属性存在。生产策略可能还需要检查配置的算法、密钥引用、例外以及与现有资源的交互。语法有效的规则仍可能在语义上过于宽松。应将规则测试与规则放在一起，并要求在任一方发生变更时进行审查。

| 控制 | 评估时机 | 主要价值 | 主要局限 |
|---|---|---|---|
| CI 中的 Guard | 合并或部署前 | 快速反馈和可重复的策略测试 | 仅覆盖运行该检查的工作流 |
| Guard Hook | 受支持的 CloudFormation 或 Cloud Control 操作时 | 在操作时集中发出警告或阻止操作 | 仅适用于已配置的范围和操作 |
| IAM 和组织策略 | API 请求获得授权时 | 限制可执行某些类别操作的主体 | 不会验证每项资源属性 |
| AWS Config 评估 | 记录资源配置时 | 检测并报告合规状态 | 通常在配置存在后才进行评估 |

成熟的工作流会同时跟踪策略状态和推出覆盖范围。CI 检查通过并不能证明生产环境中的 Hook 已启用。Hook 发出警告也不能证明源代码管理中的所有模板都已检查。应记录规则版本、Hook 配置、目标账户和区域、模式以及例外负责人。在控制审查期间，应将这些记录与实际部署路径和账户清单进行对照。

:::predict 模板通过了本地 Guard 语法检查，但团队可以通过不同流水线进行部署。什么机制能在操作时集中作出决策？
使用配置适当的 CloudFormation Hook 来评估堆栈操作，并确认相关操作的执行模式和覆盖范围。
:::

:::warning 常见问题
- **将 Guard 验证误认为能阻止部署。** 只有在流水线遵循检查结果时，CLI 检查才会阻止操作；如需在操作时进行评估，请使用 Hook。
- **让 Hook 永远停留在警告模式。** 警告是证据，不是强制执行。应定义切换标准和负责人。
- **编写含糊或范围过宽的规则。** 测试具体资源属性和有效例外，以避免漏报和不必要地阻止变更。
- **假设 Hook 覆盖范围是全局的。** 应在实际配置中确认资源类型、操作、账户、区域和堆栈筛选条件。
- **用策略检查代替访问控制。** Guard 和 Hooks 不能替代 IAM、组织防护机制或运行时检测。
- **忽视规则维护。** 对规则进行版本管理、测试变更，并记录例外的审批人，以便控制要求始终清晰易懂。
:::

:::exam-lens 考试重点
- 区分开发流水线中的模板验证与堆栈操作期间的评估。
- 选择 Guard 对 JSON 或 YAML 配置执行策略即代码检查。
- 了解 Hooks 可以对不合规操作发出警告或进行阻止。
- 评估控制范围，包括资源类型、操作和部署位置。
- 将部署策略与身份控制及部署后监控结合使用。
:::

## 总结

- Guard 根据明确的策略规则检查配置，并可在部署前运行。
- CloudFormation Hooks 会评估已配置的操作，并可发出警告或阻止操作。
- 强制执行取决于 Hook 模式和范围，必须在各账户和区域中进行审查。
- 规则需要测试、明确的负责人以及范围严格的例外。
- 策略检查可补充 IAM 授权和合规监控。
