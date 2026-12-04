---
id: clf-l-3.7
exam: clf-c02
lang: zh-hans
title: "AWS 上的 AI 与机器学习服务"
summary: "面向文档、文本、图像、语音和对话的现成 AI 服务、用于构建自有模型的 Amazon SageMaker AI，以及面向生成式 AI 的 Amazon Bedrock 和 Amazon Q。"
---

## 场景

一家保险公司每天收到 5,000 份扫描 PDF 格式的理赔申请表，文员需要手工将字段录入理赔系统。客户希望在非办公时间也能通过电话报案。投诉团队必须逐封阅读电子邮件以找出情绪愤怒的客户；两名数据科学家则希望构建一个预测理赔欺诈概率的模型。运营总监询问云架构师：每个团队应使用哪项 AWS 服务，以及其中哪些服务需要具备机器学习技能。

## 核心知识

### AWS 上的三层 AI 架构

AWS 在三个层次提供 AI 与机器学习能力。自主构建程度越高，控制力越强，所需专业技能也越高。

| 层级 | 您获得的能力 | 所需技能 | 示例 |
|---|---|---|---|
| **AI 服务** | 封装在 API 背后的已训练模型，面向常见任务 | 开发人员调用 API；无需 ML 技能 | Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate |
| **生成式 AI 服务** | 基础模型与智能助手 | 提示词编写、应用集成 | Amazon Bedrock、Amazon Q |
| **ML 平台** | 用于构建、训练和部署自有模型的工具 | 数据科学家和 ML 工程师 | Amazon SageMaker AI |

### 现成的 AI 服务

| 服务 | 任务 | 保险公司示例 |
|---|---|---|
| **Amazon Textract** | 从扫描文档中提取印刷体和手写文本、表单与表格 | 读取理赔表单字段 |
| **Amazon Comprehend** | 自然语言处理：实体、关键短语、情绪倾向、语种识别 | 按负面情绪标记愤怒邮件 |
| **Amazon Rekognition** | 分析图像与视频：物体、场景、人脸、文字、不安全内容 | 核查定损照片中是否包含车辆 |
| **Amazon Lex** | 构建支持语音和文本的对话界面（聊天机器人） | 非办公时间电话理赔报案 |
| **Amazon Polly** | 将文本转换为逼真语音 | 在电话线路中播报理赔进度 |
| **Amazon Transcribe** | 将语音转换为文本 | 将通话录音转写为文字以供复核 |
| **Amazon Translate** | 在不同语言之间翻译文本 | 翻译其他语种提交的理赔材料 |
| **Amazon Kendra** | 面向企业文档的智能搜索 | 按自然语言问题检索保单条款文档 |

这些服务均按使用量付费。您将数据发送给 API，直接获取结果。无需选择服务器或训练模型，不过部分服务支持添加自定义标签或词汇表。

### Amazon SageMaker AI

**Amazon SageMaker AI** 是用于构建、训练和部署机器学习模型的完全托管服务。它提供用于数据准备的笔记本、基于可扩展算力的托管训练、自动模型调优，以及用于提供预测服务的端点。当现成服务无法满足需求时（例如基于公司历史理赔数据训练反欺诈模型），数据科学家便会使用它。SageMaker AI 消除了搭建和运维 ML 基础设施的工作，但仍需要团队理解数据与模型本身。

### Amazon Bedrock

**Amazon Bedrock** 通过单一 API 提供来自 Amazon 及其他 AI 公司的**基础模型（foundation models）**访问能力。您无需管理基础设施，即可生成文本、总结内容、回答问题和构建智能体。您可以使用自有数据定制模型，并通过检索连接企业知识库。Bedrock 适用于生成式 AI 应用，例如起草客户回复或总结冗长的理赔档案。

### Amazon Q

**Amazon Q** 是 AWS 的生成式 AI 助手。**Amazon Q Developer** 帮助开发人员和 IT 人员编写、解释和排查代码以及理解 AWS 资源。**Amazon Q Business** 则在遵循访问控制的前提下，利用企业自身数据源回答问题并完成任务。

