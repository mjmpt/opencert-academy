---
id: dva3-l-2.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: zh-hans
title: 面向开发人员的 IAM：角色、策略、STS 与跨账户访问
summary: 身份策略与资源策略、请求评估方式、角色与信任策略、AssumeRole、PassRole 以及跨账户模式。
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-13
  expect:
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles
  checked: 2026-12-13
  expect:
  - iam role
  - temporary
- url: https://docs.aws.amazon.com/STS/latest/APIReference/API_AssumeRole.html
  title: AssumeRole (AWS STS API reference)
  checked: 2026-12-13
  expect:
  - assumerole
  - durationseconds
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
  title: Grant a user permissions to pass a role to an AWS service
  checked: 2026-12-13
  expect:
  - passrole
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM
  checked: 2026-12-13
  expect:
  - least privilege
  - temporary credentials
---

:::brief 生产 Lambda 执行角色持有过宽的 S3 通配符权限
账户 A 中的报告 Lambda 函数需要读取账户 B 拥有的一个 S3 存储桶，并且开发人员的 CI 作业必须能够部署到生产账户，而无需任何人创建长期访问密钥。队友将 `"Action": "*", "Resource": "*"` 粘贴到策略中“只是为了让它工作”。您被要求将其替换为最小权限，并解释为什么即使在更改了存储桶策略后，跨账户读取仍会失败并显示 `AccessDenied`。
:::

## 应用 IAM 角色、策略、STS AssumeRole 与跨账号访问

### 主体、身份与凭证

**主体** (principal) 是可以发出请求的实体：IAM 用户、IAM 角色、联合用户、AWS 服务或匿名调用者。对于应用程序，AWS 指南是一致的：**不要使用长期访问密钥**。赋予工作负载 **IAM 角色**，并让它们从 AWS Security Token Service (STS) 接收**临时凭证**（访问密钥 ID、秘密密钥和会话令牌）。角色由 Lambda 函数、ECS 任务、EC2 实例（通过实例配置文件）、CI/CD 作业以及通过联合身份验证的人员担任。

### 策略类型

- **基于身份的策略**：附加到用户、组或角色的 JSON。它们规定了该身份可以执行的操作。
- **基于资源的策略**：附加到资源的 JSON（S3 存储桶策略、SQS 队列策略、KMS 密钥策略、Lambda 资源策略、角色信任策略）。它们规定了谁可以访问该资源，包括来自其他账户的主体。
- **权限边界**：设置基于身份的策略可以授予用户或角色的最大权限。
- **AWS Organizations 中的服务控制策略 (SCP)**：设置账户的上限。
- **会话策略**：在担任角色时传递，以进一步缩小该会话的范围。

策略语句具有 `Effect`（允许或拒绝，Allow 或 Deny）、`Action`、`Resource`、可选的 `Principal`（仅限资源策略）以及可选的 `Condition`。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadOneTable",
    "Effect": "Allow",
    "Action": ["dynamodb:GetItem", "dynamodb:Query"],
    "Resource": "arn:aws:dynamodb:eu-west-1:111122223333:table/Orders",
    "Condition": {"ForAllValues:StringEquals": {"dynamodb:LeadingKeys": ["${aws:userid}"]}}
  }]
}
```

### 请求评估方式

对于请求，AWS 会评估所有适用的策略：

1. 默认情况下，**一切都被拒绝**（隐式拒绝，implicit deny）。
2. 任何适用策略中的**显式拒绝**（explicit Deny）优先于所有允许（Allow）。
3. 否则，必须存在**允许** (Allow)，并且边界（SCP、权限边界、会话策略）也必须允许。
4. 在**单个账户**内，身份策略**或**资源策略中的 Allow 就足够了（有一些例外，例如 KMS 密钥，其密钥政策必须允许访问）。
5. 对于**跨账户**访问，**双方**都必须允许：调用者账户中的身份策略以及资源账户中的资源策略。

这就是场景的答案：账户 B 中的存储桶策略允许了来自账户 A 的角色，但账户 A 中函数的角色对该存储桶没有 `s3:GetObject` 权限。跨账户需要双方都允许。

### 角色：信任策略与权限

IAM 角色有两种策略：

- **信任策略**（角色上的基于资源的策略），规定了**谁可以担任该角色**，例如 `lambda.amazonaws.com`、另一个账户中的角色或联合身份。
- **权限策略**，规定了角色被担任后可以做什么。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ci-deployer"},
    "Action": "sts:AssumeRole",
    "Condition": {"StringEquals": {"sts:ExternalId": "partner-7781"}}
  }]
}
```

`ExternalId` 条件可防止第三方在您的账户中担任角色时的“混淆代理人” (confused deputy) 问题。

### AWS STS 与 AssumeRole

`sts:AssumeRole` 返回角色的临时凭证。`DurationSeconds` 默认为一小时，受角色的最大会话持续时间（从一小时到 12 小时不等）限制。角色链（一个角色担任另一个角色）限制为一小时的会话。相关调用：`AssumeRoleWithWebIdentity`（OIDC 身份提供商，由 Kubernetes 服务账户和 GitHub Actions 使用）、`AssumeRoleWithSAML` 和 `GetSessionToken`。`aws sts get-caller-identity` 会告诉您正在使用哪个身份。

### PassRole

当您将角色赋予某个服务时（例如，使用执行角色创建 Lambda 函数，或创建 ECS 任务），调用者需要对该角色拥有 **`iam:PassRole`** 权限。这可以防止用户将功能更强大的角色交给服务并升级权限。将 PassRole 限制为特定的角色 ARN 以及带有 `iam:PassedToService` 条件键的服务。

