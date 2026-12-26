---
id: aif-l-3.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.3
lang: zh-hans
title: 训练和微调基础模型及数据准备
summary: 了解预训练、微调、持续预训练、蒸馏与强化微调，常见微调方法（指令调优、领域适配、迁移学习），以及如何筛选、治理、确定规模和标注数据，包括 RLHF。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - fine-tuning
  - reinforcement fine-tuning
  - distillation
  - labeled
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Model distillation (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-training.html
  title: Train a model with Amazon SageMaker AI
  checked: 2026-11-24
  expect:
  - training
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - instruction tuning
  - transfer learning
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家律师事务所使用通用基础模型起草客户信函初稿。合伙人认可生成速度，但对结果不满意：信函不符合律所的结构规范，向英国客户使用了美式拼写，还遗漏了律所的标准免责声明。在提示词中加入冗长示例虽有帮助，但会导致每次调用变慢且成本增加。知识管理负责人提议自定义模型，并要求 IT 团队制定方案：“我们需要哪种训练方式？必须准备哪些数据？鉴于数据属于客户往来信函，需要遵循哪些治理要求？”
:::

## 核心知识

### 训练基础模型的关键要素

- **预训练 (Pre-training)**：在规模庞大、覆盖广泛且大多未标注的数据集（网页文本、书籍、代码）上从头训练模型，使其掌握通用语言能力。这需要海量算力，通常由模型提供商完成，而非大多数客户。
- **微调 (Fine-tuning)**：基于预训练模型，使用规模较小、面向特定任务且通常**已标注**的提示词与响应数据对进一步训练。模型权重会随之更新，从而在该任务上表现更佳。
- **持续预训练 (Continued pre-training)**（又称连续预训练）：使用大量**未标注**的领域文本（例如法律判决书或医学文献）进一步训练预训练模型，使其掌握该领域的专业词汇与知识。
- **蒸馏 (Distillation)**：将大型**教师 (teacher)** 模型的知识迁移到较小的**学生 (student)** 模型。Amazon Bedrock 会使用教师模型针对您的提示词生成响应，再基于这些响应微调学生模型，从而为该用例提供更快、成本更低的模型。

Amazon Bedrock 目前列出的自定义方法包括监督微调、强化微调和蒸馏。强化微调根据您定义的奖励函数返回的分数进行学习，而不是依赖固定的标注答案。

### 微调方法

| 方法 | 核心思路 | 示例 |
|---|---|---|
| 指令调优 (Instruction tuning) | 使用大量指令与理想响应示例进行训练，使模型按固定方式遵循指令 | “起草一封确认信”对应符合律所风格的信函 |
| 领域适配 (Domain adaptation) | 使模型适应特定行业的语言和惯例 | 法律术语、英式拼写、引注格式 |
| 迁移学习 (Transfer learning) | 将模型在一个任务上学到的知识作为另一个任务的起点 | 从通用模型出发，适配为信函起草模型 |
| 持续预训练 (Continued pre-training) | 输入未标注的领域文本以深化领域知识 | 数千份匿名化处理的历史判决书 |

微调本身就是迁移学习的一种形式：通用知识得以迁移，新数据则用于塑造特定行为。

### 为微调准备数据

考试指南列出了以下关键方面：

- **数据筛选 (Data curation)**：挑选高质量、相关性强的示例，删除重复项、错误内容、过时模板以及任何不希望模型模仿的内容。质量重于数量。
- **数据治理 (Governance)**：确认拥有数据使用权，移除或脱敏个人及机密信息，记录数据来源，控制访问权限，并遵守保留策略。
- **数据规模 (Size)**：提供足够数量的示例以覆盖任务的多样性。微调的常见起步范围是几百到几千组优质数据对；持续预训练则需要多得多的文本。请查阅模型文档中规定的限制。
- **数据标注 (Labeling)**：对于监督微调，每条示例都需要一个正确的响应，由领域专家编写或审批。可以使用 SageMaker Ground Truth 等工具管理标注工作。
- **代表性 (Representativeness)**：数据应反映真实请求，覆盖所有信函类型、客户类型和边界情况。如果 90% 的示例都属于同一种信函类型，模型在其他类型上的表现就会较弱。
- **数据集划分 (Splits)**：将验证集和测试集与训练数据分开保存。

### 基于人类反馈的强化学习 (RLHF)

**RLHF** 用于使模型与人类偏好对齐。评估人员对同一提示词的多个模型响应进行比较或排序，这些排序用于训练奖励模型，随后优化基础模型，使其生成在奖励模型中得分更高的响应。模型提供商使用 RLHF 提升模型的实用性和安全性。对客户而言，同样的思路体现在收集人类偏好数据，或采用基于奖励的强化微调。

### 成本与工作量比较

| 方法 | 所需数据 | 相对成本 |
|---|---|---|
| 带示例的提示词工程 | 少量示例 | 最低，但每次调用都会增加 token 消耗 |
| 微调 | 数百至数千组已标注数据对 | 中等：按处理的 token 计费训练成本，另加模型存储与托管费用 |
| 蒸馏 | 提示词（由教师模型编写响应） | 训练成本中等，随后推理成本更低 |
| 持续预训练 | 大规模未标注领域语料库 | 高 |
| 预训练 | 超大规模通用语料库 | 最高 |

Amazon Bedrock 按训练处理的 token 数量（训练数据 token 数乘以训练轮次 epochs）收取模型训练费用，并按月收取自定义模型存储费用。

## 实践运作方式

IT 团队编写了如下自定义方案。

```text
函件起草模型：定制计划（KM-77）

目标        采用律所结构、英式拼写和标准免责声明的函件
方法        基于 Bedrock 基础模型进行监督微调（指令微调）
不选用      继续预训练：问题在于风格和格式，而非领域知识
            RAG：免责声明和结构属于行为模式；RAG 留待后续检索案件事实

数据
  来源        12,000 封已寄出的函件（2022-2026），由 DMS 导出
  筛选        仅保留合伙人批准的函件 -> 3,100
              删除重复项和已废弃模板 -> 2,400
  治理        使用脚本遮盖客户姓名、地址和案件编号，并进行人工检查
              法律部门批准将往来函件用于训练
              训练存储桶使用 KMS 加密；仅限 3 名指定工程师访问
  格式        JSONL，每行一条记录：{"prompt": "...", "completion": "..."}
  标签        prompt = 助理撰写的指令；completion = 已批准的函件
  平衡        8 种函件类型，每种 250 到 350 个示例
  划分        2,000 条训练 / 200 条验证 / 200 条测试（测试集保持未触碰）

评估        合伙人评阅 100 封测试函件：结构、拼写、免责声明和准确性
部署        自定义模型；推理容量遵循 Bedrock 自定义模型规则
```

### 单条训练记录示例

```text
{"prompt": "Draft a letter to the client confirming receipt of the signed lease and
 explaining the next step (registration). Client is a UK individual.",
 "completion": "Dear [CLIENT NAME],\n\nThank you for returning the signed lease, which
 we received on [DATE]. ... This letter does not constitute advice on matters outside
 the scope of our engagement.\n\nYours sincerely,\n[FEE EARNER]"}
```

### 合伙人的评估结果

微调后，100 封测试信函中有 91 封符合律所结构并包含正确的免责声明，而使用简短提示词的基础模型仅有 54 封达标。由于不再需要在每次调用中附带冗长示例来约束风格，提示词大幅缩短，从而降低了每封信函的输入 token 消耗。

:::predict 律师事务所团队是否应微调模型，让它记住当前的提交期限？
证据：拟用示例用于教授信函结构和限定说明的放置方式，而事务所还要处理不断变化的案件详情和法律期限。将会变化的事实保存在获准的检索来源或经审核的案件背景中，只用微调来强化稳定的回复行为，例如结构和语气。训练前，应确认每个示例都已获准使用、对所教行为仍然有效、标注正确，并能代表各类信函。另留出独立示例用于评估。训练后，使用相同提示词和审核标准，将微调后的模型与基础模型进行比较。训练示例上的高分不能说明模型能正确处理新案件。发送信函前，法律工作人员仍须负责审核实质性主张。
:::

:::warning 常见误区
- **试图通过微调添加会变化的事实。** 法律条文和案件细节会不断更新；请使用 RAG 处理事实，用微调塑造行为。
- **使用未经审核的数据进行训练。** 模型会复制其中的错误和旧模板，务必先筛选数据。
- **跳过治理环节。** 训练集中的客户或个人数据必须具备合法依据，并实施脱敏和访问控制。
- **示例分布不均衡。** 如果训练数据主要集中在一种信函类型上，模型在其他类型上的效果就会很差。
- **混淆持续预训练与微调。** 持续预训练使用未标注的领域文本，而微调使用已标注的提示词与响应数据对。
:::

:::exam-lens 考试重点
- 区分预训练、微调、持续预训练和蒸馏。
- 描述指令调优、领域适配和迁移学习。
- 说明数据准备要点：筛选、治理、规模、标注和代表性。
- 描述 RLHF 及其如何使模型与人类偏好对齐。
:::

## 总结

- 预训练构建通用能力；微调通过已标注示例调整模型行为。
- 持续预训练利用未标注文本补充领域知识；蒸馏使小模型模拟大模型的表现。
- 优质的微调数据应当经过筛选、治理、标注，且分布均衡、具有代表性。
- RLHF 利用人类排序训练奖励信号，从而引导模型行为。
- 训练按处理的 token 计费，自定义模型还会产生存储和托管成本。
