---
id: awsscs-l-033
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: zh-hans
title: 应用凭证的机密生命周期控制
summary: 选择托管式机密存储，严格限制检索权限，轮换凭证，并防止凭证通过部署和日志路径泄露。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/best-practices.html
  title: AWS Secrets Manager best practices
  checked: '2026-12-13'
  expect:
  - Store credentials and other sensitive information in AWS Secrets Manager
  - Rotate your secrets
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-a-parameter.html
  title: Parameter Store reference
  checked: '2026-12-13'
  expect:
  - For secrets such as database credentials, API keys, or tokens, we recommend AWS Secrets Manager
  - Only the parameter value is encrypted
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret.
  - Rotation is the process of periodically updating a secret.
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
一家区域零售商在数据库密码出现在部署代码库后收到了一项审计发现。应用团队还在一个批处理作业和两个 Web 服务之间共用同一个数据库登录凭证。你必须将该凭证移至受控存储，限制哪些工作负载可以检索它，并建立轮换流程，同时避免造成原本可以避免的中断。
:::

## 你需要了解的内容

### 根据生命周期需求选择存储方式

机密是授予访问权限或支持加密操作的敏感数据。例如数据库密码、API 令牌、私钥和第三方凭证。仅仅将某个值放入配置文件或编码为 Base64，并不会让它变得安全。如果凭证已提交到代码库、粘贴到工单中或写入日志，应将其视为已泄露。移除泄露路径，轮换该值，并评估之前的副本可能仍存于何处。

AWS Secrets Manager 专为凭证和其他机密而设计。其生命周期功能包括托管版本、轮换集成、精细访问控制和复制。Systems Manager Parameter Store 适用于集中式配置，也支持加密的 `SecureString` 参数。AWS 建议对需要自动轮换、跨账户访问或详细审计控制的凭证使用 Secrets Manager。对于某些加密配置值，`SecureString` 仍然适用，但它本身不提供轮换工作流。

根据运维需求做出选择。静态端点或不轮换的加密配置值可能适合存储在 Parameter Store 中。需要按计划更改的数据库密码应使用 Secrets Manager，并配合经过测试的轮换设计。这并不意味着某一项服务在所有情况下都更安全。两者都依赖 IAM 和 KMS 权限，而且获准检索明文的主体仍可能泄露该值。

### 检索权限与存储相互独立

工作负载应只检索其所需的机密。为应用分配 IAM 角色，并仅允许其针对特定机密 ARN 执行特定读取操作。避免使用允许访问账户中所有机密等宽泛策略。将生产凭证与非生产凭证分开，并避免在服务中使用人工管理员的长期访问密钥。工作负载使用的身份应为短期身份，并通过其支持的 AWS 角色机制获取。

成功的检索路径依赖多项权限。调用方需要获得 Secrets Manager 操作权限。如果机密使用客户托管 KMS 密钥，调用方还需要适用的 KMS 授权，同时要经过 IAM 策略和密钥策略的评估。配置了所需 KMS 权限后，资源策略可支持跨账户访问。密钥策略或组织控制中的拒绝仍可能阻止解密。请使用机密 ARN、调用方身份、区域和 KMS 密钥排查授权链，而不要扩大整个账户的访问权限。

### 轮换需要同时更改凭证的两端

轮换是一项协调更新：机密存储接收新值，目标数据库或服务也接受该值。轮换函数执行特定于服务的操作。对于数据库凭证，工作流可以创建待定凭证、测试该凭证，并在数据库接受后将其标记为当前凭证。具体操作取决于数据库引擎和轮换策略。不要以为仅启用轮换计划就能保证安全成功。

启用轮换之前，请确认轮换函数能够通过网络连接到数据库，拥有读取和更新机密的权限，并拥有更新目标凭证的权限。确认应用检索的是当前值，而不是无限期缓存过期值。如果客户端会缓存机密，请设置有界的刷新间隔，并决定客户端如何应对身份验证失败。在非生产环境中测试完整流程，包括回滚和告警。轮换可能暴露静态凭证掩盖的应用缺陷。

### 减少二次泄露

机密值可能通过命令历史记录、进程参数、调试日志、崩溃报告、构建输出和支持包泄露。避免在命令行中传入明文凭证。运行时使用安全检索 API，仅在必要时将该值保留在内存中，并确保应用绝不记录包含该值的请求对象。不要将机密值放入资源名称、标签、描述或参数名称中。Parameter Store 只加密 `SecureString` 值；拥有元数据访问权限的主体仍可看到元数据。

本地开发时，请使用数据访问受限的独立开发凭证。不要将生产机密复制到开发人员的环境中。代码库扫描可以发现泄露，但无法清除现有副本，因此应轮换已泄露的值并遵循事件处理流程。

