---
id: aif-l-4.2
exam: aif-c01
lang: zh-hans
title: "透明与可解释模型：工具、权衡与以人为本的设计"
summary: "了解透明模型与不透明模型的区别、用于记录和解释模型的工具（SageMaker Model Cards、Bedrock 评估、Clarify、开源模型与许可协议）、可解释性与性能之间的权衡，以及可解释 AI 的以人为本设计。"
---

## 场景

一家消费信贷机构在线拒绝了一笔贷款申请。客户向监管机构投诉称“电脑直接拒贷，却没人能告诉我原因”。监管机构要求该机构说明信用模型如何做出决策、使用了哪些训练数据、如何测试以及向客户告知了哪些信息。该机构的模型风险团队发现，模型文档竟然是两年前的一份幻灯片，而发给客户的信函只写着“您的申请不符合我们的标准”。模型风险负责人必须同时补齐合规证据并改善客户体验。

## 核心知识

### 透明、可解释与不透明

- **透明 (transparent)** 模型是指其内部机制可以被审查和理解的模型：您可以看清输入如何推导出输出。浅层决策树或仅含少量特征的线性模型就是透明的，每个权重或规则都可以直接读取。
- **可解释 (explainable)** 模型是指即使模型本身很复杂，您也能为特定输出给出有意义的理由。解释工具会估算哪些输入对某次决策影响最大。
- **不透明 (opaque)**（黑盒）模型，例如深度神经网络或大型基础模型，拥有数百万乃至数十亿参数，没有人能够直接读取其推理过程。

透明性还涵盖**全流程**：使用了哪些数据、由谁构建模型、如何进行测试、模型存在哪些局限以及由谁审批。

### 为何至关重要

- **监管要求**：信贷、保险、招聘和医疗决策通常要求提供当事人能够理解的理由。
- **信任建立**：客户和员工更容易接受自己能够理解的决策。
- **故障排查**：解释结果能揭示模型是否依赖了错误或不公平的特征。
- **问责机制**：文档完备的模型具备明确的负责人和审批记录。

### 透明性与可解释性工具

| 工具 | 提供的能力 |
|---|---|
| Amazon SageMaker Model Cards | 集中记录模型信息的单一位置：预期用途、风险评级、训练详情、评估结果、负责人、审批记录 |
| Amazon SageMaker Clarify | 基于 SHAP (Shapley values) 为整体模型和单个预测提供特征归因，以及部分依赖图（不再向新客户开放） |
| Amazon Bedrock 评估 | 为基础模型和知识库提供可记录、可重复的评估结果 |
| 开源模型 (Open source models) | 公开权重与架构，便于审查和测试 |
| 开放数据与文档 | 公开训练数据来源的相关信息 |
| 许可协议 (Licensing) | 明确规定模型及其输出的使用条款 |

**SHAP** 基于合作博弈论中的 Shapley 值。它为某次特定预测中的每个特征分配重要性数值，例如“债务收入比对此次评分的拉低作用最大”。

### 关键权衡

- **可解释性与性能**：更简单、透明的模型更容易解释，但在复杂数据上准确率可能略低。复杂模型得分可能更高，但更难解释。应同时衡量两者：如果透明模型的表现与复杂模型相差在可接受范围内，在受监管决策中透明模型可能是更好的选择。
- **安全性与透明性**：公开模型护栏或训练数据的每一个细节，可能会帮助攻击者绕过防护或泄露隐私数据。部分透明性信息应提供给审计人员，而非面向公众公开。
- **解释只是近似值**：特征归因描述的是模型的行为，而非因果关系的证明。

### 可解释 AI 的以人为本设计

- **AI 决策透明性**：用通俗易懂的语言告知用户其中涉及 AI、做出了什么决策以及主要原因。
- **可操作的解释**：说明改变哪些因素会影响结果（“降低信用卡余额有助于改善您的评估结果”），而不是罗列模型内部参数。
- **用户反馈机制**：允许用户质疑、更正或申诉决策，并将反馈转交人工处理，同时回流用于模型改进。
- **面向不同受众提供适当详略程度**：客户需要简明易懂的理由，审计人员则需要完整文档和测试结果。
- **人工监督**：对于高影响决策，应确保人工能够审核并推翻模型结论。

## 实践运作方式

模型风险团队重新构建了合规证据包和客户通知函。

```text
Credit model: transparency pack (regulator request REG-88)

SageMaker Model Card: credit-score-v7
  Intended use       Unsecured personal loans up to 25,000; not for mortgages
  Risk rating        High
  Training data      2019-2025 applications, 1.2 M rows; sources and exclusions listed
  Features           24 (no protected attributes; proxy review attached)
  Algorithm          Gradient-boosted trees
  Evaluation         AUC 0.81 on 2025 hold-out; subgroup results by age and gender
  Explainability     SHAP attributions computed per decision and stored 7 years
  Owner / approver   Credit risk modelling / Model risk committee, 2026-03-14
  Limitations        Thin credit files score less reliably; such cases go to manual review

Comparison kept on file
  Logistic regression (transparent): AUC 0.78
  Boosted trees + SHAP (chosen):     AUC 0.81
  Rationale: gain judged material; explainability met through per-decision SHAP
```

### 新版客户通知函

```text
We were not able to approve your loan application on 12 November.
The main reasons were:
  1. Your current credit card balances are high compared with your income.
  2. You have had two missed payments in the last 12 months.
What could help: reducing card balances or a longer record of on-time payments.
You can ask a member of our team to review this decision: reply to this letter
or call us. A person, not the computer, will review your case.
```

上述理由源自该笔申请排名靠前的 SHAP 归因结果，并转译为通俗语言。申诉渠道构成了用户反馈机制：每条申诉都会被记录并由人工复核，复核结果也会纳入季度模型审查。

### 提交给监管机构的材料

包括模型卡、评估与亚组分析结果、附带特征归因的决策样本、通知函模板以及申诉统计数据。每一项材料都对应回答了监管机构提出的一个问题。

## 常见误区

- **误以为可解释就等于透明。** 复杂模型可以为单次决策提供解释，但整体上并不透明。
- **只选准确率最高的模型而忽视可解释性。** 在受监管决策中，微小的准确率提升可能不足以支撑使用不透明模型。
- **解释充满专业术语。** 客户需要通俗易懂且可操作的理由。
- **缺少反馈路径。** 用户必须拥有质疑和申诉决策的渠道。
- **文档从未更新。** 每次版本迭代都应同步更新模型卡。

## 考试重点

- 区分透明模型、可解释模型和不透明模型。
- 识别相关工具：SageMaker Model Cards、Bedrock 评估、Clarify、开源模型、数据文档和许可协议。
- 解释可解释性与性能之间、安全性与透明性之间的权衡。
- 描述以人为本的设计原则：决策透明性与用户反馈机制。

## 总结

- 透明模型可直接读取规则；可解释模型能为每次输出提供理由。
- Model Cards 在一处集中记录模型用途、数据、评估结果、负责人与局限性。
- SHAP 特征归因用于说明哪些输入驱动了某次预测。
- 需在可解释性与性能之间、透明性与安全性之间做好权衡。
- 告知用户何时由 AI 做出决策，给出通俗理由，并提供申诉途径。
