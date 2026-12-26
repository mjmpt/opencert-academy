---
id: aip-l-2.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: zh-hans
title: Bedrock 开发者工具：Q Developer、API 密钥、CloudFormation 与 Playground
summary: 使用 Amazon Q Developer、Bedrock Playground、AWS SDK、短期与长期 API 密钥以及 CloudFormation 模板，实现可重复的 Bedrock 部署。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/amazonq/latest/qdeveloper-ug/what-is.html
  title: What is Amazon Q Developer?
  checked: 2026-12-06
  expect:
  - inline code completions
  - AWS Builder ID
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - control-plane resources
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - console playgrounds
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - Cryptographically sign
  - IAM Identity Center
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
  title: API keys
  checked: 2026-12-06
  expect:
  - Amazon Bedrock API keys
  - bearer token instead of AWS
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
一个刚组建的工程团队正在 Amazon Bedrock 上构建其第一个生成式 AI 应用。开发人员希望在控制台中快速迭代提示词，在编写 Python 服务时获得 IDE 代码辅助，在第一天无需配置完整的 IAM Identity Center 配置文件即可进行本地 API 快速测试，并希望拥有一条可重复的基础设施即代码流水线，将代理、知识库、流和护栏从开发环境推进到生产环境。在一次架构评审中，一位开发人员询问为什么微调后的模型没有出现在控制台 Playground 中；安全团队则标记出一份草稿脚本，其中硬编码了 IAM 用户访问密钥。您需要为每个阶段选择合适的开发者工具，并建立安全的凭据和基础设施实践。
:::

## 核心知识

### IDE 中的 Amazon Q Developer

Amazon Q Developer 是一款基于 Amazon Bedrock 构建的生成式 AI 对话助手（包括 Bedrock 自动滥用检测），并融合了 AWS 架构、文档、资源和最佳实践知识。在受支持的 IDE 中（Visual Studio Code、JetBrains IDE、通过 AWS Toolkit 使用的 Visual Studio，以及处于预览阶段的 Eclipse），开发人员可以就代码进行对话、接收行内代码补全、生成全新代码、扫描安全漏洞，并执行代码升级、调试和优化。个人开发人员可以使用 AWS Builder ID 免费登录，无需 AWS 账户；组织则可以使用 Amazon Q Developer Pro 订阅。请注意 AWS 记载的两项产品更新：AWS 管理控制台中原先标记为 Q Developer 的控制台聊天体验，现已更名为 AWS assistant；此外，AWS 计划于 2027 年 4 月 30 日停止支持 Amazon Q Developer IDE 插件，并推荐使用 Kiro 来进行代理式编码、聊天和 MCP 支持。

### Bedrock 控制台 Playground

Amazon Bedrock 控制台内置了 Playground，可在编写应用程序代码之前，针对受支持的基础模型快速进行提示词实验和响应测试。但 Playground 有一项明确的限制：**自定义模型**（例如微调的图像生成模型）不受控制台 Playground 支持。一旦您定制了模型并为其购买了预置吞吐量，就必须通过 Bedrock API 以编程方式测试和调用它，而不能通过控制台 Playground。

### AWS SDK、CLI 与编程凭据卫生

要从控制台测试过渡到应用程序代码，AWS 提供了 AWS 命令行界面（AWS CLI）、各编程语言的 AWS SDK，以及 Amazon SageMaker AI 笔记本。AWS SDK 通过在每次请求中自动处理三项核心任务，消除了大量样板代码：

1. **对服务请求进行加密签名**（SigV4）。
2. **根据已配置的重试模式和退避规则重试失败的请求**。
3. **以语言原生的异常类型处理错误响应**。

