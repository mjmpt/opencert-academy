---
id: aip-l-1.2c
exam: aip-c01
lang: zh-hans
title: "定制基础模型并管理其生命周期"
summary: "在微调、强化微调、模型蒸馏、自定义模型导入、SageMaker JumpStart 微调，以及 Model Registry 版本管理与部署之间做出选择。"
---

## 场景

一家医疗软件提供商需要一个抽取模型，将临床出院小结格式化为严格的机构 JSON 模式。对大型旗舰模型进行提示词设计可以达到很高的准确率，但每词元的推理成本和响应延迟超出了生产预算。与此同时，另一个团队已经在 Amazon SageMaker AI 上训练了专有的开放权重模型，希望在模型投入生产之前实现统一推理、严格的版本谱系以及正式的部署审批。您必须为每个团队选择合适的定制方法，并建立带版本的生命周期治理机制。

## 核心知识

### Amazon Bedrock 中的监督式微调与强化微调

Amazon Bedrock 支持三种托管式定制方法，按处理的词元数（训练语料中的词元数乘以轮数）计费，每个自定义模型还需支付按月计算的模型存储费用：

- **监督式微调。** 使用由输入输出对组成的有标签数据集，训练受支持的基础模型（例如在 `us-east-1` 或 `us-west-2` 等受支持区域中可用的部分 Amazon Nova、Claude 3 Haiku 或 Meta Llama 模型）。调整模型参数可以提高模型在训练数据所示的特定任务模式上的准确率。
- **强化微调。** 通过基于反馈的学习而非有标签的输出对来改进对齐效果。您需提供提示词数据集或现有的 Bedrock 调用日志，并在 AWS Lambda 中定义对候选输出进行评分的奖励函数。Bedrock 会自动执行迭代训练，并展示实时指标以跟踪学习进度。

### 面向更小、更快模型的模型蒸馏

当大型教师模型已满足质量目标，但在生产中成本过高或运行过慢时，**模型蒸馏**会将该能力迁移到更小、更快、更具成本效益的学生模型中。Amazon Bedrock 在单一工作流中自动完成蒸馏：它将增强后的数据拆分为训练集和验证集，并使生成的蒸馏模型对您的账户保持私有。

您可以通过两种方式向蒸馏作业提供输入：

- **提示词 `.jsonl` 数据集（可选提供黄金示例）。** Bedrock 会调用教师模型，并可能应用专有的数据合成技术生成多样化的合成数据（最多 15,000 个提示词-回答对），合成过程将产生教师模型的按需推理费用。
- **CloudWatch 与 S3 调用日志。** 启用调用日志记录后，您可以使用附加在 `InvokeModel` 或 `Converse` 调用上的 `requestMetadata` 筛选日志。您可以只传入提示词（由 Bedrock 重新生成教师回答），或者直接复用已记录的提示词-回答对而无需重新生成教师回答，前提是蒸馏作业的教师模型与日志中记录的模型一致。

|| 定制方法 | 训练信号 | 主要优势 | 关键要求或成本说明 |
||---|---|---|---|
|| 监督式微调 | 有标签的输入输出对 | 教授特定的风格或任务输出 | 受支持区域中的受支持 FM；按词元数乘以轮数计费 |
|| 强化微调 | AWS Lambda 奖励函数 | 无需完整的有标签答案即可对齐质量 | 需要提示词数据集或日志，以及 Lambda 奖励逻辑 |
|| 模型蒸馏 | 教师回答或调用日志 | 将教师质量压缩到更小的学生模型中 | 数据合成最多 15k 对，按教师模型的按需费率计费 |
|| 自定义模型导入 | 预训练的外部权重 | 将专有权重带入 Bedrock | 支持开源 FM，或在 SageMaker 上训练的 Amazon Nova |
|| SageMaker JumpStart 微调 | S3 `data.csv` 或 `.jpg` 类别文件夹 | 完全控制 GPU 实例和超参数 | S3 存储桶必须位于同一 AWS 区域 |

### 导入外部模型与 SageMaker 训练的模型

如果您的数据科学团队已在 Amazon Bedrock 之外定制了模型，则有两条导入路径：

- **自定义模型导入作业。** 导入持有专有模型权重的定制开源基础模型（例如 Llama 或 Mistral AI），以运行按需推理并使用 Bedrock 功能。
- **为 Amazon Nova 创建自定义模型。** 导入在 Amazon SageMaker AI 上使用专用 SageMaker AI 训练方案微调的 Amazon Nova 模型。

直接在 Amazon SageMaker JumpStart 中进行微调时，您可以对任何模型卡中 `fine-tunable` 标为 `Yes` 的模型执行迁移学习。训练数据必须放在**同一 AWS 区域**的 Amazon S3 存储桶中（文本模型要求 `data.csv` 文件，第 1 列为整数类别标签，第 2 列为文本；视觉模型要求包含 `.jpg` 文件的类别子目录）。您可以选择 GPU 计算资源，例如 `p3.2xlarge`（1 个 GPU）、`p3.8xlarge`（4 个 GPU）、`p3.16xlarge`（8 个 GPU）或 `p3dn.24xlarge`（8 个 GPU），以及 `p2` 或 `g4` 选项，并调整超参数，包括 `Epochs`、`Learning rate` 和 `Batch size`（在多 GPU 实例上，需将每个 GPU 的批次大小乘以 GPU 数量）。JumpStart 会将训练好的工件以 `model.tar.gz` 形式输出到 S3，并记录父模型、训练作业 ARN 和输出路径。

