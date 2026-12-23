---
id: psmi-l-006
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-4
lang: zh-hans
title: 选择能够促成所需调整的 Scrum 事件
summary: 将操作问题与能按预期进行检查和调整的事件相匹配。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Sprint Planning
  - The purpose of the Daily Scrum
  - The purpose of the Sprint Review
  - The purpose of the Sprint Retrospective
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Events
  - Empiricism
---

:::brief 为新出现的决策选择正确的 Scrum 事件
某市政支付团队即将结束一个 Sprint，但欺诈警报功能尚未完成，支付处理商又发布了一项新的监管通知。经理们提议用幻灯片取代 Sprint Review，把 Daily Scrum 变成向他们汇报状态的会议，并因发布延期而跳过 Retrospective。Scrum Master 需要帮助团队让每个事件都用于其预期的检查和调整。
:::

## 将每个正式事件与其经验目的对应

Sprint 是容纳其他事件的事件。它的时长固定，为一个月或更短。Sprint 包含 Sprint Planning、Daily Scrum、开发工作、Sprint Review 和 Sprint Retrospective。一个 Sprint 结束后，新的 Sprint 会立即开始。Scrum 事件提供规律性以及检查和调整工件的正式机会。如果删除某个事件或改变其用途，团队就会失去一个专为透明和学习设计的机会。这并不意味着每次有用的交流都必须在正式事件中进行。开发人员也可以在其他时间调整计划。

Sprint Planning 由整个 Scrum 团队协作规划，以此启动 Sprint。它涉及三个主题。“为什么这个 Sprint 有价值？”引出传达 Sprint 价值的 Sprint Goal。“这个 Sprint 可以完成什么？”涉及选定的 Product Backlog 条目。“如何完成选定的工作？”由开发人员进行规划。Sprint Goal 必须在 Sprint Planning 结束前最终确定。选定的条目、Sprint Goal 和计划共同构成 Sprint Backlog。对于一个月的 Sprint，Sprint Planning 的最长时限为八小时；较短的 Sprint 通常所需时间更少。

Daily Scrum 是面向开发人员的 15 分钟事件。其目的是检查朝 Sprint Goal 取得的进展，并根据需要调整 Sprint Backlog。只要聚焦于朝目标取得的进展，并产出下一天可执行的计划，开发人员就可以自行选择事件的结构和技巧。它不是向经理汇报、轮流发言的脚本，也不是唯一可以更改计划的机会。如果 Product Owner 或 Scrum Master 正在积极处理 Sprint Backlog 条目，此人就以开发人员的身份参与。否则，该事件面向开发人员。

Sprint Review 用于检查 Sprint 的成果并确定未来的调整。Scrum 团队和关键干系人讨论已完成的工作、环境变化以及朝 Product Goal 取得的进展。Product Backlog 可以调整，以响应新的机会。它是一个工作会议，而不只是演示或签核关卡。一个月的 Sprint Review 最长为四小时，较短的 Sprint 通常所需时间更少。团队可以在 Review 之前发布可用的 Increment；Review 不是发布关卡。

Sprint Retrospective 用于规划提高质量和效能的方法。Scrum 团队检查 Sprint 的开展情况，检查方面包括互动、流程、工具和 Definition of Done。团队会找出有用的变更，并尽快着手处理影响最大的改进。一个月的 Retrospective 最长为三小时，较短的 Sprint 通常所需时间更少。因为交付困难而跳过 Retrospective，就会失去检查导致交付困难的条件的机会。如果有助于团队采取行动，可以将一项改进纳入下一个 Sprint Backlog。

这些事件彼此相关，但不可互换。Planning 确立目标和预测。Daily Scrum 调整近期工作，使之朝该目标推进。Review 与干系人一起检查产品成果，并可能调整 Product Backlog。Retrospective 检查团队的工作方式，并寻求提高效能和质量的方法。团队可以安排其他会议，但这些会议不能取代某个事件的正式目的。Guide 没有规定 Daily Scrum 必须使用特定的问题清单、状态看板或演示格式。它规定了目的和约束，同时允许团队选择有用的做法。

```oca-walkthrough
{
  "id": "psmi-l-006-events-cadence",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "一个 Sprint 内的五个正式 Scrum 事件",
  "caption": "Sprint 是不超过一个月的容器事件，容纳其余四个正式事件。",
  "trademark": "基于 The 2020 Scrum Guide (CC BY-SA 4.0) 改编的示意图。Scrum.org 与 Professional Scrum Master 是 Scrum.org 的商标。OpenCert Academy 与 Scrum.org 无隶属关系。",
  "nodes": [
    {
      "id": "sprint",
      "label": "Sprint",
      "sub": "容器，一个月或更短"
    },
    {
      "id": "planning",
      "label": "Sprint Planning",
      "sub": "一个月最长8小时"
    },
    {
      "id": "daily",
      "label": "Daily Scrum",
      "sub": "每日15分钟"
    },
    {
      "id": "review",
      "label": "Sprint Review",
      "sub": "一个月最长4小时"
    },
    {
      "id": "retro",
      "label": "Retrospective",
      "sub": "一个月最长3小时"
    }
  ],
  "steps": [
    {
      "label": "1. Sprint 容器",
      "note": "为实现 Product Goal 所需的全部工作都在固定长度的 Sprint 内开展。",
      "activeNodes": [
        "sprint"
      ]
    },
    {
      "label": "2. Sprint Planning",
      "note": "Scrum Team 就本次 Sprint 的价值、可完成内容及执行方式达成一致。",
      "activeNodes": [
        "planning"
      ]
    },
    {
      "label": "3. Daily Scrum",
      "note": "Developers 检验 Sprint Goal 进展，并针对下一个工作日调整 Sprint Backlog。",
      "activeNodes": [
        "daily"
      ]
    },
    {
      "label": "4. Sprint Review",
      "note": "Scrum Team 与利益相关者检验 Sprint 成果并确定后续适应方向。",
      "activeNodes": [
        "review"
      ]
    },
    {
      "label": "5. Sprint Retrospective",
      "note": "Scrum Team 规划提高未来 Sprint 质量与效能的方法。",
      "activeNodes": [
        "retro"
      ]
    }
  ]
}
```

