---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: zh-hans
title: "AWS 上的人工智能与机器学习服务"
summary: "面向文档、文本、图像、语音和对话的开箱即用 AI 服务，用于构建自定义模型的 Amazon SageMaker AI，以及面向生成式 AI 的 Amazon Bedrock 与 Amazon Q。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保险理赔 AI 自动化战略
一家保险公司每天人工处理 5,000 份扫描版 PDF 理赔单，希望提供非工作时间电话报案、按情绪倾向分拣客户投诉、为理赔员生成卷宗摘要，并安排两名数据科学家构建自研反欺诈模型。在**现成 AWS AI API**、**生成式 AI（Bedrock / Q）**与 **Amazon SageMaker AI** 之间选对层级，可避免在现成 API 已能解决问题时重复建设自定义 ML 基础设施。
:::

## AWS 上人工智能与机器学习的三个层级

| AI 层级 | 使用人群 | 基础设施与 ML 技能要求 | AWS 服务 |
|---|---|---|---|
| **1. 现成 AI 服务** | 调用托管 API 的应用开发者 | **零 ML 经验**；按 API 调用付费 | **Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate、Kendra** |
| **2. 生成式 AI 服务** | 开发者、IT 管理员与业务用户 | 提示词设计、RAG、API 集成（无需管理 GPU 集群） | **Amazon Bedrock**（基础模型 API）、**Amazon Q**（开发与业务 AI 助手） |
| **3. 自定义 ML 平台** | 数据科学家与 ML 工程师 | 用自有数据集构建、训练、调优与部署自定义模型 | **Amazon SageMaker AI** |

## CLF-C02 AI 服务速配表

| 业务需求 | 准确 AWS 服务 | 一句话区分点 |
|---|---|---|
| 从扫描 PDF 提取印刷/手写文本、**表单与表格** | **Amazon Textract** | 超越基础 OCR，返回结构化键值对表单字段 |
| 分析文本中的**情感倾向**、关键词、实体或语言 | **Amazon Comprehend** | 自然语言处理（NLP），用于语义理解与投诉分拣 |
| 分析**图像与视频**（物体、场景、人脸、不安全内容） | **Amazon Rekognition** | 计算机视觉核验（如核验车损照片） |
| 构建**对话机器人**（语音与文本） | **Amazon Lex** | 与 Alexa 同源对话引擎，可集成 Amazon Connect |
| 将**文本转换为逼真语音** | **Amazon Polly** | 通过电话线路朗读理赔状态 |
| 将**录音语音转换为文本** | **Amazon Transcribe** | 将呼叫中心音频转成可搜索文本 |
| 跨语言翻译文本 | **Amazon Translate** | 快速神经机器翻译 |
| 自然语言**企业文档搜索** | **Amazon Kendra** | 针对内部保单知识库的智能搜索 |
| 通过单一 API 使用**基础模型**构建生成式 AI 应用 | **Amazon Bedrock** | 无服务器调用 Amazon 与第三方基础模型、RAG 知识库及代理 |
| 面向代码或企业知识的现成**生成式 AI 助手** | **Amazon Q** | **Q Developer**（代码与 AWS 排障）与 **Q Business**（受访问控制的企业问答） |
| 构建、训练、调优并部署**自定义 ML 模型** | **Amazon SageMaker AI** | 托管笔记本、训练作业、调优与推理端点（如自定义欺诈评分） |

## 在负责任 AI 监督下自动化理赔录入

```bash
# 从训练存储桶中的一份合成单页理赔单提取表单与表格。
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

请确认输出报告为单页并包含预期表单与表格对应的 Textract 块类型。在真实 AWS 上运行会产生费用；多页文档请使用异步工作流。缺失或低置信度字段应转交人工处理，提取结果仅作为草稿数据。对于 **SageMaker AI** 构建的自定义欺诈模型，必须由人工理赔员复核风险标记后再作出最终决定。

:::predict 先预测再查看：客服架构师需要（1）把录音电话转成文字记录，（2）识别哪些客户邮件表达愤怒情绪，以及（3）在不管理 GPU 的前提下使用基础模型构建摘要助手。请写出这三项准确的 AWS 服务名。
**1. Amazon Transcribe**（语音转文本）、**2. Amazon Comprehend**（情感/NLP 分析）和 **3. Amazon Bedrock**（用于摘要和生成式 AI 应用的无服务器基础模型 API）。
:::

:::warning AI/ML 考试常见混淆
- **已有现成 AI API 却选 SageMaker AI**：当 **Textract** 或 **Translate** 开箱即用时，切勿从头训练 OCR 或翻译模型。
- **混淆 Lex、Polly 与 Transcribe**：**Lex** = 对话机器人；**Polly** = 文本转语音（说）；**Transcribe** = 语音转文本（听）。
- **混淆 Textract 与 Comprehend**：**Textract** 从文档提取文字/表单/表格；**Comprehend** 从文本提取*语义与情感*。
- **误以为 Bedrock 从零训练基础模型**：Bedrock 通过 API 提供预训练**基础模型**供定制或接入企业数据。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.7 AI/ML）检查点
- 秒配全部现成 API：**Textract**（文档/表单）、**Comprehend**（NLP/情感）、**Rekognition**（图像/视频）、**Lex**（聊天机器人）、**Polly**（文本转语音）、**Transcribe**（语音转文本）、**Translate**（翻译）、**Kendra**（智能企业搜索）。
- 区分 **Amazon Bedrock**（**基础模型**无服务器 API）、**Amazon Q**（开发与业务 AI 助手）和 **Amazon SageMaker AI**（构建/训练/部署自定义 ML 模型）。
:::


## 选型前先审查 AI 请求与平台名称差异

理赔助手需要基于现有基础模型结合企业已批准文档进行总结与建议，因此优先评估 **Amazon Bedrock**。但“托管”并不意味着输出始终正确或可跳过隐私审查。另一方面，基于自有历史数据预测欺诈属于定制 ML 建模，适合评估 **Amazon SageMaker AI**。

AWS 同时拥有更广泛的 **Amazon SageMaker** 平台（涵盖数据、分析与 AI 能力）。考试中的服务名 **Amazon SageMaker AI** 专指模型构建与部署服务，切勿将两者与 Bedrock 混为可互换的同义词。无论是试点生成式助手还是验证欺诈模型，都必须制定不含个人身份数据的验收样本，核查来源引用、误报率差异并保留人工最终审批权。

:::warning 托管 AI 仍需要决策负责人
Amazon Bedrock 与 Amazon SageMaker AI 可减少基础设施运维工作，但均不能替代企业对数据权利、访问控制、准确性、偏见、隐私与重大业务决策的审查。在责任人核实之前，请始终将生成文本视为辅助输出。
:::

:::exam-lens clf-3.7 目标的服务选型
现成 API 已覆盖时选择 Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate、Kendra；构建基于基础模型的生成式 AI 应用选择 Amazon Bedrock；构建/训练/调优/部署自定义模型选择 Amazon SageMaker AI。请牢记 SageMaker 是更广泛的平台，SageMaker AI 是指定的 AI 服务。
:::
