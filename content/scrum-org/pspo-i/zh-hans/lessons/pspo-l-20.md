---
id: pspo-l-20
exam: pspo-i
lang: zh-hans
title: 调整范围时保护Sprint Goal
summary: 根据新的产品信息作出回应，不把已选Backlog事项当成固定合同。
---

:::brief 地址验证拒绝公寓号码
运输产品团队的Sprint Goal是减少无效地址导致的配送失败。Sprint进行到一半时，支持团队报告新验证功能会拒绝有效公寓格式。Developers计划了几项改进地址表单的Backlog事项。Product Owner必须在不放弃Sprint Goal、也不坚持所有选定事项保持原样的前提下作出回应。
:::

## Sprint Goal为所选工作赋予目的

Sprint Goal是一个Sprint的单一目标。它带来一致性和焦点，鼓励Scrum Team协作，而不是各自做不同举措。Sprint Goal是Sprint Backlog的承诺。Developers选择Product Backlog item并制定达成目标的计划。已选事项很重要，但Sprint Goal才是赋予它们背景的目标。

运输团队的目标是减少无效地址导致的配送失败。新发现的公寓格式问题可能有助于，也可能阻碍目标。它可能是验证改动中的缺陷、地址数据缺口或新要求。Product Owner应澄清客户影响，并与Developers讨论选项。

如果团队能调整所选工作并继续减少配送失败，Sprint Goal仍然有用。部分计划事项可以移除、替换或缩小范围。Developers更新Sprint Backlog计划。Product Owner可以帮助安排产品选项，并说明哪种结果最重要。

## 重新协商范围，不要假装计划不能改变

Sprint不是阻止团队响应学习的固定合同。随着了解增多，可以与Product Owner澄清并重新协商范围。这不代表Product Owner能单方面改变Sprint Goal或分派新任务。Scrum Team应检查目标是否仍有效，并适应计划。

假设团队计划了三项工作：规范邮政编码、增加确认消息和显示配送区域。Developers发现新的规范化规则会拒绝公寓格式。他们可能判断修复公寓地址是达成目标的必要工作。能力有限时，可推迟确认消息。Product Owner讨论产品影响，Developers决定如何改变计划。

| 新信息 | Product Owner讨论 | Developer计划问题 |
|---|---|---|
| 地址验证拒绝有效公寓 | 修复此路径是否直接关系到减少配送失败？ | 需要哪些改动和测试？ |
| 新地图视图请求 | 是否支持当前Sprint Goal？ | 能否不冒目标风险地完成？ |
| 供应商数据不完整 | 仍能实现什么产品结果？ | 备用方式在技术上安全吗？ |
| 原目标已不重要 | 是否应取消Sprint？ | 还有什么工作有用？ |

Product Owner不应因为客户正好可以讨论就加入无关请求。新事项也许有价值，但仍可留在Product Backlog中待后续排序。团队应保持焦点，同时开放于改变重要性的证据。

## 识别Sprint Goal何时过时

有时新信息会让Sprint Goal过时。如果监管机构取消地址要求，或安全问题改变了产品当前最紧迫的需求，继续同一个Sprint可能没有意义。目标过时时Product Owner可以取消Sprint，但不能只因预测改变或利益相关者希望做别的事就取消。

取消Sprint是重要选择。Scrum Team应理解证据，并考虑调整当前范围是否仍能产生价值。目标仍有用时，改变Sprint计划也许足够。目标不再有价值时，继续可能浪费能力。Product Owner应说明理由和下一项Product Goal或Product Backlog选择。

未达成Sprint Goal不会自动使Sprint过时。团队仍可以检查达成了什么并从结果学习。Sprint Review帮助Scrum Team和利益相关者检查Increment并讨论后续适应。Retrospective帮助Scrum Team改进流程。

## 调整范围时保持产品质量

达成Sprint Goal的压力不应降低质量。为避免拒绝公寓号码而接受无效数据，可能在其他地方造成配送失败。Developers仍对创建可用Increment并遵循Definition of Done负责。Product Owner可以讨论支持结果的范围，但不能要求团队把未完成工作报告为Done。

团队可能发现小范围修复比大范围规范化更安全。可以先支持受影响最大承运商使用的公寓格式，并记录不支持的格式以便进一步检查。只要达到Definition of Done并支持Sprint Goal，这可能形成有用Increment。团队要让限制可见，并理解排除其他客户的风险。

Product Owner应避免说「不惜一切代价完成」。这会迫使Developers牺牲质量或隐藏风险。应说明结果、限制和客户影响，然后让Developers提出计划。团队再检查范围是否可行、还需哪些证据。

## 从Sprint结果学习

在Sprint Review展示结果，并说明地址改动如何影响配送失败。如果新路径支持公寓地址，却漏掉乡村路线，要说明缺口。利益相关者可以提供新信息。Product Owner考虑结果后适应Product Backlog排序。

在Sprint Retrospective中，Scrum Team可以检查为什么较早没有发现公寓格式。精化时也许缺少客户示例，或测试数据只包含标准地址。团队可以不指责个人，改进实践。Developers可以增加有代表性的地址测试。Product Owner可以更早带来支持证据。Scrum Master帮助检查变化是否提升效能。

Sprint Goal提供焦点，不是逃避现实的挡箭牌。团队应避免没有计划的频繁变化，也要避免完成已经不再服务目标的计划。Scrum同时支持对目标的承诺和对计划的适应。

:::predict 一个有效公寓地址未通过验证，修复它意味着放弃计划中的地图视图。Product Owner应讨论什么？
讨论公寓地址修复是否更直接地支持减少配送失败的Sprint Goal。Developers决定如何适应计划。Product Owner不应坚持两项都保留，也不应分派工作。
:::

:::exam-lens Sprint Goal不变时范围可以变化
已选Product Backlog item不是固定合同。Sprint Goal仍是焦点。随着学习增多，Product Owner和Developers可以重新协商范围，Developers适应Sprint Backlog计划并保持质量。
:::

## 持续关注客户影响

配送验证改动影响的不只是表单，也会影响支持量、承运商交接，以及客户对货物能否送达的信心。Product Owner应听取处理被拒地址的群体意见，并了解哪些失败最重要。如果团队只能选择一种范围方案，应优先支持Sprint Goal，并公开推迟其他工作的后果。这样讨论就会围绕产品结果，而不是完成了多少工单。