编程访问应遵循严格的凭据卫生准则。切勿使用 AWS 账户根用户凭据进行开发或应用程序调用；为根用户启用 MFA，并仅将其保留给必须使用根用户的任务。切勿在应用程序代码仓库中嵌入字面的访问密钥或凭据文件。优先通过 IAM 角色获取临时凭据（适用于计算环境），或通过 AWS IAM Identity Center 获取工作人员身份（适用于使用 CLI 或 SDK 的开发人员）。如果暂时无法避免使用 IAM 用户访问密钥，请使用以 `aws:CurrentTime` 为条件的内联拒绝策略来限制其有效期（IAM 建议将密钥限制在 12 小时内），并在临时凭据就绪后删除该 IAM 用户。若要让开发人员角色或用户在调用 Bedrock 的同时订阅基于 Marketplace 的模型，请在 Bedrock 权限（例如 `AmazonBedrockFullAccess` 或最小权限范围的策略）之外，附加 `aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe` 和 `aws-marketplace:Unsubscribe` 权限。

### 用于快速测试与生产环境的 Bedrock API 密钥

Amazon Bedrock API 密钥允许 HTTP 或 SDK 请求通过不记名令牌进行身份验证（使用 `AWS_BEARER_TOKEN_BEDROCK` 环境变量或 `Authorization: Bearer` 标头），而无需在客户端配置 SigV4 IAM 凭据。正如 API 密钥文档所述，**长期 API 密钥**通过 `iam:CreateServiceSpecificCredential`（`ServiceName="bedrock.amazonaws.com"`）与 IAM 用户绑定，仅用于快速探索，绝不用于生产环境。**短期 API 密钥**继承调用方 IAM 主体的权限，最长 12 小时（或会话结束）后过期，仅限于一个 AWS 区域，并可通过 `aws-bedrock-token-generator`（`provide_token()`）自动刷新，因此在生产环境中需要不记名令牌身份验证时较为适用。

### 使用 AWS CloudFormation 的基础设施即代码

手动在控制台中进行配置适用于单个原型，但要在多个账户和区域之间可靠地推广生成式 AI 技术栈，就需要使用 AWS CloudFormation。在 CloudFormation 模板中只需描述一次资源，团队即可在开发、预发布和生产账户中反复预置完全相同的配置。Amazon Bedrock 提供两个 CloudFormation 资源命名空间：

- **`AWS::Bedrock`**：用于控制平面资源，包括代理、知识库、流、护栏和提示词。
- **`AWS::BedrockMantle`**：用于管理 `bedrock-mantle` 端点上的项目。

将 CloudFormation 模板与带版本的提示词管理、Bedrock Flows 和护栏结合使用，可确保部署可重复、可审计，并且不会因控制台手动修改而产生偏差。

## 实践运作方式

对于团队的本地快速入门阶段，可为开发人员授予临时的 IAM Identity Center 访问权限，或让他们使用从其活动 IAM 会话生成的短期令牌安全地测试不记名身份验证，而不是嵌入 IAM 用户访问密钥。同时，对任何遗留的 IAM 测试用户实施有时间限制的保护措施，或通过 IAM JSON 策略干净地授予 Marketplace 订阅权限：

```json
{
  "Version": "2012-10-17",
  "Statement": [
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

当开发人员需要在 Python 中进行快速的不记名令牌调用，又不希望将凭据提交到 Git 时，可以从活动会话生成短期密钥，并通过 `AWS_BEARER_TOKEN_BEDROCK` 或令牌生成器辅助函数传递该密钥：

```python
import os
import boto3
from aws_bedrock_token_generator import provide_token

MODEL_ID = "MODEL_ID"

os.environ["AWS_BEARER_TOKEN_BEDROCK"] = provide_token()

client = boto3.client("bedrock-runtime", region_name="us-east-1")
response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "List three Bedrock developer tools."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

提示词和护栏通过测试之后，请将控制平面组件（位于 `AWS::Bedrock` 下）以及所有 Mantle 项目资源（位于 `AWS::BedrockMantle` 下）编码到 CloudFormation 模板中，使预发布和生产环境的技术栈能够在各区域和各账户之间完全一致地部署。

### 选择合适的 Bedrock 开发者工具

