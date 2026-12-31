---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: zh-hans
title: "白盒测试：语句覆盖率、分支覆盖率和实际价值"
summary: "使用控制流图解释语句测试和分支测试，说明 100% 分支覆盖率为何能保证 100% 语句覆盖率而反向不成立，并权衡白盒测试的优势和盲点，练习用 Python 实现完整分支覆盖。"
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect: [branch coverage, statement, exit]
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect: [code coverage, branch coverage, coverage.py]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 税务故障前，账单仪表板的代码行全绿
某 SaaS 工程团队要求合并拉取请求前 CI 中的行覆盖率必须达到 100%。开发人员编写了一个辅助函数，将 `tax_rate = 0` 初始化，再检查 `if is_taxable:` 获取州税率（没有 `else` 分支），并除以 `net_amount`。一个单元测试传入 `is_taxable = True` 和 `net_amount = 100`，所有可执行行都运行了，语句覆盖率达到 100%。免税非营利组织提交订单时，未检查的隐式 `False` 分支却把未处理的舍入缺陷直接带入生产环境。
:::

## 语句测试和语句覆盖率（FL-4.3.1）

白盒测试技术也称基于结构的技术，它分析代码的**内部结构**，而不只依赖外部规格说明。CTFL v4.0 的基础知识重点包括两种代码测试技术：**语句测试**和**分支测试**。（安全关键和专业领域会增加 MC/DC 或神经网络覆盖等更严格准则，这些超出 Foundation Level 范围。）

在**语句测试**中，**覆盖项**是测试对象中的**可执行语句**（声明、注释和空行不属于可执行语句）。覆盖率衡量测试期间至少运行一次的语句占比：

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

测试套件达到 **100% 语句覆盖率**，表示每条可执行语句都至少运行过一次。如果某行包含无条件的语法或逻辑缺陷，执行到该行时总会抛错，那么运行它就会暴露缺陷。

### 100% 语句覆盖率仍会遗漏什么

100% 语句覆盖率有用，但不能保证代码没有缺陷，主要有两个原因：

1. **依赖数据的缺陷**：例如 `ratio = total / count`，测试中 `count = 4` 时该行正常运行，语句覆盖率达到 100%，却没有发现 `count = 0` 时会发生除零崩溃。
2. **未测试的判定结果**：`if` 语句没有 `else` 块时，只需一个令条件为 `True` 的测试，就可能执行函数中的每一行，然而**完全没测试条件为 `False` 时的行为**。

:::predict 看这个三行函数：`fee = 5`、`if amount < 50: fee = fee + 10`、`return fee`。如果一个测试用 `amount = 20` 调用函数，语句覆盖率是多少？
**语句覆盖率为 100%。** `amount = 20` 会执行每条可执行行。但隐式 `False` 路径（`amount >= 50`）完全没有执行，因此一半的条件判定逻辑未测试。
:::

## 分支测试和分支覆盖率（FL-4.3.2）

为了严格建模判定结果，白盒测试人员会把代码映射成**控制流图（CFG）**。节点表示语句基本块，有向边表示可能的控制转移。

**分支**是控制流图中两个节点之间的**控制转移**。分支包括两类：

- **无条件分支**：从一个语句块直接顺序流向下一个语句块，不涉及判定。
- **条件分支**：由判定结果控制的转移，例如：
  - `if ... then` 或 `if ... else` 的 `True` 和 `False` 结果
  - `switch`/`match` 块中的各个 `case` 分支（以及默认分支）
  - 循环的**进入或继续**与**退出**判定

在**分支测试**中，**覆盖项**是控制流图中的**分支**：

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

测试套件达到 **100% 分支覆盖率**时，每个无条件和条件控制转移都至少执行过一次。

### 为什么 100% 分支覆盖率能保证 100% 语句覆盖率

考试题经常测试这两项指标之间的数学**包含关系**：

> **100% 分支覆盖率保证 100% 语句覆盖率，但 100% 语句覆盖率并不能保证 100% 分支覆盖率。**

这可以直接从控制流结构推导。每条可达可执行语句都位于 CFG 的一个节点中，该节点至少通过一个分支到达。测试若遍历**每个分支**，必然会进入**每个节点**，从而执行**每条可达语句**。反向不成立：条件没有 `else` 语句体时，空分支中没有额外语句需要触发，语句覆盖率可以达到 100%，分支覆盖率却只有 50%。

### 语句覆盖率和分支覆盖率示例

看这个有两个独立 `if` 语句（没有 `else` 块）的折扣函数：

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

统计条件判定结果：
- 判定 **D1**（`amount >= 100`）：分支 `D1_T`（到 S3）和 `D1_F`（跳过 S3，直接到 S4）。
- 判定 **D2**（`is_member`）：分支 `D2_T`（到 S5）和 `D2_F`（跳过 S5，直接到 S6）。
- 条件分支总数：**4**（`D1_T`、`D1_F`、`D2_T`、`D2_F`）。

