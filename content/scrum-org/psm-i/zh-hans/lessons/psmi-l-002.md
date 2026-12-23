---
id: psmi-l-002
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-1
lang: zh-hans
title: 在短反馈周期中检查、调整并学习
summary: 将检查与及时调整联系起来，同时不要把度量指标误当成确定性。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Inspection enables adaptation
  - the adjustment must be made as soon as possible
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - continual improvement
  - Scrum is based on empiricism
---

:::brief 账单团队在结账假设落空后迅速适应
一家公用事业供应商正在用移动应用取代纸质现场检查流程。第一个 Sprint 结束后，团队报告说核心表单可以正常使用，但网络连接不稳定地区的技术人员无法可靠地提交表单。发布计划假设网络始终连接，一位经理要求团队在收集更多数据后再处理，同时维持原定进度。Scrum Team 需要检查已学到的内容，并趁证据仍然新鲜时调整后续步骤。
:::

## 以证据为锚运行短周期经验反馈环

### 实证循环

Scrum 将迭代式工作与增量式工作结合起来，以提高可预测性并控制风险。一个增量让人们有具体内容可供检查。检查会揭示偏差、新的约束，或与预期不同的结果。调整则会据此改变产品或流程。只有三大支柱都具备时，这一循环才有用。透明化使状态清晰可见；检查评估状态；必要时通过调整改变方向。

检查不是找错。它是对工件和朝着约定目标取得的进展进行有意审查，以发现不理想的偏差或问题。Scrum 事件为这种审查提供固定节奏。Daily Scrum 为 Developers 提供检查 Sprint Goal 进展并调整计划的机会。Sprint Review 与利益相关者一起检查产品成果和环境。Sprint Retrospective 检查上一个 Sprint 的情况，包括人员、互动、流程、工具和 Definition of Done。

这些事件的检查对象和参与者各不相同，因此不能互换。Daily Scrum 面向 Developers，重点是 Sprint Goal 和下一步可执行的计划。Sprint Review 由 Scrum Team 和利益相关者共同检查成果并确定未来的调整。Retrospective 则关注质量和成效。若会议没有检查相关主题，就不会因此产生实证性。反过来，Developers 可以在当天调整计划；他们不必等到下一次 Daily Scrum 才响应新信息。

### 调整应及时跟进证据

当流程偏差超出可接受范围，或产品结果无法接受时，应尽快调整相关流程或材料，以减少进一步偏差。拖延是有代价的。如果团队发现表单在信号较弱的区域会丢失提交内容，却继续只针对强网络连接进行优化，就可能产生更多无法使用的工作。及时调整并不意味着根据一个个例仓促做出永久性更改，而是缩短发现有意义信号与采取适度下一步行动之间的间隔。

调整可以是更改产品、修订计划，或改变工作方式。对于公用事业团队，Developers 可以测试本地保存草稿并同步的行为，与 Product Owner 讨论一个有针对性的工作切片，并修订 Sprint Backlog。如果这一发现改变了后续工作的相对价值，可以重新排列 Product Backlog 的顺序。如果 Product Goal 本身已不再有用，Product Owner 可以考虑是否继续朝该目标推进。Scrum Master 可以帮助人们理解框架并消除障碍，但不会替 Developers 选择技术方案。

### 数据有助于判断，但不能取代判断

预测和图表可以帮助团队了解已经发生的情况，却无法让复杂工作变得确定。Scrum Guide 提醒，在复杂环境中，只有已经发生的事情可用于面向未来的决策。趋势是预测的证据，而非承诺。团队应说明估算所依据的假设，并随着结果出现而重新审视这些假设。

例如，“最近三次部署都通过了连接测试”是一项观察。“所有技术人员都能可靠地提交”则是一个更广泛的说法，未必能由已观察到的样本推导出来。团队可以检查测试覆盖的地理区域和设备范围，然后选择一个有用的实验。决策应与不确定性和风险相匹配。证据薄弱时，小规模且安全的测试可能比全面重新设计或僵化的发布承诺更合适。

Sprint 为检查提供固定的时间范围，但不会冻结所有学习。Sprint Goal 使工作保持连贯；随着了解增多，可以与 Product Owner 澄清并重新协商范围，前提是更改不会危及该目标。Developers 会调整 Sprint Backlog 计划。如果 Sprint Goal 已经过时，只有 Product Owner 有权取消 Sprint。这是一项特定决策，并非用于抹去不便偏差的通用机制。

| 情况 | 有用的检查 | 适度的调整 |
|---|---|---|
| 出现新的用户故障 | 检查可用的 Increment 和相关用户证据 | 测试一项有针对性的更改并更新计划 |
| 工作进度落后于图表预测 | 检查朝着 Sprint Goal 取得的实际进展 | 根据已观察到的工作重新预测并讨论范围 |
| 流程问题反复出现 | 在 Retrospective 中检查工作流程 | 选择一项改进并评估其效果 |
| 产品方向失去相关性 | 检查成果和利益相关者的需求 | Product Owner 重新考虑 Product Goal 或待办事项顺序 |

