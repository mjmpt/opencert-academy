---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: zh-hans
title: "决策表测试：完整表、合并表、有限项和扩展项"
summary: "使用有限项和扩展项决策表为复杂的多条件业务规则建模，删除不可行规则，合并冗余列，计算可行规则覆盖率，并练习评估结账策略。"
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [validation, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 节日结账期间悄然发生的促销冲突
某电商团队分别制定了三条促销规则：会员享受 10% 折扣，订单金额达到 `$100` 可免运费，闪购商品不能与会员折扣叠加。团队没有把三条规则放在一起检查。上线周末，一名会员购买 `$120` 的闪购电子产品，意外同时获得禁止叠加的折扣和免费加急配送，侵蚀利润，最终财务部门不得不暂停促销。决策表能把缠绕在一起的文字规则转换为明确矩阵，暴露缺失或冲突的组合。
:::

## 何时使用决策表测试（FL-4.2.3）

等价类划分和边界值分析适用于单个字段和范围。业务软件却经常要组合**多个相互作用的条件**来决定应执行哪些操作。**决策表测试**是一种黑盒技术，专门用于结果取决于条件组合的需求。

决策表用行和列组织逻辑：

- **上方各行（条件）**：执行操作前要评估的输入、标志或业务谓词。
- **下方各行（操作）**：产生的输出、计算、权限或状态更新。
- **各列（决策规则）**：每列定义一种唯一条件值组合，以及必须触发的确切操作。

决策表也能用于需求分析中的**静态测试**：操作单元格为空可以暴露遗漏；输出不同的重复规则可以暴露矛盾；不可行列则说明需求表述不严谨。

### CTFL v4.0 标准表格符号

| 部分 | 符号 | 含义 |
|---|---|---|
| **条件** | `T` | 条件为真，已满足 |
| **条件** | `F` | 条件为假，未满足 |
| **条件** | `-` | **无关**，即“不关心”；该值不影响操作结果 |
| **条件** | `N/A` | **不可行**；该条件在此规则中不可能成立或不适用 |
| **操作** | `X` | 应执行该操作 |
| **操作** | *(空白)* | **不应**执行该操作 |

团队也可以采用自定义符号（例如 `Y`/`N` 或 `Yes`/`No`），只要图例清楚即可。

## 有限项与扩展项决策表

根据条件行是严格布尔标志还是多值类别，决策表分为两种结构：

| 特征 | 有限项决策表 | 扩展项决策表 |
|---|---|---|
| **条件值** | 严格布尔值（`T`、`F`，以及 `-` 或 `N/A`） | 多种值（范围、等价类、`Gold`、`Silver`、`Guest` 等离散代码） |
| **操作值** | 严格布尔值（`X` 或空白） | 多种值（如折扣率 `0%`、`10%`、`20%`，或配送等级 `Standard`、`Express`） |
| **完整表规则数** | `n` 个布尔条件时为 `2^n` | 各值数量的乘积（`k1 * k2 * ... * kn`） |
| **适用场景** | 二元策略标志、资格门控、访问检查 | 分级定价、税率档位、配送矩阵 |

例如，**扩展项**配送表可以用一行 `Order total` 表示 `< $50`、`$50 to $99`、`>= $100`，无需拆成三行布尔条件。输入可以清楚划分成等价类时，扩展项表更紧凑。

## 示例：完整决策表与合并决策表

考虑一条电商结账规则，包含**三个布尔条件**（`n = 3`），因此**完整（未最小化）决策表**有 `2^3 = 8` 列：

- **C1**：客户是**忠诚会员**吗？
- **C2**：订单含有**危险或超大件商品**吗？
- **C3**：订单小计是否**`>= $100`**？

业务规则：
1. 危险或超大件商品**不能**享受免运费或加急折扣（需支付运费；符合条件的会员仍可享受 10% 折扣）。
2. 非危险订单且金额 **`>= $100`** 时**免运费**。
3. 忠诚会员无论小计金额多少，都享受 **10% 折扣**。

### 完整有限项决策表（8 条规则）

| 条件或操作 | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1：忠诚会员？** | T | T | T | T | F | F | F | F |
| **C2：危险或超大件？** | T | T | F | F | T | T | F | F |
| **C3：小计 >= $100？** | T | F | T | F | T | F | T | F |
| **A1：应用 10% 折扣** | X | X | X | X | | | | |
| **A2：免运费** | | | X | | | | X | |
| **A3：收取标准运费** | X | X | | X | X | X | | X |

仔细比较结果完全相同的列：

- **R1 和 R2** 都应用 `A1` 和 `A3`，不受 C3 的 `T` 或 `F` 影响。可合并为一条 `C3 = -` 的规则。
- **R5 和 R6** 都只应用 `A3`，同样不受 C3 影响。也可合并为一条 `C3 = -` 的规则。

### 合并（最小化）决策表（6 条规则）

| 条件或操作 | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1：忠诚会员？** | T | T | T | F | F | F |
| **C2：危险或超大件？** | T | F | F | T | F | F |
| **C3：小计 >= $100？** | `-` | T | F | `-` | T | F |
| **A1：应用 10% 折扣** | X | X | X | | | |
| **A2：免运费** | | X | | | X | |
| **A3：收取标准运费** | X | | X | X | | X |

合并结果一致且某条件无关的列，可以在不损失逻辑完整性的情况下把测试用例从 **8 个减至 6 个**。（形式化代数最小化算法不在 CTFL v4.0 教纲范围内，考试中只需目视合并明显的列对。）

### 处理不可行组合

假设在**另一个**结账功能中加入领域规则：“访客账户不能拥有忠诚会员等级。”如果 C1 是“已登录用户？”且 C2 是“拥有有效忠诚等级？”，那么 `(C1 = F, C2 = T)` 在逻辑上不可能，是一条**不可行**规则。

- 构建可执行测试套件时，可用 `N/A` 标记不可行条件单元格，或**删除整个列**。
- 覆盖率分母必须**排除不可行列**，因为没有有效测试输入能够执行这些规则。

:::predict 一个策略表有 4 个布尔条件（完整表有 `2^4 = 16` 列）。分析发现其中 4 列在逻辑上不可行。若测试套件执行了 9 个不同的可行列，覆盖率是多少？
覆盖率分母**只计可行列**：`16-4 = 12` 列。因此覆盖率为 `9 / 12 * 100 = 75%`，而不是 `9 / 16 = 56.25%`。
:::

## 覆盖率计算与指数增长

决策表测试的**覆盖项**是包含**可行**条件组合的列：

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

达到 **100% 覆盖率**表示每个可行列都至少由一个测试用例执行一次，无论使用完整可行表还是正确合并后的表。

需要留意一个实际限制：布尔条件数量为 `n` 时，完整表会按 `2^n` **指数增长**。

| 布尔条件数（`n`） | 完整表列数（`2^n`） | 实用缓解方法 |
|---|---|---|
| 3 | 8 | 直接测试所有可行列 |
| 4 | 16 | 删除不可行规则，合并无关条件 |
| 6 | 64 | 积极最小化并优先测试高风险规则 |
| 10 | 1,024 | 拆分相互独立的子表或按风险选择 |

将大型表拆成若干内聚的小表（例如定价规则与配送规则分开），可让测试维护保持可行，同时维持较强覆盖。

## 交互式实验：评估结账折扣和配送策略规则

使用下面的策略评估器模拟相互作用的业务规则如何产生 **ALLOW** 或 **DENY** 决策。评估采用 **deny-overrides**：任何启用的显式 `DENY` 规则都会覆盖 `ALLOW`；没有匹配项时默认为隐式 `DENY`。切换复选框，让每个结账请求都符合预期决策。

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "结账折扣和配送决策规则评估器",
  "prompt": "配置规则，使会员在标准订单上获得折扣和免运费，大额访客订单获得免运费，并阻止危险商品免运费以及访客获得会员折扣。",
  "trademark": "ISTQB 是 International Software Testing Qualifications Board 的注册商标。OpenCert Academy 独立运营，与 ISTQB 无关联，也未获得其认可。",
  "rules": [
    {"id": "r1-member-discount", "effect": "ALLOW", "subject": "loyalty_member", "action": "apply:Discount10", "resource": "Cart*", "enabled": true},
    {"id": "r2-member-free-ship", "effect": "ALLOW", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartStandard", "enabled": false},
    {"id": "r3-guest-large-free-ship", "effect": "ALLOW", "subject": "guest_over100", "action": "ship:FreeStandard", "resource": "CartStandard", "enabled": false},
    {"id": "r4-block-hazardous-free", "effect": "DENY", "subject": "*", "action": "ship:FreeStandard", "resource": "CartHazardous", "enabled": false},
    {"id": "r5-legacy-guest-discount", "effect": "ALLOW", "subject": "guest_over100", "action": "apply:Discount10", "resource": "Cart*", "enabled": true}
  ],
  "requests": [
    {"label": "会员购买标准购物车（10% 折扣）", "subject": "loyalty_member", "action": "apply:Discount10", "resource": "CartStandard", "expect": "ALLOW", "explain": "启用的会员规则 r1 授予 10% 会员折扣。"},
    {"label": "会员的标准购物车 >= $100（免运费）", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartStandard", "expect": "ALLOW", "explain": "启用 r2，让符合条件的会员订单获得标准配送免运费。"},
    {"label": "访客购买 >= $100 的标准购物车（免运费）", "subject": "guest_over100", "action": "ship:FreeStandard", "resource": "CartStandard", "expect": "ALLOW", "explain": "启用 r3，为符合条件的访客购物车提供标准配送免运费。"},
    {"label": "会员请求危险购物车免运费", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartHazardous", "expect": "DENY", "explain": "启用 r4，让显式 DENY 规则覆盖危险商品的配送优惠。"},
    {"label": "访客请求标准购物车的 10% 会员折扣", "subject": "guest_over100", "action": "apply:Discount10", "resource": "CartStandard", "expect": "DENY", "explain": "禁用配置错误的旧规则 r5，阻止访客获得会员折扣。"}
  ]
}
```

注意危险购物车的显式 `DENY` 规则如何在 `ALLOW` 规则匹配客户等级时仍阻止免运费。这与真实策略引擎如何在合并决策表中编码例外行相对应。

:::warning 不要合并副作用不同的规则
合并两列前，检查**每一条操作行**是否都相同，其中也包括日志、审计通知和错误消息。如果两列的主要返回值相同，但邮件提醒不同，合并会悄悄隐藏缺陷。
:::

:::exam-lens CTFL v4.0 FL-4.2.3 决策表考点
- `n` 个布尔条件的完整表大小为 **`2^n`**。先仔细核对计算，再扣除不可行列。
- 覆盖率分母要**排除不可行规则**；检查合并规则中的 `-` 时，要记住它可能代表两列合并，并据此确认测试用例与规则的对应关系。
- 区分**有限项**（`T`/`F`、`X`/空白）和**扩展项**（多值等价类、范围或命名结果）。
- 决策表擅长**发现需求中的空缺和矛盾**，因此既能用于静态评审，也能用于动态测试设计。
:::
