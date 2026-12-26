---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: zh-hans
title: 用于构建 GenAI 应用的 AWS 服务、基础设施及其成本权衡
summary: 各 AWS 服务适配的 GenAI 需求（Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick、Kiro）、托管服务的优势，以及按需、批量、预置吞吐量、区域和自定义模型如何影响成本。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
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
一家中型保险公司批准了四个 GenAI 创意，但仅有一个小型平台团队。理赔部门希望构建文档摘要工具；数据科学团队希望试验一个可供内部审查的开放权重模型；IT 部门希望构建能够自动提交服务台工单的内部代理；业务分析师希望用自然语言查询数据。平台负责人必须推荐应采用的 AWS 服务，而财务合作伙伴要求在任何系统上线前先给出成本模型：“我们需要支付哪些费用、何时产生费用，以及用量翻倍时账单会如何变化？”
:::

## 核心知识

### AWS 上主要的 GenAI 选项

| 服务 | 定位 | 最适用场景 |
|---|---|---|
| Amazon Bedrock | 完全托管服务，通过单一 API 调用来自 AWS 及其他提供商的基础模型，内置 Knowledge Bases、Guardrails、评估与模型定制能力 | 大多数 GenAI 应用：无需管理基础设施即可调用 FM |
| Amazon SageMaker AI | 在您选择的实例上构建、训练、微调和托管模型的平台 | 需要对模型、训练和托管拥有完全控制权 |
| SageMaker JumpStart | SageMaker AI 内的模型中心，提供可在您账户中部署和微调的预训练和开放模型 | 在自有终端节点上试验开放模型 |
| Amazon Bedrock AgentCore | 用于大规模部署和运维代理的平台服务（Runtime、Memory、Gateway、Identity、Policy、Observability） | 基于任意框架或模型的生产级代理 |
| Strands Agents | AWS 推出的开源 SDK，用于以代码方式构建代理 | 编写可运行于 AgentCore 或其他环境的代理逻辑 |
| Amazon Quick | 面向业务用户的 AI 工作区：研究分析、自动化流程、仪表板与助手 | 业务用户无需编写代码即可结合企业数据使用 AI |
| Kiro | AWS AI 开发工具，借助代理协助编写和修改代码 | 开发人员构建应用程序 |

### AWS GenAI 服务的优势

- **易用性与更低的准入门槛**：通过 API 调用模型，无需自建 GPU 集群。
- **高效率与更快的上市速度**：托管功能（检索、护栏、评估）可替代数月的定制开发工作。
- **成本效益**：按需按使用量付费，原型开发阶段无需为闲置硬件买单。
- **满足业务目标的能力**：丰富的模型选择使您能够为每个用例匹配最合适的质量与价格。

### AWS 基础设施的优势

- **安全性**：IAM 访问控制、AWS KMS 加密、AWS PrivateLink 私有连接以及 AWS CloudTrail 日志记录。
- **合规性**：AWS 服务覆盖众多合规项目，相关报告可通过 AWS Artifact 获取。
- **责任共担**：AWS 保障云基础设施安全，您负责保护自身数据、访问权限、提示词和应用程序。
- **内容安全**：Amazon Bedrock Guardrails 等工具有助于过滤有害内容。
- **数据处理**：Amazon Bedrock 文档明确说明，模型提供商无法访问 Bedrock 模型部署账户中的客户提示词与模型输出。

### 成本权衡

| 选项 | 计费方式 | 权衡取舍 |
|---|---|---|
| 按需调用（On-demand） | 按输入和输出词元计费 | 无需承诺期限、按实际使用量付费；受配额和共享容量限制 |
| 批量推理（Batch inference） | 按词元计费，单价低于按需调用 | 结果稍后返回，适合大规模离线作业 |
| 预置吞吐量（Provisioned Throughput） | 按每模型单元每小时计费，可选 1 个月或 6 个月承诺期 | 为稳定的高吞吐提供有保障的容量；空闲时仍需付费；部分自定义模型强制要求 |
| 服务层级（Service tiers） | 优先（Priority）层级高于标准层级，弹性（Flex）层级更低 | 在价格与延迟优先级之间权衡 |
| 跨区域推理（Cross-Region inference） | 在地理范围内的多个区域间路由请求 | 提高可用性和吞吐量，但需核查数据驻留要求 |
| 自定义模型（Custom models） | 按处理词元收取训练费，外加每月模型存储费和推理费 | 任务表现更好，但增加了额外成本与维护工作 |
| 在 SageMaker AI 上自托管 | 按实例小时计费 | 拥有完全控制权，但无论是否有流量都需为已配容量付费 |

