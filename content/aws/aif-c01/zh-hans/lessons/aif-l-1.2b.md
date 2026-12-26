---
id: aif-l-1.2b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: zh-hans
title: AWS 托管 AI 服务，以及何时选择传统 ML 或基础模型
summary: Amazon Comprehend、Transcribe、Translate、Polly、Lex、Rekognition、Textract、Personalize 和 SageMaker AI 各自的功能，以及监管、可解释性与运维约束如何决定采用传统 ML 还是基础模型。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend?
  checked: 2026-11-24
  expect:
  - comprehend
  - natural language
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-11-24
  expect:
  - transcribe
  - speech
- url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
  title: What is Amazon Translate?
  checked: 2026-11-24
  expect:
  - translate
- url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
  title: What is Amazon Polly?
  checked: 2026-11-24
  expect:
  - polly
  - speech
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2?
  checked: 2026-11-24
  expect:
  - lex
  - conversational
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition?
  checked: 2026-11-24
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract?
  checked: 2026-11-24
  expect:
  - textract
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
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
一家保险公司的联络中心希望进行现代化改造。项目需求书列出了六项需求：将所有通话录音转为文本、检测客户是否愤怒、翻译使用葡萄牙语或波兰语撰写的客户来信、读取以扫描 PDF 形式提交的理赔单、提供可通过电话受理首次出险报案的语音机器人，以及对每笔理赔进行欺诈风险评分。IT 负责人手下只有一个小型团队，没有数据科学家。她在架构评审会上问道：“这些需求中哪些可以直接采用现成的 AWS 服务，哪些需要定制模型，又有哪些适合使用基础模型？”
:::

## 核心知识

### 托管 AI 服务：预训练完成，通过 API 调用

AWS 提供多种内置 AWS 预训练模型的 AI 服务。您只需向 API 发送数据即可获得结果，无需 ML 专业知识、训练数据或服务器管理。考试要求您识别以下服务：

| 服务 | 功能 | 联络中心用途 |
|---|---|---|
| Amazon Transcribe | 自动语音识别：语音转文本 | 转录通话录音 |
| Amazon Comprehend | NLP：情感分析、实体识别、关键短语、语言检测、PII 检测、自定义分类 | 检测愤怒来电、在文本中查找保单号 |
| Amazon Translate | 语言之间的神经机器翻译 | 翻译客户来信 |
| Amazon Polly | 文本转语音：逼真语音合成 | 在语音机器人中朗读回复 |
| Amazon Lex | 构建具备意图（intents）和槽位（slots）的对话式界面（聊天机器人和语音机器人） | 通过电话受理首次出险报案的机器人 |
| Amazon Rekognition | 图像和视频分析：物体、人脸、图像中的文本、内容审核 | 检查车辆受损照片 |
| Amazon Textract | 从文档中提取印刷体和手写体文本、表单和表格 | 读取扫描的理赔单 |
| Amazon Personalize | 基于交互数据提供实时个性化推荐 | 推荐相关的附加险种 |

当业务问题与这些服务的功能相匹配时，它们通常是最快、成本最低的路径。您还可以将多项服务组合使用：Transcribe 将通话转为文本，Comprehend 分析情感，Translate 处理其他语言。

### Amazon SageMaker AI：自行构建模型

**Amazon SageMaker AI** 是用于构建、训练和部署自定义 ML 模型的平台。当没有合适的托管服务时（例如基于自有历史理赔数据训练欺诈检测模型），应使用该平台。它涵盖数据准备、训练、调优、部署到终端节点及监控等环节。相比托管服务，它需要更多专业技能，但能对数据、算法和模型提供完全控制。

### 基础模型（Foundation models）

**基础模型（FM）**是在广泛数据上预训练的超大型模型，能够通过提示词处理多种任务，包括摘要、问答、写作、分类等。在 AWS 上，您可以通过 **Amazon Bedrock**（托管 API）或 **SageMaker JumpStart**（将模型部署到您自己的 SageMaker 环境中）访问 FM。FM 非常灵活，但与小型专用模型相比，其体积更大、单次调用速度更慢且更难解释。

### 选择传统 ML 还是基础模型

考试指南指出了三个决定性因素：监管要求、可解释性需求与运维约束。

| 因素 | 倾向传统 ML | 倾向基础模型 |
|---|---|---|
| 监管要求 | 接受监管机构审计的决策（信贷、理赔、招聘）需要有文档记录且稳定的模型 | 由人工复核输出的起草和摘要任务 |
| 可解释性 | 必须说明哪些输入特征驱动了某项决策 | 合理且经过人工复核的回答即可满足要求 |
| 数据形态 | 带标签的结构化、表格数据 | 非结构化文本、图像、开放式问题 |
| 运维约束 | 严格低延迟、高吞吐、单次调用成本低、输出可预测 | 涵盖多种不同任务、无需训练数据即可快速启动 |
| 输出形式 | 评分、类别、数值 | 自然语言或生成内容 |

基于表格化理赔数据的欺诈评分属于典型的传统 ML 问题，它需要大规模、一致且可审计的结果。为理赔员总结一段 40 分钟的通话录音则是很好的 FM 任务：输入是非结构化的，输出是文本，且由人工阅读确认。

## 实践运作方式

架构评审会议为这六项需求（外加通话摘要）制定了一份服务映射表。