| 测试用例输入 | 已执行语句（共 6 条） | 语句覆盖率 | 已执行分支（共 4 个） | 分支覆盖率 |
|---|---|---|---|---|
| `TC1: (120, True)` | S1、S2、S3、S4、S5、S6 | **100%**（6/6） | `D1_T`、`D2_T` | **50%**（2/4） |
| `TC2: (80, False)` | S1、S2、S4、S6 | 66.7%（4/6） | `D1_F`、`D2_F` | **50%**（2/4） |
| **TC1 + TC2 合并** | S1 至 S6 | **100%**（6/6） | `D1_T`、`D1_F`、`D2_T`、`D2_F` | **100%**（4/4） |

矩阵清楚地证明了两点：
- **1 个测试用例**（`TC1`）足以实现 **100% 语句覆盖率**。
- 实现 **100% 分支覆盖率**至少需要 **2 个测试用例**（`TC1` 和 `TC2`）。
- 即使分支覆盖率达到 100%，某些**路径组合**（例如 `(120, False)` 和 `(80, True)`）仍未执行。因此，分支测试无法发现所有需要特定多分支序列才能触发的缺陷。

### 语句覆盖率与分支覆盖率摘要

| 维度 | 语句覆盖率 | 分支覆盖率 |
|---|---|---|
| **覆盖项** | 可执行语句 | 控制流转移（条件和无条件） |
| **隐式空 `else` 是否测试？** | 否 | 是 |
| **是否包含另一项？** | 否，较弱 | 是，100% 分支意味着 100% 语句 |
| **能否保证发现依赖数据的故障（如 `/ 0`）？** | 不能 | 不能 |
| **能否保证所有路径组合？** | 不能 | 不能 |
| **常见工具** | `coverage.py`、JaCoCo、Istanbul/c8 | `coverage.py --branch`、JaCoCo、Istanbul/c8 |

## 交互式 Python 实验：实现 100% 分支覆盖

下面的脚本会跟踪两个条件（`amount >= 100` 和 `is_member`）各自是否执行了 `True` 和 `False` 分支。目前 `cases` 只有一个测试用例，因此覆盖了 **4 个分支中的 2 个（50%）**。添加一个最精简的测试用例，使全部 **4 个分支（100%）**都执行。

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "用最少测试输入实现 100% 分支覆盖率",
  "prompt": "向 cases 列表添加一个测试用例，使 amount >= 100 和 is_member 都分别走过 True 和 False 分支，并打印：4 100",
  "trademark": "ISTQB 是 International Software Testing Qualifications Board 的注册商标。OpenCert Academy 独立运营，与 ISTQB 无关联，也未获其认可。",
  "hint": "保留 [120, True]，再向 cases 添加 [80, False]，使两个条件判定都执行 True 和 False 结果。",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "添加第二个测试用例到 cases 后，删除 TODO 注释。"
    }
  ],
  "tests": [
    {
      "name": "覆盖 4 个分支中的 4 个（100%）",
      "expectOutput": "4 100",
      "okMsg": "全部 4 个条件分支都已执行（分支覆盖率 100%）。",
      "failMsg": "预期输出 '4 100'。添加一个 amount < 100 且 is_member 为 False 的测试用例。"
    },
    {
      "name": "调用 hit_member 函数",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "调用 hit_member(c[1])，不要把 covered 硬编码为 4。"
    }
  ]
}
```

## 白盒测试的更广泛价值和局限（FL-4.3.3）

白盒测试有三项黑盒测试单独无法提供的工程优势：

1. **规格说明薄弱或过时时仍适用**：白盒技术检查实际实现，因此即使需求文档落后于代码，也能分析分支、循环和错误处理器。
2. **客观覆盖率度量**：只运行黑盒测试时，无法知道实际运行了多少源代码。覆盖率工具会指出未执行的代码行和分支，帮助测试人员发现盲区并设计有针对性的测试。
3. **可在静态演练时应用**：团队无需等待可执行构建。评审时可通过心智演练检查伪代码、设计流程图或尚未能编译的代码。

白盒测试有一个主要结构性盲点：**遗漏型缺陷**。如果需求规定“国际订单加收 5%”，开发人员却完全忘记编写对应的 `if` 语句，覆盖工具仍可能报告现有代码 100% 全绿。因此，白盒与黑盒技术应共同纳入测试策略。

:::warning 只追逐覆盖率而不做有效断言，会变成表演
如果测试执行了每个分支，却不检查返回值、异常或副作用，那么即使分支覆盖率达到 100%，缺陷检测率仍是 0%。测量代码覆盖率是为了发现**未测试区域**，不能用它替代有力断言和基于风险的黑盒检查。
:::

:::exam-lens CTFL v4.0 第 4.3 章重点检查
- **分支覆盖包含语句覆盖**：100% 分支 -> 100% 语句；100% 语句**不**保证 100% 分支。
- 记住**遗漏型缺陷**：白盒测试检查代码中**已有**的内容，因此难以发现完全**缺失的需求**。
- 记住**静态使用**：评审未就绪代码或伪代码时，可以通过心智演练应用白盒推理。
- CFG 最少用例题要谨慎追踪：`if` 块是**顺序执行**（通常可以用全 T 和全 F 两个用例组合）还是**嵌套执行**（需要计算每个不同分支）。
:::
