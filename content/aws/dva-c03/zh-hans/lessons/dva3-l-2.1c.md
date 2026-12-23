---
id: dva3-l-2.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: zh-hans
title: 编程访问、Signature Version 4 与 API 授权模式
summary: CLI 与 SDK 如何进行身份验证（配置文件、SSO、角色凭证、Signature Version 4），以及如何保护 API Gateway 授权方和服务间调用。
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv.html
  title: AWS Signature Version 4 for API requests
  checked: 2026-12-13
  expect:
  - signature version 4
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-role.html
  title: Using an IAM role in the AWS CLI
  checked: 2026-12-13
  expect:
  - role_arn
  - source_profile
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html
  title: Configuring IAM Identity Center authentication with the AWS CLI
  checked: 2026-12-13
  expect:
  - sso
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-use-lambda-authorizer.html
  title: Use API Gateway Lambda authorizers
  checked: 2026-12-13
  expect:
  - lambda authorizer
  - token
  - request
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - time-limited permission
  - presigned URL
---

:::brief 内部服务调用返回 SignatureDoesNotMatch
开发人员的笔记本电脑、CI 运行器、Lambda 函数以及本地批处理服务器都需要调用 AWS API，各自使用不同的凭证。安全团队发现上个季度有一个访问密钥被提交到了公共代码仓库，因此要求将所有工作负载迁移到短期凭证。与此同时，合作伙伴需要使用自己的令牌格式调用您的内部 API，并且两个微服务必须在彼此不共享密码的情况下互相调用。您将把每种场景映射到合适的身份验证方法。
:::

## 应用 SigV4 签名与 API 授权模式

### 凭证的来源

编程访问是指通过 SDK、CLI 或原始 HTTP 调用 AWS API。每个请求都会使用凭证进行**签名**。SDK 和 CLI 按固定顺序搜索凭证，称为**凭证提供程序链**。精确顺序在《AWS SDK 和工具参考指南》中定义，通常涵盖：

1. 代码中或命令行上的显式参数（应避免）。
2. 环境变量（`AWS_ACCESS_KEY_ID`、`AWS_SECRET_ACCESS_KEY`、`AWS_SESSION_TOKEN`、`AWS_PROFILE`）。
3. Web 身份令牌（例如通过 `AssumeRoleWithWebIdentity` 使用的 Kubernetes 或 GitHub Actions）。
4. 共享的 `~/.aws/credentials` 和 `~/.aws/config` 文件以及**配置文件**，包括 **IAM Identity Center (SSO)** 和角色配置文件。
5. 容器凭证（ECS 任务角色）和**实例配置文件**凭证（EC2）。

Lambda 通过环境变量提供函数的执行角色凭证，因此 SDK 可开箱即用。针对每种工作负载的推荐选择：

| 工作负载 | 凭证来源 |
|---|---|
| Lambda、ECS 任务、EC2、EKS Pod | 附加的 IAM 角色（任务角色、实例配置文件、IRSA 或 EKS Pod Identity） |
| 笔记本电脑上的开发人员 | 结合 `aws sso login` 的 IAM Identity Center，获取临时凭证 |
| CI/CD（GitHub、GitLab） | OIDC 联合到角色，无存储密钥 |
| 本地服务器 | IAM Roles Anywhere（基于证书），或最坏情况下的轮换专用单一用途密钥 |
| 跨账户访问 | `AssumeRole` 代入目标账户中的角色 |

### CLI 配置文件与角色

`~/.aws/config` 定义命名配置文件。配置文件可以通过源配置文件代入角色并自动刷新凭证：

```ini
[profile dev]
sso_session = corp
sso_account_id = 111122223333
sso_role_name = Developer
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start
sso_region = eu-west-1
sso_registration_scopes = sso:account:access

[profile prod-deployer]
role_arn = arn:aws:iam::999988887777:role/prod-deployer
source_profile = dev
role_session_name = laptop
region = eu-west-1
```

`aws sso login --profile dev` 会打开浏览器进行登录。此后，`aws s3 ls --profile prod-deployer` 会透明地代入该角色。`aws configure list` 显示 CLI 在何处找到其凭证，而 `aws sts get-caller-identity` 显示其最终解析到的身份。

