---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: zh-hans
title: "访问管理：IAM 用户、角色、策略、根用户与 IAM Identity Center"
summary: "谁可以在 AWS 账号中执行哪些操作、为何必须严加保护根用户、策略与角色及最小权限如何运作，以及 IAM Identity Center 和 Secrets Manager 的适用场景。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 审计前访问权限整改
一家营销机构两年前使用创始人的邮箱创建了 AWS 账号，至今所有人仍在共用该**根用户**密码。一个夜间报表脚本使用粘贴在共享文档中的静态访问密钥，且一名已离职外包人员仍知道登录信息。要在下月客户评审前加固 AWS 访问权限，必须保护根用户、将员工迁移至 **AWS IAM Identity Center**、用 **IAM Roles（临时凭证）**替代静态密钥，并将剩余凭据保存在 **AWS Secrets Manager** 中。
:::

## AWS IAM 核心组件与根用户保护

- **AWS 账号根用户（Root User）**：随账号创建的身份，其访问权限并非来自用户或角色策略。请保护根凭据、为根登录启用 MFA，并仅在必须使用根用户的任务中使用。AWS Organizations 可集中管理成员账号的根访问。
- **IAM Identity Center**（员工访问推荐）：利用既有身份提供商（如 Microsoft Entra ID 或 Okta）实现多账号单点登录，并通过 **permission sets** 借助账号角色定义访问权限。人员离职时请移除分配，并在需要于会话过期前中止权限时执行活动会话吊销流程。
- **IAM Roles**（工作负载与跨账号访问推荐）：自动向 EC2 实例、Lambda 函数或联合身份用户发放**临时凭证**，避免在服务器或代码中存放长期访问密钥。
- **IAM Users & Groups**：单个账号内的长期身份；请将策略附加到 **IAM Groups** 而非单个用户，并在可用联合身份或角色时避免使用 IAM 用户。
- **IAM 策略（Policies）**：描述允许或拒绝请求的 JSON 文档。语句可指定 `Effect`、`Action`、`Resource` 与 `Condition`。访问默认隐式拒绝；适用的 Allow 可在权限边界内授权；匹配的显式 Deny 始终覆盖任何 Allow。
- **AWS Secrets Manager 对比 Systems Manager Parameter Store**：**Secrets Manager** 用于存储数据库凭据等机密并支持配置轮换；**Parameter Store** 用于存储应用配置值和较简单的机密。

## 交互实验：执行 AWS IAM 最小权限评估

请切换 `reporting_lambda_role` 的规则。初始状态包含一条允许删除活动对象的遗留 Allow 规则。实验结束时，该角色必须能够读取指定的输入对象并写入指定的输出对象，且不能删除输入或列出源存储桶。本实验仅评估单个角色上的匹配语句，不评估条件、权限边界、组织策略或存储桶策略。

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM 最小权限与显式拒绝评估",
  "prompt": "启用最小必需规则，使 Lambda 角色能够读取 campaigns/q4.csv、写入 reports/q4.csv，且既不能删除输入也不能列出源存储桶。",
  "trademark": "模拟 AWS IAM 策略练习。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda 角色读取 agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "显式 Allow 授予对源活动存储桶中指定对象的读取权限。"
    },
    {
      "label": "Lambda 角色写入 agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "请启用 iam-lambda-write-reports，以便角色能够写入生成的报表。"
    },
    {
      "label": "Lambda 角色尝试对 agency-campaign-data 执行 s3:DeleteObject",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "启用 iam-explicit-deny-delete-campaign（或禁用遗留 Allow）：显式 Deny 始终覆盖任何 Allow。"
    },
    {
      "label": "Lambda 角色尝试列出源存储桶",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "工作程序读取的是已知对象键，没有任何规则授予存储桶级 ListBucket 操作。"
    }
  ]
}
```

## 编写范围受限的 S3 身份策略

请参考 AWS [Amazon S3 身份策略示例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)确认每项操作对应的资源类型。在报表工单中，Lambda 函数从任务配置中直接获得两个对象键，无需浏览存储桶，因此仅授予命名对象权限并省略存储桶操作。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

将此类权限附加到执行角色。另外，角色的信任策略（trust policy）允许 Lambda 服务代入该角色：信任关系回答“谁能获取此角色的凭证”，权限策略回答“获得角色后能做什么”。若旧的删除授权不再需要请直接移除；过渡期间，针对 `s3:DeleteObject` 的显式 Deny 会覆盖匹配的 Allow。

## 分别管理员工访问与活动会话

按工单任务为分析师和运维人员分配不同的 permission sets。外包人员离开时，移除其角色分配；在紧急事件中执行 IAM Identity Center 的[活动会话吊销流程](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html)，因为在身份提供商中禁用用户不会立即清除已签发的 AWS 角色会话。

## 使用 IAM Credential Report 审计账号凭据

迁移报表脚本后，按照 AWS [凭据报告流程](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html)核查旧 IAM 用户与密钥的状态：

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` 返回 Base64 编码的 CSV，记录密码状态、MFA 状态以及每个 IAM 用户前两个访问密钥的信息。四小时内生成的报告可能被 AWS 复用，因此请核对生成时间。另需单独审查 IAM Identity Center 分配及 Secrets Manager 中的凭据轮换。