```text
联络中心现代化改造：服务映射表（架构评审 AR-212）

需求                              方式                  服务
通话录音 -> 文本                  托管 AI 服务          Amazon Transcribe
愤怒客户检测                      托管 AI 服务          Amazon Comprehend（情感分析）
葡萄牙语 / 波兰语来信翻译         托管 AI 服务          Amazon Translate
扫描理赔单读取                    托管 AI 服务          Amazon Textract（表单、表格）
首次出险报案语音机器人            托管 AI 服务          Amazon Lex + Amazon Polly
理赔欺诈风险评分                  自定义传统 ML         Amazon SageMaker AI
供理赔员查看的通话摘要            基础模型              Amazon Bedrock（人工复核）

所需技能：7 项中有 5 项仅需 API 集成；另聘一名外包 ML 工程师负责欺诈模型。
```

### 通话处理管道的顺序

1. 通话录音上传至 Amazon S3 存储桶。
2. Amazon Transcribe 生成转录文本。
3. 如果语言不是英语，Amazon Translate 对转录文本进行翻译。
4. Amazon Comprehend 返回情感分析结果并提取保单号等实体。
5. Amazon Bedrock 中的 FM 为理赔员撰写简短的通话摘要。
6. 理赔字段发送至 SageMaker AI 欺诈评分终端节点，返回风险评分。

### 为什么欺诈模型不采用 FM

合规官要求每一笔被拒赔或升级审查的理赔都能向客户和监管机构清楚解释原因。在 SageMaker AI 中基于有标签理赔数据训练的梯度提升树模型能够输出稳定评分，可通过特征归因进行解释，且每次调用的成本不到一美分。虽然也可以通过提示词让 FM 对欺诈风险评分，但其回答在不同运行间可能存在波动、难以解释，而且在每年一百万笔理赔的规模下成本要高得多。

### 案例解析：划清 API 与定制工作的界限

对于联络中心，要列出每种通话所需的输出，并检查它属于标准能力还是特定于业务的预测。转录、情感分析、翻译和文档文本提取都是常见任务，而且团队构建模型的能力有限，因此可以评估通过托管 API 调用这些能力。语音机器人并不只是一个转录端点：它必须结合语音输入、对话式回复和获准的操作流程，因此架构评审应明确哪些部分可以使用现成服务，哪些部分适合使用基础模型。欺诈评分则不同，因为公司需要根据自身已标注的理赔结果学习风险估计；通用生成模型不能替代这项任务定义。对于每项服务，都要明确哪些数据会离开应用、哪些结果会被存储，以及不确定或后果重大的结果由谁处理。估算调用量和费用，并在作出运营承诺前测试有代表性的样本。托管服务可以减少基础设施工作，但不会免除隐私保护、质量检查、异常处理，也不会替团队决定输出是否适用于理赔决策。

### 审核说明：守住处理流程的边界

将样本语言和文档发送到任何服务之前，先行检查，并根据存储输出的敏感程度限制访问。提取文本时保留原始文件引用，以便审核人员追溯错误来源。定义服务超时时的重试行为，并避免工作流重试时存储重复结果。对于语音机器人，要区分口头回答与更改理赔记录等操作；授权和确认应放在应用流程中。这些检查让小团队能够使用托管能力，同时继续承担数据和业务决策的责任。

:::predict 保险公司需要转录、情感分析、翻译、扫描表单提取、语音机器人和欺诈评分，但没有数据科学团队；架构评审应如何区分这些需求？
对常见的转录、情感分析、翻译和文档提取任务评估托管 API；对语音机器人的对话体验评估基础模型，并明确控制其操作的方式。如果已标注结果和验证足以支持，就将理赔欺诈评分保留为定制监督式 ML 问题，而不是把它当作通用文本生成。
:::

:::warning 常见误区
- **为已解决的问题训练自定义模型。** 语音转文本、翻译和 OCR 已有现成的托管服务，应优先从这里入手。
- **混淆 Polly 和 Transcribe。** Transcribe 将语音转为文本；Polly 将文本转为语音。
- **混淆 Textract 和 Rekognition。** Textract 读取文档、表单和表格；Rekognition 分析图像和视频中的物体、人脸和场景。
- **将 FM 用于受监管的评分任务。** 非确定性、难以解释的输出不适合结构化数据上的受审计决策。
- **忽略用于机器人的 Lex。** Lex 提供意图、槽位和对话管理，是构建对话式界面的托管服务。
:::

:::exam-lens 考试重点
- 将业务需求匹配到 Comprehend、Transcribe、Translate、Polly、Lex、Rekognition、Textract、Personalize 或 SageMaker AI。
- 阐明托管 AI 服务是预训练的且无需 ML 专业知识，而 SageMaker AI 用于构建自定义模型。
- 依据监管要求、可解释性和运维约束，在传统 ML 与 FM 之间做出选择。
- 识别组合服务管道，例如先使用 Transcribe 再使用 Comprehend。
:::

## 总结

- 托管 AI 服务通过 API 提供预训练能力，无需自行训练。
- Transcribe 负责语音转文本，Polly 负责文本转语音，Translate 负责语言翻译，Comprehend 负责文本洞察，Lex 负责对话机器人，Rekognition 负责图像和视频分析，Textract 负责文档提取。
- 当没有合适的托管服务时，使用 SageMaker AI 构建、训练和托管自定义模型。
- 传统 ML 适用于结构化、受监管、高并发且必须可解释的评分任务。
- 基础模型适用于非结构化、开放式且由人工复核输出的任务。