|| 工具 | 阶段 | 主要能力 | 关键限制或规则 |
||---|---|---|---|
|| Bedrock Playground | 早期原型设计 | 控制台中的交互式提示词测试 | 不支持自定义模型 |
|| Amazon Q Developer（IDE） | 实现与重构 | 代码补全、聊天、安全扫描、升级 | IDE 插件将于 2027 年 4 月 30 日停止支持 |
|| 短期 API 密钥 | 快速 API 测试或不记名身份验证 | 自动刷新、最长 12 小时的不记名令牌 | 仅限于生成它时所在的区域 |
|| 长期 API 密钥 | 仅限个人探索 | IAM 用户的服务专用凭据 | 不建议用于生产工作负载 |
|| AWS SDK 与 CLI | 应用集成 | 自动请求签名、重试、错误处理 | 优先使用 IAM 角色或 Identity Center 凭据 |
|| AWS CloudFormation | 预发布与生产发布 | 可重复的模板（`AWS::Bedrock`、`AWS::BedrockMantle`） | 涵盖控制平面和 Mantle 项目资源 |

:::predict 证据：服务需要从受管运行时访问 Bedrock，但部署审查不允许将长期 API key 存储在容器环境变量中。哪种凭证模式合适？
使用分配给运行时的 IAM 角色，并仅授予服务所需的 Bedrock actions 和 resources。让 AWS SDK 获取临时角色凭证。这样无需分发长期 bearer key，并可通过常规 IAM 策略流程审查访问权限。
:::

:::warning 常见误区
- **试图在控制台 Playground 中测试自定义模型。** 带有预置吞吐量的微调或自定义模型不受 Playground 支持，必须通过 API 以编程方式调用。
- **在代码中硬编码 IAM 用户访问密钥或长期 Bedrock API 密钥。** 源文件或共享的明文凭据文件存在泄露风险；应使用 IAM 角色、IAM Identity Center 或自动刷新的短期令牌。
- **忘记为第三方模型配置 AWS Marketplace 权限。** 即使拥有 `AmazonBedrockFullAccess`，订阅模型仍需要 `aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe` 和 `aws-marketplace:Unsubscribe` 权限。
- **在生产环境中手动创建 Bedrock 资源。** 通过控制台逐步点击会导致各环境之间出现配置偏差；应在 `AWS::Bedrock` CloudFormation 模板中定义代理、知识库、流、护栏和提示词。
- **在不同 AWS 区域之间复用同一个短期 API 密钥。** 短期密钥仅在生成它的区域内有效；切换区域时应生成新的令牌。
:::

:::exam-lens 考试重点
- 了解 AWS SDK 自动处理的内容（加密签名、重试、错误处理），以及推荐的凭据层级（优先使用 IAM 角色和 IAM Identity Center，而非 IAM 用户密钥，且绝不使用根用户）。
- 了解控制台 Playground 不包含自定义模型，自定义模型必须通过带有预置吞吐量的编程式 API 调用。
- 了解 Amazon Q Developer 在 IDE 中的作用（由 Bedrock 提供支持、Builder ID 登录、安全扫描、代码升级，以及 2027 年 4 月 30 日 IDE 插件停止支持并过渡到 Kiro）。
- 了解 Bedrock 的两个 CloudFormation 命名空间（用于代理、知识库、流、护栏和提示词的 `AWS::Bedrock`，以及用于 Mantle 项目的 `AWS::BedrockMantle`）。
- 了解短期与长期 Bedrock API 密钥的区别，以及 Marketplace 订阅权限如何与 IAM 配合工作。
:::

## 总结

- 使用控制台 Playground 进行快速的基础模型原型设计，在评估自定义模型时则切换为编程式 API 调用。
- 在 IDE 中使用 Amazon Q Developer 进行代码生成、安全扫描、调试和升级，并注意控制台体验现已更名为 AWS assistant。
- 依赖 AWS SDK 实现自动请求签名、重试和错误处理，并通过 IAM 角色、IAM Identity Center 或短期不记名令牌进行身份验证，而非使用静态密钥。
- 将长期 Bedrock API 密钥严格视为探索性工具，并在共享环境中强制使用短期密钥或 IAM 角色身份验证。
- 使用 AWS CloudFormation 预置控制平面 Bedrock 资源（`AWS::Bedrock`）和 Mantle 项目（`AWS::BedrockMantle`），以实现跨多个账户和区域的一致部署。
