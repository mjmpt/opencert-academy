---
id: aif-l-1.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: zh-hans
title: AI/ML 开发生命周期：管道阶段、模型来源与生产部署选项
summary: 从业务目标到监控的 ML 管道各阶段、模型的来源、生产环境中的服务方式，以及支持各阶段的 AWS 服务。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
  title: Amazon SageMaker Feature Store
  checked: 2026-11-24
  expect:
  - feature store
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - kiro
  - amazon quick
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
一家能源公用事业公司希望预测电网中哪些变压器可能在未来 90 天内发生故障，以便现场运维团队在停电前进行更换。一名数据科学家上个季度在笔记本中构建了一个很有前景的模型，但没人知道如何将其投入生产、由谁负责维护，以及如何保持其准确性。运营经理提交了一张工单：“在批准第二阶段资金前，我们需要一套从数据到上线模型的可重复流程，明确各个阶段及对应的 AWS 服务。”云架构师据此制定了完整的生命周期方案。
:::

## 核心知识

### ML 管道的各个阶段

AWS Well-Architected Machine Learning Lens 将 ML 生命周期划分为一系列阶段。用通俗的话来说包括：

1. **业务目标与问题构建（Problem framing）。** 模型要支持什么决策，以及如何衡量成功？“将计划外变压器停电减少 20%”是业务目标；问题构建则将其转化为 ML 任务：二元分类，判断 90 天内是否发生故障。
2. **数据收集。** 从源系统收集传感器读数、维护记录、天气和设备年限等数据，汇集到 Amazon S3 等集中式存储中。
3. **数据准备（预处理）。** 清理缺失值、统一单位、关联多源数据，并划分为训练集、验证集和测试集。
4. **特征工程。** 将原始数据转化为模型可以学习的输入特征，例如“30 天平均油温”或“距离上次检修的天数”。特征可以存储并在特征存储（feature store）中共享。
5. **数据标注。** 对于监督学习，每条训练样本都需要正确答案。在此场景中即：该变压器在采集读数后的 90 天内是否发生故障。
6. **模型训练。** 在训练数据上运行算法。
7. **超参数调优。** 尝试不同的算法设置（例如树深度或学习率），并保留效果最佳的组合。
8. **模型评估。** 使用在问题构建阶段选定的指标，在模型未见过的数据上评估性能。
9. **模型部署。** 将模型发布以供推理使用，形式可以是终端节点、批处理作业或 API。
10. **监控与反馈。** 观察模型在生产环境中的表现，检测数据或质量漂移，并将新的有标签数据回流用于重新训练。

ML 管道是一个闭环，而非单向直线。监控结果会促使工作回流到数据收集和重新训练阶段。

### 各阶段对应的 AWS 服务

| 阶段 | AWS 服务或功能 |
|---|---|
| 收集与存储数据 | Amazon S3、AWS Glue |
| 准备数据 | SageMaker Data Wrangler、AWS Glue |
| 存储与共享特征 | SageMaker Feature Store |
| 标注数据 | SageMaker Ground Truth |
| 训练与调优 | SageMaker AI 训练作业、自动模型调优 |
| 无代码构建模型 | SageMaker Canvas |
| 预训练与开放模型 | SageMaker JumpStart、Amazon Bedrock |
| 注册与审批模型 | SageMaker Model Registry |
| 部署模型 | SageMaker AI 终端节点、批量转换 |
| 监控模型 | SageMaker Model Monitor |
| 自动化整个流程 | SageMaker Pipelines |

考试指南还提到了 **Amazon Quick**（面向业务用户处理数据、报表和 AI 助手的工作区）以及 **Kiro**（面向开发人员协助编写和修改代码的 AWS AI 工具）。您只需识别它们的定位：Quick 面向业务用户，Kiro 面向开发人员，而 Bedrock 和 SageMaker AI 用于构建和运行模型。

### 模型的来源

- **开源或第三方预训练模型。** 从他人在大规模数据上训练好的模型起步。SageMaker JumpStart 和 Amazon Bedrock 提供了大量此类模型，可节省时间和训练成本。
- **微调模型（Fine-tuned models）。** 获取预训练模型后，使用您自己的数据针对特定任务继续训练。
- **从零开始训练的自定义模型。** 使用自有数据自行构建模型。对于变压器故障预测这类表格数据问题，这种方式很常见且成本可控；但对于大型基础模型，从零开始训练往往得不偿失。

