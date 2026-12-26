---
id: awsdop-l-016
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-3
lang: zh-hans
title: 在整个资源集规模上编排安全操作
summary: 构建分阶段、可观测的自动化流程，以处理跨账户、区域和托管节点的部分故障。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: 'Content Domain 2: Configuration Management and IaC'
  checked: '2026-12-13'
  expect:
  - Developing AWS Lambda function automations for complex scenarios
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
  title: AWS Systems Manager State Manager
  checked: '2026-12-13'
  expect:
  - State Manager supports targeting AWS resources by using tags
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-inventory.html
  title: AWS Systems Manager Inventory
  checked: '2026-12-13'
  expect:
  - configure and view inventory data from multiple AWS Regions and AWS accounts by using Amazon Athena
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - You can scan instances to see only a report of missing patches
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
一家物流公司在三个 AWS 区域的 EC2 上运行调度服务。安全更新后，团队发现部分服务器运行着旧版监控代理，另一些服务器则漏掉了一项配置更改。现有自动化会同时向每个实例发送一条命令，没有持久化的合规性视图，也没有明确的方式让操作人员在区域金丝雀测试失败后停止流程。运维负责人需要一种受控的自动化设计，既能扩展，又不会让常规修正演变成整个资源集的服务中断。
:::

## 需要了解的内容

### 将编排与操作分开

可靠的运维工作流会将触发、决策、操作和证据分开。EventBridge 规则可以响应受支持的 AWS 事件。Systems Manager Automation 运行手册可以协调跨 AWS 资源和托管节点的步骤。当工作流需要特定于应用程序的决策时，Lambda 函数可以使用 AWS SDK 实现自定义逻辑。Systems Manager 文档或 Run Command 可以在托管节点上执行范围明确的操作。设计应确保每个步骤都可观测，并且可以安全重试。

不要把所有决策都放进一段在每台主机上执行的长 Shell 脚本中。这种模式难以审计，而且通常缺少部分成功的记录。集中式编排可以验证前提条件、选择一组目标、调用已知文档、等待结果，并根据失败情况停止或转向其他分支。操作文档应有明确且有限的用途。其参数应经过验证，权限应限定为所需资源。

### 使用清单和合规性作为反馈

Systems Manager Inventory 会收集节点元数据，而 State Manager 关联会维护定义好的配置。Patch Manager 会报告补丁合规性，并可以扫描或安装补丁。这些是互为补充的反馈机制。Inventory 可以识别缺少的代理；关联可以修正已知状态；后续的 Inventory 或合规性检查则可确认观测到的结果。工作流不应仅因为命令返回成功，就将实例标记为合规。

整个资源集很少完全一致。操作系统系列、应用程序角色、账户边界、区域、维护时段和业务重要性都可能影响正确的操作。在标签受管控且保持最新时，使用标签很有帮助。执行操作前，应验证目标集是否符合预期。过时的标签可能会将重要节点归入错误的组。在更改开始前，试运行或计数步骤可以发现异常庞大的目标集。

### 针对部分故障进行设计

在大规模环境中，部分节点会处于离线、维护中或无法满足前提条件的状态。应决定工作流是继续处理健康节点、重试暂时性故障，还是停止整个批次。为所选的 Systems Manager 操作设置适当的并发数和错误阈值。将控制平面的编排状态与业务结果分开。一次运行在技术上可能成功，但应用程序仍然不健康。

尽可能使用幂等操作。先检查已安装版本，仅在需要时进行更改的命令，比盲目覆盖文件的命令更适合安全重试。记录所用运行手册或文档的版本、执行标识符、选定目标、时间戳和结果。如果可以回滚，应将其设计为明确的路径，而不是依赖操作人员在事件期间临时应对。

多区域流程需要明确的账户和区域选择模型。集中式可见性并不意味着每项操作都应跨越所有边界。使用经过明确授权的委派管理或跨账户角色，并将生产部署权限与 Inventory 读取权限分开。如果自动化能够更改安全组、修补系统或重启服务，应要求审查其 IAM policy 和执行角色。

### 根据工作流形态选择工具

| 工作流形态 | 适用工具 | 关键设计检查 |
|---|---|---|
| 查询多个节点上的软件状态 | Inventory 与集中聚合 | 数据新鲜度以及账户或区域覆盖范围 |
| 维护周期性节点配置 | State Manager | 目标标签、计划、首次立即运行、输出处理 |
| 对选定的一组目标运行一条命令 | Run Command | 并发数、错误阈值和重试行为 |
| 按顺序执行带分支的 AWS API 步骤 | Systems Manager Automation | 运行手册权限和明确的失败分支 |
| 执行自定义的事件驱动逻辑 | Lambda 与 EventBridge | 幂等性、限流和运维警报 |

