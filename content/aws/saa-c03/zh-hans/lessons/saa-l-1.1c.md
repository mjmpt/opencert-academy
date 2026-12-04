---
id: saa-l-1.1c
exam: saa-c03
lang: zh-hans
title: "多账户安全：Organizations、SCP、Control Tower、Identity Center 与联合身份认证"
summary: "使用 Organizations、服务控制策略、Control Tower、IAM Identity Center 和目录联合身份认证，为多个 AWS 账户设计安全策略。"
---

## 场景

一家金融科技公司在两年内从 3 个 AWS 账户增长到 40 个账户。每个账户都有各自独立的 IAM 用户。部分团队为了省钱关闭了 CloudTrail，一个账户在未经批准的区域运行，审计团队也无法获取一份完整的访问权限清单。CISO 要求建立一套架构：新账户在创建时就自带安全护栏，员工只需单点登录，且特定操作对所有人（包括账户管理员）都予以阻止。

## 核心知识

### 为什么要使用多账户

AWS 账户是权限、配额、计费和影响范围（blast radius）方面最强的隔离边界。企业通常按环境（生产、测试）、工作负载、团队以及职能（安全、日志、共享服务）拆分账户。单一账户中的安全事件或操作失误不会蔓延到其他账户。多账户的代价在于管理开销，而 AWS Organizations、Control Tower 和 IAM Identity Center 正是为了消除这类开销而设计的。

### AWS Organizations

AWS Organizations 允许您在一个**组织（organization）**中创建或邀请账户，并在顶层设置一个**管理账户（management account）**。账户位于**组织单位（OU）**中，OU 可以嵌套。您将策略附加到根、OU 或账户，策略会向下继承。Organizations 还提供合并账单功能，由单一付款账户接收合并账单，并在整个组织内享受批量折扣。Organizations 支持多种策略类型，包括服务控制策略、标签策略、备份策略和 AI 服务退出策略。

常见的组织结构包含 Security、Infrastructure、Workloads（其下再分 Prod 和 NonProd）、Sandbox 和 Suspended 等 OU。管理账户中不应运行任何工作负载，仅用于计费和组织管理。

### 服务控制策略

SCP 是针对成员账户中 IAM 用户和角色可用最大权限的护栏。重要特性如下：

- SCP 从不授予权限。身份必须同时在自身策略中拥有允许语句，且不受 SCP 阻止。
- SCP 适用于成员账户中的每个主体，包括该账户的根用户，但不适用于管理账户。
- SCP 不影响服务相关角色。
- 有效权限是从根一路向下到账户各级 SCP 的交集。
- 存在两种常见策略模式。**拒绝列表**保留默认的 `FullAWSAccess` 策略并添加显式拒绝；**允许列表**移除 `FullAWSAccess` 并仅列出允许的服务。拒绝列表更易于维护。

典型 SCP 用途包括：阻止离开组织，防止禁用 CloudTrail、GuardDuty 或 Config，使用 `aws:RequestedRegion` 限制区域，强制要求加密，以及禁止创建带访问密钥的 IAM 用户。

### AWS Control Tower

Control Tower 使用最佳实践蓝图搭建并治理多账户环境，称为**着陆区（landing zone）**。它会创建 OU 结构、日志归档账户和审计账户，跨账户启用 CloudTrail 和 Config，并配置 IAM Identity Center。**控制措施（Controls）**（以前称为护栏）分为预防性（通过 SCP 或资源控制策略实现）、检测性（通过 AWS Config 规则实现）或主动性（CloudFormation hooks）。**Account Factory** 负责配置符合基线规范的新账户。如果您希望无需自行搭建即可获得受治理的基线环境，请选择 Control Tower；如果您需要高度自定义的结构并计划以代码方式管理基线，则单独使用 Organizations。

### IAM Identity Center

