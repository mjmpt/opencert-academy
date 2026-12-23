---
id: psmi-l-009
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-5
lang: zh-hans
title: 三个工件，三项承诺
summary: 将每个 Scrum 工件与其承诺对应起来，让检查有共同的参照点。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide (HTML)
  checked: 2026-12-13
  expect:
  - For the Product Backlog it is the Product Goal
  - For the Sprint Backlog it is the Sprint Goal
  - For the Increment it is the Definition of Done
  - an emergent, ordered list
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: 2026-12-13
  expect:
  - Understanding and Applying the Scrum Framework
  - Artifacts, Done
---

:::brief 工件与承诺防止各方假设冲突
一个公共部门福利团队已经完成一个 Sprint，但指导小组看到三份不同的状态报告。一份称续期版本已就绪，另一份统计尚未完成的集成工作，第三份则称该版本已完成。Scrum Master 帮助团队在下一次检查前，让工件信息及其承诺变得清晰易懂。
:::

## 将每个 Scrum 工件映射到其唯一的正式承诺

### 工件让工作和价值可供检查
Scrum 定义了三个正式工件：产品待办列表、Sprint 待办列表和增量。它们代表工作或价值，其设计旨在最大限度地提高关键信息的透明度。利益相关者应能够检查相关工件，并理解其中的信息，而无需依赖私下讲述的状态情况。工件不只是文档或工具界面。它是能够为检查和调整提供共同依据的信息。

每个工件都有一项承诺。产品待办列表的承诺是产品目标。Sprint 待办列表的承诺是 Sprint 目标。增量的承诺是完成的定义。这些对应关系很容易记住，但更重要的是它们的实际作用：每项承诺都有助于人们把检查聚焦在有意义的进展上。如果团队报告了许多已完成任务，却没有说明这些任务如何关联产品目标，那么团队可能很忙，却无法证明产品取得了有用的进展。

产品目标描述产品的未来状态，可作为 Scrum 团队据以规划的目标。它存在于产品待办列表中。待办列表的其余内容逐步形成，以明确哪些工作能够实现该目标。团队会先完成或放弃一个产品目标，再承担另一个目标。这并不意味着在开始时就已知晓每一项待办事项。待办列表是逐步形成的，因为学习可能改变人们对所需工作的理解。

Sprint 目标是该 Sprint 的单一目标。开发人员对其作出承诺，它使 Sprint 工作保持连贯，同时让具体工作保有灵活性。Sprint 待办列表结合了原因、内容和方法：Sprint 目标、选定的产品待办事项，以及可执行的计划。开发人员负责该计划，并随着学习不断更新。没有 Sprint 目标的任务清单可能会掩盖团队是否仍在追求有用的结果。

增量是朝产品目标迈进的具体一步。它在先前增量的基础上累加，并经过全面验证，以确保各增量能够协同工作。增量必须可用，才能提供价值。它的承诺，即完成的定义，是对增量达到产品所需质量标准时状态的正式描述。这项承诺并不意味着每个增量都必须立即发布。它意味着，除非工作符合完成的定义，否则不能将其计入增量。

### 承诺不可互换
产品目标的期限长于 Sprint 目标。Sprint 目标指导一个 Sprint。完成的定义描述的是质量状态，而不是业务结果或 Sprint 目标。如果团队将“所有测试通过”作为 Sprint 目标，就混淆了质量标准与 Sprint 的原因。如果团队将“发布新服务”作为完成的定义，就把质量描述变成了产品结果。

透明度取决于清晰且可供检查的内容。像“改进门户”这样模糊的产品目标，无法帮助团队或利益相关者确定预期的未来状态。“完成工单 14 到 19”这样的 Sprint 目标只列出了工作，却未必说明这些事项为何归为一组。写着“质量良好”的完成定义，无法为增量是否完成提供共同的判断标准。Scrum 指南没有规定这些陈述必须使用的模板或工具。团队应使信息清晰到足以适用于其具体情境。

产品负责人还负责有效管理产品待办列表，包括制定并传达产品目标。开发人员制定 Sprint 待办列表计划，并负责遵循完成的定义。Scrum 团队负责在每个 Sprint 中创建有价值且有用的增量。这些职责将各个工件联系起来，但并不会让各项承诺变成同义词，也不会把所有工件相关工作都交给一个人。

### 检查工件能够揭示什么
工件会让当前的理解变得可见。检查可以揭示不一致之处：选定的待办事项可能已不再支持 Sprint 目标，或者增量可能未达到完成的定义中的质量标准。随后团队可以进行调整。团队不应在看板上把未完成的工作标为已完成来掩盖事实，也不应把预测说成保证实现的结果。进展证据应指向正在检查的工件和承诺。