### 选型指南

| 需求 | 推荐选择 |
|---|---|
| OCR、翻译或语音等常见任务 | AI 服务（Textract、Translate、Transcribe） |
| 聊天机器人或语音机器人 | Amazon Lex |
| 基于基础模型的生成式 AI 应用 | Amazon Bedrock |
| 面向开发人员或企业知识的助手 | Amazon Q |
| 基于自有数据训练的定制模型 | Amazon SageMaker AI |

## 实践运作方式

架构师将每个团队的需求映射到对应服务。

```text
Team              Need                               Service
Claims intake     Read 5,000 scanned forms a day      Amazon Textract (forms and tables)
Call center       After-hours voice claim reporting   Amazon Lex bot, Amazon Polly voice,
                                                      through the contact center
Complaints        Find angry emails                   Amazon Comprehend sentiment
Data science      Fraud prediction model              Amazon SageMaker AI
Claims handlers   Summaries of long claim files       Amazon Bedrock foundation model
```

### 理赔受理流程

1. 扫描后的 PDF 进入 S3 存储桶。
2. S3 事件触发一个 Lambda 函数。
3. 该函数调用 Textract 分析文档中的表单和表格。
4. Textract 返回键值对（如“Policy number”及其数值）并附带置信度评分。
5. 函数将字段写入理赔数据库。置信度较低的字段转交文员人工复核。

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

文员不再逐个录入所有字段，只需复核不确定项。

### 反欺诈模型

数据科学团队将两年已标注的理赔数据导出至 S3，在 SageMaker AI 笔记本中准备特征，在托管算力上训练模型并将其部署到端点。理赔系统对每笔新理赔调用该端点获取风险评分。随着欺诈手法变化，模型需要定期重训，团队将其安排为每季度执行一次。

### 负责任地使用 AI

架构师在设计中加入了两条规则：在拒绝任何被模型标记的理赔之前，必须由人工复核；团队还需按客户群体检查模型输出是否存在不公平偏差。AWS 为 Bedrock 和 SageMaker AI 均发布了负责任 AI 实践文档，考试也要求您明确人工复核与持续监控始终是您的责任。

## 常见误区

- **对已有现成 AI 服务能完成的任务选择 SageMaker AI。** 如果 Textract 或 Translate 能直接满足需求，应直接使用，无需自行训练。
- **混淆 Lex、Polly 与 Transcribe。** Lex 构建对话逻辑；Polly 将文本转为语音；Transcribe 将语音转为文本。
- **以为 Bedrock 是从零开始训练模型。** 它提供对现有基础模型的访问，您可以在此基础上进行定制。
- **混淆 Comprehend 与 Textract。** Textract 从文档中提取文字；Comprehend 分析文本的语义与情绪。
- **认为 AI 输出无需复核。** 对于会影响客户的决策，务必保留人工复核环节。

## 考试重点

- 将业务任务准确匹配到现成 AI 服务，如 Textract、Comprehend、Rekognition、Lex、Polly、Transcribe 或 Translate。
- 掌握 SageMaker AI 用于构建、训练和部署自定义模型。
- 识别 Amazon Bedrock 是面向基础模型和生成式 AI 应用的服务。
- 识别 Amazon Q 是面向开发人员与业务用户的生成式 AI 助手。
- 理解 AI 服务无需 ML 专业知识，而 SageMaker AI 需要。

## 总结

- AWS AI 服务通过 API 暴露已训练模型，覆盖文档、文本、图像、语音和对话场景。
- Textract 读取文档，Comprehend 分析文本，Rekognition 分析图像和视频。
- Lex 构建机器人；Polly 朗读文本；Transcribe 识别语音；Translate 翻译文本。
- SageMaker AI 用于构建、训练和部署自定义机器学习模型。
- Bedrock 提供基础模型访问能力；Amazon Q 是生成式 AI 助手。
