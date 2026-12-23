---
id: dva3-l-2.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.3
lang: zh-hans
title: 保护使用 AWS AI 服务的应用程序流程
summary: 控制模型访问，保护输入和输出，限制代理操作，并避免敏感内容出现在监控日志中。
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
  title: 'Content Domain 2: Security in the AWS DVA-C03 exam guide'
  checked: 2026-12-13
  expect:
  - Identify and mitigate security risks associated with using and integrating AI services into application development
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
  title: Prerequisites for running model inference (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - allow it to perform the model invocation API actions
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - block or mask PII data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
  title: Get user confirmation before invoking action group functions (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - requesting confirmation from your application users before invoking the action group function
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - Model invocation logging is disabled by default
  - model input data, and model output data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention (Amazon Bedrock)
  checked: 2026-12-17
  expect:
  - retains your inputs and outputs within the AWS boundary for up to 30 days
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
  title: Resource-based policies for Amazon Bedrock AgentCore
  checked: 2026-12-13
  expect:
  - Runtime, Gateway and Memory
  - identity-based and resource-based policies
---

:::brief 生成式 AI 助手存在泄露 PII 或误调工具的风险
某地区理赔团队添加了一个可总结文档并创建后续工单的助手。应用程序角色可以调用所有模型，流量经过公有路径，调试日志包含理赔内容。恶意文档还可能试图诱导助手创建未授权工单。安全评审需要分别控制身份、网络、数据、操作和可观测性。
:::

## 识别集成 AWS AI 服务的应用流安全风险

### AI 服务访问
应用程序应使用工作负载身份调用服务，例如执行 IAM 角色。将角色限制为获批模型所需的推理操作和资源。 对选定模型资源调用 Converse API 时，Bedrock 需要 `bedrock:InvokeModel` 权限。将该角色与可配置权限或护栏的部署角色分开。应用程序不应扩大自己的权限或管理账户设置。

### 隐私和数据路径
使用 AWS PrivateLink 的 VPC 接口端点可在不经过 Internet 网关或 NAT 的情况下私有连接到受支持的 Bedrock API。端点不会验证用户身份，也不能代替 IAM。生成提示前，应用程序必须确认用户有权查看具体理赔记录，并且只发送任务所需的数据。单独检查当前模型和服务的数据策略，不要把某个模型的条件推广到所有模型。

在 Amazon Bedrock 中发送数据前，应查看当前数据保留模式和所选模型的要求。可以按区域中的账户或项目配置保留模式。某些模型可能要求允许保留数据或由 AWS 审核的模式。AWS 文档说明 Bedrock 目前不会与模型提供商共享内容，但处理和保留方式仍取决于所选模型及配置的模式。在声称输入和输出不会用于训练或不会被保留之前，应检查当前条款和设置。对于外部 AI 提供商，应单独检查合同和控制措施。

Bedrock Guardrails 可过滤敏感信息、拒绝主题和不需要的指令。它可以阻止或屏蔽所选 PII 模式，但不会授权用户访问理赔记录，也不能保证发现所有敏感值。应用程序还应验证输入、限制检索上下文，并在展示输出或执行操作前进行检查。将文档、提示和响应都视为不可信数据。

### 限制工具和代理操作

仅生成文本的助手几乎不能更改系统状态。连接业务 API 的代理可以创建工单、修改记录或发放额度。应用程序必须验证调用者身份，检查其对具体记录和操作的权限，验证所有参数，并在 API 中实施限制。不要依赖模型执行这些检查。

对于具有财务、法律或运营影响的操作，在支持时使用明确的确认步骤。Amazon Bedrock Agents 可要求用户在调用选定的操作组函数前确认。展示拟执行的操作和参数，用户确认后才继续。函数本身仍须执行授权检查和输入验证。确认有助于减少意外调用，但不会授予权限。

将每个会话标识符绑定到已验证用户，并阻止调用者选择其他用户的会话。将对话状态视为敏感数据。对于使用 Amazon Bedrock AgentCore 的设计，基于资源的策略可以限制哪些主体能够调用 Runtime 和 Gateway 资源。下游工具 API 仍必须检查用户对数据和操作的权限。

### 决定记录哪些内容

Bedrock 模型调用日志默认处于禁用状态。启用后可以将模型请求、响应和元数据记录到 CloudWatch Logs 或 Amazon S3。大型负载可能写入 S3 对象。启用之前，应确定数据类型、目标账户和区域、访问角色、加密、保留时间及删除流程。

常规应用程序日志记录请求标识符、模型、状态、延迟和错误类别即可。默认不要记录原始提示、凭证、个人数据或模型输出。如果有限调查需要捕获负载，应在启用前规定获批读取者和保留期限。在声称输入和输出不会用于训练或会保留特定时间之前，先检查具体服务和模型的条款与配置。

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "调用 Amazon Bedrock 的 AI 助手最小权限策略",
  "prompt": "仅允许 assistant_role 对获准模型执行 InvokeModel，并拒绝读取机密 PII 存储桶。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role 调用获准的 Bedrock 模型",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "助手仅需对获准模型拥有 InvokeModel 权限。"
    },
    {
      "label": "assistant_role 尝试读取机密 PII 存储桶",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "启用 deny-confidential-pii 或禁用遗留 Allow 规则。"
    },
    {
      "label": "assistant_role 尝试 iam:AttachRolePolicy",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "没有任何 Allow 规则允许变更 IAM 权限。"
    }
  ]
}
```

## 落实最小权限、护栏与输出校验

在变更评审中，团队将角色限制为获批模型和操作，并为受支持的服务创建私有端点。在将数据放入提示前，应用程序检查登录用户是否有权查看理赔记录。护栏阻止禁止主题并屏蔽选定标识符。

助手可以起草工单，但工单 API 会再次检查用户权限，验证字段和限制，并要求对高影响操作进行确认。会话标识符由应用程序生成并绑定到已验证用户。客户端不能选择其他用户的会话 ID 来读取其状态。

常规诊断日志记录请求 ID、模型、状态、延迟和错误类别。除非有经过批准的需要，否则不启用包含提示和响应的调用日志。如果为有限调查启用日志，应记录访问权限、目标位置、加密、保留和删除方式。隐私配置取决于所用模型和服务；在声称数据不会用于训练之前，应检查具体条件。


| 控制措施 | 可执行的控制 | 不能替代的内容 |
|---|---|---|
| IAM 角色权限 | 限制工作负载可调用的 API 和模型资源 | 用户对每条记录的授权 |
| VPC 端点 | 为受支持 API 提供私有连接 | IAM、提示过滤或内容安全 |
| 护栏 | 过滤已配置的模式和主题 | 授权、完整验证或绝对的注入防护 |
| 用户确认 | 在批准前暂停已配置的操作 | 服务器端权限检查和参数验证 |
| 日志控制 | 限制提示和响应的存储位置 | 应用日志最小化和安全访问管理 |

:::predict 为什么 AI 助手绝不应使用通配符 IAM 角色直接写数据库？
提示词注入可能诱导模型执行非预期操作；最小权限和确定性校验可限制爆炸半径。
:::

:::warning 避免直接信任未经校验的 LLM 输出去执行特权操作
- 给执行角色授予所有模型的完全访问权限。只授予所需操作和资源。
- 认为私有端点会过滤提示或授予权限。应分别配置各项控制。
- 将护栏视为授权或完美的注入检测器。应用程序也必须验证。
- 让模型决定调用者是否可以读取记录。检索数据前先检查授权。
- 接受模型生成的工具参数，却不在 API 中验证。
- 未检查访问权限、保留期限和目标位置，就启用完整内容日志。
:::

:::exam-lens 缓解提示词注入、数据泄露与过度授权
- 限制应用程序对 AI 服务和模型的访问。
- 选择隐私控制和私有网络路径，并与 IAM 区分开。
- 过滤输入和输出，包括 PII、PHI、拒绝主题和操纵指令。
- 授权每项工具操作、隔离会话，并为敏感操作请求人工批准。
- 保护监控日志中的敏感内容，并了解启用调用日志的影响。

核心要点：

- 将每个会话绑定到已验证身份，并将状态作为敏感数据保护。
- 发送数据前检查保留模式和模型条款。
- 执行角色只需要获批的操作和模型权限。
- PrivateLink 控制网络路径；IAM 和应用程序授权仍不可少。
- 最小化数据并应用过滤器，但不能只依赖过滤器。
- 工具操作需要服务器端授权、验证，并在适当时进行确认。
- 调用日志可能生成另一份机密数据副本；应控制其位置和生命周期。
:::
