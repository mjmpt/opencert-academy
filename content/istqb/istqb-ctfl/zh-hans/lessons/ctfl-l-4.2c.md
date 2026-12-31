---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: zh-hans
title: "状态转换测试：图、状态表和覆盖准则"
summary: "使用状态、事件、守卫和操作为系统生命周期建模，将状态图转换为能揭示无效转换的状态表，并比较全部状态、有效转换（0-switch）、全部转换和多转换覆盖。"
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 非法状态转换导致重复退款
某网店将订单建模为从 `Draft` 转到 `Paid`、`Shipped` 和 `Delivered`，并允许发货前执行 `Cancel`。一次移动端超时期间，仓库人员已将包裹标为 `Shipped` 后，客户连续两次点击 **Cancel**。由于 API 没有禁止从 `Shipped` 状态取消，系统全额退款时包裹已经在送货卡车上。状态转换测试会映射有效路径和禁止跳转，帮助在发布前暴露生命周期缺陷。
:::

## 状态转换模型的构件（FL-4.2.4）

许多软件组件的行为取决于**历史**，而不只是当前输入。同一个 `cancel()` 调用在 `Paid` 订单上可能成功，在 `Delivered` 订单上则必须失败。**状态转换测试**用四个核心概念为这种依赖历史的行为建模：

- **状态**：系统等待事件时所处的条件或模式，例如 `Draft`、`Paid`、`Shipped`、`Delivered`、`Cancelled`。
- **事件**：可能启动转换的外部或内部触发器，例如 `pay`、`ship`、`deliver`、`cancel`。
- **守卫条件**：写在方括号 `[guard]` 中、转换生效所必须满足的布尔条件，例如 `[payment approved]`、`[stock reserved]`。
- **操作**：转换发生时执行的操作，写在斜杠 `/action` 之后，例如 `/charge card` 或 `/send receipt`。

标准转换标签语法组合了这些元素：

```text
event [guard condition] / action
```

守卫条件和操作均为可选项。若不存在或无助于测试目标，可以省略。转换被建模为从源状态到目标状态的**瞬时**变化。

### 订单生命周期交互式流程