### 服务角色与执行角色

**服务角色**是服务为在您的账户中行事而担任的角色（CodePipeline、CloudFormation、Lambda）。保持每个角色窄小，按函数或按管道划分。

### 基于属性和基于条件的访问

条件通过标签、IP、时间、加密、多重身份验证或请求的主体标签来优化权限。**ABAC（基于属性的访问控制）**比较主体和资源上的标签（`aws:PrincipalTag/team` 等于 `aws:ResourceTag/team`），以便单个策略扩展到许多团队。

| 访问方式 | 适用场景 | 主要检查 |
|---|---|---|
| 使用临时凭证的 IAM 角色 | AWS 工作负载和跨账户访问 | 同时检查信任策略和权限策略 |
| Cognito 用户池 | 应用程序用户登录 | 验证预期的 JWT 和声明 |
| Cognito 身份池 | 为应用用户提供临时 AWS 凭证 | 将角色限制为用户自己的资源 |
| 预签名 URL | 临时访问一项 S3 操作 | 将 URL 作为持有者凭证保护 |

- **会话时间长于角色允许的时间。** `DurationSeconds` 不能超过角色的最大会话持续时间。

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Lambda 执行角色最小权限检查",
  "prompt": "调整规则使 order_fn 仅能读取 orders/in.json 与写入 results/out.json，同时禁止删除订单或执行无关 IAM 操作。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "rules": [
    {
      "id": "allow-s3-get-orders",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "allow-s3-put-results",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "enabled": false
    },
    {
      "id": "allow-s3-delete-legacy",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "deny-s3-delete-orders",
      "effect": "DENY",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "order_fn 读取 orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "函数需要读取输入对象。"
    },
    {
      "label": "order_fn 写入 results/out.json",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "启用 allow-s3-put-results 以保存输出。"
    },
    {
      "label": "order_fn 尝试删除 orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "启用 deny-s3-delete-orders 或禁用 allow-s3-delete-legacy。"
    },
    {
      "label": "order_fn 尝试 iam:CreateUser",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "无 Allow 规则的无关 IAM 操作会被隐式拒绝。"
    }
  ]
}
```

## 将执行角色与信任策略收紧至最小权限

替换报告函数的通配符策略。首先找出它需要什么（例如，从 CloudTrail 或 IAM Access Analyzer 策略生成中获取），然后在账户 A 中编写狭窄的语句：

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

在账户 B 中编写存储桶策略：

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/report-reader"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

两者到位后，函数即可读取。如果存储桶使用带有客户托管密钥的 SSE-KMS，则 B 中的密钥策略也必须允许该角色（参见 KMS 课程）。

对于 CI，担任部署角色而不是存储密钥。从外壳 (shell) 执行：

```bash
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::999988887777:role/prod-deployer \
  --role-session-name ci-$CI_JOB_ID \
  --duration-seconds 3600 \
  --query Credentials --output json)

export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
aws sts get-caller-identity
```

在代码中，SDK 可以做同样的事情并在过期前刷新：

```python
import boto3

sts = boto3.client("sts")
resp = sts.assume_role(RoleArn="arn:aws:iam::999988887777:role/prod-deployer",
                       RoleSessionName="deploy")
c = resp["Credentials"]
s3 = boto3.client("s3", aws_access_key_id=c["AccessKeyId"],
                  aws_secret_access_key=c["SecretAccessKey"],
                  aws_session_token=c["SessionToken"])
```

CLI 配置文件可以通过声明方式执行此操作，在 `~/.aws/config` 中配置 `role_arn` 和 `source_profile`。最后，添加对危险操作的拒绝作为护栏，因为显式拒绝是无法被覆盖的：

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict 身份策略允许 s3:DeleteObject，但存储桶策略显式拒绝该操作，最终效果是什么？
拒绝（Deny）。在 AWS IAM 中，显式拒绝始终覆盖所有允许。
:::

:::warning 避免在应用代码中硬编码长期 IAM 访问密钥
- **生产策略中的通配符。** 使用特定的操作和资源 ARN。从代码调用的内容开始。
- **仅修复跨账户调用的单侧。** 身份策略和资源策略都必须允许。
- **代码或 CI 变量中的长期访问密钥。** 使用角色、Web 身份联合或 IAM Identity Center。
- **忘记 `iam:PassRole`。** 使用角色创建函数或任务会失败，并显示“无权执行 iam:PassRole”。
- **混淆信任策略和权限策略。** “无权执行 sts:AssumeRole”是信任问题。“无权执行 s3:GetObject”是权限问题。
- **假设允许可以战胜拒绝。** 显式拒绝永远获胜。
:::

:::exam-lens 综合评估身份策略、资源策略与显式拒绝
- 确定缺失的权限位于何处：身份策略、资源策略、信任策略、权限边界、SCP 或 KMS 密钥策略。
- 应用评估规则：隐式拒绝、显式拒绝获胜、跨账户需要双方允许。
- 使用角色和通过 STS 的临时凭证代替访问密钥，并为 OIDC 联合选择 `AssumeRoleWithWebIdentity`。
- 正确使用 `iam:PassRole`，并使用条件或 ABAC 来实现扩展的最小权限。
- 阅读策略并说明其允许的内容。

核心要点：

- 优先使用角色和临时凭证。避免使用长期密钥。
- 请求默认被拒绝。显式拒绝获胜。跨账户需要双方允许。
- 角色具有信任策略（谁可以担任）和权限策略（它可以做什么）。
- STS 发行临时凭证，默认会话时间为一小时。
- `iam:PassRole` 保护角色交接。条件和 ABAC 扩展最小权限。
:::