任何一种选择都不能免除测试。事件驱动工作流应能安全处理重复到达的事件。批处理作业应能处理部分完成的情况。在影响重大的生产操作前，可以设置人工审批，但不应借此掩盖目标范围不明确或回滚方式不清楚的问题。

## 实际运作方式

调度服务团队定义了三个标签：`Environment`、`RegionWave` 和 `ServiceTier`。工作流的第一阶段读取预期发布版本，并查询 Inventory，查找具有调度角色的托管节点。它会按账户和区域生成目标计数。如果计数超出预期范围，运行会在任何变更发生前停止，并发送运维通知。

下一阶段使用 Systems Manager Automation 运行手册处理金丝雀组。运行手册会验证每个节点均受管理、检查可用磁盘空间，并调用一个有版本号的文档来更新代理。该文档是幂等的：它会比较已安装的软件包版本与请求的版本；如果版本已匹配，则不会进行更改。运行手册会等待命令完成，并记录每个节点的结果。

金丝雀测试完成后，工作流会使用团队现有的警报信号检查应用程序层面的调度延迟和错误率。金丝雀运行健康后，流程会推进到下一组目标。如果命令失败或服务警报触发，发布流程就会结束，并保留结果以供诊断。自动化不会通过重复执行可能造成中断的更新，来自动重试应用程序故障。值班负责人会评估重试、修复或回滚是否合适。

进行更大范围的发布时，团队会为开发和生产环境使用不同的执行角色。生产角色只能对带有服务标签的节点调用已批准的运行手册和文档。它无法更改运行手册定义，也不能为自己授予额外访问权限。日志会发送到受保护的目标位置，审计记录会关联变更工单、执行 ID、文档版本、目标集和最终合规性查询。

有用的测试计划应覆盖重复事件、离线节点、格式错误的参数、磁盘空间不足的节点、失败的金丝雀警报以及部分区域中断。每种情况下的预期行为都应明确：门槛检查失败后不得扩大范围；目标仍未解决时不得宣称整个资源集已完成；不得悄悄重复执行非幂等步骤。这样，自动化在最重要的条件下也能保持可预测。

:::predict Systems Manager 命令已在三个区域启动，但配置更改后，首批实例报告应用错误激增。编排是否应继续应用到其余机群？
在配置的控制点停止或暂停发布，并保留命令和目标状态供审查。按区域和实例批次比较故障，依据已批准配置检查变更，并在决定回滚或修正前验证服务运行状况。只有在有限批次证明目标状态已达成且错误未增加后才恢复发布。命令触达许多节点并不能证明最终服务状态健康。
:::

:::warning 常见陷阱
- **从单个触发器向整个资源集发送命令。** 添加目标验证、分阶段目标组、有限并发和停止条件。
- **将 AWS API 成功视为业务成功。** 基础设施操作完成后，验证服务级运行状况。
- **忽略重复或延迟的事件。** 使事件驱动步骤具备幂等性，并记录执行标识符。
- **使用无人维护的标签。** 明确由谁维护目标标签，并针对缺失或冲突的值发出警报。
- **向运行手册授予宽泛的管理员权限。** 将执行角色限定为所需操作和资源。
- **将部分运行报告为已完成。** 关闭变更前，核对失败和不可达的目标。
:::

:::exam-lens 考试重点
- 设计自动化时，明确触发器、编排器、范围有限的操作和证据链。
- 将 Inventory、State Manager 和 Patch Manager 用作反馈和修正组件。
- 为重试、重复事件、离线节点、部分故障和安全停止条件做好规划。
- 为整个资源集的运维使用独立的账户和区域权限。
- 区分技术执行状态、合规性和应用程序运行状况。
:::

## 总结

- 复杂自动化通过分离事件处理、编排、节点操作和验证，可以获得更好的效果。
- 幂等性和范围有限的目标组能让整个资源集的操作更安全地重试和扩展。
- Inventory 和合规性数据有助于确认发生了哪些变化，但存在新鲜度限制。
- 发布流程应在门槛检查失败时停止，并保留足够证据以供修复和审计。
- 最小权限原则以及明确的账户或区域边界应纳入自动化设计。
