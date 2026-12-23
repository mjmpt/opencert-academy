---
id: dva3-l-2.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: zh-hans
title: 在代码中管理敏感数据：Secrets Manager、Parameter Store 与 AppConfig
summary: 使密码、API 密钥和配置远离源代码：支持轮换的 AWS Secrets Manager、Systems Manager Parameter Store SecureString、AWS AppConfig 以及在 Lambda 中缓存机密。
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager?
  checked: 2026-12-13
  expect:
  - secret
  - rotation
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: 2026-12-13
  expect:
  - rotation
  - lambda
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
  title: AWS Systems Manager Parameter Store
  checked: 2026-12-13
  expect:
  - securestring
  - parameter
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
  title: Managing parameter tiers (Parameter Store)
  checked: 2026-12-13
  expect:
  - advanced
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
  title: Use AWS Secrets Manager secrets in AWS Lambda functions
  checked: 2026-12-13
  expect:
  - extension
  - cache
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-13
  expect:
  - feature flag
  - rollback
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
  title: Help protect sensitive log data with masking (CloudWatch Logs)
  checked: 2026-12-13
  expect:
  - audit and mask sensitive data
  - logs:Unmask
  - not masked
---

:::brief 数据库密码轮换导致缓存旧密钥的工作进程中断
对某支付服务的安全审查发现了三个问题。数据库密码保存在代码库的 `config.py` 文件中。第三方 API 密钥以纯文本形式存放在 Lambda 环境变量里，且两年未曾更换。用于开启新结账流程的功能开关是一条硬编码的 `if` 语句，因此在发生故障时关闭它需要完整重新部署。工单要求团队将机密移出代码、自动轮换数据库密码，并使功能开关无需发布即可更改。本课介绍解决这些问题的三项 AWS 服务，以及开发人员如何安全地从中读取数据。
:::

## 对比 Secrets Manager、Parameter Store 与 AppConfig

### 哪些数据属于敏感数据

应用程序代码中的敏感数据包括数据库凭证、API 密钥和 OAuth 客户端密钥、签名密钥、嵌入了密码的连接字符串，以及应用处理的个人数据（姓名、电子邮件、银行卡数据）。开发人员的目标包含三部分：使机密远离源代码和构建构件、在运行时以最小权限检索它们，以及在日志和输出中保护敏感值（脱敏、清理）。即使后续提交删除了 Git 历史中的机密，它仍会留在历史记录中，因此泄露机密的补救措施始终是**轮换**，而不仅仅是删除。

### AWS Secrets Manager

Secrets Manager 存储机密（文本或 JSON 键值对），使用 AWS KMS 密钥对其加密，通过 IAM 和资源策略控制访问，并在 AWS CloudTrail 中记录每次检索。其主要面向开发人员的功能包括：

- **轮换**：Secrets Manager 可以按计划轮换机密。对于 Amazon RDS、Aurora、Redshift 和 DocumentDB 凭证，提供了托管轮换选项。对于其他机密，轮换会运行您编写或取自 AWS 模板的 **Lambda 轮换函数**。该函数遵循四个步骤：创建机密的新版本、在数据库或服务上设置它、测试它，最后将 `AWSCURRENT` 标签移至新版本。
- **版本与暂存标签**：每个机密都有多个版本。`AWSCURRENT` 标记客户端应使用的版本，`AWSPREVIOUS` 标记前一个版本，`AWSPENDING` 标记正在轮换中的版本。始终请求 `AWSCURRENT` 的客户端无需更改代码即可获取新值。
- **跨账户访问**通过机密上的资源策略加上其密钥策略允许另一账户的客户托管 KMS 密钥来实现（AWS 托管密钥无法共享）。
- **检索**：通过 SDK 调用 `GetSecretValue`。为避免每次请求都发起一次 API 调用，请缓存该值：使用 AWS SDK 缓存库，或使用 **AWS Parameters and Secrets Lambda Extension**，它在 Lambda 执行环境中运行，并通过本地 HTTP 端点提供缓存值。