IAM Identity Center 是为员工提供跨 AWS 账户和应用程序单点登录访问的推荐方式。它构建在 Organizations 之上。您可以连接身份源：内置的 Identity Center 目录、Active Directory（通过 AWS Managed Microsoft AD 或 AD Connector），或支持 SAML 2.0 及 SCIM 预配的外部身份提供商。随后，您创建作为策略模板的**权限集（permission sets）**，并将用户或组连同权限集分配到相应账户。Identity Center 会在每个目标账户中创建角色，用户可通过访问门户或 CLI（`aws sso login`）获取短期凭证。

### 联合身份认证与目录服务

当身份信息已存在于企业目录中时，请使用联合身份认证。主要有以下几种方案：

| 需求 | 选择 |
|---|---|
| 员工访问多个账户和应用 | IAM Identity Center 搭配企业 IdP 或 AD |
| 单一账户、已有 SAML IdP、不使用 Identity Center | IAM SAML 身份提供商及按组配置的角色 |
| Windows 工作负载需要在 AWS 中使用 Active Directory | AWS Managed Microsoft AD，需要时与本地 AD 建立信任关系 |
| 代理登录到现有本地 AD 且不复制数据 | AD Connector |
| 您的应用程序客户登录 | Amazon Cognito（与员工访问属于不同场景） |

### 跨账户共享资源

AWS Resource Access Manager (RAM) 可在不复制资源的情况下，与其他账户或 OU 共享 VPC 子网、Transit Gateway 附件、Route 53 Resolver 规则和 License Manager 配置等资源。组织内部的共享只需启用一次，之后无需逐一发送邀请。例如，共享服务账户拥有一个 VPC，并将子网共享给工作负载账户，各团队即可在并非由其所有的子网中启动资源。

## 实践运作方式

以下 SCP 示例用于阻止在两个已批准区域之外执行操作（全局服务除外），并保护安全服务不被关闭。该策略附加到 Workloads OU。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

推行步骤：

1. 在管理账户中启用 Control Tower，并选择主区域和受治理区域。
2. 将现有账户移入新的 OU（注册纳入管理），使其接收基线配置。
3. 将企业身份提供商连接到 IAM Identity Center，并启用 SCIM 以同步组信息。
4. 创建权限集（ReadOnly、Developer、Admin），并将组分配到各个账户。
5. 先在 Sandbox OU 上测试该 SCP，然后再将其附加到 Workloads OU。错误的 SCP 可能会锁死整个账户。
6. 确认 SSO 访问正常后，删除旧的 IAM 用户。

## 常见误区

- **指望 SCP 授予访问权限。** 它只做限制。如果 IAM 中没有允许语句，任何操作都无法成功。
- **一开始就在根层级附加严格的 SCP。** 请先在沙盒 OU 中测试。错误的拒绝语句会阻断其下的所有账户。
- **忘记 SCP 会跳过管理账户。** 不要在管理账户中运行工作负载。
- **在每个账户中分别使用 IAM 用户，而不是 Identity Center。** 这会成倍增加凭证数量和审计工作量。
- **混淆 Cognito 与 Identity Center。** Cognito 面向应用程序客户，Identity Center 面向企业员工。
- **允许列表 SCP 包含的服务不足。** 这会导致新服务悄然失效。除非合规体系明确要求允许列表，否则应优先使用拒绝列表。

## 考试重点

- 推荐使用带 OU 和 SCP 的 Organizations 实施全组织范围的护栏。
- 选择 Control Tower 构建受治理的着陆区，并使用 Account Factory 预配新账户。
- 为员工 SSO 选择 IAM Identity Center，并选择正确的目录方案（Managed AD、AD Connector、外部 IdP）。
- 将有效权限推演为 IAM 策略与 SCP 的交集。
- 选择 RAM 跨账户共享子网等资源，而无需复制资源。

## 总结

- 多账户提供强隔离；Organizations 增加层级结构、合并账单和策略管理。
- SCP 对成员账户中的所有主体（包括根用户）设定权限上限，但从不授予权限。
- Control Tower 使用预防性、检测性和主动性控制搭建并治理着陆区。
- IAM Identity Center 通过权限集为员工提供跨账户 SSO。
- 选择与现有身份系统相匹配的目录方案。
- RAM 可跨账户共享资源而无需复制。
