---
id: aif-l-4.1
exam: aif-c01
lang: zh-hans
title: "负责任的 AI：核心特征、工具、法律风险、数据集与偏见"
summary: "了解负责任 AI 的核心特征（偏见、公平性、包容性、稳健性、安全性、真实性）、Amazon Bedrock Guardrails 等辅助工具、可持续模型选择、生成式 AI 法律风险、数据集特征、偏差与方差以及如何监控偏见。"
---

## 场景

一家招聘平台使用机器学习对求职者进行排序，并使用生成式 AI 助手为未进入复试的候选人撰写反馈。一名记者向该公司发来分析报告：50 岁以上的求职者很少出现在靠前排名中，而且一名被拒候选人收到的反馈提到了“缺乏近期学位”，而她的申请材料中根本没有这项信息。首席风险官随即立案，要求 AI 负责人开展全面的负责任 AI 审查：问题出在哪里？存在哪些法律风险？平台需要哪些控制措施？

## 核心知识

### 负责任 AI 的特征

考试指南列出了以下需要掌握的特征：

- **偏见 (Bias)**：数据或模型输出中的系统性倾斜，导致部分人群或案例处于不利地位。
- **公平性 (Fairness)**：结果不会在缺乏正当且与工作相关的理由时，对特定群体（例如按年龄、性别或种族划分）造成不利影响。
- **包容性 (Inclusivity)**：系统适用于各类使用人群，涵盖不同语言、能力、口音和背景。
- **稳健性 (Robustness)**：当输入存在噪声、异常或轻微变动时，系统仍能正常工作并抵御操纵。
- **安全性 (Safety)**：系统避免产生有害输出和执行有害操作。
- **真实性 (Veracity)**：输出真实准确，系统不会凭空捏造事实。

常与上述特征并列的其他维度还包括可解释性、透明性、隐私与安全、治理以及可控性。

### 辅助工具

- **Amazon Bedrock Guardrails** 对提示词和响应应用可配置的安全防护措施：内容过滤器（仇恨、侮辱、色情、暴力、不当行为、提示词攻击）、拒绝主题、词汇过滤器、敏感信息过滤器（拦截或脱敏 PII）、上下文锚定检查（检测缺乏依据或不相关的回答）以及 Automated Reasoning checks。它可在模型调用期间应用，也可通过 ApplyGuardrail API 调用。
- **Amazon SageMaker Clarify** 用于检测数据和模型中的偏见，并通过特征归因解释预测结果。AWS 说明 Clarify 已不再向新客户开放，现有客户可继续使用。
- **Amazon Augmented AI (Amazon A2I)** 为低置信度或敏感预测添加人工审核环路。
- **Amazon Bedrock 评估** 可在模型评估中纳入毒性和稳健性等指标。

### 负责任的模型选择

选择模型同样是一项负责任的决策。需要考虑**环境影响与可持续性**：规模越大的模型在训练和运行时消耗的能源越多。如果较小的模型已能达到质量标准，它每次请求消耗的资源就更少。AWS Well-Architected Sustainability Pillar 提倡合理调整规模并高效使用托管服务。此外，还应考量提供商关于训练数据、安全测试和许可协议的文档。

### 生成式 AI 的法律风险

| 风险 | 示例 |
|---|---|
| 知识产权侵权索赔 | 生成的文本或图像与受版权保护的作品过于相似 |
| 带有偏见的模型输出 | 对受保护群体构成歧视的反馈或决策 |
| 客户信任流失 | 关于不公平或错误输出的公开报道 |
| 最终用户风险 | 用户采信错误建议并遭受损失 |
| 幻觉 (Hallucinations) | 关于真实人物或事实的虚假陈述，可能构成诽谤或误导 |

### 优质数据集的特征

- **包容性与多样性**：数据涵盖模型将面对的各类群体和场景。
- **经过筛选的数据源**：来源明确、可信，并有记录在案的采集流程。
- **均衡的数据集**：没有任何群体或类别过于稀少导致模型学习不足，也不会过于占优导致结果倾斜。
- **代表真实世界**：而非仅仅复制本身带有偏见的历史决策。

### 偏差与方差