```oca-walkthrough
{
  "id": "psmi-l-002-empiricism-loop",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "Scrum 中的经验过程控制循环",
  "caption": "经验主义的三大支柱将可见的观察结果转化为及时的团队适应。",
  "trademark": "基于 The 2020 Scrum Guide (CC BY-SA 4.0) 改编的示意图。Scrum.org 与 Professional Scrum Master 是 Scrum.org 的商标。OpenCert Academy 与 Scrum.org 无隶属关系。",
  "nodes": [
    {
      "id": "transparency",
      "label": "透明",
      "sub": "共享的可见状态"
    },
    {
      "id": "inspection",
      "label": "检验",
      "sub": "尽早发现偏差"
    },
    {
      "id": "adaptation",
      "label": "适应",
      "sub": "调整计划或流程"
    },
    {
      "id": "learning",
      "label": "更新工件",
      "sub": "下一个可观察 Increment"
    }
  ],
  "steps": [
    {
      "label": "1. 让状态透明",
      "note": "团队在工件中如实暴露实际工作、质量证据以及剩余的不确定性。",
      "activeNodes": [
        "transparency"
      ]
    },
    {
      "label": "2. 频繁检验",
      "note": "Scrum 事件为检验目标进展与产品结果提供定期机会。",
      "activeNodes": [
        "inspection"
      ]
    },
    {
      "label": "3. 及时适应",
      "note": "一旦某个方面偏离可接受范围，就尽快调整流程或工作材料。",
      "activeNodes": [
        "adaptation"
      ]
    },
    {
      "label": "4. 沉淀学习",
      "note": "将更新后的认知反映到 Product Backlog、Sprint Backlog 或工作约定中。",
      "activeNodes": [
        "learning"
      ]
    }
  ]
}
```

## 及时闭环检验与适应过程

现场应用团队收到三位技术人员的报告，他们在服务时断时续的区域工作。开发人员先用一台处于飞行模式的设备复现故障，然后检查日志并确认提交失败后表单数据会消失。这比“移动同步坏了”更准确地描述了观察结果。团队记录产生问题的应用版本、工作流程和网络状况。

在 Daily Scrum 上，Developers 检查这一发现对 Sprint Goal 进度的影响：“让技术人员能够在现场记录检查并将其发送给调度部门。”他们更新 Sprint Backlog，加入一项小规模调查和一项保留草稿的测试。他们讨论次日计划，而不是向经理逐一汇报状态。Product Owner 与团队协作权衡范围。Sprint Goal 仍然相关，因此团队继续推进并调整工作。

在 Sprint Review 上，技术人员和调度人员一起检查正在运行的流程。团队演示了成功的在线提交，以及网络连接较弱时的新行为。利益相关者指出，重复提交可能引发安全方面的混淆。团队记录这一风险，并计划在后续工作切片中检查实现幂等重试的设计。在 Retrospective 上，团队发现邀请现场用户参与的时间太晚。团队决定在待办事项梳理期间邀请一位技术人员参与，并在下一个 Sprint 检查更早的反馈是否减少了返工。

简单的决策记录可以让这一循环更加清晰：

```text
Observed: submission loses a saved form during an offline test.
Impact: the Sprint Goal is still achievable, but reliability is at risk.
Adaptation: preserve a local draft and test reconnect behavior.
Follow-up: inspect duplicate handling with dispatch users at Review.
```

这份记录不会取代 Scrum 工件，而是帮助团队说明学到了什么，以及为何更改计划。Sprint Backlog 仍然是 Developers 的计划，并会随着理解加深而演变。Product Owner 负责 Product Backlog 的排序，并可以利用新证据重新审视优先级。之后，团队会将实际结果与预期进行比较，而不会假定所选调整已经奏效。

:::predict 团队在 Sprint 中途发现用户误解了必填的账单字段。是否应等到下季度路线图会议再处理？
否。Scrum 提倡在关注当前 Sprint Goal 的同时，依据观察到的证据及时适应。
:::

:::warning 避免延迟检验与未经核查的假设
- **等待预定事件后再响应。** 事件提供固定节奏，但 Developers 在了解到重要信息时可以随时调整计划。
- **把图表当成确定性。** 使用观察到的结果进行预测，说明不确定性，并在证据变化时修订预测。
- **把 Daily Scrum 当作面向经理的状态汇报会。** 聚焦 Sprint Goal 的进展和可执行的计划。
- **混淆事件的用途。** 在 Review 上与利益相关者检查产品成果，在 Retrospective 上检查团队成效。
- **更改范围时不保护目标。** 与 Product Owner 协作，并确保 Sprint Goal 不受威胁。
:::

:::exam-lens 将每个 Scrum 事件与检验和适应关联起来
- 将每个 Scrum 事件与其支持的检查类型对应起来。
- 识别新证据何时要求调整 Sprint Backlog 或 Product Backlog。
- 说明为什么复杂工作中的预测仍然不确定。
- 识别谁可以取消 Sprint，以及在什么条件下可以取消。

核心要点：

- 实证主义将可见证据、检查和调整联系起来。
- 事件提供定期检查并响应的机会。
- Daily Scrum 聚焦 Sprint Goal 和可执行的计划。
- Sprint Review 与利益相关者检查成果；Retrospective 检查成效。
- 新信息出现时，Developers 会调整计划；如果 Sprint Goal 已经过时，Product Owner 可以取消 Sprint。
:::