利益相关者可能会询问某项功能是否已可发布。相关问题是这项工作是否属于可用的增量并符合完成的定义，而不是开发人员是否将卡片移动到了名为“完成”的列。如果工作不符合团队的完成的定义，就不属于增量。它会返回产品待办列表，供将来考虑。这是框架规则，不能为了改善状态报告而按本地偏好豁免。

```oca-walkthrough
{
  "id": "psmi-l-009-artifacts-commitments",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "三个 Scrum 工件及其三项承诺",
  "caption": "每个工件都承载用于最大化关键信息透明度的内容。",
  "trademark": "基于 The 2020 Scrum Guide (CC BY-SA 4.0) 改编的示意图。Scrum.org 与 Professional Scrum Master 是 Scrum.org 的商标。OpenCert Academy 与 Scrum.org 无隶属关系。",
  "nodes": [
    {
      "id": "pb",
      "label": "Product Backlog",
      "sub": "Product Goal"
    },
    {
      "id": "sb",
      "label": "Sprint Backlog",
      "sub": "Sprint Goal"
    },
    {
      "id": "inc",
      "label": "Increment",
      "sub": "Definition of Done"
    }
  ],
  "steps": [
    {
      "label": "1. Product Backlog -> Product Goal",
      "note": "改进产品所需事项的涌现且有序清单，Product Goal 是其长期目标。",
      "activeNodes": [
        "pb"
      ]
    },
    {
      "label": "2. Sprint Backlog -> Sprint Goal",
      "note": "Developers 为实现 Sprint Goal 计划完成的实时工作全景。",
      "activeNodes": [
        "sb"
      ]
    },
    {
      "label": "3. Increment -> Definition of Done",
      "note": "通往 Product Goal 的具体基石；只有满足 Definition of Done 的工作才进入 Increment。",
      "activeNodes": [
        "inc"
      ]
    }
  ]
}
```

## 利用承诺暴露不一致的预期

一个福利团队的产品目标是让符合条件的居民能够在线续期，而无需打电话。在 Sprint 计划会议期间，团队一致同意减少续期申请人的身份验证失败情况。开发人员选择了改进身份验证重试流程的待办事项，并在 Sprint 待办列表中编写可执行的计划。即使团队在 Sprint 期间调整任务顺序，Sprint 目标仍然是预期结果。

到评审时，开发人员演示了集成后的流程。其中一项工作通过了单元检查，却未能通过团队完成的定义所要求的无障碍验证。产品负责人询问能否将该项工作计入增量。答案是否定的。这项工作尚未完成，应返回产品待办列表，供将来考虑。团队仍可检查增量中可用的部分，但不能声称未通过验证的工作已经完成。

Scrum Master 可以主持一次简短的工件讲解。首先，询问产品目标描述了什么未来状态。其次，询问 Sprint 目标如何推动实现该状态。然后，检查 Sprint 待办列表，查看当前计划和选定的工作。最后，对照完成的定义检查增量。这一顺序可以检验工件是否讲述了连贯的故事，同时避免将 Sprint 评审变成状态汇报。

| 工件 | 承诺 | 有用的检查问题 |
|---|---|---|
| 产品待办列表 | 产品目标 | 团队正在追求什么未来状态？ |
| Sprint 待办列表 | Sprint 目标 | 这个 Sprint 的目标和当前计划是什么？ |
| 增量 | 完成的定义 | 哪些工作可用并符合所需的质量标准？ |

:::predict 哪项承诺为衡量 Product Backlog 进展提供透明性与专注点？
Product Goal 是 Product Backlog 的承诺，描述产品未来的目标状态，作为 Scrum Team 的长期目标。
:::

:::warning 避免发明额外工件模糊责任
- **把看板本身当作工件。** 检查看板所代表的信息，以及这些信息是否透明。
- **把产品目标当作 Sprint 任务清单。** 区分长期产品目标与单个 Sprint 的单一目标。
- **把一组已选事项称为 Sprint 目标。** 说明 Sprint 为何有价值，再单独展示选定的工作。
- **将仅完成部分验证的工作计入增量。** 始终如一地应用完成的定义。
- **认为 Sprint 评审是发布关卡。** 指南指出，可用的增量可以在 Sprint 评审之前交付。
:::

:::exam-lens 准确配对 Product Backlog、Sprint Backlog 与 Increment
- 将三个工件分别与其承诺对应起来。
- 区分长期的产品目标与 Sprint 目标。
- 说明承诺如何提高透明度并为检查提供依据。
- 判断未达到完成的定义的工作是否属于增量。

核心要点：

- Scrum 有三个工件，每个工件都有不同的承诺。
- 产品目标位于产品待办列表中，描述未来状态。
- Sprint 目标是开发人员为该 Sprint 设定的单一目标。
- 完成的定义描述增量必须达到的状态。
- 当当前证据与预期结果不一致时，检查工件有助于进行调整。
:::
