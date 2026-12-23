---
id: psmi-l-008
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-4
lang: zh-hans
title: 利用事件根据利益相关者证据调整产品计划
summary: 将 Sprint 事件与产品检查、待办列表调整和基于证据的预测联系起来。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - an emergent, ordered list
  - Product Backlog refinement is the act
  - The purpose of the Sprint Review
  - inspect the results and adjust for the next Sprint
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Product Value
  - Product Backlog Management
  - Stakeholder & Customers
---

:::brief 利益相关者证据重塑下一轮 Sprint 计划
一个公民技术团队收到社区协会的请求，希望优先开发一项仪表板功能。财务总监另行要求提供账单导出功能，而客户支持团队报告称，用户会放弃当前的续订流程。Scrum Team 只有一位 Product Owner，利益相关者不清楚他们的意见如何影响决策。同时，一位高级经理希望根据固定的功能清单估算发布日期。团队需要一条透明的路径，将利益相关者证据转化为产品决策，并据此做出负责任的预测。
:::

## 将 Sprint Review 反馈连接到 Product Backlog 适应

产品有明确的目标、利益相关者和用户，且其价值可以衡量。Product Goal 描述 Scrum Team 所追求的产品未来状态。它位于 Product Backlog 中。Product Backlog 的其余内容逐步形成，以明确哪些工作能够实现该目标。团队不应将功能请求清单与产品目标混为一谈。目标为评估请求和学习提供方向。

Product Backlog 是一份不断演进、经过排序的清单，列出改进产品所需的内容，也是 Scrum Team 所承担工作的唯一来源。“经过排序”很重要：工作有一个可见的优先顺序，而不是一堆未经审查的事项。Product Owner 还负责确保 Product Backlog 得到有效管理，包括传达 Product Goal、让条目清晰、对条目排序，并确保待办列表透明、可见且易于理解。Product Owner 可以委派起草条目等工作，但不能转移责任。利益相关者通过提供证据和说明需求来影响 Product Owner。他们不会各自直接向独立的团队队列中加入具有约束力的工作。

Product Backlog refinement 是一项持续进行的活动。它通过有用的细节，例如描述、顺序和规模，将条目拆分并进一步定义。能够在一个 Sprint 内完成的条目，就视为已准备好在 Sprint Planning 中供选择。Scrum Guide 没有规定强制格式、固定数量的 refinement 会议或必需的字段集合。负责执行工作的 Developers 有责任估算规模。Product Owner 可以帮助他们理解权衡，并阐明条目的重要性。

产品价值并不等同于产出数量。交付的功能可能很少有人使用，或未能解决客户的问题。团队和利益相关者会检查结果和新信息，然后调整 Product Backlog。在 Sprint Review 中，利益相关者和 Scrum Team 会评审成果、环境变化以及实现 Product Goal 的进展。这是一次协作讨论下一步工作的工作会议。Product Backlog 可以调整，以把握新的机会。Review 不保证预测一定准确，但会为下一次预测提供证据。

预测是在不确定性下做出的决策。Scrum 会依据已经发生的情况和团队当前的理解，为面向未来的决策提供信息。预测可以使用过去的绩效、即将到来的产能以及当前的 Definition of Done 等证据。无论有何发现，它都不是对所有已选功能必定会在固定日期交付的承诺。Developers 对过去绩效和即将到来的产能了解得越多，其 Sprint 预测就越有把握。对于发布预测，应说明假设、范围和估算依据的证据。当检查带来新信息时，应更新预测。不要把预测变成对范围的强制承诺，以免损害质量或 Sprint Goal。

利益相关者协作并不限于 Sprint 结束时的演示。Scrum Master 可以根据请求或需要促进协作，并帮助消除利益相关者与团队之间的障碍。Product Owner 可以在待办列表排序时利用利益相关者提供的证据。Developers 会提供有关可行性、依赖关系以及创建可用 Increment 所需工作的相关信息。各方的贡献都会为决策提供依据，但不会抹去各自不同的责任。Product Owner 仍由一个人担任，而不是一个委员会；Developers 决定如何完成已选工作。

有用的利益相关者对话从问题和证据入手。应询问谁遇到了问题、问题发生的频率、哪些结果能够改善情况，以及有哪些限制条件。然后让由此产生的待办条目易于理解，并按照其与 Product Goal 和价值的关联进行排序。下一个 Increment 可以用来检验一个假设。如果仪表板功能没有改善结果，团队就能在投入更大的发布之前吸取教训。这就是经验性产品管理：工作透明、检查结果，并根据观察到的情况进行调整。

## 对比 Sprint Review 与 Sprint Retrospective 的目的

