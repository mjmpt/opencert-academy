---
id: sap-l-2.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.1
lang: zh-hans
title: 设计身份安全架构：主体、联合和最小权限
summary: 人员联合身份，工作负载担任角色，密钥是例外。 临时凭证到期并限制泄露损害。 权限集把岗位集中映射到账户。 边界阻止委派管理员铸造过量权限。 Access Analyzer 发现的未用访问应删除，而不是归档。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles (AWS)
  checked: 2026-12-10
  expect:
  - iam roles
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: AWS multi-factor authentication in IAM (AWS)
  checked: 2026-12-10
  expect:
  - multi-factor authentication
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html
  title: Access keys for IAM users (AWS)
  checked: 2026-12-10
  expect:
  - access keys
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
一家有 300 名员工和 20 个 AWS 账户的公司，每个项目仍使用一个共享管理员访问密钥，存放在 wiki 里。前承包商离职数月后密钥仍有效，能创建角色的开发人员可给角色授予完整管理员权限。管理层要求人员一次登录、工作负载短期凭证、权限仅限本岗位。您需要一种消除常驻密钥并防提权的身份架构。
:::

## 核心知识

### 主体与临时凭证

每个 AWS 请求都由主体发出：根用户、IAM 用户、IAM 角色会话，或映射到角色的联合身份。根用户每账户只有一个，能做任何事，包括关闭账户，必须带 MFA、无访问密钥，只用于保留给它的少数任务。IAM 用户是带密码或访问密钥的长期身份。某些遗留路径仍需要它们，但它们是最可能泄露的身份类型，因为复制到笔记本或仓库的密钥会一直授予访问，直到有人记得轮换或删除。IAM 角色携带权限却无永久凭证，因此工作负载或人员担任角色后收到会到期的凭证。

临时凭证改变风险计算。泄露的会话凭证在几分钟到几小时内过期，而不是工作到手工吊销为止。角色可按工作负载、任务和环境作用域，使最小权限切实可行。计算方面，实例配置文件把角色附加到 EC2 实例，任务角色作用域 ECS 任务，Lambda 执行角色作用域函数。人员方面，经 IAM Identity Center 或外部身份提供商联合，在企业身份验证和 MFA 后发放角色会话，免除每账户 IAM 用户。架构规则简单易述却难事后改造：人员经联合进入，工作负载经角色运行，长期密钥是带负责人和轮换日期的例外。

### 联合与单点登录

IAM Identity Center 是 AWS Organizations 中跨账户中心登录的 AWS 服务。用户经 Identity Center 本身或经连接的外部身份提供商（如 Microsoft Entra ID 或 Okta）验证，由提供商强制 MFA。访问由附加到主体、作用于特定账户的权限集授予，每次登录只产生带那些权限的角色会话。在提供商停用用户可一次移除处处访问，解决场景中的前承包商问题。权限集有版本，可按代码管理，提供商组可映射到权限集，而不是逐账户手工维护名单。

工作负载联合循同一直觉经信任策略。GitHub Actions 工作流、Kubernetes 服务账户或本地应用，可在外部身份呈现可验声明、且满足仓库、分支或集群等条件时担任角色。信任策略而非存储密钥才是凭证。短期 Web 身份令牌和实例元数据服务是这类声明源。遗留系统实在无法联合时，用一个窄 IAM 用户隔离它，拒绝交互式控制台登录，自动轮换密钥，并记录到期计划。把密钥存在代码、镜像或环境文件中的考试答案，直接使身份目标失败。

### 作为设计循环的最小权限

最小权限意味着主体只收到任务所需的权限、所需资源上、适用条件之下。它迭代实现：从岗位职能托管策略出发，用 IAM Access Analyzer 从 CloudTrail 历史和最后使用数据生成策略并仪表化实际使用，移除未用权限，添加来源组织、MFA 是否存在、区域或资源标签等条件。权限边界封顶委派管理员可授予的范围，解决角色创建者铸造管理员的场景：创建者只能附加边界内策略，边界本身修改需职责分离。

提权路径需要有意评审。创建角色并附加强大策略、更新策略版本、把角色传给服务、修改信任策略，组合后都可成为提权步骤。以边界策略控制这些，在工作负载账户拒绝敏感 IAM 操作，把 IAM 管理集中到安全账户，并经 CloudTrail 事件规则对策略变更告警。根用户加固、人员主体强制 MFA、移除未用凭证和季度访问评审是基线控制。考试期待最小权限答案写明机制、作用域条件和评审循环，而不只是重复该短语。

## 实践运作方式

移除共享密钥，经 Identity Center 权限集重发访问。命令块在授予前模拟主体策略，这是最小权限变更的安全顺序。

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:role/DeployOrders \
  --action-names dynamodb:PutItem,s3:PutObject \
  --resource-arns arn:aws:dynamodb:us-east-1:111122223333:table/orders,arn:aws:s3:::deploy-artifacts/orders/app.zip
