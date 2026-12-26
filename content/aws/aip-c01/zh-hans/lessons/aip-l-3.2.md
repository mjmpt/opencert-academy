---
id: aip-l-3.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: zh-hans
title: Amazon Bedrock 中的数据安全：隔离、加密、VPC 与 IAM
summary: Amazon Bedrock 如何借助模型部署账户、AWS KMS 加密、Amazon VPC 与 AWS PrivateLink 端点以及最小权限 IAM 策略来保护客户数据。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
  title: Data protection
  checked: 2026-12-06
  expect:
  - Model Deployment Account
  - recommend TLS 1.3
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-encryption.html
  title: Data encryption
  checked: 2026-12-06
  expect:
  - customModelKmsKeyId field
  - customerEncryptionKeyArn field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
  title: Protect your data using Amazon VPC and AWS PrivateLink
  checked: 2026-12-06
  expect:
  - VPC Flow Logs
  - default DNS settings
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Enable Private DNS Name
  - VPC endpoint policy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/security_iam_id-based-policy-examples.html
  title: Identity-based policy examples for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - least-privilege permissions
  - IAM Access Analyzer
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
一个医疗科技团队正在将临床病历摘要服务从概念验证推进到 Amazon Bedrock 上的生产环境。在架构安全评审中，浮现出三项强制性控制要求。第一，法律顾问要求提供书面保证：第三方基础模型提供商无法读取患者的提示词、补全内容或 Bedrock 日志，并且传输过程中使用经 FIPS 140-3 验证的加密技术。第二，安全工程团队要求，对于自定义模型、代理、知识库摄取和评估作业，必须使用客户托管的 AWS KMS 密钥进行静态加密，并且私有应用子网零互联网出站流量。第三，IAM 审计发现，应用程序的 Lambda 执行角色附加了 `AmazonBedrockFullAccess` 托管策略，而不是一个仅限于已批准预置模型的限定范围策略。
:::

## 核心知识

### 共担责任与模型部署账户

Amazon Bedrock 的数据保护遵循 AWS 共担责任模型：AWS 负责保护全球基础设施和 Bedrock 服务，而您则控制自己的内容，并在您的 AWS 资源上配置安全设置。Bedrock 的一项核心架构保证是**模型部署账户**。在 Bedrock 运营的每个 AWS 区域中，Amazon Bedrock 服务团队为每个模型提供商拥有并运营一个相互隔离的模型部署账户。当提供商将模型交付给 AWS 时，Bedrock 会将提供商的推理与训练软件深度复制到该账户中。由于模型提供商无法访问模型部署账户，因此它们无法访问 Bedrock 日志、客户的提示词或补全内容。

在传输和运维规范方面，AWS 要求所有与 AWS 资源之间的通信至少使用 TLS 1.2，并推荐使用 TLS 1.3。当法规要求 CLI 或 API 调用使用经 FIPS 140-3 验证的加密模块时，请通过 FIPS 端点进行连接（在 `us-east-1`、`us-east-2`、`us-west-2`、`ca-central-1`、`us-gov-east-1` 和 `us-gov-west-1` 等受支持的区域中，使用 `bedrock-fips` 和 `bedrock-runtime-fips`）。AWS 还建议为账户启用 MFA，使用 AWS CloudTrail 审计活动，使用 Amazon Macie 发现敏感的 S3 数据，并且切勿将机密值（例如客户邮箱）放入资源标签或自由格式的 `Name` 字段中，因为这些字段可能出现在账单或诊断日志中。同样，切勿将凭据嵌入发送给外部服务器的 URL 中。

### 使用 AWS KMS 进行传输中与静态加密

AWS 内部所有跨网络的传输中数据均支持 TLS 1.2 加密，API 和控制台请求均通过 SSL/TLS 运行。当 Bedrock 在训练或部署期间访问您的资源时，它会承担您传递给该服务的 IAM 角色。

