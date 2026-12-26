---
id: aip-l-1.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.1
lang: zh-hans
title: 概念验证与 AWS Well-Architected 透镜的标准化审查
summary: 借助 Amazon Bedrock Playground 和 API 快速入门验证生成式 AI 的可行性，并在 AWS Well-Architected Tool 中标准化架构审查。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - experiment with foundation models
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - AmazonBedrockFullAccess
  - temporary credentials
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: 'Generative AI Lens: AWS Well-Architected Framework'
  checked: 2026-12-06
  expect:
  - AWS Well-Architected Tool
  - continuous improvement
- url: https://docs.aws.amazon.com/wellarchitected/latest/userguide/lenses.html
  title: Using lenses in AWS WA Tool
  checked: 2026-12-06
  expect:
  - Lens Catalog
  - maximum of 20 lenses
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
一支零售工程团队需要一个为期两周的概念验证（PoC），以测试 Amazon Bedrock 模型能否起草准确的客户服务回复并对退货进行分类。开发人员希望先在浏览器中快速测试，随后再从本地工作站和 Amazon SageMaker AI 笔记本中使用 Python 脚本进行测试。与此同时，云架构委员会要求，任何 PoC 在迁移到生产环境之前都必须经过可重复的审查流程，以免各团队自行拟定不一致的安全或成本检查清单。
:::

## 核心知识

### 在控制台 Playground 中快速实验

Amazon Bedrock 控制台包含 Playground，构建者无需编写代码即可交互式地试验基础模型。借助 Playground，您可以并排调整提示词、模型配置和推理参数，观察不同模型在代表性测试输入上的表现。

在围绕控制台制定 PoC 计划之前，请先了解一项已有文档说明的限制：控制台 Playground 不支持自定义模型，例如经过微调的图像生成模型。一旦 PoC 使用了带 Provisioned Throughput 的自定义模型，就必须通过 API 以编程方式调用该模型。

### 转向 API 以验证 PoC

要在代码中验证集成，AWS 提供了 AWS CLI、AWS SDK 以及 Amazon SageMaker AI 笔记本。AWS SDK 会自动处理三项繁重的工作：对服务请求进行加密签名、重试失败的请求，以及处理错误响应。

PoC 的身份验证方式取决于您的安全态势：

- **30 天 Amazon Bedrock API 密钥。** 适用于快速的初始 API 测试，让您能够尽快完成第一次调用。
- **IAM 角色与 IAM Identity Center。** 推荐用于更强的安全性。IAM 角色以及在 AWS IAM Identity Center 中管理的工作人员身份，均使用临时凭证对发往 AWS CLI、AWS SDK 和 AWS API 的编程请求进行签名。
- **IAM 用户访问密钥（仅作为备选）。** 如果 PoC 环境必须使用 IAM 用户访问密钥，请将其视为长期凭证并限制风险。IAM 建议将访问密钥的有效期限制为 12 小时，AWS 建议附加一个内联拒绝策略，并使用 `aws:CurrentTime` 上的 `DateGreaterThan` 使密钥自动过期。切勿使用根用户凭证，切勿在应用文件中存储明文密钥，并请记住共享的 AWS 凭证文件会以明文形式保存密钥。

要授权 IAM 用户或角色调用 Amazon Bedrock API，可在早期实验阶段附加 `AmazonBedrockFullAccess` AWS 托管策略。如果该主体还需要订阅第三方模型，请附加一个内联策略，授予 `aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe` 和 `aws-marketplace:Unsubscribe` 权限。PoC 结束后，请将 `AmazonBedrockFullAccess` 替换为最小权限，并删除临时 IAM 用户。

### 使用 AWS WA Tool 透镜实现标准化审查

PoC 证明技术可行性之后，团队在投入生产之前需要一致的治理。在 AWS Well-Architected Tool（AWS WA Tool）中，透镜让您可以依据已记录的最佳实践衡量架构，并生成改进计划。每个已定义的工作负载都会自动获得 AWS Well-Architected 框架透镜。

AWS WA Tool 支持两类透镜：

- **Lens Catalog 透镜。** 由 AWS 创建和维护的官方透镜，无需安装即可立即使用。
- **自定义透镜。** 由用户定义，包含自定义支柱、问题、最佳实践和改进计划，并可在多个 AWS 账户之间共享。

