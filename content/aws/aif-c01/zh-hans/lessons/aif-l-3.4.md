---
id: aif-l-3.4
exam: aif-c01
lang: zh-hans
title: "评估基础模型：人工审核、基准测试、Bedrock 评估与指标"
summary: "了解如何使用人工介入审核、基准数据集和 Amazon Bedrock 评估来评估基础模型输出，以及 ROUGE、BLEU、BERTScore 和 LLM-as-a-judge 各自衡量的内容。"
---

## 场景

一家媒体公司希望使用基础模型为每篇新闻报道撰写简短摘要，并将其翻译成德语和法语。总编辑坚持必须看到依据才批准上线：“在发布任何内容之前，请向我证明摘要准确且符合我们的语气，并且翻译质量过关。”机器学习工程师有三个候选模型和两周时间。她需要制定一套能够赢得管理层信任的评估方案，并且每次模型或提示词变更时，团队都能重新运行该评估。

## 核心知识

### 评估方法

| 方法 | 简介 | 优势 | 局限性 |
|---|---|---|---|
| 人工介入评估 (Human-in-the-loop) | 由人员依据标准对输出进行评分或比较 | 能判断细微差别、语气和事实准确性 | 速度慢、成本高、不同评审员之间可能存在差异 |
| 基准数据集 (Benchmark datasets) | 带有已知答案或参考输出的标准公开数据集 | 便于跨模型对比，可重复执行 | 可能不契合您的业务领域；模型可能在训练时见过这些数据 |
| 自有测试数据集 | 来自您真实用例的提示词及参考答案 | 相关性最高 | 构建和维护需要投入精力 |
| 自动指标 | 算法将输出与参考文本进行比对评分 | 快速、低成本、可重复 | 难以捕捉语义和语气 |
| LLM-as-a-judge | 由第二个模型按标准对输出评分并给出解释 | 具备自动化扩展能力，接近人工判断 | 评判模型自身存在偏差，需人工抽检校验 |

优秀的评估方案会将多种方法结合起来：在数百条样本上运行自动指标和 LLM 评判模型，并对抽样结果进行人工审核。

### Amazon Bedrock 评估

Amazon Bedrock 评估可以评估模型和知识库，如果您提供响应数据，也可以评估 Bedrock 之外的模型和 RAG 来源：

- **编程式（自动）模型评估作业**：使用内置数据集或您自己的提示词数据集，对模型在特定任务上的表现进行评分。
- **基于人工的评估作业**：由工作团队（您自己的员工或领域专家）根据您定义的指标对响应进行评分。
- **评判模型评估 (Judge-model evaluations)**：使用第二个 LLM 对每条响应评分并提供解释。
- **RAG 评估**：衡量知识库是否检索到相关信息，以及生成的答案是否正确、有用。

评估结果以包含各项指标分数的报告形式输出，便于并排比较不同模型。对于生产环境中单个预测结果的人工审核，Amazon Augmented AI (Amazon A2I) 可提供人工审核工作流。

### 生成文本的评估指标

| 指标 | 衡量内容 | 典型任务 |
|---|---|---|
| ROUGE (Recall-Oriented Understudy for Gisting Evaluation) | 生成文本与参考文本之间的词或词序列重叠度，侧重召回率 | 摘要生成 |
| BLEU (Bilingual Evaluation Understudy) | 与参考译文之间的词序列重叠度，侧重精确率 | 机器翻译 |
| BERTScore | 使用嵌入向量衡量生成文本与参考文本之间的语义相似度，因此同义改写也能获得高分 | 摘要、问答、翻译 |
| LLM-as-a-judge | 由模型对正确性、完整性、实用性、有害性等维度进行评分 | 开放式问答、对话 |

其他常见指标还包括分类或问答任务的准确率、稳健性（提示词略有变动时输出是否保持正确）以及毒性。

ROUGE 和 BLEU 侧重字面词匹配。换一种措辞表达相同意思的摘要可能会得分偏低。BERTScore 和 LLM 评判模型更擅长理解语义，但仍需结合人工判断进行校验。

### 构建优质的测试集

