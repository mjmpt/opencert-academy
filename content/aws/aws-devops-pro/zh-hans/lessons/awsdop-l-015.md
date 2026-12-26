---
id: awsdop-l-015
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-3
lang: zh-hans
title: 托管实例群的清单与期望状态
summary: 使用 Systems Manager Inventory 和 State Manager 发现实例群配置，并维持已批准的设置。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: 'Content Domain 2: Configuration Management and IaC'
  checked: '2026-12-13'
  expect:
  - Automating system inventory, configuration, and patch management
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-inventory.html
  title: AWS Systems Manager Inventory
  checked: '2026-12-13'
  expect:
  - The shortest collection interval is every 30 minutes
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
  title: AWS Systems Manager State Manager
  checked: '2026-12-13'
  expect:
  - State Manager is a secure and scalable configuration management service
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - Using patch policies is the recommended method for configuring your patching operations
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
一家区域性医疗软件提供商在开发、预发布和生产账户中运行着 280 个 EC2 实例。季度审计发现代理版本不一致、多个主机缺少端点保护，以及补丁记录在变更窗口结束数天后才到达。运维人员目前从跳板主机运行各自独立的 shell 脚本。平台团队需要一种可重复且集中可见的方式来盘点节点并维护已批准的配置，同时无需授予广泛的交互式访问权限。
:::

## 需要了解的内容

### 先掌握可见性，再执行配置

大规模自动化始于对实例群的可靠描述。AWS Systems Manager Inventory 从托管节点收集元数据，包括已安装的应用程序、AWS 组件、网络设置、服务、标签和 Windows 更新。它可以回答诸如哪些节点安装了已批准的代理版本等问题。它不是应用程序数据扫描器，也不能替代应用程序运行状况监控。请将其输出视为运维元数据，并明确哪些字段与策略相关。

Inventory 数据可以面向所有托管节点、选定节点或标签组。资源数据同步可以将数据收集到中央 Amazon S3 存储桶，团队可在其中使用 Athena 查询跨账户和区域的信息。这样无需登录每个实例即可了解实例群情况。Inventory 收集并非即时完成。文档规定的最短间隔为每 30 分钟一次，报告还可能额外延迟数分钟。不要承诺通过 Inventory 视图实现逐分钟检测。

### 使用 State Manager 维护配置

Systems Manager State Manager 将期望配置与资源关联，并按计划进行评估。关联可以面向标签、资源组、节点 ID，或某个账户和区域中的所有托管节点。它可以在启动时安装软件、按计划运行脚本，或确保服务持续运行。关联描述应达到的状态，文档定义实现该状态的操作。

创建关联后，通常会立即执行首次运行。如果变更必须等到指定维护时段才应用，请选择仅在下一个 cron 间隔应用的选项。State Manager 支持速率表达式和大多数标准 cron 表达式，但其关联 cron 表达式不支持指定月份。使用计划来承诺合规性之前，请验证其调度语义。

State Manager 和 Maintenance Windows 都可以协调节点操作。若目标是持续符合期望状态，例如确保代理始终处于安装状态，请选择 State Manager。若目标是在指定时段运行高优先级任务，例如已批准的补丁批次，请选择 Maintenance Window。Patch Manager 是补丁管理功能；Quick Setup 补丁策略可在整个组织内集中配置。

### 在整个实例群中安全扩展

面向整个实例群的关联可能会放大一个小错误。首先使用稳定的标签来标识环境、应用程序和维护批次。将金丝雀批次与大范围生产环境分开。确认托管节点具备所需的 SSM Agent 和实例权限，并确保文档遵循最小权限原则。使用便于事件审查的输出目标和保留期限。命令状态成功不等于应用程序运行状况正常。

对于补丁管理，请区分评估和安装。Patch Manager 可以扫描并报告缺失的补丁，也可以扫描并安装补丁。自定义补丁基准定义哪些补丁视为已批准。AWS 声明，在补丁通过 Patch Manager 提供之前不会对其进行测试，而且 Patch Manager 不执行主要操作系统版本升级。因此，安全的部署需要有代表性的测试组、变更窗口、应用程序运行状况检查，以及补丁操作本身之外的回滚或替换计划。

### 选择自动化方式

如果要了解现有的软件或配置，请使用 Inventory。如果某项设置需要反复收敛到期望状态，请使用 State Manager。若要按需对托管节点运行命令，请使用 Run Command。若工作流需要协调多个 AWS 资源，或需要分支和审批，请使用 Automation 运行手册。使用 EventBridge 将受支持的服务事件路由到自动化目标。这些服务可以协同工作，但各自承担不同职责。