您可以一次为工作负载添加五个透镜，单个工作负载最多可应用 20 个透镜。如果从工作负载中移除某个透镜，AWS WA Tool 会保留相关数据，并在您之后重新添加该透镜时恢复这些数据。

### 在整个生命周期中应用生成式 AI 透镜

由于生成式 AI 透镜以自定义透镜的形式提供，您需要从公共 AWS Well-Architected 自定义透镜 GitHub 仓库下载，然后将其导入 AWS WA Tool。导入后，架构师即可借助它审查涵盖全部六个生命周期阶段（范围界定、模型选择、定制、开发、部署和持续改进）的工作负载。

在 PoC 签收和生产就绪审查期间，该透镜可帮助团队围绕已记录的运营与性能目标建立可重复的成功标准：实现稳定的模型输出质量，维持可接受的性能水平，平衡推理的成本与性能，保护端点，并验证负责任 AI 控制措施。团队还可以创建针对内部合规标准定制的组织级透镜，并在各账户之间共享，以统一从 PoC 到生产的关卡。

|| 方法 | 最佳阶段 | 凭证模式 | 主要限制或约束 |
||---|---|---|---|
|| 控制台 Playground | 初始提示词和模型探索 | 控制台会话 | 不支持自定义模型 |
|| API 密钥快速入门 | 首次编程调用 | 30 天 API 密钥 | 适用于快速入门，不适用于严格的企业治理 |
|| 使用 IAM 的 AWS SDK 或 CLI | 应用 PoC 与自动化 | IAM 角色或 Identity Center 临时凭证 | 避免明文密钥或永不过期的用户密钥 |
|| WA Tool 生成式 AI 透镜 | 架构与就绪审查 | AWS WA Tool 工作负载治理 | 必须作为自定义透镜从 GitHub 导入 |

## 实践运作方式

零售团队首先在控制台 Playground 中使用基座模型，验证示例客户邮件的提示词质量。提示词稳定后，开发人员借助 IAM Identity Center 的临时凭证，在 SageMaker AI 笔记本中使用 `boto3` 运行自动化评估。

当一条隔离的测试流水线临时需要 IAM 用户访问密钥时，安全工程师会附加一个内联过期策略，使该密钥无法在两周的 PoC 窗口之后继续使用；同时附加一个用于模型订阅的内联策略，并与 `AmazonBedrockFullAccess` 并存：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "TimeBoundAccess",
      "Effect": "Deny",
      "Action": "*",
      "Resource": "*",
      "Condition": {
        "DateGreaterThan": {
          "aws:CurrentTime": "2026-12-20T00:00:00Z"
        }
      }
    },
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

请注意一个关键的 IAM 细节：带有 `DateGreaterThan` 的显式 `Deny` 会在时间戳过期后阻止所有操作，而 `AmazonBedrockFullAccess` 和 `MarketplaceBedrock` 则在测试窗口期间允许使用 Bedrock 并订阅模型。投产之前，架构师会将生成式 AI 透镜导入 AWS WA Tool，将其添加到工作负载中（保持在 20 个透镜的上限之内），并记录审查结果和改进计划，涵盖安全性、可靠性、成本优化和卓越运营。

:::predict Playground 试用对 18 个（共 20 个）经过评审的策略提示答对了，但使用的是粘贴的摘录和一个操作员账户。这足以批准投入生产吗？
不够。该结果只能支持有限的质量比较，不能证明已具备生产就绪条件。应使用维护中的手册来源测试检索，并在批准前检查应用凭证、权限、运维行为和其余失败案例。
:::

有用的概念验证应记录每次试验的确切问题、模型标识符、推理设置、输入版本和评审结果。比较集应足够小，便于评审人员检查，同时包含常规请求和已知难例。Playground 结果可以揭示模型是否遵循指定格式，或是否遗漏必填字段。但它本身不能证明并发负载下的生产行为、服务级别，或对业务系统的安全访问。只有团队能够说明哪些证据支持下一项决策后，才从控制台探索转到 API quickstart。