:::predict 先预测再查看：某个 IAM 用户属于两个 IAM 组。A 组附加了允许所有存储桶 `Allow s3:*` 的策略，B 组附加了 `Deny s3:DeleteObject` 作用于 `arn:aws:s3:::agency-campaign-data/*` 的策略。该用户能否删除 `agency-campaign-data` 中的对象？
**不能。** 在 AWS IAM 策略评估中，无论哪条策略或哪个组授予了 Allow，**显式 Deny 始终优先覆盖任何显式 Allow**。
:::

:::warning IAM 常见考试陷阱
- **将访问密钥放在 EC2 实例或应用代码中**：请改用 **IAM Role**，由 AWS 自动签发短期临时凭证。
- **为每位员工在每个 AWS 账号重复创建 IAM 用户**：请使用 **AWS IAM Identity Center** 实现多账号集中式 SSO。
- **混淆 Secrets Manager 与 KMS**：**AWS KMS** 管理加密密钥；**AWS Secrets Manager** 存储机密并支持为凭据配置自动轮换。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.3）检查点
- 严控**根用户**（启用 MFA、不创建访问密钥、仅执行根用户专属任务）。
- 优先采用**临时凭证**（工作负载与跨账号用 **IAM Roles**；员工 SSO 用 **IAM Identity Center**）。
- 熟记策略评估顺序：**默认隐式 Deny -> 显式 Allow -> 显式 Deny 永远优先**。
- 当题目要求存储并**自动轮换**数据库密码或 API 密钥时，选择 **AWS Secrets Manager**。
:::


## 对比身份策略、资源策略与角色信任策略

身份策略附加到 IAM 用户、组或角色，描述该身份可以请求什么；资源策略附加到资源（如 S3 存储桶），描述哪个主体可以对资源执行哪些操作；IAM 角色的信任策略则是决定谁能调用 `sts:AssumeRole` 的资源策略。以下同账号存储桶策略授予读取输入对象的权限并拒绝所有非 TLS 请求：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

以下信任策略仅允许 Lambda 服务主体代入角色，不含任何密钥或密码：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

只读审查时请分别检查角色信任文档、附加的托管/内联策略以及存储桶策略，并核对准确的动作与 ARN：`s3:ListBucket` 作用于存储桶 ARN，而 `s3:GetObject`、`s3:PutObject` 和 `s3:DeleteObject` 作用于对象 ARN。在跨账号场景中必须同时审查身份侧和资源侧授权，且任何匹配的显式 Deny 仍会覆盖 Allow。请仅在获批的审计目录存放 credential report，切勿在课程、fixture 或工单中填入真实密钥。