考试清单中的其他影响因素包括：**响应速度**（更快的模型和优先容量成本更高）、**可用性与冗余**（多区域设计成本更高）、**性能**（更大的模型单词元成本更高）以及**区域覆盖**（并非所有模型在每个区域都可用）。

## 实践运作方式

平台负责人起草了服务推荐方案与成本模型。

```text
GenAI 平台推荐方案（PLAT-58）

1. 理赔文档摘要工具
   服务：Amazon Bedrock，按需调用，中等规模文本模型
   历史理赔夜间积压处理：Bedrock 批量推理（单价更低）
2. 开放权重模型实验
   服务：SageMaker JumpStart，部署至数据科学账户中的 SageMaker AI 终端节点
   成本控制：每日 19:00 自动停止开发终端节点
3. 服务台代理
   服务：Strands Agents 代码运行于 AgentCore Runtime，通过 AgentCore Gateway 接入工单 API
4. 分析师数据问答
   服务：面向业务用户的 Amazon Quick

第 1 项的成本模型（月度）
  新增理赔：40,000 份 x（3,000 输入词元 + 400 输出词元）
  输入：1.2 亿词元    输出：1,600 万词元 -> 按需单价表 x 用量
  历史积压：一次性处理 200,000 份理赔 -> 采用折扣价的批量推理
  若用量翻倍：按需调用成本呈线性翻倍
  复核节点：当稳定用量超过与预置吞吐量的盈亏平衡点时，
            对比每模型单元 1 个月承诺期的价格与按需支出
```

### 解读盈亏平衡点

按需成本随词元数量呈直线增长；预置吞吐量则按每个模型单元收取固定小时费。在低流量或波动流量下，按需调用更便宜，因为空闲时不产生费用。在高且稳定的流量下，固定小时费可能低于按词元计费总额，并且还能保障容量。平台负责人设定了月度复核机制：当摘要工具的按需支出超过所需模型单元的费用时，团队即开展测试并决定是否切换。

### 区域选择

该保险公司必须将理赔数据保留在欧盟境内。团队选择了一个支持所选模型的欧盟区域；若启用跨区域推理，则选择欧盟地理配置文件，以确保请求始终留在欧盟区域内。

### 示例：为每种工作负载选择服务并比较费用

如果理赔量尚不确定，保险公司应先使用 Amazon Bedrock 按需推理运行理赔摘要器。这样在团队仍在衡量请求规模和输出质量时，无须为预置容量付费。如果旧理赔案件可以等到计划任务处理，批量推理可用于这部分积压任务。使用相同数量的文档、token 总量和验收检查来比较两种方案。只有当交付时限符合理赔运营需求时，较低的批量价格才有价值。

数据科学团队的需求不同：它希望检查和试验开放模型。SageMaker JumpStart 可以将选定模型部署到 SageMaker AI 端点。团队应将端点运行时长计入估算，因为端点闲置时也可能产生费用。为开发端点设置自动停止可减少闲置运行时间，而生产环境的可用性需要单独设计并评估成本。

对于服务台智能体，可以使用 Strands Agents 定义智能体逻辑，并由 AgentCore 运行和运维。Gateway 可以将工单 API 作为工具开放。平台团队仍负责工单创建相关的权限、身份验证和操作策略。需要面向业务用户的工作区时，Amazon Quick 比仅为提供自然语言访问而构建自定义智能体更合适。

