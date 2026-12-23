---
id: psmi-l-013
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-people-1
lang: zh-hans
title: 交付压力下的自我管理
summary: 自我管理赋予团队在 Scrum 目标和约束范围内自行组织工作的权力
sources:
- url: https://scrumguides.org/scrum-guide.html?lang=en
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - they internally decide who does what, when, and how
- url: https://www.scrum.org/resources/characteristics-self-managing-scrum-teams
  title: Characteristics of Self-Managing Scrum Teams
  checked: '2026-12-13'
  expect:
  - self-managing teams determine what to do, when and how the work should be done and who does it
---

:::brief 交付压力诱使管理者收回决策权
某区域医院的软件团队在一个 Sprint 还剩两天时，发现其身份提供方更改了 API 响应。医院部门主任要求 Scrum Master 分派剩余工作并承诺交付日期。团队必须根据新证据作出响应，同时保持 Sprint 目标，并对自己的计划负责。
:::

## 在清晰边界内支持自我管理

### 自我管理的含义

自我管理意味着 Scrum 团队在内部决定由谁做什么、何时做以及如何做。这并不意味着每个人都独自工作，也不意味着团队可以忽视产品方向。Product Owner 仍对最大化产品价值和管理 Product Backlog 负责。开发人员制定并调整 Sprint Backlog 计划。Scrum Master 对团队效能负责，并帮助团队改进实践。这些职责并存，但不会因此在 Scrum 团队内部形成上下级管理关系。

团队在目标和约束范围内工作。Product Goal 提供长期目标。Sprint Goal 赋予当前 Sprint 连贯的目的。Definition of Done 设定质量门槛。安全规则、法律义务和运营限制也可能约束实施。在这些界限内，实际执行工作的人最适合决定实施顺序、协作方式和技术方案。团队有责任让计划保持可见，并随着学习不断调整。

自我管理并不意味着利益相关者可以通过私下渠道给某个人分派任务。利益相关者可以向 Product Owner 和团队说明需求、风险或期限。Product Owner 评估价值并排列 Product Backlog 的顺序。在 Sprint 期间，必要时开发人员会与 Product Owner 协作讨论范围变更，同时保护 Sprint Goal。团队可以重新协商范围，而无需将计划的所有权转交给经理。

### 目标、产能和边界

当原先的任务顺序不再适用时，Sprint Goal 帮助团队作出选择。它是一个单一目标，而不是所选每个事项的清单。如果医院团队的目标是为试点病房启用安全的身份验证，团队可以决定是测试兼容的响应适配器、更新监控，还是缩减计划范围中价值较低的部分。团队必须透明地说明这些选择对目标和质量的影响。如果必要工作未达到 Definition of Done，团队就不应宣称成功。

产能是预测时考虑的输入，不是个人配额。开发人员在预测工作时会考虑过往表现、接下来的可用时间以及 Definition of Done。如果一名工程师被调去处理生产故障，团队可以修订计划。经理若给每个人分派相同数量的任务，就会掩盖实际约束，还可能助长局部优化。目标是交付可用的 Increment 并朝目标推进，而不是让任务数量相等。

跨职能描述的是团队整体的技能，而不是要求每位成员都能胜任所有专业工作。如果 API 变更需要身份领域的专业知识，团队可以与专家结对、请求帮助或补充缺失的知识。团队仍对创造价值负责。团队外部的依赖是需要管理的可见信息，并不意味着团队应该默默等待，也不意味着 Scrum Master 应接管工作。

### Scrum Master 的赋能立场

Scrum Master 通过指导团队进行自我管理和跨职能协作、帮助团队专注于有价值的 Increment、促使障碍得到排除，以及确保 Scrum 活动富有成效来服务团队。这种立场积极主动，但不加以控制。在医院案例中，Scrum Master 可以澄清请求，帮助主任与 Product Owner 沟通，揭示对供应商的依赖，并询问团队需要哪些证据。Scrum Master 不应把适配器工作分派给资历最深的开发人员。

有些障碍需要团队权限之外的行动。例如，安全审查队列可能阻碍部署。团队要识别其影响并透明地提出问题。Scrum Master 可以与组织合作，消除这种系统性延误。在等待期间，团队仍决定如何调整自己的计划。排除障碍并不意味着实际执行工作的人可以免于承担责任。

