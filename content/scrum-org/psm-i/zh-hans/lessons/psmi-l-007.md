---
id: psmi-l-007
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-3
lang: zh-hans
title: 随着范围变化，让 Sprint 目标保持有用
summary: 使用 Sprint 目标和工件承诺，区分适应变化与失去 Sprint 焦点。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - No changes are made that would endanger the Sprint Goal
  - Only the Product Owner has the authority to cancel the Sprint
  - The Sprint Backlog is composed of the Sprint Goal
  - Work cannot be considered part of an Increment
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Artifacts
  - Done
---

:::brief Sprint 中途出现紧急范围并威胁目标
一支公共交通团队启动为期两周的 Sprint，以改进车费卡续期。Sprint 进行到一半时，市政府宣布，原计划采用的支付服务提供商不会在目标地区上线。开发人员询问是否应保持 Sprint 待办事项列表不变，以保留原先的预测。产品负责人请 Scrum Master 决定是否取消 Sprint。团队需要在响应新信息的同时守住目标。
:::

## 围绕成果而非固定任务清单锚定 Sprint

Sprint 是一个固定时长的事件，长度为一个月或更短。它包含所有其他 Scrum 事件和开发工作。固定的节奏提供定期检查朝产品目标推进情况的机会。一个 Sprint 在上一个 Sprint 结束后立即开始。各事件之间工作不会暂停，Scrum 也没有规定需要留出一段时间等待管理层批准。

在 Sprint 期间，不得进行会危及 Sprint 目标的变更；质量不得降低；应根据需要细化产品待办事项列表；随着了解增多，可以与产品负责人澄清并重新协商范围。这种平衡既维护整体一致性，又不会冻结所有细节。Sprint 目标是一项建立焦点的承诺，而所选条目和详细计划可以为了支持目标而改变。如果团队发现某条已选的实现路径无法采用，开发人员和产品负责人可以考虑仍能支持目标的其他范围。

Sprint 目标是该 Sprint 的单一目标。它鼓励团队协同工作，而不是各自追求互不相关的工作。Sprint 目标在 Sprint 计划会议期间制定，并加入 Sprint 待办事项列表。开发人员承诺实现目标，同时保留对具体所需工作的灵活性。如果目标仍有价值，团队可以在 Sprint 期间协商范围。如果目标已经过时，只有产品负责人有权取消 Sprint。利益相关者可以说明目标为何可能已不再重要，Scrum Master 可以帮助产品负责人了解情况，但两者都无权取消 Sprint。

Sprint 待办事项列表由 Sprint 目标、选定的产品待办事项条目，以及交付增量的可执行计划组成。它是由开发人员制定、供开发人员使用的计划，也是他们计划完成工作的可见实时图景。随着了解增多，该列表会持续更新。项目看板或燃尽图可以帮助检查进度，但除非它让目标、已选工作和可执行计划清晰可见，否则它们本身都不等同于 Sprint 待办事项列表。

产品待办事项列表是一个不断演进、按顺序排列的列表，列出改进产品所需的内容，也是 Scrum 团队开展工作的唯一来源。产品目标是产品待办事项列表的承诺，它描述一个未来状态，为规划提供目标。产品待办事项列表的细化工作持续进行。细化会拆分条目，并通过描述、顺序和规模等细节进一步明确条目。将要执行工作的开发人员负责估算规模。产品负责人可以澄清价值和权衡，但不能以强加估算的方式取代开发人员的估算。

增量是迈向产品目标的具体一步。它在先前增量的基础上累加，并经过全面验证，以确保各增量能够协同工作。增量必须可用才能提供价值。一个 Sprint 期间可以创建多个增量，增量也可以在 Sprint 结束前交付。Sprint 评审不是发布价值的关卡。但是，任何工作只有符合完成的定义，才能被视为增量的一部分。如果某个条目不符合该定义，就应回到产品待办事项列表，留待将来考虑，且不得作为增量的一部分发布或展示。

完成的定义是对增量状态的正式描述，用于说明增量何时达到产品质量标准。它通过让人们对已完成的工作形成共同理解来支持透明度。如果组织已有标准，Scrum 团队至少必须遵循该标准。如果没有，Scrum 团队就为产品制定合适的完成定义。多个 Scrum 团队共同开发同一产品时，必须共同制定并遵循同一完成定义。每个工件所附的承诺，帮助人们依据有意义的目标检查进度：产品待办事项列表对应产品目标，Sprint 待办事项列表对应 Sprint 目标，增量对应完成的定义。

```oca-lab
{
  "id": "psmi-l-007-sprint-goal-scope",
  "type": "branch",
  "title": "应对 Sprint 中途的紧急变更",
  "prompt": "两周 Sprint 进行到一半时，安全团队指出一个与 Sprint Goal 无关的登录回归缺陷。请选择处理方式。",
  "trademark": "基于 The 2020 Scrum Guide (CC BY-SA 4.0) 的浏览器模拟。Scrum.org 与 Professional Scrum Master 是 Scrum.org 的商标。OpenCert Academy 与 Scrum.org 无隶属关系。",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "Developers 估算修复需 1 天，Sprint Goal 仍可实现。接下来应做什么？",
      "choices": [
        {
          "label": "与 Product Owner 澄清并重新协商 Sprint 范围",
          "next": "quality",
          "verdict": "best",
          "outcome": "在明确权衡的前提下将修复纳入计划",
          "explain": "随着认知增加，可与 Product Owner 澄清并重新协商范围。"
        },
        {
          "label": "因为原定待办列表有变，立即取消 Sprint",
          "verdict": "avoid",
          "outcome": "无谓地丢弃了有效进展",
          "explain": "只有当 Sprint Goal 过时时才会取消 Sprint。"
        }
      ]
    },
    "quality": {
      "prompt": "利益相关者询问能否跳过自动回归测试以便更快完成。正确选择是什么？",
      "choices": [
        {
          "label": "保持 Definition of Done 不变，必要时缩减范围",
          "verdict": "best",
          "outcome": "质量透明得以维持，Increment 保持可用",
          "explain": "即使在 Sprint 中重新协商范围，质量也不能下降。"
        },
        {
          "label": "临时放宽 Definition of Done 以塞下两项工作",
          "verdict": "avoid",
          "outcome": "技术债与隐性风险在 Increment 中累积",
          "explain": "Scrum 明确禁止在 Sprint 期间降低质量。"
        }
      ]
    }
  }
}
```