### 在生产环境中使用模型的方式

| 选项 | 含义 | 权衡取舍 |
|---|---|---|
| 托管 API 服务 | 调用由提供商托管的模型，例如 Amazon Bedrock 中的基础模型 | 无需运维基础设施、按使用量付费；对运行时环境的控制力较低 |
| 自托管 API | 将模型部署在您自己的终端节点上，例如 SageMaker AI 终端节点或自运维容器 | 拥有完全控制权和定制能力；需要自行规划容量、扩展、打补丁并为所配容量付费 |

## 实践运作方式

架构师为第二阶段编写了生命周期计划。

```text
变压器故障预测模型：生命周期计划（工单 OPS-3310）

业务目标   在 12 个月内将计划外变压器停电减少 20%
问题构建   二元分类：90 天内是否故障（是/否），每周为每台设备评分
数据收集   SCADA 传感器导出 + 维护系统 + 天气数据 -> s3://grid-ml-raw/
数据准备   Glue 夜间作业：清洗、关联，并按设备每周聚合
特征工程   oil_temp_avg_30d、load_peak_7d、age_years、days_since_service
           -> SageMaker Feature Store（与可靠性团队共享）
数据标注   来自停电记录：failed_within_90d = 1 / 0
模型训练   SageMaker AI 训练作业，XGBoost 内置算法，围绕召回率调优
模型评估   留出 2025 年数据，要求精确率 0.30 时召回率不低于 0.75
模型注册   SageMaker Model Registry，状态为 PendingManualApproval
模型部署   每周一 05:00 执行批量转换 -> 生成现场运维团队清单
模型监控   SageMaker Model Monitor 监控输入数据；每季度复核召回率
重新训练   每季度一次，或在触发漂移告警时执行
```

### 为何在此选择批量转换与自托管

现场运维团队在周一早晨安排当周工作，没有人需要毫秒级返回评分，因此每周一次的批量转换比实时终端节点更经济。该模型是基于公用事业公司自有数据训练的自定义 XGBoost 模型，因此自托管在 SageMaker AI 上，而非调用托管 FM API。

### 各阶段职责归属

计划为每个阶段都明确了负责人：数据工程团队负责数据收集与准备，数据科学家负责训练与评估，运营经理在模型注册表中审批模型，平台团队负责部署与监控。清晰的职责划分正是将笔记本实验转化为生产产品的关键。

### 案例解析：让生命周期交接过程可审计

公用事业公司的 notebook 目前只是实验，还不是生产流程。在界定阶段，写明故障时间范围、评分频率和业务指标，使数据管道与评估服务于同一目标。为每个数据源指定负责人，并保存可复现的数据快照或版本引用。准备阶段应记录数据连接、缺失值和特征计算方式，确保下一次运行产生可比较的输入。训练记录必须把代码、数据和参数关联到模型产物。评估应使用留出样本，并采用能够体现漏报故障与不必要检查的运营成本的指标。部署前，记录由谁审核结果并批准晋级。发布后，在每个评分中记录模型版本，并根据基准监控输入数据和模型质量。监控到变化时应创建审核任务，不应悄悄重新训练并替换已部署产物。团队的责任分工表应涵盖数据收集、特征、训练、审批、端点或批处理运行以及重新训练。这些记录让运营人员能够说明每周清单由哪个模型生成、复现结果并回滚效果不佳的版本。记录也能揭示模型输出是否仍值得投入数据收集和处理成本。

### 发布审核：保留回滚路径

公用事业公司应将候选模型的结果与当前运营流程比较，而不能只看 notebook 指标。记录预期的每周清单规模、派遣人员检查正常变压器的成本，以及漏掉即将发生的故障的风险。保留之前获批的模型，以便新版本产生意外变化时回滚。评分清单应标明模型版本和生成时间；现场反馈只有经过验证并标注后，才能反馈给团队。这些决策把技术监控与明确负责的服务负责人联系起来，并为质量变化时的实际应对提供依据。