按以下电商订单生命周期的有效转换逐步查看：

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "订单生命周期状态机",
  "title": "电商订单的有效状态和转换",
  "caption": "跟踪事件、守卫和操作如何推动订单从 Draft 转到 Delivered 或 Cancelled。",
  "trademark": "ISTQB 是 International Software Testing Qualifications Board 的注册商标。OpenCert Academy 独立运营，与 ISTQB 无关联，也未获其认可。",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "购物车已创建"},
    {"id": "paid", "label": "Paid", "sub": "资金已授权"},
    {"id": "shipped", "label": "Shipped", "sub": "已交给承运商"},
    {"id": "delivered", "label": "Delivered", "sub": "已确认收货"},
    {"id": "cancelled", "label": "Cancelled", "sub": "订单已关闭"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "事件：submit_payment [card approved] / capture_funds。订单从 Draft 转为 Paid，并锁定行项目价格。", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "事件：dispatch [inventory picked] / notify_carrier。发货后不再允许客户按标准流程取消。", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "事件：confirm_delivery / close_invoice。完成正向履约生命周期。", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "事件：cancel / release_cart。放弃或撤回的未付款草稿会正常终止，无需退款。", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "事件：cancel [before pickup] / issue_refund。在派送前触发时撤销付款并恢复库存。", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## 状态图与状态表

**状态图**能让相关人员快速了解有效路径。它的盲点是未绘出的内容：因为禁止的转换不会显示为箭头，所以容易被忽略。

**状态表**是等价的表格表示。**行**表示当前状态，**列**表示事件（必要时包括守卫条件变体），**单元格**显示结果目标状态和操作。特别是，**空单元格会明确揭示无效转换**，这些转换应被拒绝或妥善忽略。

| 当前状态 \ 事件 | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(无效)* | *(无效)* | Cancelled / `release_cart` |
| **Paid** | *(无效)* | Shipped / `notify_carrier` | *(无效)* | Cancelled / `issue_refund` |
| **Shipped** | *(无效)* | *(无效)* | Delivered / `close_invoice` | *(无效)* |
| **Delivered** | *(无效)* | *(无效)* | *(无效)* | *(无效)* |
| **Cancelled** | *(无效)* | *(无效)* | *(无效)* | *(无效)* |

状态表能快速显示问题数量：

- **状态总数**：`5`（`Draft`、`Paid`、`Shipped`、`Delivered`、`Cancelled`）。
- **有效转换数**：填充的 `5` 个单元格（`Draft->Paid`、`Draft->Cancelled`、`Paid->Shipped`、`Paid->Cancelled`、`Shipped->Delivered`）。
- **无效转换数**：空的 `15` 个单元格（共 `5 * 4 = 20` 个单元格，减去 `5` 个有效单元格）。

根据状态模型编写的测试用例通常是一串从初始状态开始的**事件序列**，每一步都要检查结果状态和操作。一个用例通常会顺序执行多个转换，例如 `Draft -> Paid -> Shipped -> Delivered`，一次端到端流程就覆盖 3 个有效转换。

:::warning 每个测试用例只测一个无效转换
检查无效转换时，每个测试用例中**只放一个**无效事件尝试。如果把两个无效尝试串在一起，且第一个使订单崩溃或进入损坏状态，就无法确认第二个无效检查是否有效。隔离无效转换可以避免**缺陷屏蔽**，即一个缺陷掩盖另一个缺陷。
:::

## 覆盖准则比较

CTFL v4.0 重点介绍三个从弱到强的正式覆盖准则：

| 覆盖准则 | 覆盖项 | 公式 | 强度和典型用途 |
|---|---|---|---|
| **全部状态覆盖** | 每个不同状态 | `(States visited / Total states) * 100` | **最弱**：可能访问所有状态，却跳过有效箭头 |
| **有效转换覆盖**（0-switch） | 每个单独的有效转换 | `(Valid transitions exercised / Total valid transitions) * 100` | **最常用**：保证 100% 全部状态覆盖 |
| **全部转换覆盖** | 状态表中的每个单元格（有效和无效） | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **三者中最强**：同时保证全部状态和有效转换；是任务关键或安全关键软件的基准 |

### 订单状态表的覆盖计算

假设团队从 `Draft` 开始执行**两个**测试用例：

- **TC1**：`submit_payment` -> `dispatch` -> `confirm_delivery`（访问 `Draft`、`Paid`、`Shipped`、`Delivered`；覆盖 3 个有效转换）。
- **TC2**：`cancel`（访问 `Draft`、`Cancelled`；覆盖 1 个有效转换：`Draft->Cancelled`）。

分别计算：

1. **全部状态覆盖**：访问 `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`。
2. **有效转换（0-switch）覆盖**：覆盖 5 个有效转换中的 4 个，遗漏 `Paid->Cancelled`。覆盖率 = `4 / 5 * 100 = 80%`。
3. **全部转换覆盖**：覆盖 4 个有效转换和 0 个无效转换 = `4 / 20 * 100 = 20%`。

要将**有效转换覆盖率提高到 100%**，增加 **TC3**：`submit_payment` -> `cancel`（`Draft->Paid->Cancelled`），执行缺失的 `Paid->Cancelled`。这样有效转换覆盖率达到 `5 / 5 = 100%`，全部转换覆盖率为 `5 / 20 = 25%`。要达到**全部转换 100% 覆盖**，还要尝试其余 15 个空单元格（通常每个无效单元格安排一个隔离的负向测试用例，确认错误消息并验证订单仍处于原状态）。

:::predict 为什么 0-switch（有效转换）覆盖严格强于全部状态覆盖？
每个有效转换都会进入或离开状态。要达到 100% 有效转换覆盖，测试必须遍历每条箭头，自然会访问每个状态。反向推理不成立：如 TC1 和 TC2 所示，测试访问了全部 5 个状态，却没有测试关键的 `Paid->Cancelled` 退款路径。
:::

### 超出 0-switch：简述 1-switch 序列

更广泛的测试资料（超出 CTFL v4.0 的三项核心准则）中，**0-switch** 指测试单个有效转换（`A -> B`），**1-switch** 指测试连续的有效转换对（`A -> B -> C`）。测试 1-switch 序列可以发现细微的状态残留缺陷，例如订单从 `Draft -> Paid -> Cancelled` 后未清除优惠券标志，导致新结账流程出错。CTFL v4.0 考试中要知道：**有效转换覆盖等于 0-switch 覆盖**，并把计算重点放在教纲的三项准则：全部状态、有效转换和全部转换。

## 实用提示：留意依赖守卫的重复箭头

当两个转换拥有相同源状态和事件名，但使用**互斥守卫**时（例如 `submit_payment [card valid]` -> `Paid` 和 `submit_payment [card declined]` -> `PaymentFailed`），在图和状态表中都要将其视为**两个不同的有效转换**。拆分列标题或明确列出每个守卫条件，避免覆盖统计时漏掉分支。

:::exam-lens CTFL v4.0 FL-4.2.4 考点
- 记住标准语法：**`event [guard] / action`**。
- **状态图**在视觉上隐藏无效转换；**状态表**用空单元格明确列出它们。
- 通过每个测试用例只测试**一个无效转换**来**避免缺陷屏蔽**，不要串联无效跳转。
- 记住层级：**100% 全部转换覆盖**意味着**100% 有效转换（0-switch）覆盖**，后者意味着**100% 全部状态覆盖**。
- 留意题目问的是从初始状态开始的事件序列所需的最少**测试用例数**，还是状态或转换的**覆盖项总数**。
:::