```

步骤 1：清点每个带密钥的 IAM 用户、每个根密钥，以及允许宽泛外部主体的每个角色信任。立即停用已离职用户的密钥，为每个剩余密钥设带具名负责人的删除日期。

步骤 2：把 Identity Center 连接到企业提供商，在提供商强制 MFA，按岗位和账户定义权限集，例如沙箱中 DeveloperReadOnly 和生产中 Deployer，默认无控制台管理员。

步骤 3：以角色替换工作负载密钥。用作用域精确到工作负载使用的表、存储桶和队列的策略附加实例配置文件和任务角色，然后从配置存储删除密钥，并轮换曾共享的任何凭证。

步骤 4：给委派角色创建者应用权限边界，使创建角色永不超过边界。开启 Access Analyzer 关于外部访问和未用权限的发现，以删除工单而非仅报告每月评审它们。

### 对比

| 身份类型 | 用途 | 凭证寿命 |
| --- | --- | --- |
| 根用户 | 仅账户保留任务，带 MFA | 无密钥，仅保险库保存的应急用途 |
| 经 Identity Center 联合的人员 | 员工跨账户访问 | 会话到期，提供商强制 MFA |
| IAM 角色会话 | EC2、ECS、Lambda 与 CI 系统上的工作负载 | 临时凭证自动轮换 |
| 带密钥的 IAM 用户 | 带负责人和到期的遗留例外 | 长期，轮换监控或删除 |

:::predict 承包商账户已在企业身份提供商中停用，但账户清单中仍显示一把旧 IAM 访问密钥。管理员应怎么做？今后员工应如何访问？
停用并删除承包商密钥，然后确认 CloudTrail 和凭证报告中没有仍在使用且需要例外处理的记录。让员工通过映射到岗位组的 IAM Identity Center 权限集访问，并由身份提供商强制执行 MFA。工作负载应使用权限范围严格受限的角色，并获取临时凭证。角色权限边界应限制委派的角色创建，且只有独立的可信团队才能更改该边界。这同时弥补已发现的两个缺口：离职停权由中央统一处理，创建角色也不再自动获得不受限制的权限。迁移后检查最后使用时间和策略活动，删减岗位不需要的权限。
:::

```oca-lab
{
  "id": "sap-c03-identity-key-offboarding",
  "type": "branch",
  "title": "弥补离职停权缺口并限制委派角色",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "企业身份提供商显示一名承包商已停用，但账户清单中此人的 IAM 访问密钥仍处于启用状态。管理员首先应怎么做？",
      "choices": [
        {
          "label": "立即停用密钥，保留其使用证据，检查是否存在获批的依赖，并在检查完成后将其删除。",
          "verdict": "best",
          "outcome": "前承包商无法再使用该有效密钥，同时团队会记录是否仍有合法工作负载依赖它。",
          "explain": "身份提供商账户停用不会使独立的 IAM 访问密钥失效。停用密钥，调查 CloudTrail 和凭证使用证据，并在解决任何已记录的依赖后删除凭证。",
          "next": "second"
        },
        {
          "label": "等到下次常规轮换时再停用密钥，因为身份提供商账户已经停用。",
          "verdict": "avoid",
          "outcome": "已离职人员仍持有可用凭证，且身份提供商的停用操作不会影响该凭证。",
          "explain": "IAM 访问密钥可直接向 AWS 验证身份，在联合身份停用后仍可能可用。必须单独立即管控该密钥，并依据证据将其删除。"
        }
      ]
    },
    "second": {
      "prompt": "团队可以创建应用程序角色，设计要求使用权限边界限制这些角色。谁应有权更改边界本身？",
      "choices": [
        {
          "label": "部署需要更多权限时，允许每位角色创建者编辑或移除边界。",
          "verdict": "avoid",
          "outcome": "受委派的角色创建者可能移除本应限制其授权范围的上限。",
          "explain": "如果同一主体能更改边界，这项护栏就无法限制委派角色的创建。边界更改应由独立的可信安全角色管理，并接受审查。"
        },
        {
          "label": "由独立的可信团队管理边界更改，并验证新建角色仍在获批上限内。",
          "verdict": "best",
          "outcome": "应用团队可以创建受边界约束的角色，同时由独立权限方控制护栏更改。",
          "explain": "权限边界限制角色可获得的最大权限。将边界控制权分开可维持这一限制，审查则确认已部署的角色仍遵守该限制。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 每项目在 wiki 共享一个管理员密钥，它在人员变更后仍存活且不可归属。
- 让角色创建者附加任何策略，使角色创建变成管理员创建。
- 把访问密钥存在代码、容器镜像或实例用户数据中。
- 授予宽泛岗位策略却从不评审最后使用数据修剪它。
- 联合登录却默认给每组管理员权限集。
:::

:::exam-lens 考试重点
- 根用户保持无密钥、受 MFA 保护，只留应急任务。
- 经 Identity Center 联合人员，按账户和岗位设权限集。
- 工作负载在带作用域信任策略的角色上以临时凭证运行。
- 以 Access Analyzer、条件、边界和评审循环实现最小权限。
- 控制角色创建和策略附加周边的提权动作。
:::

## 总结

- 人员联合身份，工作负载担任角色，密钥是例外。
- 临时凭证到期并限制泄露损害。
- 权限集把岗位集中映射到账户。
- 边界阻止委派管理员铸造过量权限。
- Access Analyzer 发现的未用访问应删除，而不是归档。