:::predict 变压器模型在 notebook 中表现不错，但没人能指出生产负责人，也无法复现训练过程；第二阶段应要求提供哪些生命周期证据？
要求建立可重复且带版本记录的管道，从数据收集和准备一直涵盖特征、标签、训练、调优及留出评估。登记模型并指定审批人，在评分中记录已部署版本，分配监控和重新训练负责人，并定义能够证明持续使用合理性的运营指标。
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "将变压器 notebook 转为受控的生产模型",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "公用事业公司有一个有前景的 notebook，但无法复现训练过程，也无法说出模型负责人。第二阶段计划应首先建立什么？",
      "choices": [
        {
          "label": "在可重复的管道中为数据、代码、特征和训练配置记录版本，并为各阶段指定负责人。",
          "verdict": "best",
          "outcome": "团队能够复现一次运行，并明确每个交接环节由谁负责。",
          "explain": "单独的 notebook 无法记录可重复的生产流程。将输入、代码、设置和责任人关联起来，训练过程才可追溯。",
          "next": "promote"
        },
        {
          "label": "直接部署 notebook 的输出，让每个现场班组自行判断哪份评分清单是当前版本。",
          "verdict": "avoid",
          "outcome": "不同班组可能依据未经追踪的模型产物采取行动，且没有可复现的评估或明确负责人。",
          "explain": "生产环境要求明确模型版本、受控部署和清晰的责任归属。非正式分发无法提供生命周期证据。"
        }
      ]
    },
    "promote": {
      "prompt": "可重复的运行生成了一个候选模型。现场人员使用其每周评分前，应经过什么关卡？",
      "choices": [
        {
          "label": "使用留出数据按照商定的故障指标进行评估，登记候选模型，并要求指定审批人批准后再部署。",
          "verdict": "best",
          "outcome": "晋级的模型产物有记录在案的证据，也有明确负责的审批人。",
          "explain": "留出评估用于检查泛化能力，登记和审批则使生产模型的选择可审计。所用指标应体现既定的运营目标。"
        },
        {
          "label": "因为最近的训练日期说明准确度更高，所以晋级最新一次运行的模型。",
          "verdict": "avoid",
          "outcome": "即使没有证据证明质量达到公用事业公司的要求，较新的模型也可能被提供给现场人员使用。",
          "explain": "新近程度不等于评估结果。晋级前要在未见数据上比较候选模型的表现，并保留审批记录。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **跳过问题构建阶段。** 如果没有明确的目标和成功指标，团队就无法判断模型是否达标。
- **将测试数据泄漏到训练过程中。** 如果测试集影响了训练或特征设计，评估分数会虚高于真实表现。
- **把部署视为终点。** 随着数据分布变化，模型性能会逐渐退化，监控和重新训练是生命周期的必要组成部分。
- **从零开始训练基础模型。** 应从预训练模型起步再进行适配，完整预训练的成本要高得多。
- **混淆 Ground Truth 与 Model Monitor。** Ground Truth 用于训练前的数据标注，Model Monitor 用于部署后的模型监控。
:::

:::exam-lens 考试重点
- 按顺序排列 ML 管道的各个阶段，并说明每个阶段的产出。
- 说出支持特定阶段的 AWS 服务（Ground Truth、Feature Store、Data Wrangler、Model Registry、Model Monitor、Pipelines）。
- 描述模型来源：预训练开源模型、微调模型以及自定义训练模型。
- 比较生产环境中使用模型的托管 API 服务与自托管 API 两种方式。
- 识别 Amazon Bedrock、SageMaker AI、Amazon Quick 和 Kiro 各自的定位。
:::

## 总结

- ML 生命周期从业务目标出发，历经数据、特征、训练、评估、部署直至监控，并形成闭环回流。
- SageMaker AI 覆盖大部分阶段：Ground Truth、Feature Store、训练、Model Registry、终端节点、Model Monitor、Pipelines。
- 模型来源包括预训练模型、微调模型和自定义训练模型。
- 托管 API 省去基础设施运维工作，自托管终端节点则以更多运维投入换取更高控制权。
- 为每个阶段指定明确负责人，确保模型持续得到维护。