| 需求 | 适用机制 | 运维边界 |
|---|---|---|
| 发现已安装的软件包版本 | Systems Manager Inventory | 元数据收集存在间隔和报告延迟 |
| 确保代理保持安装状态 | State Manager 关联 | 需要托管节点、目标、权限和文档审查 |
| 执行已批准的一次性命令 | Run Command | 本身不定义持久的期望状态 |
| 协调多步骤修复 | Systems Manager Automation | 需要审查运行手册权限和失败分支 |
| 为多个账户和区域打补丁 | Quick Setup 补丁策略 | 仍需明确管理基准、窗口和分阶段部署的责任人 |

## 实际运作方式

提供商首先为现有节点添加诸如 `Environment=prod`、`PatchWave=canary` 和 `Service=claims` 之类的标签。运维人员验证托管节点状态和实例角色权限。随后，他们为相关标签启用 Inventory，并配置资源数据同步，将数据发送到受控的 S3 存储桶。Athena 查询或 Inventory 视图可识别已安装代理版本低于批准版本的节点。

团队为经过审查的 SSM 文档创建 State Manager 关联，该文档会检查代理，并且仅在代理缺失或版本过旧时安装。关联面向 `PatchWave=canary` 并以受控速率运行。文档会将命令输出写入已批准的日志目标。团队检查关联状态，然后通过自己的监控验证代理运行状况。只有在金丝雀批次表现符合预期后，他们才会将目标扩展到下一个批次。

对于补丁管理，变更负责人定义已批准的基准和 Quick Setup 补丁策略，并明确纳入生产账户。安装前先运行扫描，以生成合规证据。安装安排在已批准的窗口内，运维仪表板监控服务级错误率和延迟。如果这些指标恶化，值班运维人员会暂停下一个批次，并遵循服务回滚流程。补丁自动化会更改节点，但不会判断业务服务是否能够承受由此产生的行为变化。

有用的运维记录应包含关联标识符、文档版本、目标表达式、计划、执行状态和变更工单。为审计保留合规视图以及授权补丁基准的审批记录。不要将机密值或完整实例状态复制到工单中。使用 IAM 角色访问服务，并将权限限定到预期节点、文档和输出位置。

:::predict 季度机群审查发现若干受管实例缺少所需监控代理，而库存数据仅对部分机群保持最新。操作员在大范围强制执行目标状态之前应做什么？
首先确认哪些实例受管，以及库存缺口是否源于缺少关联、访问权限或报告延迟。将已知实例总体与库存和合规记录进行比较，然后在有代表性的非生产批次中测试 State Manager 关联。确认关联会安装或维护目标代理版本，并且故障可见。只有在团队能解释缺失记录并为失败实例制定安全处理方式后才扩展。
:::

:::warning 常见陷阱
- **将 Inventory 当作实时遥测。** 将其用于元数据发现，并考虑收集和报告延迟。
- **立即面向所有生产节点。** 先在金丝雀批次验证，再通过明确的关卡逐步扩展。
- **假设关联只会在下一个计划时间运行。** 默认情况下，创建关联会触发立即运行；需要时设置延迟应用行为。
- **所有有时限的操作都使用 State Manager。** 如果任务必须在指定时段执行，请优先使用 Maintenance Window。
- **混淆缺失补丁和补丁安装。** 决定本次运行是只扫描还是安装，并先审查基准。
- **将命令完成视为服务运行状况正常的证明。** 单独检查应用程序信号，出现退化时暂停部署。
:::

:::exam-lens 考试重点
- 将 Inventory、State Manager、Patch Manager、Run Command 和 Automation 与各自的运维职责相匹配。
- 为大型托管节点实例群设计基于标签的目标和分阶段变更。
- 说明持续执行期望状态与计划维护任务之间的区别。
- 认识到 Inventory 提供的是有收集间隔的元数据，而非即时监控。
- 在安全自动化设计中纳入权限、合规证据和金丝雀关卡。
:::

## 总结

- Inventory 提供可搜索的托管节点元数据，并可跨账户和区域汇总。
- State Manager 关联按计划将定义的配置应用到选定目标。
- Quick Setup 补丁策略集中管理补丁配置，基准则定义已批准的补丁。
- 大规模自动化应使用范围受限的目标、经过审查的文档、最小权限和分阶段部署。
- 应独立验证应用程序运行状况，不要只看 Systems Manager 命令的成功状态。