进行 Well-Architected 评审时，为每项发现指定负责人和证据来源。关于回答质量的发现可以指向经过评审的评估集。关于凭证的发现应指向应用预期的访问方式和最小必要权限。关于容量的发现应说明预期流量及其测量依据。这样在模型、提示或数据源变更时，评审仍可重复进行。原型数据必须适合当前环境，并记录生产部署前必须替换的内容。

```oca-lab
{
  "id": "aip11b-branch-01",
  "type": "branch",
  "title": "评审运维决策",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "原型根据粘贴的手册文本回答策略问题。要认定它已具备生产就绪条件，应先收集哪些证据？",
      "choices": [
        {
          "label": "使用维护中的来源测试经过评审的问题，并检查访问和运维要求。",
          "verdict": "best",
          "outcome": "评审会检查依据来源和生产责任。",
          "explain": "Playground 试用成功不能证明来源是最新的，也不能证明已具备部署条件。",
          "next": "second"
        },
        {
          "label": "演示看起来可信，所以批准。",
          "verdict": "avoid",
          "outcome": "重要的生产证据仍未经过测试。",
          "explain": "小型演示并不等于完整的架构评审。"
        }
      ]
    },
    "second": {
      "prompt": "评估结果可接受，但有一次失败涉及必填响应字段。下一步应做什么？",
      "choices": [
        {
          "label": "记录失败，修正或否决候选方案，然后重新运行经过评审的案例集。",
          "verdict": "best",
          "outcome": "该决策与明确的验收条件关联。",
          "explain": "必填字段属于响应契约的一部分。"
        },
        {
          "label": "忽略这一个案例并立即批准。",
          "verdict": "avoid",
          "outcome": "已知的契约失败会进入生产环境。",
          "explain": "平均值不能抵消必需条件未满足的问题。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **尝试在控制台 Playground 中测试自定义模型。** 控制台 Playground 不支持自定义模型；应通过 API 调用带 Provisioned Throughput 的自定义模型。
- **将凭证提交到 PoC 代码仓库。** 切勿在项目目录中放置明文访问密钥或凭证文件，开发时也切勿使用根用户凭证。
- **保留 `AmazonBedrockFullAccess` 和长期 IAM 密钥。** 应将 `AmazonBedrockFullAccess` 替换为限定范围的策略，使用 `aws:CurrentTime` 让临时 IAM 用户密钥过期，并在测试结束后删除测试 IAM 用户。
- **跳过第三方模型的模型市场权限。** 订阅提供商模型的主体需要 `aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe` 和 `aws-marketplace:Unsubscribe`。
- **将 WA Tool 审查视为一次性事件。** 生成式 AI 透镜包含持续改进的内容；随着模型、提示词和定制需求的演变，应重新评估工作负载。
:::

:::exam-lens 考试重点
- 了解控制台 Playground 支持以交互方式测试提示词和推理参数，但自定义模型需要带 Provisioned Throughput 的编程式 API 调用。
- 优先使用临时凭证（IAM 角色或 IAM Identity Center），而非长期 IAM 用户访问密钥；如果必须使用访问密钥，请使用 `aws:CurrentTime` 上的 `DateGreaterThan` 强制设置过期时间。
- 掌握 AWS WA Tool 透镜机制：Well-Architected 框架透镜会自动应用，Lens Catalog 透镜由 AWS 维护，自定义透镜由用户定义并可跨账户共享，每次可添加 5 个，每个工作负载最多 20 个。
- 记住，生成式 AI 透镜需要从公共 AWS Well-Architected 自定义透镜 GitHub 仓库导入到 AWS WA Tool 中。
:::

## 总结

- 先在 Amazon Bedrock 控制台 Playground 中探索 PoC，快速迭代提示词和参数；在进行自动化测试和自定义模型开发时，再切换到 SDK 或笔记本。
- 使用 AWS SDK 自动完成请求的加密签名、重试和错误处理。
- 为编程式 PoC 访问使用 IAM 角色或 IAM Identity Center 的临时凭证；如果无法避免使用短期 IAM 用户密钥，则应用 `aws:CurrentTime` 过期策略。
- 将生成式 AI 透镜作为自定义透镜导入 AWS Well-Architected Tool，以便在各团队和各账户之间开展一致、可重复的架构审查。