### Systems Manager Parameter Store

Parameter Store 以分层结构（例如 `/payments/prod/db/host`）保存配置值。参数类型有 `String`、`StringList` 和 `SecureString`。**SecureString** 值使用 KMS 密钥加密，您可使用 `GetParameter --with-decryption` 对其解密读取，这需要同时具备 `ssm:GetParameter` 和 `kms:Decrypt` 权限。参数分为两个层级：**标准层**（无额外费用，值较小）和**高级层**（值较大，支持过期等参数策略，按参数收费）。Parameter Store 没有内置轮换功能。团队通常将非机密配置存放在 Parameter Store 中，而将需要轮换的机密存放在 Secrets Manager 中。CloudFormation 模板可以使用动态引用（`{{resolve:ssm:<parameter-name>}}` 和 `{{resolve:secretsmanager:<secret-name>}}`）来引用两者，从而避免将值留在模板文本中。

### AWS AppConfig

AWS AppConfig 是 Systems Manager 的一项功能，可在不重新部署代码的情况下将**应用程序配置与功能开关**部署到正在运行的应用程序中。您需要创建一个应用程序、一个环境（例如 `prod`）以及一个配置配置文件（功能开关或自由格式的 JSON 或 YAML）。**部署策略**控制新配置到达客户端的速度（例如在 10 分钟内线性部署并带有烘焙时间），如果在部署期间触发了 CloudWatch 告警，AppConfig 可以自动回滚。验证器（JSON 模式或 Lambda 函数）可在错误配置发布前将其拒绝。应用程序通过 AppConfig 数据 API 获取配置，或者在 Lambda 中通过会进行缓存的 AppConfig Lambda 扩展获取配置。

### 如何选择

| 需求 | 最佳选择 | 原因 |
|---|---|---|
| 必须轮换的数据库密码 | Secrets Manager | 内置基于 Lambda 的轮换、暂存标签 |
| 多个服务共享的第三方 API 密钥 | Secrets Manager | 资源策略、跨账户、审计跟踪 |
| 非机密设置（主机名、表名） | Parameter Store String | 分层结构，标准层无额外费用 |
| 无需轮换的低成本机密值 | Parameter Store SecureString | KMS 加密、IAM 控制 |
| 功能开关与运行时开关 | AWS AppConfig | 渐进式发布、验证、基于告警的回滚 |
| 仅在部署时于模板中需要的值 | CloudFormation 动态引用 | 值绝不会存储在模板中 |

### 环境变量及其局限性

Lambda 环境变量在静态时使用 KMS 密钥加密，但任何有权查看函数配置的人都可以读取它们，而且它们会出现在导出函数设置的工具中。它们适合存放表名等非机密配置。对于机密，请在环境变量中仅存储**引用**（机密名称或 ARN），并在运行时获取实际值。

### 避免在日志中记录敏感数据

结构化日志有助于调试，但打印整个请求的日志行可能会泄露令牌、密码或个人数据。请在记录日志前对字段进行脱敏（例如只保留银行卡的最后四位数字），绝不要记录 `Authorization` 标头，并使用 CloudWatch Logs **数据保护策略**在日志组中检测并脱敏敏感数据模式。不要将包含机密的堆栈跟踪信息返回给 API 客户端。

### 屏蔽日志中的敏感数据

将日志视为另一种数据存储。记录前删除不需要的个人信息和健康信息。CloudWatch Logs 数据保护策略可以审计并屏蔽已摄取事件中选定的托管或自定义数据标识符。屏蔽会应用于受支持的输出位置；拥有 `logs:Unmask` 权限的主体可以查看原始值。策略配置前摄取的事件不会被追溯屏蔽。检测结果取决于所选标识符和模式，因此仍需在应用程序中执行数据最小化和访问控制。

- 应用程序：记录前省略或编辑不必要的字段
- CloudWatch Logs：摄取时审计并屏蔽所选标识符
- IAM：仅向获批响应人员授予 logs:Unmask

## 审慎缓存密钥并在认证失败时刷新