### 比较托管存储选项

| 需求 | Secrets Manager | Parameter Store |
|---|---|---|
| 需要定期轮换的凭证 | 专门构建的轮换集成 | `SecureString` 可加密值，但不提供自动轮换 |
| 集中式非机密配置 | 可以存储机密值，但这可能没有必要 | `String` 或 `StringList` 适用于普通配置 |
| 使用 KMS 加密的值 | 使用基于 KMS 的信封加密来加密机密值 | `SecureString` 值使用 KMS 加密 |
| 访问设计 | IAM、资源策略和 KMS 授权 | IAM 参数访问权限，以及针对 `SecureString` 的 KMS 授权 |
| 元数据机密性 | 名称、描述、标签和轮换设置都不是机密 | 参数名称和描述未加密 |

## 实际工作方式

零售商为每个应用边界创建一个机密，例如 `prod/orders/database`。工作负载使用限定为该机密的 IAM 角色运行。单独的运维角色可以配置轮换，而应用角色不能更改机密或其计划。团队先针对暂存数据库测试检索和轮换，然后部署运行时检索变更，确认数据库连接正常，并在观察到的低流量时段安排生产轮换。

下面是应用角色的一条示例策略语句，范围刻意设置得很窄。请将示例中的账户、区域和 ARN 替换为实际资源标识符。该策略仅授予读取权限，不允许创建或删除机密，也不允许配置轮换。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["secretsmanager:GetSecretValue"],
    "Resource": "arn:aws:secretsmanager:us-east-1:111122223333:secret:prod/orders/database-AbCdEf"
  }]
}
```

机密的加密密钥和资源策略也可能影响访问，尤其是在使用客户托管密钥或跨账户访问时。请使用实际应用角色进行测试。不要只用管理员身份测试，因为其宽泛权限可能掩盖工作负载权限缺失的问题。使用 CloudTrail 和服务日志确认预期主体访问了机密，同时确保应用日志只记录成功或失败信号，而不记录返回的值。

使用可衡量的检查来规划轮换。记录轮换状态，但不要将凭证复制到工单中。确认函数可以连接到数据库，并具备所需角色权限。测试新的已验证连接、应用重启、缓存刷新以及凭证被拒绝时的响应。已有的开放连接并不能证明新连接能够通过身份验证。

部署后，监控轮换失败和身份验证错误。将告警发送给能够区分轮换失败和应用中断的负责人。如果目标接受新值之前轮换失败，应维持服务运行，并调查失败阶段。如果目标已更改，但机密存储未推进到预期版本，请遵循该轮换策略的文档化恢复流程。切勿通过将值打印到共享终端记录中来处理轮换事件。

:::predict 数据库密码被提交到了部署代码库，三个工作负载共用该密码。事件负责人首先应采取什么措施？
将该凭证视为已泄露，在数据库端轮换凭证，把新值移入获批的密钥存储，并将工作负载迁移到彼此独立且遵循最低权限原则的访问方式。
:::

:::warning 常见陷阱
- **将加密存储视为自动轮换。** `SecureString` 可保护静态存储的值，但仍需单独的流程来更改目标凭证和存储的值。
- **授予账户范围的读取权限。** 将角色权限限定为所需的机密，并且仅在所选密钥有要求时添加 KMS 权限。
- **未测试使用方就进行轮换。** 在安排生产轮换之前，验证新连接、缓存、连接池和重启行为。
- **将凭证放入命令参数。** Shell 历史记录、进程检查和自动化日志可能暴露明文值。
- **误以为机密元数据也是机密。** 名称和描述中不要包含密码、令牌或敏感客户信息。
- **以为成功检索就代表处理安全。** 检查应用日志、跟踪记录和错误报告，避免检索到的值泄露。
:::

:::exam-lens 考试重点
- 当凭证需要托管轮换或其他机密生命周期控制时，选择 Secrets Manager。
- 区分机密存储与检索明文所需的 IAM 和 KMS 权限。
- 围绕角色和范围严格限定的机密资源设计工作负载访问权限。
- 识别可能泄露敏感值的元数据、命令行和日志路径。
- 将轮换视为对存储、目标系统和应用使用方的协调更改。
:::

## 总结

- Secrets Manager 专为凭证和轮换等生命周期需求而设计。
- Parameter Store `SecureString` 会加密其值，但本身不会轮换凭证。
- 检索取决于主体的服务权限和适用的 KMS 授权。
- 轮换必须同时适用于凭证存储和目标数据库或服务。
- 即使值在静态存储时已加密，名称、日志、命令历史记录和复制的构件仍可能泄露信息。
