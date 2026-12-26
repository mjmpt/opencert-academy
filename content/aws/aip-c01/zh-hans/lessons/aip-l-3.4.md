---
id: aip-l-3.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.4
lang: zh-hans
title: 实践中的负责任 AI：公平性检查、人工审核与滥用检测
summary: 使用 SageMaker Clarify 实施偏差与可解释性分析，使用 Amazon A2I 构建人工审核循环，并借助 Amazon Bedrock 中的自动化审核与人工审核进行滥用检测。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-configure-processing-jobs.html
  title: Fairness, model explainability and bias detection with SageMaker Clarify
  checked: 2026-12-06
  expect:
  - Pre-training bias metrics
  - shadow endpoint
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Using Amazon Augmented AI for Human Review
  checked: 2026-12-06
  expect:
  - low-confidence predictions
  - built-in human review workflows
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/abuse-detection.html
  title: Amazon Bedrock abuse detection
  checked: 2026-12-06
  expect:
  - abuse detection mechanisms
  - automated offline abuse detection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/automated-review-human-review.html
  title: Automated review and human review in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - mode to aws_review
  - Enterprise Frontier Safeguards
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
一家受监管的贷款机构在 AWS 上运行两套 AI 系统：一套是在 Amazon SageMaker AI 中训练和托管的自定义信用风险分类器，另一套是基于 Amazon Bedrock 构建的内部承保助手。在年度合规审计前，风险委员会提出了三个问题。第一，团队缺乏针对该贷款分类器的训练前和训练后公平性指标、特征归因以及生产环境漂移基线的书面记录。第二，即使提取置信度较低，手写字迹潦草的扫描房贷申请仍会直接进入自动化决策。第三，法律顾问希望了解 Amazon Bedrock 在什么情况下会为滥用检测而留存提示词和输出，AWS 审核人员何时可以检查被标记的对话记录，以及客户自主管理的审核计划或服务控制策略（SCP）会如何改变这些行为。您需要设计一套负责任 AI 架构，涵盖自动化偏差检查、人工审核循环以及 Bedrock 安全审核控制措施。
:::

## 核心知识

### 使用 SageMaker Clarify 实现公平性与可解释性

Amazon SageMaker Clarify 可帮助机器学习团队检测偏差、借助特征归因解释预测结果、监控生产模型的偏差漂移和特征归因漂移，并为风险、合规和监管方生成治理报告。请注意，Amazon SageMaker Clarify 已不再向新客户开放；现有客户可照常使用该服务，AWS 会继续维护其安全性与可用性，但不会再新增功能。

SageMaker Clarify 处理作业在专用的 SageMaker Clarify 容器镜像中运行。它从 Amazon S3 读取您的输入数据集和 JSON 分析配置文件，并将分析结果写回 S3。输出结果包括一个包含偏差指标与全局特征归因的 JSON 文件、一份可视化报告，以及单独的局部特征归因文件。您可以在机器学习生命周期的多个阶段运行 Clarify 处理作业：

- **训练前偏差指标。** 在训练开始之前衡量原始训练数据和标签中的偏差，以便在构建模型之前修改或平衡数据集（例如在流水线中使用合成少数类过采样技术）。训练前作业只需要 S3 数据集和 JSON 分析配置文件。
- **训练后偏差指标。** 检测由算法选择、超参数设置或原始数据中不可见的模式所引入的偏差。由于训练后分析会将模型预测结果与输入数据和标签进行比较，因此配置中必须包含模型名称或端点名称。
- **Shapley 值。** 计算与模型无关的特征归因，展示训练后每个输入特征对预测结果的贡献。
- **部分依赖图（PDP）。** 展示在保持其他特征不变的情况下，改变单个特征的值时，预测目标变量如何变化。

当 Clarify 处理作业需要预测结果，且您传入的是模型名称而非现有端点时，Clarify 容器会验证输入、创建一个名为影子端点（shadow endpoint）的临时推理端点、将数据集加载到数据框中、向影子端点查询预测结果、计算偏差指标和特征归因，并在将最终结果写入 S3 之前自动删除该影子端点。在生产环境中，SageMaker Clarify 可与 Amazon SageMaker Model Monitor 集成，以监控已部署端点是否出现偏离训练基线的偏差漂移和特征贡献漂移。

### 借助 Amazon A2I 实现人工审核循环