对于静态加密，AWS Key Management Service（AWS KMS）可保护 Bedrock 资源及其支持的数据存储。通过 API 而非控制台创建资源时，不同操作对客户托管 KMS 密钥使用不同的参数名称：

- **模型定制作业和自定义模型**：在 `CreateModelCustomizationJob` 中指定 `customModelKmsKeyId`（之后可通过 `GetModelCustomizationJob` 验证）。
- **代理**：在 `CreateAgent` 中指定 `customerEncryptionKeyArn`（通过 `GetAgent` 验证）。
- **知识库数据源摄取**：在 `CreateDataSource` 或 `UpdateDataSource` 中指定 `kmsKeyArn`（通过 `GetIngestionJob` 验证）。
- **模型评估作业**：在 `CreateEvaluationJob` 中指定 `customerEncryptionKeyId`。
- **支持性存储**：在创建集合时对 Amazon OpenSearch Service 向量集合进行静态加密；对模型定制数据集和知识库数据源使用 S3 SSE-KMS；并使用 AWS Secrets Manager 保存第三方向量存储的凭据。

### 借助 Amazon VPC 与 AWS PrivateLink 实现私有连接

为了使流量不经过公共互联网，并使用 VPC 流日志监控网络流，请将 Bedrock 工作负载部署在 Amazon VPC 内，并通过 **AWS PrivateLink** 接口 VPC 端点进行连接。使用 VPC 可以保护模型定制作业、批量推理作业，以及连接到 Amazon OpenSearch Serverless 的知识库。为 Bedrock 配置 VPC 时，请保留端点路由表上的默认 DNS 设置，以确保标准的 Amazon S3 URL 能够正确解析。

接口 VPC 端点会在您所选的每个子网中放置由请求方管理的网络接口，使私有子网中没有公共 IP 地址的实例和 Lambda 函数，无需互联网网关、NAT 设备、VPN 或 Direct Connect 即可私密地访问 Bedrock。Bedrock 按 API 类别提供独立的接口端点服务名称：

- `com.amazonaws.<region>.bedrock`（控制平面 API 操作）
- `com.amazonaws.<region>.bedrock-runtime`（运行时推理操作）
- `com.amazonaws.<region>.bedrock-mantle`（Bedrock Mantle API 操作）
- `com.amazonaws.<region>.bedrock-agent`（Agents 构建时操作）
- `com.amazonaws.<region>.bedrock-agent-runtime`（Agents 运行时操作）
- `com.amazonaws.<region>.bedrock-fips` 和 `com.amazonaws.<region>.bedrock-runtime-fips`（FIPS 端点）

创建接口端点时，需要决定是否选择 **Enable Private DNS Name**。启用私有 DNS 后，现有的 SDK 和 CLI 代码无需修改即可工作，因为标准的区域 DNS 名称（例如 `bedrock-runtime.<region>.amazonaws.com` 或 `bedrock-mantle.<region>.api.aws`）会直接解析到私有端点的 ENI。如果未启用私有 DNS，调用方必须在 AWS CLI 中使用 `--endpoint-url`，或在 `boto3` 中使用 `endpoint_url`，显式覆盖目标地址。

您还可以在接口端点上附加基于资源的 **VPC 端点策略**，以控制哪些主体、操作和资源可以通过该端点。默认的端点策略允许完全访问 Amazon Bedrock；将其替换为限定范围的策略（例如仅允许 `bedrock:InvokeModel` 和 `bedrock:InvokeModelWithResponseStream`），即可在 VPC 内的身份拥有更广泛的 IAM 权限时，仍然提供网络层面的边界防护。

### 各层级的安全控制

