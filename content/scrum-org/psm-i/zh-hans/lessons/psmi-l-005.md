---
id: psmi-l-005
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-3
lang: zh-hans
title: Scrum 团队在运营决策中的职责
summary: 运用 Scrum 职责，明确产品排序、Sprint 规划和障碍移除，同时由团队进行自我管理。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - one Product Owner
  - The Scrum Team consists of one Scrum Master
  - self-managing
  - The Product Owner is one person, not a committee
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Scrum Team
  - Events
  - Artifacts
---

:::brief 运维故障期间跨职能责任边界发生碰撞
某区域医疗网络有一个产品团队，负责一项患者预约服务。运营总监要求 Scrum Master 为每个数据库事项指派数据库专家，并要求 Product Owner 批准每项技术选择。团队还被要求在 Sprint 内增设一个独立的“测试团队”。眼下最紧迫的问题是发布日期延误，但拟议的结构会让责任更加模糊，也会减慢反馈。
:::

## 理清 Scrum Team 的三项责任

Scrum 团队是一个专注于产品目标的整体协作单位。团队由一名 Product Owner、一名 Scrum Master 和 Developers 组成。Developers 指创建可用 Increment 的任何组成部分的人员，不仅仅是程序员。参与 Increment 创建的临床人员、验证工作流程的人员、安全工程师和数据库专家都可以是 Developers。Scrum 定义的是职责，而不是职位名称或必须具备的技能名单。

Product Owner 对最大化产品价值负责。这项职责包括制定并传达产品目标、创建并清晰传达 Product Backlog 条目、对这些条目排序，以及确保待办列表透明、可见且易于理解。Product Owner 可以委派工作，但仍然对结果负责。当多个部门主管提出相互竞争的变更请求时，这一点很重要。他们可以提供证据并尝试影响排序，但排序决策仍由一名 Product Owner 负责。委员会可以提供建议，但不能取代这项职责。

Developers 负责制定 Sprint 计划、遵守 Definition of Done、每天调整计划以实现 Sprint Goal，并以专业态度相互问责。他们决定由谁做什么、何时做以及如何做。经理可以说明法规约束或明确所需结果，但不能通过指派个人任务来代替 Developers 制定计划。团队可以选择让专家负责某项任务、安排成员结对工作，或培养共享能力。Scrum 不规定这种分工方式。

Scrum Master 负责按照 Scrum Guide 所定义的方式建立 Scrum，并对 Scrum 团队的效能负责。服务内容包括帮助团队成员进行自我管理并提升跨职能能力，帮助团队专注于符合 Definition of Done 的高价值 Increment，促使障碍得到移除，并确保 Scrum 活动如期举行且富有成效，并遵守其时间限制。Scrum Master 不是指挥 Developers 日常工作的项目经理，职责也不只是安排会议。Scrum Master 还服务于 Product Owner 和组织，例如帮助开展经验性规划，以及移除利益相关者与 Scrum 团队之间的障碍。

自我管理涉及由谁做什么、何时做以及如何做。跨职能意味着 Scrum 团队具备每个 Sprint 创造价值所需的技能，同时成员可以根据需要分享或学习技能。这两者都不意味着每个人都必须能完成每一项任务。如果预约团队中只有一人能审查数据库变更，团队可以揭示这一风险，并安排结对或培训。团队不应因此创建拥有独立目标并需要进行交接的子团队。整个 Scrum 团队仍对每个 Sprint 中有价值且可用的 Increment 负责。

该框架允许 Scrum 团队周围存在有用的组织角色和专业知识。这些人员可以提供建议或参与协作。但是，在 Scrum 团队内部增加层级，或把专家小组当作独立且负责质量的单位，会改变各项职责，并模糊共同成果。团队可以使用看板、结对工作、检查清单或其他技巧来组织工作。这些属于实践方法，不是额外的 Scrum 职责。

回应总监时，一个有效的方法是先明确期望结果：可靠地完成预约变更，并提供充分的数据保护。请 Product Owner 清晰呈现价值和排序。请 Developers 规划如何让选定的工作符合 Definition of Done。请 Scrum Master 帮助揭示组织约束、改善协作并让障碍显现。这样既能让适当的职责承担者做出决策，也不会忽视合理的运营需求。总监仍是信息很重要的利益相关者，但不会因此成为一项额外的 Scrum 团队职责承担者。

```oca-lab
{
  "id": "psmi-l-005-accountability-conflict",
  "type": "branch",
  "title": "化解 Sprint 中的责任冲突",
  "prompt": "某部门总监绕过 Product Owner，要求 Developers 将一份未细化的报表拉入当前 Sprint。请选择 Scrum Master 的引导方式。",
  "trademark": "基于 The 2020 Scrum Guide (CC BY-SA 4.0) 的浏览器模拟。Scrum.org 与 Professional Scrum Master 是 Scrum.org 的商标。OpenCert Academy 与 Scrum.org 无隶属关系。",
  "start": "bypass",
  "nodes": {
    "bypass": {
      "prompt": "Developers 不确定是否该接受直接请求。Scrum Master 最好的第一步是什么？",
      "choices": [
        {
          "label": "辅导总监将需求提交给 Product Owner 评估价值与优先级",
          "next": "goal_check",
          "verdict": "best",
          "outcome": "Product Backlog 排序保持清晰与透明",
          "explain": "Product Owner 对价值最大化与 Product Backlog 排序负责。"
        },
        {
          "label": "直接把任务指派给两名资深 Developers 以安抚总监",
          "verdict": "avoid",
          "outcome": "同时削弱了自我管理与 Product Owner 的责任",
          "explain": "Sprint Backlog 的工作方式由 Developers 管理，Scrum Master 不指派任务。"
        }
      ]
    },
    "goal_check": {
      "prompt": "Product Owner 确认该需求非常紧急。应由谁决定如何调整 Sprint Backlog？",
      "choices": [
        {
          "label": "Product Owner 与 Developers 在不危及 Sprint Goal 的前提下重新协商范围",
          "verdict": "best",
          "outcome": "Sprint Goal 得以保留，范围被透明地重新协商",
          "explain": "在 2020 Scrum Guide 中，随着认知增加，可与 Product Owner 澄清和重新协商范围。"
        },
        {
          "label": "Scrum Master 自动取消本次 Sprint",
          "verdict": "avoid",
          "outcome": "不必要的打断中止了本可实现的价值",
          "explain": "只有当 Sprint Goal 过时时，才有权由 Product Owner 取消 Sprint。"
        }
      ]
    }
  }
}
```