| 情况 | Scrum 解读 | 实际的下一步 |
|---|---|---|
| 多位利益相关者提出相互竞争的功能请求 | Product Owner 对一个 Product Backlog 进行排序 | 让价值证据和排序过程透明 |
| 条目过大或不清晰 | 持续进行 refinement | 改进描述并拆分条目，使其成为可在一个 Sprint 内完成的工作 |
| Sprint 的结果改变了团队的理解 | Sprint Review | 检查结果并调整未来的待办列表决策 |
| 领导者要求给出发布日期 | 基于证据的预测 | 说明假设，并根据观察到的结果更新预测 |

## 把利益相关者现场观察转化为更新计划

对于公民仪表板，Product Owner 首先明确 Product Goal，例如：“居民可以在不致电市政工作人员的情况下解决服务请求。”社区协会提出的仪表板请求、财务部门的导出请求以及客户支持提供的续订流程证据，都会结合这一目标加以考量。Product Owner 做出排序决策并将其传达给相关方。利益相关者可以说明紧迫性和证据，但高管不会为 Scrum Team 维护第二个强制待办列表。

在 refinement 期间，Developers 会帮助拆分过大的仪表板条目，并估算他们预计要执行的工作。Product Owner 可以讨论权衡，例如导出功能是否为法规对账所需，或者续订流程的阻碍是否影响了更多用户。当某个条目能够在一个 Sprint 内完成时，它就已准备好供选择。准备就绪是一个有用的门槛，并不保证该条目一定会被选中。在 Planning 期间，Developers 仍会与 Product Owner 一起选择工作并制定计划。

对于发布预测，应列出假设：当前排序、近期交付证据、可用产能以及 Definition of Done。如果 Sprint Review 显示居民会使用仪表板，但仍需致电工作人员才能完成请求，团队就会更新自己的理解。Product Owner 可以重新排列待办条目的顺序，下一次预测也应反映这一变化。这不是规划失败，而是根据价值证据做出的响应。

| 输入或决策 | Scrum 处理方式 | 应公开的证据 |
|---|---|---|
| 利益相关者称某项功能很紧急 | Product Owner 考虑将其纳入排序 | 用户影响、时间安排、限制条件 |
| 条目对于一个 Sprint 来说过于宽泛 | 对其进行 refinement 和澄清 | 描述、顺序、规模 |
| Developers 估算已选工作 | Developers 负责估算规模 | 他们的理解和权衡 |
| 实际结果与预期价值不同 | 检查并调整待办列表 | Increment 的结果和环境变化 |
| 领导层要求给出发布日期 | 提供基于证据的预测 | 过去的绩效、产能、假设 |

预测应帮助利益相关者做出决策。如果把握不大，应说明缺少哪些信息，以及下一个检查节点可能揭示什么。不要用一个精确日期掩盖不确定性，也不要在验证价值之前承诺固定的功能清单。Scrum 要求依据经验做出决策，并保持工件透明。

:::predict 谁参加 Sprint Review？为什么它不能只是幻灯片演示？
Scrum Team 与关键利益相关者共同参与，以检验 Sprint 成果和环境变化，协作调整 Product Backlog。
:::

:::warning 避免将 Sprint Review 办成单向演示会
- **把 Product Backlog 当作利益相关者投票队列。** Product Owner 有责任对其排序，而利益相关者提供证据并施加影响。
- **把功能清单与 Product Goal 混为一谈。** 目标描述产品的未来状态，为规划提供指引。
- **认为 refinement 是一个正式事件。** 它是一项持续进行的活动；Scrum 不规定固定频率或条目模板。
- **让经理为 Developers 的工作估算规模。** 执行工作的 Developers 负责估算规模。
- **把预测称为保证。** 预测取决于已知信息、过去的绩效、产能和假设。
- **仅将 Review 用作演示。** 利益相关者和 Scrum Team 应结合成果和条件变化，协作决定下一步工作。
:::

:::exam-lens 区分产品检验与团队流程改进
- 说明利益相关者证据如何影响 Product Backlog 的排序。
- 识别 Product Goal 是 Product Backlog 的承诺。
- 区分 refinement 与 Sprint Planning，并说明条目何时准备好供选择。
- 解释为什么 Developers 要为自己将执行的工作估算规模。
- 利用 Review 的结果和观察到的绩效来调整预测。

核心要点：

- Product Backlog 是经过排序、不断演进的 Scrum Team 工作来源。
- Product Owner 仍负责管理和排序 Product Backlog。
- refinement 作为持续进行的工作，能够提升条目的透明度。
- Review 用于检查结果，并支持后续调整。
- 预测应公开假设，并随证据变化而更新。
:::