|| 安全层 | 主要 AWS 机制 | 限制内容 | 关键运维细节 |
||---|---|---|---|
|| 提供商隔离 | 模型部署账户 | 模型提供商对提示词、补全内容和日志的访问 | 由 Amazon Bedrock 团队针对每个提供商和区域拥有并运营 |
|| 网络传输 | PrivateLink 接口 VPC 端点 | VPC 与 Bedrock API 之间的流量路径 | 支持 `bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime` |
|| 网络边界 | VPC 端点策略 | 允许通过端点的主体、操作和资源 | 附加在接口端点上的基于资源的策略；默认为完全访问 |
|| 身份权限 | 基于 IAM 身份的策略 | 用户或角色可对特定模型 ARN 执行的操作 | 拒绝 `InvokeModel` 同时也会阻止 `Converse` 和 `StartAsyncInvoke` |
|| 静态数据 | 客户托管的 AWS KMS 密钥 | 模型、代理、摄取、评估和 S3 的加密 | 参数名称因 API 而异（`customModelKmsKeyId`、`customerEncryptionKeyArn`、`kmsKeyArn`） |

### 最小权限的 IAM 基于身份的策略

默认情况下，IAM 用户和角色没有调用或管理 Bedrock 资源的权限。虽然 `AmazonBedrockFullAccess` 和 `AmazonBedrockReadOnly` 等 AWS 托管策略可以加快初始设置，但生产工作负载必须过渡到遵循最小权限原则的客户托管策略。

应将人工控制台用户与程序化工作负载分开。控制台用户需要读取和列出操作（例如用于 Playground 聊天的 `bedrock:ListFoundationModels`、`bedrock:ListInferenceProfiles`、`bedrock:ListGuardrails` 和 `sagemaker:ListHubContents`，以及以 `aws:CalledViaLast` 等于 `bedrock.amazonaws.com` 为条件的 `aws-marketplace:ViewSubscriptions` 和 `aws-marketplace:Subscribe`），否则控制台将无法渲染。CLI 和 SDK 应用程序角色应省略控制台发现操作，只授予针对特定模型或预置模型 ARN 所需的精确推理操作（例如 `arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model`）。

若要阻止未经批准的模型，请添加一条显式的 `Deny` 语句，针对 `bedrock:InvokeModel`、`bedrock:InvokeModelWithResponseStream` 和 `bedrock:CreateModelInvocationJob`。拒绝 `InvokeModel` 会自动同时阻止 `Converse` 和 `StartAsyncInvoke`；您也可以使用 `bedrock:InvokeModel*`，并显式包含 `bedrock:Converse` 和 `bedrock:ConverseStream`。在部署 IAM 变更之前，请使用 **IAM Access Analyzer** 对照其超过 100 项的检查来验证 JSON 语法和最佳实践；并在需要时使用 IAM 条件来强制使用 SSL/TLS 或 MFA。

## 实践运作方式

为了锁定临床摘要 Lambda 的角色，请附加一个最小权限的 IAM 基于身份的策略：仅允许针对已批准的预置吞吐量模型 ARN 进行推理，并显式拒绝直接调用未经批准的按需基础模型：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ProvisionedThroughputModelInvocation",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"
    },
    {
      "Sid": "DenyUnapprovedFoundationModels",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:CreateModelInvocationJob"
      ],
      "Resource": "arn:aws:bedrock:*::foundation-model/*"
    }
  ]
}
```

如果您 VPC 中 `com.amazonaws.us-east-1.bedrock-runtime` 接口端点上禁用了私有 DNS，请在 Lambda 函数中使用显式的 `endpoint_url` 配置 `boto3` 客户端，使流量保留在 VPC 内，而无需 NAT 或互联网网关：

```python
import boto3