在手写字迹潦草或扫描件有噪点等边缘情况下，自动化模型仍会给出不确定的预测。Amazon Augmented AI（Amazon A2I）免去了您自行构建人工审核流水线、管理任务队列以及协调大量审核人员的运维负担。与 Clarify 一样，Amazon SageMaker A2I 也已不再向新客户开放，但现有客户可以正常继续使用。

Amazon A2I 为内容审核和文档文本提取等常见任务提供了内置的人工审核工作流，并允许您为托管在 SageMaker AI 上的模型或外部工具定义自定义工作流。您可以配置相应条件，将低置信度预测或随机抽样的审计样本分配给人工审核人员，然后收集他们的修正结果，用于后续验证或增量再训练。有文档记载的集成模式包括：

- **Amazon Textract。** 审核单页扫描表单（例如房贷申请）中的键值对，或随机抽取文档进行质量审计。
- **Amazon Rekognition。** 将内容审核得分较低、可能涉及露骨成人或暴力内容的图像转交人工审核，或审计随机抽取的图像样本。
- **Amazon Comprehend 和 Amazon Translate。** 核实情感、句法和实体识别的输出结果，或审核置信度较低的翻译。
- **Amazon Transcribe。** 审核音频和视频转录内容，并将人工修正结果反馈到自定义词汇表中，以提高未来转录的准确率。
- **SageMaker AI 端点与表格模型。** 将托管端点或表格流水线中置信度较低的实时推理结果发送给人工审核人员，并将经审核的 A2I 输出数据存放于 S3 中，用于增量模型再训练。

### Amazon Bedrock 的滥用检测与数据安全

在生成式 AI 方面，客户仍需对其本人及终端用户发送至 Amazon Bedrock 的数据以及由此生成的内容负责。Amazon Bedrock 采用零运营人员访问（ZOA）数据安全模型，并受限于特定模型的滥用检测以及通用的儿童性虐待材料（CSAM）检测。

在特定模型的滥用检测下，数据留存与审核取决于第三方提供商及具体模型：

- **OpenAI 模型。** 对于除 GPT OSS Safeguard 120B、GPT OSS Safeguard 20B、`gpt-oss-120b` 和 `gpt-oss-20b` 之外的所有 OpenAI 模型，被分类器标记的流量最多会留存 30 天，用于自动化的离线滥用检测。符合条件的账户可通过其 AWS 客户团队申请完全的零数据留存（ZDR）。GPT-6 Cyber 是一个例外，它需要 30 天的数据留存（或在 Private Safety Processing 预览版下，将留存数据存储于您自己的 S3 存储桶中）。
- **Anthropic Claude Fable 5、5.1 和 5.2。** Amazon Bedrock 会将所有流量留存最多 30 天，用于自动化的离线滥用检测；被分类器标记的流量可能会由 AWS 进行人工审核，除非您的账户已加入 Anthropic Enterprise Frontier Safeguards（EFS）或 Anthropic Enterprise Data Controls（EDC）。

关键在于，被留存的输入和输出严格由 AWS 存储和处理，且绝不会与第三方模型提供商共享。另外，自动化的 CSAM 检测适用于每个 AWS 账户和每一次 API 请求，无论 ZDR、EFS、EDC 或留存设置如何。当 Bedrock 在图像输入或输出中检测到疑似 CSAM 时，它可以返回 HTTP 400 `ValidationException` 拦截该请求，仅为确认其是否为 CSAM 而存储并审核被标记的负载，并向美国国家失踪与受虐儿童中心（NCMEC）或其他相关机构提交报告。请确保您的 AWS 账户联系邮箱保持有效，因为 AWS 会将政策合规询问发送至该邮箱；若账户无人响应或违反条款，AWS 可能会暂停模型或服务的访问权限。

### 自动化审核、人工审核与客户自主管理的审核

对于提供商要求将用量审核作为访问条件的模型，您必须在调用这些模型的每个 AWS 区域中，将数据留存模式设置为 `aws_review`。在 `aws_review` 模式下，Bedrock 会留存这些模型的全部输入和输出（而不仅仅是被标记的内容），并在请求完成后运行自动化审核，跨多次请求扫描违反政策的使用模式，而不是只针对单个孤立的提示词作出反应。在美国处理的输入和输出，或通过全局跨区域推理配置文件（CRIS）处理的输入和输出，会在美国进行审核；而在欧盟处理的流量则会在欧盟进行审核。不需要人工审核的模型，其留存数据仍可能经历自动化审核，且无需任何人工检查；已获批准 ZDR 的账户，对该模型则不会留存任何输入或输出。