### Signature Version 4 (SigV4)

AWS 通过使用从您的秘密访问密钥、日期、区域和服务派生出的密钥计算**签名**，来对每个 API 请求进行身份验证。签名涵盖 HTTP 方法、路径、标头、查询字符串以及正文的哈希值。请求在 `Authorization` 标头中（或对于预签名 URL，在查询参数中）携带该签名。重要事实：

- **秘密密钥本身绝不会被发送**。
- 签名仅在短时间内有效（超过约五分钟的请求会被拒绝），因此**时钟偏差**会导致签名失败。
- SDK 会为您完成签名。只有对于自定义 HTTP 客户端（例如从未使用 AWS SDK 的代码调用**启用 IAM 授权的 API Gateway 端点**或 OpenSearch 域）时，您才需要手动签名。
- 临时凭证会添加一个 `X-Amz-Security-Token` 标头。

### 为您自己的 API 授权 (API Gateway)

| 机制 | 适用场景 | 调用方发送的内容 |
|---|---|---|
| **IAM 授权** | 调用方是 AWS 主体（其他服务、内部工具） | 经过 SigV4 签名的请求。调用方的 IAM 策略需要 `execute-api:Invoke` |
| **Cognito 用户池授权方 / JWT 授权方** | 来自用户池或 OIDC 提供商的最终用户 | `Authorization: Bearer <token>` |
| **Lambda 授权方** | 自定义令牌、数据库中的 API 密钥、第三方身份、任何您必须编写的逻辑 | 令牌（`TOKEN` 类型）或请求参数（`REQUEST` 类型） |
| **资源策略** | 按源 IP、VPC 端点或账户进行限制 | 不适用 |
| **带使用计划的 API 密钥** | 对客户端进行计量和限流，**而非**身份验证 | `x-api-key` |

**Lambda 授权方**会在后端之前运行您的代码。它接收令牌（或请求上下文），对其进行验证，并返回一个允许或拒绝在资源上执行 `execute-api:Invoke` 的 **IAM 策略**，以及一个传递给后端的可选 **context** 映射。API Gateway 可以按令牌（或选定的请求参数）作为键将策略**缓存**一段 TTL，从而减少调用次数。如果缓存的策略范围过窄，可能会错误地拒绝后续对其他路径的调用，因此请包含正确的资源模式。

### 微服务中的服务间身份验证

相互调用的服务不应共享静态密码。常见模式：

- **IAM SigV4**：调用方的角色对请求签名，被调用方的 API（API Gateway、启用 `AWS_IAM` 身份验证的 Lambda 函数 URL、VPC Lattice）检查 IAM。无需轮换密钥。
- **短期令牌**：服务从身份提供商（例如使用客户端凭证流程和自定义作用域的 Cognito）获取 JWT，并将其作为承载令牌发送。
- **mTLS**（双向 TLS），双方均出示证书（请参阅加密相关课程）。
- **传播最终用户的身份**（JWT 或签名声明）以及调用服务的身份，以便下游服务可以对用户执行细粒度授权。

### 应用程序级授权

身份验证说明您是谁。**授权**说明您可以做什么。除了 IAM 和网关检查外，应用程序还必须执行**细粒度规则**：该用户只能编辑自己的订单，该经理只能在限额内审批。常见工具：来自令牌声明的角色和组、针对数据的逐项检查（将令牌的 `sub` 与记录的所有者 ID 进行比较），或使用 Cedar 策略的策略引擎（如 Amazon Verified Permissions）。当令牌已经明确告诉您用户身份时，切勿信任请求正文中发送的标识符。

### 使用预签名 URL 临时访问对象

如果客户需要下载一个私有报告，但不能获得 AWS 凭证，可针对该对象和操作生成 S3 预签名 URL。该 URL 使用签名者的权限授予限时访问。获得 URL 的任何人都可以在有效期内使用它，因此应通过 HTTPS 发送、避免写入日志，并设置较短的有效期。预签名 URL 不会绕过存储桶策略、显式拒绝或签名者权限。若要控制 CloudFront 分配的访问，请使用签名 URL 或签名 Cookie。

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **指望 Lambda 上存在 `~/.aws/credentials`。** 并不存在该文件。角色本身就是凭证。