MODEL_ID = "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize the discharge note."}]}],
)
```

请注意两项控制如何相互补充：VPC 端点确保网络数据包永远不会经过公共互联网，而 IAM 策略则确保即使应用程序代码传入了不同的 `modelId`，Bedrock 也会拒绝对任何未经批准的基础模型的访问。

:::predict 证据：私有应用必须通过 VPC 端点访问 Bedrock，但应用变更仍可能提供未经批准的模型 ID。哪两种控件可以分别处理这两种风险？
使用 VPC 端点保持服务路径私有，然后应用 IAM 条件以限制允许的模型资源。验证这两种控件：确认请求通过该端点，并确认对未经批准模型的请求会被拒绝。网络路由和授权负责请求中的不同环节。
:::

:::warning 常见误区
- **将 PII 或凭据放入资源标签或 `Name` 字段**：标签和自由格式 `Name` 字段中的值可能会传播到账单和诊断日志中，从而泄露敏感的客户数据。
- **在使用 Agents 或控制平面 API 时只创建 `bedrock-runtime` VPC 端点**：每个 API 层面都使用独立的接口端点（`bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime`），因此缺少端点会导致私有子网超时。
- **禁用私有 DNS 时忘记设置 `endpoint_url`**：如果 VPC 端点上未启用私有 DNS，则除非显式设置了 `endpoint_url`，否则标准的区域主机名会尝试公共 DNS 解析，并在隔离子网中失败。
- **只拒绝 `InvokeModel` 而未意识到 `Converse` 的行为或遗漏批量作业**：拒绝 `InvokeModel` 虽然会阻止 `Converse` 和 `StartAsyncInvoke`，但仍应包含 `bedrock:CreateModelInvocationJob`（并为清晰起见包含 `bedrock:Converse`/`ConverseStream`），以关闭批量推理路径。
- **将仅限 API 的最小策略附加给控制台用户**：使用 Bedrock 控制台或 Playground 的开发人员需要读取/列出以及 Marketplace 订阅权限（`aws:CalledViaLast`）；否则控制台页面将无法加载。
:::

:::exam-lens 考试重点
- 理解**模型部署账户**：由 Amazon Bedrock 团队按区域和模型提供商拥有的隔离账户，可防止模型提供商访问提示词、补全内容或日志。
- 了解哪个 **AWS KMS 参数**属于哪个 API（`CreateModelCustomizationJob` 上的 `customModelKmsKeyId`，`CreateAgent` 上的 `customerEncryptionKeyArn`，`CreateDataSource`/`UpdateDataSource` 上的 `kmsKeyArn`，`CreateEvaluationJob` 上的 `customerEncryptionKeyId`），以及 S3 SSE-KMS 和 Secrets Manager。
- 区分 **PrivateLink 接口 VPC 端点**（无需互联网网关或 NAT 即可实现私有连接，FIPS 变体 `bedrock-fips` 和 `bedrock-runtime-fips`，私有 DNS 与 `endpoint_url` 的区别）与 **VPC 端点策略**（在端点边界处进行基于资源的访问控制）。
- 掌握**最小权限 IAM** 模式：将 `Resource` 限制为特定的模型或 `provisioned-model` ARN，对未经批准的模型使用显式 `Deny` 语句，并使用 **IAM Access Analyzer** 验证策略。
- 牢记传输标准：**要求 TLS 1.2，推荐 TLS 1.3**，并且对于受监管的 CLI/API 流量使用 FIPS 140-3 端点。
:::

## 总结

- 模型提供商无法访问模型部署账户，从而保护客户的提示词、补全内容和日志不被提供商看到。
- Bedrock 在传输中强制执行 TLS 1.2 及以上版本（推荐 TLS 1.3），在受支持的区域提供 FIPS 端点，并与客户托管的 AWS KMS 密钥集成，涵盖定制、代理、知识库摄取、评估和 S3。
- 由 AWS PrivateLink 提供支持的接口 VPC 端点可使 Bedrock API 调用与公共互联网隔离，并支持自定义 VPC 端点策略。
- 启用私有 DNS 可在不修改代码的情况下，通过 VPC 端点路由标准的区域 SDK 端点；而禁用私有 DNS 则需要传递 `endpoint_url`。
- 最小权限 IAM 策略将推理操作限定在已批准的模型或预置模型 ARN 范围内，使用显式 `Deny` 语句阻止未经批准的模型，并通过 IAM Access Analyzer 进行验证。