## 对比五个 Scrum 事件的目的与时间盒

| 情况 | Scrum 解读 | 实际下一步 |
|---|---|---|
| 新的 Sprint 需要目标和交付计划 | Sprint Planning | Sprint Goal、选定的工作和计划 |
| 开发人员需要调整明天的工作 | Daily Scrum | 朝 Sprint Goal 推进的可执行计划 |
| 干系人需要检查产品成果 | Sprint Review | 产品讨论和可能的待办事项列表调整 |
| 团队希望改进工作方式 | Sprint Retrospective | 质量和效能改进 |

## 将问题引导至专为该适应设计的事件

对于支付团队的 Sprint，先在 Planning 中讨论为什么现在减少重复扣款很重要。商定一个 Sprint Goal，例如“客户能够在支付结算前识别并报告重复扣款”。开发人员选定他们认为可以完成的条目，并制定交付计划。如果满足处理商的每项请求会危及目标或降低质量，他们就不应承诺全部完成。随着了解增多，范围可以与 Product Owner 澄清并重新协商，前提是不危及 Sprint Goal 且不降低质量。

在 Daily Scrum 上，开发人员检查朝该目标取得的进展。如果支付处理商的沙箱访问受阻，他们就调整计划，并确定由谁跟进访问权限。Scrum Master 可以帮助消除组织层面的障碍，但不应把事件变成个人状态收集会。团队可以在当天晚些时候进行更深入的技术讨论。

在 Sprint Review 上，展示可用的警报功能，讨论支付处理商规则有哪些变化，并询问干系人这些变化对未来的产品方向意味着什么。如果警报尚未达到 Done，就应如实说明 Increment 包含和不包含哪些内容。在 Retrospective 上，检查沙箱访问权限为何延迟，并决定一项改进，例如在下一个 Sprint 开始前确认测试凭据。

事件用途矩阵有助于确定某个议题应在哪个事件中讨论：

| 待解决的问题 | 事件 | 主要参与者或产出 |
|---|---|---|
| 这个 Sprint 的原因、内容和做法是什么？ | Sprint Planning | 整个 Scrum 团队；Sprint Goal 和计划 |
| 哪种调整有助于朝 Sprint Goal 推进？ | Daily Scrum | 开发人员；可执行的计划 |
| Increment 揭示了产品方向的哪些信息？ | Sprint Review | Scrum 团队和干系人；未来的调整 |
| 如何提高质量和效能？ | Sprint Retrospective | Scrum 团队；改进行动 |

紧迫性较高时，应保留事件目的并调整做法。简短的 Review 仍可以是工作会议。聚焦的 Retrospective 也可以找出一项有意义的变更。对于一个月的 Sprint，事件时限是最长时限，不是每个较短 Sprint 都必须用满的目标时长。

:::predict Daily Scrum 上两名 Developers 就架构重构展开了 20 分钟辩论。这类深入讨论应放在哪里？
Daily Scrum 是用 15 分钟检验 Sprint Goal 进展并调整 Sprint Backlog 的事件；详细解题应紧接着由相关人员另行讨论。
:::

:::warning 避免用临时状态会议替代正式事件
- **把 Daily Scrum 当成向经理汇报的会议。**其目的是让开发人员检查进展并调整 Sprint Backlog。
- **把 Review 仅当作演示。**它是与干系人一起检查成果并考虑未来调整的工作会议。
- **把 Review 当成发布关卡。**可用的 Increment 可以在 Review 之前交付。
- **压力大时跳过 Retrospective。**这会让团队失去正式改进质量和效能的机会。
- **混淆事件时限。**对于一个月的 Sprint，Planning 最长八小时，Review 最长四小时，Retrospective 最长三小时，Daily Scrum 为 15 分钟。
- **认为开发人员只能在 Daily Scrum 上更改计划。**他们可以在全天进行调整和重新规划。
:::

:::exam-lens 核对事件参与者、聚焦点与最大时间盒
- 根据事件的目的选择事件，而不是根据谁提出了会议请求。
- 区分 Review 对产品的检查和 Retrospective 对流程的检查。
- 说明 Planning 的三个主题以及由此形成的 Sprint Backlog。
- 识别 Daily Scrum 是面向开发人员的 15 分钟事件。
- 应用一个月 Sprint 的最长时限，并认识到较短的事件通常所需时间更少。

核心要点：

- Sprint Planning 确立 Sprint 的原因、内容和做法。
- Daily Scrum 帮助开发人员朝 Sprint Goal 调整工作。
- Sprint Review 与干系人一起检查产品成果。
- Retrospective 规划提高质量和效能的改进。
- 事件是进行检查和调整的正式机会。
:::
