---
id: clf-l-2.3
exam: clf-c02
lang: zh-hans
title: "访问管理：IAM 用户、角色、策略、根用户与 IAM Identity Center"
summary: "谁能在 AWS 账户中执行哪些操作、为何必须封存根用户、策略、角色与最小权限如何运作，以及 IAM Identity Center 和 Secrets Manager 的定位。"
---

## 场景

一家营销机构两年前使用创始人的电子邮箱注册了 AWS 账户。至今所有人仍然使用该根用户和共享密码登录。一个夜间报表脚本的访问密钥被粘贴在共享文档中，而今年春天离职的一名外包人员仍然知道密码。一位客户安排了下个月的安全审查。新上任的 IT 经理收到一张工单：“在审查之前修复访问权限。禁止任何人使用根用户，每人拥有独立登录凭据，且脚本不再使用明文保存的密钥。”

## 核心知识

### 根用户（Root user）

创建账户时使用的电子邮箱和密码属于**根用户**。它对账户中的所有服务和资源拥有完全访问权限，账户内的 IAM 策略无法限制它。正因为权限极高，AWS 建议：

- 使用 **MFA** 保护根用户。AWS 对根用户强制要求 MFA，但您仍需妥善注册并保管该设备。
- 不要为根用户创建访问密钥。
- 仅在必须由根用户执行的任务中使用它，日常工作一律使用其他身份。

仅根用户可执行的任务包括更改根用户电子邮箱或密码、关闭账户、在唯一 IAM 管理员误锁自己时恢复权限，以及编辑拒绝所有主体的 S3 存储桶策略。IAM 文档维护着完整清单。

### IAM 核心组件

**AWS Identity and Access Management (IAM)** 控制谁可以登录（身份验证）以及登录后可以执行什么操作（授权）。

| 组件 | 含义 | 适用场景 |
|---|---|---|
| **IAM user** | 单个账户内具有长期凭据的身份 | 无法使用联合身份或角色的极少数情况 |
| **IAM group** | 共享策略的用户集合 | 为多名用户授予相同权限 |
| **IAM role** | 可由人员或服务担任并获取临时凭据的身份 | AWS 上的工作负载、跨账户访问、联合身份员工 |
| **IAM policy** | 允许或拒绝对资源执行操作的 JSON 文档 | 定义权限 |

### 策略的工作原理

策略由多条语句组成。每条语句包含 **Effect**（Allow 或 Deny）、**Actions**（如 `s3:GetObject`）、**Resources**（如单个存储桶）以及可选的 **Conditions**。所有请求默认被拒绝。显式 Allow 授予访问权限，而显式 Deny 永远优先于 Allow。

**AWS managed policies** 由 AWS 编写并更新，适用于常见工作职能。**Customer managed policies** 由您自行编写，权限控制更精确。起步阶段可以使用 AWS 托管策略，随后逐步过渡到仅授予必要权限的客户托管策略。

### 考试重点考查的最佳实践

- **最小权限**：只授予任务所需的权限，随后结合访问数据继续收紧。
- **临时凭据**：人员通过联合身份登录，工作负载使用角色。为 EC2 实例或 Lambda 函数附加 IAM 角色，而不是存放访问密钥。
- **MFA**：为所有访问控制台的人员启用 MFA，尤其是根用户。
- **清理未使用的对象**：删除闲置的用户、角色、密钥和权限。IAM 会显示最后使用信息供参考。
- **使用条件**：添加额外护栏，例如要求启用 MFA 或限制来源网络。

### IAM Identity Center

**AWS IAM Identity Center** 是为企业员工提供跨多个 AWS 账户和应用访问的推荐方式。用户使用 Identity Center 目录或外部身份提供商（如 Microsoft Entra ID 或 Okta）单点登录。**Permission sets** 定义用户在每个账户中可执行的操作，Identity Center 会据此创建对应角色。当员工离职时，在身份提供商中禁用该账户即可立即撤销其所有访问权限。

### 密钥与机密管理

**AWS Secrets Manager** 用于存储数据库密码和 API 密钥等机密信息，通过 IAM 控制读取权限，并支持自动**轮换**。**AWS Systems Manager Parameter Store** 用于存储配置值和较简单的机密。应用程序在运行时获取机密，因此无需将其写入代码或共享文档。

### 授权方式对比

| 需求 | 最佳选择 |
|---|---|
| 员工通过单次登录访问多个账户 | 配合 Permission sets 使用 IAM Identity Center |
| EC2 实例读取 S3 | 为实例附加 IAM 角色 |
| 合作伙伴账户读取单个存储桶 | 跨账户 IAM 角色或存储桶策略 |
| 无法使用角色的第三方工具 | 作为最后手段，使用窄权限策略并定期轮换密钥的 IAM 用户 |

## 实践运作方式

IT 经理将整改规划为一次包含四个步骤的变更。

```text
Change: AWS access cleanup (agency account 111122223333)

Step 1  Root user
        Change password, register MFA device, delete any root access keys
        Store recovery details in the company safe, not a shared doc
Step 2  Workforce sign-in
        Enable IAM Identity Center, connect the company identity provider
        Permission sets: AdminAccess (2 people), PowerUser (devs), ReadOnly (account managers)
Step 3  Reporting script
        Move the script to a Lambda function with an IAM role
        Role policy: read one S3 bucket, write one reports bucket
        Delete the old access key
Step 4  Review
        IAM credential report, remove unused users and keys
```

### 面向脚本的最小权限策略

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

该角色只能读取一个存储桶并写入另一个存储桶。其他所有操作均被禁止，因为未显式允许的操作默认被拒绝。

### 验证整改结果

IAM 控制台仪表板会展示安全建议，例如根用户 MFA 状态。通过 CLI 可以执行：

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

账户摘要统计用户、角色和 MFA 设备数量。凭据报告列出每个用户的密码和密钥使用年限及最后使用时间，可直接放进提交给客户的证据包中。

## 常见误区

- **用根用户处理日常工作。** 根用户不受 IAM 策略限制。应启用 MFA 封存，仅用于根用户专属任务。
- **把访问密钥存放在实例或代码中。** 应附加角色，由 AWS 自动发放临时凭据。
- **图省事直接授予 AdministratorAccess。** 应从最小权限起步，仅在确有需求时再增加权限。
- **以为 Allow 可以覆盖 Deny。** 显式 Deny 永远优先。
- **在每个账户中为每个人单独创建 IAM 用户。** 应使用 IAM Identity Center 实现跨账户集中登录。

## 考试重点

- 解释为何必须为根用户启用 MFA 且仅用于根用户专属任务。
- 区分 IAM 用户、组、角色和策略，并为工作负载选择角色。
- 应用最小权限原则，理解默认拒绝与显式拒绝规则。
- 为跨账户员工单点登录选择 IAM Identity Center。
- 选择 Secrets Manager 存储并自动轮换凭据。

## 总结

- 根用户拥有无法受限的完全权限；需启用 MFA 保护并避免日常使用。
- IAM 用户、组、角色和策略定义谁能做什么；角色提供临时凭据。
- 请求默认拒绝，Allow 授予权限，显式 Deny 始终胜出。
- IAM Identity Center 通过 Permission sets 为员工提供跨多账户的单点登录。
- Secrets Manager 存储并轮换机密，避免其出现在代码或文档中。