当自动化审核标记出可疑活动时，它会开立一个包含案例 ID、状态和结果的案例，并将被标记的请求及其留存的对话记录归集在一起。由谁审核该案例，取决于您账户的计划注册状态（`enabled` 与 `eligible` 或 `disabled` 的区别）：

- **AWS 人工审核人员（未加入 EFS 或 EDC 时的默认方式）。** 审核人员只能在分配给他们的案例中看到被标记的对话记录（绝不会看到全部留存流量），并同时看到相关背景信息，例如提供商是否已批准该账户用于特定的专门用途。访问权限按案例限定，并记录在审计日志中。提供商仅接收案例元数据（案例 ID、案例状态、账户 ID 和审核结果），绝不会获得原始提示词或输出。
- **EFS 或 EDC 下的客户自主审核。** 加入 EFS 后，Bedrock 会将案例和对话记录直接写入您自己的 S3 存储桶，并使用您的 AWS KMS 密钥加密；您需要在审核窗口关闭前检查对话记录并提交回复。在 EDC 下，Bedrock 将留存数据保存在 Amazon 托管的存储中，并共享案例元数据；您配置 S3 存储桶后，未结案例和活跃对话记录会被复制到该存储桶。超过审核窗口仍未解决的案例，可能导致模型访问权限被暂停。
- **OpenAI 模型的 Private Safety Processing（PSP）。** 已加入的账户仅接受自动化审核，AWS 和 OpenAI 均不会进行人工审核。

如果您的组织禁止对提示词或输出进行任何人工审核，请附加一条 AWS Organizations 服务控制策略（SCP），以拒绝将数据留存模式设置为 `aws_review`。此时，任何需要人工审核的模型都将在受治理的账户中不可用，而通用的 CSAM 检测仍将保持生效。

## 实践运作方式

在生产环境的 Bedrock 网关中，您必须处理因滥用或 CSAM 过滤器拦截请求而返回的 HTTP 400 `ValidationException` 响应，将策略拦截与临时性错误区分开来，并为被标记的事件保留审计线索，以便进行后续合规跟进。以下 Python 示例使用 `boto3` 在 `bedrock-runtime` 上调用 `converse`，清晰地检查 `ClientError` 错误码；如果请求因验证或安全规则被拒绝，则会触发内部合规日志路径：

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def submit_underwriting_prompt(prompt_text, application_id):
    messages = [
        {
            "role": "user",
            "content": [{"text": prompt_text}],
        }
    ]
    try:
        response = bedrock_runtime.converse(
            modelId=MODEL_ID,
            messages=messages,
        )
        return {
            "status": "completed",
            "application_id": application_id,
            "reply": response["output"]["message"]["content"][0]["text"],
        }
    except ClientError as err:
        error_code = err.response["Error"]["Code"]
        error_message = err.response["Error"]["Message"]
        if error_code == "ValidationException":
            # Route blocked payloads for internal compliance triage without retrying
            return {
                "status": "blocked_validation",
                "application_id": application_id,
                "reason": error_message,
            }
        raise