## 对比 Product Owner、Developers 与 Scrum Master 的责任

| 情况 | Scrum 解读 | 实际后续步骤 |
|---|---|---|
| 某部门请求优先处理更高价值的工作 | Product Owner 仍对 Product Backlog 排序负责 | 清晰呈现价值证据和排序 |
| 一项技术任务需要负责人 | Developers 决定由谁做什么以及如何做 | 让 Developers 制定并调整计划 |
| 无法访问测试环境 | Scrum Master 帮助促成障碍移除 | 明确指出阻碍，并与组织合作解决 |
| 专家提供法规建议 | 利益相关者的意见为团队决策提供参考 | 公开约束，并将其纳入决策 |

## 在不增加层级的情况下消除归属模糊

以一个具体 Sprint 为例，假设产品目标是让患者无需致电诊所即可重新安排预约。Product Owner 将一项允许患者查看可预约时段的条目排在前面。在 Sprint Planning 中，Developers 会讨论这项工作能否产出符合 Definition of Done 的可用 Increment。他们制定自己的计划，例如安排用户界面开发人员与数据库专家结对工作。Scrum Master 发现团队无法使用测试环境，并与组织合作移除这一障碍。

收到请求时，可以检查相关职责：

1. 判断请求是否涉及产品价值和排序。Product Owner 对这项决策负责。
2. 判断请求是否涉及交付已选工作所需的计划。该计划由 Developers 负责。
3. 判断请求是否涉及理解 Scrum、提升效能、引导活动或处理障碍。Scrum Master 在这些工作中服务于团队和组织。
4. 判断请求是否属于团队外部的建议或约束。让它透明可见，再由相关职责承担者采取行动。

例如，隐私官可以说明数据保留义务。Product Owner 可以考虑相关待办工作的价值和排序。Developers 决定如何让选定条目符合 Definition of Done，包括适用的质量衡量标准。Scrum Master 可以帮助组织解决缓慢的审批流程。无需在 Scrum 中另设“隐私负责人”职责，不过团队可以安排某人协调一项技术活动。

如果团队被要求创建测试子团队，可以先询问这个要求试图解决什么问题。如果测试发生得太晚，团队可以检查工作流程，并改进将质量融入 Increment 的方式。工作交接可能掩盖未完成的工作并延迟学习。Definition of Done 为已完成的工作建立共同理解。不符合该定义的工作不属于 Increment。这样的界限让利益相关者能够检查真实成果，而不是一个状态标签。

:::predict 故障期间运维负责人要求 Scrum Master 重排 Product Backlog。谁对 Product Backlog 排序负责？
Product Owner 对 Product Backlog 排序负责；具体工作可以委派，但最终责任始终归属 Product Owner。
:::

:::warning 避免模糊责任或制造代理负责人
- **由团队外部人员指派任务。** 这绕过了 Developers 对计划所承担的职责。明确结果和约束，再让 Developers 组织工作。
- **把 Developers 仅仅理解为程序员。** 这项职责包括创建可用 Increment 的任何组成部分的人员。应采用 Scrum 对该术语的定义。
- **把 Product Owner 变成委员会。** 利益相关者可以提供建议，但一名 Product Owner 对价值和待办列表管理负责。
- **把 Scrum Master 变成会议安排人员。** 这项职责包括提升效能、辅导自我管理、帮助移除障碍以及服务于组织。
- **创建测试子团队。** 工作交接可能掩盖质量问题。应让 Scrum 团队共同对可用 Increment 和共同的 Definition of Done 负责。
- **认为自我管理意味着无需承担责任。** Developers 仍对 Sprint 计划、质量、调整和专业协作负责。
:::

:::exam-lens 区分谁对价值、质量与效能负责
- 根据具体请求区分 Scrum 团队的三项职责。
- 说明由谁对 Product Backlog 条目排序，以及由谁确定 Sprint 计划。
- 认识到 Developers 的范围比软件程序员更广。
- 识别 Scrum Master 为团队、Product Owner 和组织提供的服务。
- 说明自我管理与不受约束之间的区别。

核心要点：

- 一个 Scrum 团队由 Product Owner、Scrum Master 和 Developers 组成。
- 即使待办工作已委派，Product Owner 仍承担相应职责。
- Developers 决定如何组织和调整 Sprint 工作。
- Scrum Master 支持团队效能并帮助处理障碍。
- 利益相关者可以提供意见，但不能取代 Scrum 团队的职责承担者。
:::