评估质量很大程度上取决于测试集，而非仅仅取决于指标。实用的测试集应来源于真实请求而非凭空编造，并覆盖简单案例、困难案例和边界案例：超长文章、包含大量数字的报道、敏感主题以及每种目标语言的内容。每条样本都需要一份由专家撰写或审批的参考答案，以便自动指标和评判模型有据可依。请将测试集与提示词示例或微调数据完全隔离，否则得分反映的是记忆而非泛化能力。像管理代码一样对测试集进行版本控制，当生产环境暴露出未覆盖的故障时及时补充新样本。

### 设计人工评估

人工评分的一致性取决于指导说明的清晰程度。请为评审员提供简明评分细则和明确量表（例如“准确性：1 = 包含虚假陈述，5 = 完全准确”），并附上若干已评分示例。对抽样样本安排至少两名评审员独立评分，并检查他们的一致率。向评审员隐藏每条输出由哪个模型生成，以免先入为主。Amazon Bedrock 人工评估作业支持您为工作团队自定义指标和评分方式。

## 实践运作方式

机器学习工程师制定了如下评估方案。

```text
Article summary and translation evaluation (EVAL-31)

Test set     400 recent articles with editor-written summaries (reference)
             150 of those summaries with professional DE and FR translations
Candidates   Model A (large), Model B (medium), Model C (small)
Prompt       same template, temperature 0.2, max 60 words

Automatic    Bedrock programmatic evaluation job: summarization on the custom dataset
             ROUGE-L and BERTScore vs editor summaries
             BLEU for DE and FR vs professional translations
LLM judge    Bedrock judge-model job: correctness (no facts absent from article),
             completeness, house style; score 1 to 5 with explanation
Human        Bedrock human evaluation job: 3 editors rate 60 summaries per model
             (accuracy, tone, would publish yes/no)
Pass bar     zero factual errors in human sample; judge correctness >= 4.5;
             would-publish >= 90%
```

### 评估结果

```text
Model  ROUGE-L  BERTScore  BLEU-DE  BLEU-FR  Judge correctness  Editors: publish
A      0.41     0.90       0.38     0.42     4.7                94%
B      0.39     0.89       0.36     0.41     4.6                92%
C      0.33     0.85       0.27     0.31     4.0                71%
```

模型 C 未达到通过标准。模型 A 和模型 B 在各项指标上非常接近，而模型 B 成本更低、速度更快，因此团队选定了模型 B。一条编辑批注说明了人工审核的价值：模型 A 有一次使用了编辑认为过于耸人听闻的措辞，而没有任何自动指标发现这一问题。

### 重新运行评估

测试集、提示词和作业配置均已保存。每当团队调整提示词或出现新版本模型时，都会重新运行相同作业并与该基线对比，确认无退化后再切换。

## 常见误区

- **仅依赖公开基准测试。** 它们只能反映通用能力，不能代表模型在您业务内容和风格上的表现。
- **将 ROUGE 或 BLEU 视为绝对标准。** 它们只统计词重叠，既可能低估正确的改写，也可能漏掉事实错误。
- **跳过人工审核。** 语气、敏感性和细微的事实错误必须由人工把关，至少要抽样审核。
- **盲目信任 LLM 评判模型。** 在依赖其结果前，务必用人工评分校验其准确性。
- **只评估一次。** 每当模型、提示词或数据变更时，都应重新运行评估。

## 考试重点

- 根据场景在人工评估、基准数据集、自动指标和 LLM-as-a-judge 之间做出选择。
- 描述 Amazon Bedrock 评估提供的作业类型：编程式、基于人工、评判模型和 RAG 评估。
- 准确对应指标与任务：ROUGE 对应摘要，BLEU 对应翻译，BERTScore 对应语义相似度。
- 解释基于词重叠指标的局限性。

## 总结

- 结合自动指标、LLM 评判模型和人工审核，才能构建可信的评估体系。
- Bedrock 评估支持运行编程式、人工、评判模型和 RAG 评估作业并生成分数报告。
- ROUGE 衡量摘要的词重叠，BLEU 衡量翻译，BERTScore 衡量语义相似度。
- LLM-as-a-judge 可扩展类人工评分，但需要人工抽检校验。
- 保留测试集并在每次变更时重新运行评估。