```

请注意，`ValidationException` 绝不应在退避重试循环中重试：重试被拦截的负载只会浪费配额，并重复违反政策的行为。对于信用风险分类器，应在训练流水线中将该网关与 SageMaker Clarify 处理步骤配合使用（将训练前和训练后的 JSON 报告发布至 S3）；对于已使用 A2I 的账户，则应在做出放贷决策之前，将置信度较低的房贷扫描件转交 A2I 人工审核工作流处理。

### 对比 AWS 负责任 AI 的审核与分析机制

| 机制 | 主要用途 | 由谁执行审核 | 关键运营要求 |
|---|---|---|---|
| SageMaker Clarify | 偏差指标、Shapley 值、PDP、漂移检查 | 通过 S3 报告生成的自动化容器作业 | 训练后分析需要模型或端点；已不再向新客户开放 |
| Amazon A2I | 对置信度较低的机器学习预测进行人工审核 | 私有或供应商提供的人工审核人员 | 支持内置与自定义工作流；已不再向新客户开放 |
| Bedrock AWS 人工审核 | 在 `aws_review` 模式下检查自动化滥用标记 | 限定范围的 AWS 审核人员，并保留审计日志 | 需在每个区域设置 `aws_review` 留存模式；原始文本不与提供商共享 |
| Bedrock EFS 或 EDC | 客户自主审核 Anthropic 模型的标记 | 客户的安全或合规团队 | 客户在自有 S3 存储桶中检查案例，并须在审核窗口结束前回复 |
| Bedrock PSP | 面向 OpenAI 模型的自动化安全审核 | 仅自动化审核（无人工审核人员） | 数据留存于客户的 S3 存储桶中；AWS 和 OpenAI 均不进行人工检查 |

:::predict 证据：当前低提取置信度的抵押贷款扫描仍会进入自动决策流程，审计还要求提供分类器的公平性证据。应如何调整工作流以处理这两项发现？
将低置信度的提取结果转交人工审查，然后再作出贷款决策。在适当的训练阶段添加 Clarify 分析，并将其偏差指标和特征归因报告保存在 S3 中。人工审查处理不确定的个案，而分析报告提供模型级证据。
:::

:::warning 常见误区
- **以为零数据留存会禁用 CSAM 筛查。** 无论 ZDR、EFS、EDC 或 SCP 设置如何，CSAM 检测都适用于每个账户和每次请求，被标记的负载仍可能被 HTTP 400 `ValidationException` 拦截，并仅为判定是否为 CSAM 而接受审核。
- **认为第三方提供商会读取留存的 Bedrock 对话记录。** 即使启用了 `aws_review` 留存或 AWS 人工审核，AWS 也只会在内部存储和处理留存的输入和输出，并仅与模型提供商共享案例元数据（案例 ID、状态、账户 ID 和结果）。
- **在 EFS 或 EDC 案例上不作回应，任由其过期。** 在自主审核计划下，若未在审核窗口结束前回复未结案例，可能导致需要审核的模型访问权限被暂停。
- **在没有模型引用的情况下运行 Clarify 训练后作业。** 训练前偏差作业只需要 S3 数据集和 JSON 配置；而训练后偏差、Shapley 值和 PDP 则需要端点名称或模型名称，以便 Clarify 启动并清理影子端点。
- **忽视 AWS 账户邮件通知。** Bedrock 会将滥用和合规询问发送至 AWS 账户上登记的邮箱地址；若该邮箱无人查看，可能导致服务被暂停。
:::

:::exam-lens 考试重点
- 区分 SageMaker Clarify 的训练前偏差指标（仅依赖数据）、训练后偏差指标（依赖模型预测以及数据和标签）、Shapley 值、PDP 以及临时影子端点。
- 认识 Amazon A2I 是一种托管的人机协同模式，可用于审核来自 Textract、Rekognition、Comprehend、Transcribe、Translate 以及 SageMaker 端点的低置信度预测或随机样本。
- 理解 Bedrock `aws_review` 模式：自动化审核会在留存流量中扫描跨请求的模式；美国及全局 CRIS 流量在美国审核，欧盟流量在欧盟审核；而拒绝 `aws_review` 的 SCP 会通过禁用需要审核的模型，阻止人工审核。
- 区分 AWS 人工审核（未加入时的默认方式）与客户自主审核（Anthropic EFS 通过 KMS 直接写入客户 S3；EDC 在添加 S3 存储桶后复制未结案例），以及 OpenAI PSP（仅自动化审核）。
:::

## 总结

- SageMaker Clarify 借助基于 S3 的处理作业和影子端点，计算训练前和训练后的偏差指标、Shapley 归因、PDP，以及生产环境的漂移基线。
- Amazon A2I 简化了对置信度较低的预测和随机审计样本的人工审核工作流，适用于 AWS AI 服务和自定义 SageMaker 模型。
- Amazon Bedrock 采用零运营人员访问模型，并结合特定模型的离线滥用检测与通用 CSAM 检测；后者会以 HTTP 400 `ValidationException` 拦截违规请求。
- 需要审核的模型在每个区域使用 `aws_review` 留存模式；自动化审核会开立案例，由 AWS 审核（原始文本不提供给提供商）或由您自己的团队在 EFS 或 EDC 下审核。
- 组织可以通过拒绝 `aws_review` 的 SCP，在各账户间阻止人工审核，但代价是无法使用强制要求审核的模型。