## 对比保护 Sprint Goal 与协商范围

| 情况 | Scrum 解读 | 实际下一步 |
|---|---|---|
| Sprint 目标仍有用，但某个条目变得不可行 | 协商范围 | 保持质量并更新 Sprint 待办事项列表 |
| Sprint 目标已经过时 | 产品负责人可以取消 | 不要让利益相关者或 Scrum Master 取消 Sprint |
| 工作未达到质量标准 | 不属于增量 | 将条目退回产品待办事项列表，留待考虑 |
| 已完成的工作在 Sprint 结束前创造了可用价值 | 可以交付 | 评审不是发布关卡 |

## 在保护 Sprint Goal 的同时重新协商范围

对于车费卡续期，首先用结果来表述 Sprint 目标，例如：“乘客无需前往服务台即可续办车费卡。”服务提供商的公告可能使某个已选条目或实现方法失效，但不会自动让目标变得过时。开发人员和产品负责人检查新信息。如果有其他方案仍能实现目标，他们就重新协商范围并更新 Sprint 待办事项列表。如果没有可行路径，且目标本身已不再有价值，产品负责人就决定是否取消 Sprint。

在下一次每日 Scrum 会议上，开发人员可以更新可执行计划并提出阻碍。他们应维持质量并遵循完成的定义。无法验证的部分集成代码不会仅仅因为它曾列入预测，就成为增量。如果另一个独立的续期改进可用且符合完成的定义，就可以交付该增量，无需等待 Sprint 评审。

Sprint 进行到一半时收到请求，可按以下顺序处理：

1. 确认该请求改变的是 Sprint 目标，还是实现目标的手段和范围。
2. 向产品负责人和开发人员透明地说明新信息。
3. 如果目标仍然有效，就在不危及目标或降低质量的前提下协商范围。
4. 更新 Sprint 待办事项列表，使其继续成为由开发人员制定、供开发人员使用的当前计划。
5. 如果目标已经过时，只有产品负责人可以取消 Sprint。
6. 在将任何已完成工作称为增量之前，先依据完成的定义进行检查。

| 发现的证据 | 可能的应对方式 | 责任归属或工件 |
|---|---|---|
| 选定的服务提供商无法使用，但目标仍有价值 | 重新协商范围和计划 | 产品负责人和开发人员；Sprint 待办事项列表 |
| Sprint 目标已不再有价值 | 考虑取消 | 产品负责人 |
| 条目已编码，但未通过约定的验证 | 不计为增量 | 完成的定义 |
| 可用条目提前达到质量标准 | 可以交付 | 增量 |

这种逻辑可以避免两个相反的错误。僵化地冻结范围，可能会阻止团队适应变化，即使目标仍然可实现。把每个新请求都当作替换目标的许可，则会让焦点消散。Scrum 为团队提供需要守护的承诺，也提供一份可随着学习而调整的计划。每日 Scrum 会议、评审和回顾各自提供检查机会，但开发人员在了解到相关信息时，可以随时调整计划。

:::predict 若利益相关者提出一项不影响 Sprint Goal 的小型紧急修复，首先应发生什么？
Developers 与 Product Owner 在确保 Sprint Goal 仍可实现且质量不降低的前提下，澄清并重新协商 Sprint Backlog 范围。
:::

:::warning 避免把每次变更请求都当作取消 Sprint
- **把 Sprint 待办事项列表当作固定不变。** 开发人员在学习过程中会更新该列表，它始终是实时计划。
- **认为任何请求的变更都可以接受。** 变更不得危及 Sprint 目标或降低质量。
- **让利益相关者取消 Sprint。** 只有在目标过时的情况下，产品负责人有权取消 Sprint。
- **把未完成的工作称为增量。** 工作必须符合完成的定义。
- **混淆已选范围与 Sprint 目标。** 只要目标仍保持一致，范围就可以重新协商。
- **等到评审后才发布价值。** 可用的增量可以提前交付。
:::

:::exam-lens 识别何时协商范围、何时 Sprint Goal 已过时
- 将 Sprint 目标识别为开发人员的单一目标和承诺。
- 判断新信息是让目标过时，还是只改变范围。
- 确认产品负责人是唯一有权取消 Sprint 的人。
- 说明 Sprint 待办事项列表包含哪些信息。
- 在判断工作是否构成增量时应用完成的定义。

核心要点：

- Sprint 目标在维持整体一致性的同时允许范围灵活调整。
- 开发人员和产品负责人可以在 Sprint 期间协商范围。
- 只有产品负责人可以取消已过时的 Sprint。
- Sprint 待办事项列表包含原因、内容和方式。
- 只有符合完成的定义的工作才属于增量。
:::