团队逐一修复每个问题。

**1. 将数据库密码迁移到支持轮换的 Secrets Manager。**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

函数的执行角色仅获得以下权限（如果使用客户托管密钥，还需加上该密钥上的 `kms:Decrypt`）：

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. 在 Lambda 中通过缓存读取。** 将 AWS Parameters and Secrets Lambda Extension 作为层添加后，函数即可从本地端点读取，扩展会根据其生存时间刷新缓存：

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

不使用该扩展时，SDK 也可以实现同样的思路：在处理程序外部调用一次 `get_secret_value`，并在发生身份验证失败时刷新它，这样轮换就不会中断正在运行的函数。

**3. 替换纯文本 API 密钥变量。** 密钥移入 Secrets Manager。Lambda 环境变量现在仅保存 `API_KEY_SECRET=payments/prod/partner-key`。旧密钥已在合作伙伴处吊销，因为它曾被暴露。

**4. 将功能开关迁移到 AppConfig。** 功能开关配置文件 `checkout` 保存 `{"newFlow": {"enabled": false}}`。团队使用线性策略和针对结账错误率的 CloudWatch 告警将更改部署为 `true`。如果告警触发，AppConfig 无需发布代码即可回滚该开关。

**5. 非机密设置。** 表名和合作伙伴 API 基础 URL 存入 `/payments/prod/` 下的 Parameter Store，并在冷启动时通过 `get_parameters_by_path` 一次性读取。

:::predict 哪项 AWS 服务内置自动密钥轮换和跨账号密钥管理？
AWS Secrets Manager 通过 Lambda 提供内置轮换流程，并支持 KMS 加密与资源策略。
:::

:::warning 避免未经评审将明文密钥放入 Lambda 环境变量
- **仅从代码中删除已泄露的机密而不进行轮换。** 它仍留在代码库历史记录和旧构建构件中。请先轮换，再清理。
- **每次请求都获取机密。** 这会增加延迟、成本以及限流风险。请使用 SDK 缓存或 Lambda 扩展进行缓存，并在失败时刷新。
- **在 `*` 上授予 `secretsmanager:*`。** 请将角色限定到特定机密 ARN 和 `GetSecretValue`，并仅针对保护它的密钥添加 `kms:Decrypt`。
- **使用 AWS 托管密钥跨账户共享机密。** 跨账户访问需要客户托管 KMS 密钥。
- **不带解密读取 SecureString。** 除非传入 `WithDecryption`，否则调用将返回密文，且角色还需要 `kms:Decrypt`。
- **记录完整事件。** 令牌和个人数据会进入 CloudWatch Logs。请对字段脱敏并使用数据保护策略。
:::

:::exam-lens 在 Secrets Manager、Parameter Store 与 AppConfig 间选型
- 当场景提到轮换、RDS 凭证或跨账户机密时选择 Secrets Manager；需要分层配置和低成本 SecureString 值时选择 Parameter Store。
- 需要无需重新部署的功能开关和配置更改，且带渐进式发布和回滚时选择 AppConfig。
- 了解 Lambda 函数如何高效读取机密（缓存、扩展）以及需要哪些 IAM 和 KMS 权限。
- 明确环境变量适合非机密设置，代码或变量中的机密必须移出并轮换。
- 了解如何避免敏感数据出现在日志和响应中。

核心要点：

- 机密应保存在 Secrets Manager 或 Parameter Store SecureString 中，绝不能放在代码、模板或纯文本环境变量中。
- Secrets Manager 通过 Lambda 函数提供轮换、暂存标签以及使用客户托管密钥的跨账户共享。
- Parameter Store 以标准层或高级层保存分层配置；SecureString 使用 KMS。
- AppConfig 渐进式地部署功能开关和配置，并支持验证和基于告警的回滚。
- 在运行时缓存机密，并且仅在特定资源上授予 `GetSecretValue` 和 `kms:Decrypt`。
- 在日志中脱敏敏感值，并轮换任何已泄露的内容。
:::