组织领导者通过设定明确的结果和约束，然后允许在接近工作现场的地方作出决策，来支持自我管理。他们可以制定安全或监管标准，但应避免规定每一项技术操作，也不应为了个人利用率而牺牲共同成果。如果团队一再无法使用必需的测试环境，这可能是需要通过更多措施解决的组织障碍，而不是提醒大家开会就能解决的问题。

### 检视并调整，同时明确权衡

Daily Scrum 供开发人员检视 Sprint Goal 的进展并调整计划。它不是向 Scrum Master 汇报。开发人员可以自行决定活动形式，只要活动能产出可执行的计划并聚焦目标即可。团队之后可以再协调详细设计。随着了解增多，Sprint Backlog 会发生变化，因此 Sprint Planning 制定的计划不是一份不可更改的合同。

出现范围压力时，要明确说明权衡。Product Owner 可以澄清哪项结果最重要。开发人员评估技术后果并提出可行方案。随后团队更新计划。如果目标已经失去意义，Product Owner 可以取消 Sprint。这是一项特定职责，并非每次出现意外时的常规应对。大多数变更都应通过协作处理，同时继续 Sprint。

透明度很重要，因为状态标签可能掩盖风险。“进行中”并未说明身份提供方测试是否通过、Increment 是否符合 Definition of Done，或目标是否仍可实现。有用的更新会说明观察到的事实、它带来的影响，以及需要作出的下一项决策。这样可以进行检视，也让团队有空间调整，而不必为过时的承诺辩护。

## 保护团队自主性同时保持风险可见

在 Daily Scrum 上，开发人员检视 Sprint Goal，并发现了新的响应字段。他们更新 Sprint Backlog，列出一个用于复现变更的探查任务、一项结对完成的适配器任务，以及对现有身份验证流程的测试。他们询问 Product Owner，是否可以将可选的部门仪表板移出 Sprint，同时保留试点目标。Product Owner 确认仪表板优先级较低。团队自行决定由谁结对、何时运行测试，以及如何保持 Increment 可发布。Scrum Master 联系平台组，获取安全的测试租户，并帮助主任了解修订后的预测。团队报告风险和证据，而不是作出缺乏依据的保证。如果不降低质量就无法实现试点目标，他们会明确说明这一事实，并与 Product Owner 讨论选项。

| 情况 | 团队自主决定 | Scrum Master 的贡献 |
|---|---|---|
| 出现意料之外的 API 行为 | 开发人员复现问题并调整计划 | 帮助获取测试租户并消除访问障碍 |
| 价值较低的范围内容与目标发生冲突 | 开发人员和 Product Owner 协商 Sprint 范围 | 让目标和权衡保持可见 |
| 安全规则限制部署 | 团队遵守约束并寻找合规方案 | 与组织协作处理阻碍进展的审查 |

:::predict 在 Scrum Team 内部，由谁决定谁在何时如何完成工作？
Scrum Team 是自我管理的，由团队内部自行决定谁在何时如何完成工作。
:::

:::warning 避免用指令式任务分配来“拯救”团队
- 因为期限临近就给个人分派任务。让开发人员组织工作，并明确展示产能。
- 认为 Sprint Backlog 在 Planning 后就固定不变。检视结果改变最佳计划时，应更新它。
- 将自我管理误解为无需承担责任。让 Sprint Goal、Definition of Done 和 Product Goal 保持可见。
- 允许利益相关者直接把紧急工作塞进开发人员的任务队列。将请求提交给 Product Owner，并讨论其影响。
- 将个人利用率作为主要成功指标。检视成果、质量和目标进展。
:::

:::exam-lens 识别自我管理的 Scrum Team 在内部决定哪些事项
- 区分团队自主决定由谁、何时以及如何工作的权力，与 Product Owner 对价值和工作排序的责任。
- 选择能够培养团队自我管理能力的 Scrum Master 赋能式响应。
- 运用 Sprint Goal 和 Definition of Done 推理团队在压力下如何调整。
- 认识到开发人员会在 Sprint 期间更新 Sprint Backlog 计划。

核心要点：

- 自我管理赋予团队在 Scrum 目标和约束范围内自行组织工作的权力。
- Product Owner 对工作进行排序并协作讨论范围；开发人员拥有 Sprint 计划。
- Scrum Master 赋能团队提升效能并排除障碍，但不分派团队任务。
- 可见的证据使团队能够在保持质量的同时作出调整。
:::