### Model Registry 中的版本管理、治理与生命周期

训练自定义模型只是运维挑战的一半；随着版本演进，团队还需要可重现的治理机制。Amazon SageMaker Model Registry 为生产模型提供中央目录：

- **编目与谱系。** 将解决同一问题的模型迭代归入一个**模型包组**（Model Group），将每次流水线运行注册为编号的**模型版本**，并将各组织织到**集合**（Collections）中。Model Registry 跟踪谱系以确保可重现性，关联训练指标元数据，并展示 Amazon SageMaker Model Cards。
- **暂存、审批与部署。** 定义用于模型生命周期推进的暂存结构，在晋升之前管理每个版本的**审批状态**，在用户之间共享已批准的模型，并在新版本获批时触发自动化的 CI/CD 生产部署。

## 实践运作方式

医疗团队在生产中使用旗舰教师模型，同时在 `Converse` API 调用中为出院小结请求添加 `requestMetadata` 标签。启用调用日志记录后，这些带标签的日志之后可用于 Amazon Bedrock 模型蒸馏作业，利用已记录的提示词-回答对训练更小的学生模型，而无需支付重新生成教师输出的费用：

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")
MODEL_ID = "anthropic.claude-opus-4-7"

response = client.converse(
    modelId=MODEL_ID,
    messages=[
        {
            "role": "user",
            "content": [
                {
                    "text": "Extract diagnosis and follow-up instructions as JSON."
                }
            ],
        }
    ],
    requestMetadata={
        "useCase": "discharge-summary-json",
        "environment": "production",
    },
)

print(response["output"]["message"]["content"][0]["text"])
```

与此同时，数据科学团队将 SageMaker 流水线中经过微调的 JumpStart `model.tar.gz` 工件注册到 SageMaker Model Registry 的模型组中。审核人员检查附带的训练指标和模型卡，更新模型版本的审批状态，并让 CI/CD 流水线将已批准的版本经由暂存环境推进到生产环境；或者将开放权重或 Nova 定制模型导入 Amazon Bedrock，以实现统一调用。

## 常见误区

- **从不匹配的调用日志进行蒸馏。** 如果您复用调用日志中的提示词-回答对，则蒸馏作业中配置的教师模型必须与日志中记录的模型一致，否则日志会被忽略。
- **忽视蒸馏中的合成数据费用。** 启用 Bedrock 数据合成可能会将数据集扩展至最多 15,000 对，并按教师模型的按需推理费率向您的账户计费。
- **将 SageMaker JumpStart 训练数据放在不同的区域。** S3 训练存储桶必须与您的 SageMaker 环境位于同一 AWS 区域，因为不支持跨区域请求。
- **忘记在多 GPU 实例上调整批次大小。** 在 `p3.8xlarge`（4 个 GPU）等多 GPU 实例上，应将总批次大小分配到各 GPU，或将每个 GPU 的批次大小乘以 GPU 数量。
- **对 Nova 与开源模型使用错误的 Bedrock 导入流程。** 开源权重（Llama、Mistral AI）使用自定义模型导入作业，而在 SageMaker 上训练的 Amazon Nova 模型则需要专用的 SageMaker 训练方案以及 Bedrock 自定义模型创建。

## 考试重点

- 将 Bedrock 定制方法与需求匹配：监督式微调（有标签对）、强化微调（Lambda 奖励函数），以及模型蒸馏（使用 `.jsonl` 提示词或经 `requestMetadata` 筛选的调用日志进行教师到学生的压缩）。
- 了解两条 Bedrock 导入路径：用于开源 FM 的自定义模型导入作业，以及使用专用 SageMaker AI 方案为微调后的 Amazon Nova 模型创建自定义模型。
- 记住 SageMaker JumpStart 微调的要求：`fine-tunable: Yes`、同一区域的 S3 存储桶、`data.csv` 与 `.jpg` 子目录、`Epochs`/`Learning rate`/`Batch size`，以及 `model.tar.gz` 输出。
- 掌握 SageMaker Model Registry 的概念：模型包组、模型版本、集合、模型卡、谱系、暂存结构、审批状态以及 CI/CD 自动化。

## 总结

- 对于有标签的任务适配使用监督式微调；当 AWS Lambda 奖励函数比静态标签更能评估质量时，使用强化微调；使用蒸馏将教师模型的准确率迁移到更小、更便宜的学生模型中。
- 为生产环境的 `InvokeModel` 或 `Converse` 请求添加 `requestMetadata` 标签，以便蒸馏作业可以筛选并复用现有的调用日志。
- 使用自定义模型导入作业导入外部开源模型，或使用专用训练方案将在 SageMaker 上训练的 Nova 模型引入 Amazon Bedrock。
- 在 SageMaker Model Registry 中跟踪模型版本、训练指标、谱系、暂存生命周期和审批状态，以实现安全的 CI/CD 自动化部署。