月度审核应跟踪实际输入和输出 token、批量任务量、端点运行时长和响应时间。如果交互式用量趋于稳定，应将按需推理的实测费用与所需的 Provisioned Throughput 承诺进行比较。选择区域或跨区域推理配置文件前，应确认模型是否可用，以及保险公司的欧盟数据要求。建议应依据工作负载时效、控制要求和实测用量制定，而不是为所有团队选用同一种服务。

:::predict 理赔团队可以等到夜间处理积压案件，但新理赔需要即时响应，而且月度用量仍不确定。这两类工作负载适合哪些推理方式？
新理赔使用按需推理，并评估将批量推理用于积压案件，因为这些案件可以延迟处理。使用实际 token 用量和积压任务截止时间评估两者。在交互式需求稳定到足以证明按小时购买容量合理之前，不要承诺 Provisioned Throughput。
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "根据工作负载时效匹配服务成本",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "保险公司有需要交互式处理的新理赔，也有可在夜间完成的大量积压案件。月度用量尚无法预测。平台负责人应如何开始成本比较？",
      "choices": [
        {
          "label": "交互式请求采用按需推理，并比较夜间积压任务使用批量推理的方案。",
          "verdict": "best",
          "outcome": "按响应时限为每种工作负载选择服务，同时衡量实际用量。",
          "explain": "按需推理无需承诺容量，批量推理适合可以等待的任务。",
          "next": "endpoint-hours"
        },
        {
          "label": "在衡量需求之前，就为两种工作负载购买 Provisioned Throughput。",
          "verdict": "avoid",
          "outcome": "保险公司可能要为用量不确定的工作负载支付未使用的容量费用。",
          "explain": "在用量稳定之前，很难证明固定的按小时承诺是合理的。"
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "数据科学家将开放模型部署到 SageMaker AI 端点，以便在白天进行实验。夜间没有请求，但端点仍在运行。成本建议中应包含什么？",
      "choices": [
        {
          "label": "计入端点运行时长，并为开发用途设置获准的停止计划。",
          "verdict": "best",
          "outcome": "估算反映了容量占用时间，并消除了可避免的闲置运行时间。",
          "explain": "即使没有运行实验，端点运行时长也属于成本的一部分。"
        },
        {
          "label": "只计算科学家使用模型时生成的 token。",
          "verdict": "avoid",
          "outcome": "估算遗漏了端点闲置期间的费用。",
          "explain": "自托管端点容量可能按实例小时计费，即使没有流量也一样。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在试点阶段购买预置吞吐量。** 承诺期适合稳定且经过验证的流量，初期应从按需调用开始。
- **使用实时调用处理海量积压数据。** 当结果可以等待时，批量推理更经济。
- **忘记关闭 SageMaker AI 终端节点。** 自托管终端节点即使没有流量也会按小时计费。
- **假设每个模型在所有区域均可用。** 设计方案前务必核查模型可用性与数据驻留要求。
- **忽略客户自身的安全责任。** AWS 保障云基础设施安全，您负责保护数据、访问权限和应用程序。
:::

:::exam-lens 考试重点
- 将具体需求匹配到 Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick 或 Kiro。
- 阐明托管 GenAI 服务的优势：降低门槛、加快上线、提高效率、优化成本。
- 描述 AWS 基础设施在安全性、合规性和责任共担方面的优势。
- 比较按需调用、批量推理、预置吞吐量和自定义模型的成本，以及延迟、可用性和区域选择的影响。
:::

## 总结

- Bedrock 是使用多种 FM 的托管路径；SageMaker AI 和 JumpStart 提供对开放模型的完全控制。
- AgentCore 负责运维代理，Strands Agents 用于构建代理，Amazon Quick 服务业务用户，Kiro 服务开发人员。
- 按需调用按词元计费，批量推理适合更低成本的离线作业，预置吞吐量按小时购买固定容量。
- 自定义模型会增加训练和存储成本，自托管终端节点在空闲时也会持续计费。
- 区域、可用性和延迟方面的选择都会直接影响账单。