- **高偏差 (High bias)**（统计学含义）指模型过于简单而欠拟合：对所有群体都不够准确，对模型从未学习过的少数群体模式往往表现更差。
- **高方差 (High variance)** 指模型对训练数据过于敏感而过拟合：在训练数据上表现良好，但在新数据上表现不佳。
- 两者都可能**对不同人口群体产生不同影响**。主要基于某一群体训练的模型在整体上可能表现准确，但对其他群体却不准确。

### 检测与监控偏见、可信度与真实性

- **分析标签质量**：检查标签是否隐含了过去的人为偏见（例如历史招聘决策）。
- **人工审计**：由专家按计划抽查决策与输出样本。
- **亚组分析 (Subgroup analysis)**：按不同群体分别计算指标（入选率、精确率、召回率）并进行比较。
- **生产环境监控**：持续追踪这些亚组指标随时间推移发生的漂移。

## 实践运作方式

AI 负责人的审查产出了以下发现与整改措施。

```text
Responsible AI review: incident RISK-219

Finding 1: ranking model
  Subgroup analysis (last 6 months, 48,000 applicants)
  Age group   Applicants  Shortlisted  Selection rate
  Under 30     14,200      2,130        15.0%
  30 to 49     25,600      3,580        14.0%
  50 and over   8,200        490         6.0%
  Ratio 50+ vs highest group: 6.0 / 15.0 = 0.40 (far below parity)
  Root cause: labels = past recruiter shortlists; feature "years since graduation"
  Action: remove age-proxy features, retrain on job-relevant labels,
          recompute subgroup metrics before release, quarterly human audit

Finding 2: feedback assistant
  Hallucinated "lack of recent degree" (not in application)
  Action: ground feedback only in the scored criteria passed to the prompt
          Bedrock Guardrails: contextual grounding check on responses,
          denied topic "age, gender, ethnicity, health",
          sensitive information filter masks personal data in logs
          A2I human review for all feedback during 60-day remediation

Finding 3: legal exposure
  Possible discrimination claim, loss of client trust
  Action: legal review, notify affected clients, publish fairness statement
```

### 为何代理特征至关重要

模型从未见过“年龄”这一列，但通过与年龄高度相关的“毕业年限”特征学会了推断年龄。仅仅删除受保护属性是不够的，还必须识别并测试代理特征。正是亚组分析揭示了这一问题。

### 验证修复效果

重新训练后，团队在发布前对留出测试集重新运行了亚组分析。发布准入标准要求各年龄组的入选率处于约定范围内，且各组精确率相近，从而避免修复方案仅仅是随机扩大入围人数。

## 常见误区

- **删除受保护属性后便止步于此。** 邮政编码或毕业年份等代理特征可能携带同样的偏见。
- **未经核查就将历史人工决策用作标签。** 模型会学会并延续原有的偏见。
- **只衡量整体准确率。** 应按亚组分别计算指标。
- **仅依靠提示词保障安全。** 应结合 Guardrails 过滤器和锚定检查，并对高影响输出引入人工审核。
- **忽视模型规模与能耗。** 只要较小模型能满足需求，它就是更负责任的选择。

## 考试重点

- 定义偏见、公平性、包容性、稳健性、安全性和真实性。
- 识别 Amazon Bedrock Guardrails、SageMaker Clarify 和 A2I 等工具及其各自作用。
- 识别生成式 AI 的法律风险：知识产权索赔、偏见输出、信任流失、最终用户风险和幻觉。
- 描述优质数据集的特征以及偏差和方差对不同群体的影响。
- 描述检测与监控偏见的方法：标签质量分析、人工审计和亚组分析。

## 总结

- 负责任的 AI 涵盖公平性、包容性、稳健性、安全性、真实性等多个维度。
- Bedrock Guardrails 可过滤有害内容、拒绝主题和 PII，并执行上下文锚定检查。
- 数据集应当具备多样性、经过筛选、分布均衡且具有代表性。
- 偏差和方差误差可能对特定群体造成更严重的影响，亚组分析能够将其揭示出来。
- 法律风险包括知识产权索赔、歧视以及幻觉造成的损害，人工审核有助于加以限制。