## 排查时钟偏差、规范请求头与 IAM 鉴权错误

逐步解决存储密钥的问题。

1. Lambda 和 ECS 代码：删除所有密钥并依赖角色。代码只需使用 `boto3.client("s3")`。
2. 笔记本电脑：运行 `aws configure sso`，然后运行 `aws sso login`。磁盘上不保留长期密钥。
3. CI：创建一个 OIDC 身份提供商和一个信任策略接受流水线令牌的角色，然后代入该角色。GitHub Actions 的信任策略如下所示：

```json
{
  "Effect": "Allow",
  "Principal": {"Federated": "arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com"},
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
    "StringLike": {"token.actions.githubusercontent.com:sub": "repo:acme/shop:ref:refs/heads/main"}
  }
}
```

4. 泄露的密钥：**停用并删除**它，在 CloudTrail 中审查其使用情况，然后轮换它可能触及的任何凭证。

针对合作伙伴的自定义令牌，编写一个 Lambda 授权方（REQUEST 或 TOKEN 类型）：

```python
def handler(event, context):
    token = event["authorizationToken"]            # TOKEN authorizer
    valid, partner = check_partner_token(token)    # your validation
    effect = "Allow" if valid else "Deny"
    return {
        "principalId": partner or "anonymous",
        "policyDocument": {
            "Version": "2012-10-17",
            "Statement": [{"Action": "execute-api:Invoke", "Effect": effect,
                           "Resource": event["methodArn"].split("/")[0] + "/*"}],
        },
        "context": {"partnerId": partner or ""},   # visible to the backend
    }
```

对于两个微服务，为每个微服务分配一个角色，并在被调用方上使用 IAM 授权。使用签名辅助库时，调用方的代码会自动签名：

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

被调用方的资源策略或调用方角色的策略必须允许在该 API 上执行 `execute-api:Invoke`。

:::predict 为什么使用 AWS SDK 通常能避免手动拼装导致的 SignatureDoesNotMatch 错误？
SDK 会按 Signature Version 4 自动计算规范请求、签名请求头、区域、服务名与时间戳。
:::

:::warning 避免在官方 SDK 可用时手写 SigV4 签名
- **将密钥放在代码库、镜像和 CI 变量中。** 请改用角色、SSO 和 OIDC。使用密钥扫描，并立即轮换任何已暴露的密钥。
- **将 API 密钥当作安全认证。** 它们仅用于识别客户端以便进行限流。
- **Lambda 授权方缓存了过窄的策略。** 后续对其他路由的调用会在缓存 TTL 期间被拒绝。请返回覆盖整个 API 的策略，或正确设置缓存键。
- **签名区域或服务名称错误。** 签名会失败并报 `SignatureDoesNotMatch` 或 `InvalidSignatureException`。请检查时钟、区域和服务名称。
- **在后端完全不验证用户权限。** 仅凭有效令牌并不代表该用户可以操作某条记录。
- **所有服务共用同一个角色。** 一个服务被攻破就会波及所有服务。请为每个服务分配其自己的最小权限角色。
:::

:::exam-lens 选择 IAM、JWT、Lambda 授权器或资源策略控制
- 为每种工作负载选择凭证来源，并掌握凭证提供程序链。
- 为角色和 SSO 配置 CLI 配置文件，并使用 `get-caller-identity` 进行调试。
- 能够概括 SigV4 的核心特点：“签名请求、绝不发送密钥、短暂有效期、临时令牌标头”。
- 选择正确的 API Gateway 授权方式：IAM、Cognito 或 JWT、Lambda 授权方、资源策略。明确 API 密钥并非身份验证。
- 设计无共享密钥的服务间身份验证，并在数据层强制执行应用程序级授权。

核心要点：

- 工作负载使用角色。人员使用 SSO。CI 使用 OIDC 联合。避免长期密钥。
- SDK 和 CLI 遵循凭证提供程序链，并使用 SigV4 对每个请求进行签名。
- API Gateway 提供 IAM、Cognito 和 JWT 授权方、Lambda 授权方、资源策略及使用计划。
- Lambda 授权方返回 IAM 策略和上下文，并可进行缓存。
- 应用程序代码仍需强制执行细粒度的逐条记录授权。
:::
