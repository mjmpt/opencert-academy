---
id: awsdop-l-036
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-1
lang: zh-hans
title: 机器身份的护栏与凭证
summary: 限制委派的 IAM 管理权限，并为工作负载提供可控轮换的临时凭证。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Permission management delegation by using IAM permissions boundaries
  - Automating credential rotation for machine identities
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: '2026-12-13'
  expect:
  - A permissions boundary is an advanced feature in which you set the maximum permissions
  - defines the maximum permissions that the identity-based policies can grant
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions to the IAM users and IAM roles
  - An SCP defines a permission guardrail
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret
  - Secrets Manager rotation uses a Lambda function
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
一家软件公司允许应用团队在各自的 AWS 账户中创建部署角色。一次审查发现，一个团队创建了权限过于宽泛的角色，并将数据库密码放在环境文件中。云安全团队需要为委派角色设定权限上限，并建立一种不会在源代码管理中暴露静态密码的凭证流程。
:::

## 需要了解的内容

### 不同策略层回答不同问题

身份策略向 IAM 用户或角色授予操作权限。资源策略可以授予对 S3 存储桶或 KMS 密钥等资源的访问权限。权限边界设定基于身份的策略可授予 IAM 实体的最大权限。AWS Organizations 服务控制策略（SCP）为成员账户中的 IAM 主体设定最大权限边界。这些机制不能相互替代。

对于成员账户中的主体，某项操作必须通过所有适用的限制，并且具有适用的允许规则。身份策略、权限边界和 SCP 都必须允许该操作，资源策略和显式拒绝也会影响最终判定。SCP 从不授予权限。SCP 仅允许某项操作，只表示组织在该策略层没有禁止它。账户仍需要 IAM 策略或资源策略来授予访问权限。

如果中央团队委派角色创建权限，但希望限制新角色可以执行的操作，请使用权限边界。开发人员可以在允许的范围内创建策略，而权限边界会阻止其超出该范围。权限边界不会为开发人员的角色授予新的操作权限。如果权限边界未包含某项操作，即使附加了允许该操作的身份策略，该操作仍不可用。通过受控的预置流程应用权限边界，并针对预期用例进行测试。

SCP 可应用于组织、根、组织单元（OU）或账户层。各层级的限制会逐层累积。即使成员账户的管理员附加了宽泛的 IAM 权限，父级策略中的拒绝仍可阻止该账户执行操作。SCP 不影响管理账户的主体，也不限制服务关联角色。规划控制面保护时，应考虑这些边界。严格限制管理账户的使用，并单独进行监控。

### 工作负载临时凭证

应用应通过分配的 IAM 角色或其他受支持的联合身份验证流程获取凭证，而不是使用开发人员的个人访问密钥。EC2 实例配置文件会向实例上的应用提供一个角色。其他计算服务有各自特定的角色附加方式。信任策略应指定预期的服务主体，并在支持的情况下，限制可使用该角色的资源或账户上下文。角色策略应指定所需的操作和资源。

临时凭证可缩短凭证暴露后的有效时间，但无法解决权限过宽的问题。角色权限宽泛的工作负载，在凭证有效期间仍然是权限宽泛的主体。为不同应用和环境使用单独的角色。避免在无关服务之间共享一个生产角色。每当工作负载迁移或其部署方式发生变化时，都应审查信任关系和权限。

### 密钥与轮换

某些系统仍需要密码或 API 令牌。AWS Secrets Manager 使用 AWS KMS 加密存储密钥值，并通过 IAM 控制检索权限。轮换会同时更新 AWS Secrets Manager 中的凭证以及目标数据库或服务中的凭证。对于托管密钥，AWS 可以提供托管轮换。对于其他类型的密钥，可以使用 Lambda 函数同时更新两端。轮换设计必须考虑使用方：应用需要检索当前值，并安全地重新连接或刷新凭证。

轮换不只是按计划更改字符串。目标服务和已存储的密钥必须保持一致，使用方也必须能够适应过渡过程。轮换失败可能导致应用继续使用旧值，或导致密钥所有者被锁定在系统之外。监控轮换状态，并在非生产环境中测试恢复流程。诊断故障时不要记录密钥值。仅允许工作负载角色以及有记录在案的必要需求的管理员检索密钥。

| 控制措施 | 限制或提供 | 不会执行的操作 |
|---|---|---|
| 身份策略 | 向身份授予操作权限 | 覆盖显式拒绝或权限边界 |
| 权限边界 | 限定身份策略的权限上限 | 单独授予操作权限 |
| SCP | 限定成员账户中的权限 | 授予权限或管理管理账户主体 |
| IAM 角色凭证 | 为工作负载提供临时凭证 | 限制角色策略所授予的权限 |
| Secrets Manager 轮换 | 更改已存储的凭证和目标凭证 | 保证使用方成功刷新凭证 |

## 实际工作方式

公司创建 WorkloadRoleBoundary 策略，并在账户供应流程中强制要求附加该策略。委派的应用团队可以为其服务创建角色，但权限边界会将操作限制在获批的工作负载类别内。部署审查会检查三项内容：角色信任策略是否指定了预期的计算服务、角色权限是否限定到特定资源，以及是否存在权限边界。随后使用一个应成功的请求和一个应被拒绝的请求来测试该角色。

在组织层面，安全团队会在沙盒 OU 中测试拟议的 SCP。在将策略附加到更多账户之前，团队会检查 CloudTrail 中的服务使用情况和部署依赖项。SCP 会分小步应用，并监控被拒绝的 API 调用。团队不会将必需的服务关联角色纳入普通 IAM 用户和角色的假设范围。团队绝不会仅依靠 SCP 授予部署流水线访问权限。

对于数据库密码，团队会将其存储在 Secrets Manager 中，并仅向应用角色授予针对指定密钥的 GetSecretValue 操作权限。如果选择了客户托管的 KMS 密钥，密钥策略和 IAM 权限也必须允许所需的加密操作。应用会在运行时通过 AWS SDK 凭证链检索密钥。它不会将密码嵌入映像，也不会将响应打印到日志中。

轮换工作流会针对暂存数据库进行测试。测试会验证轮换是否更新数据库凭证、是否生成新的密钥版本，以及新启动的应用任务是否能够连接。团队还会测试轮换期间数据库终端节点不可访问时的情况。轮换失败时，运维人员会收到警报，并按照有记录的重试或回滚流程处理。只有在应用能够刷新连接，且无需通过部署嵌入旧值后，才会启用生产环境轮换。

如果团队之后需要新的 API 操作，就会在代码中更新角色策略，检查权限边界是否允许该操作，并提交变更供安全审查。如果身份策略已允许该操作，但请求仍然失败，团队会检查权限边界、SCP 层级、资源策略和显式拒绝。按此顺序排查，可以避免操作人员在未确定哪个策略层阻止请求时，就通过附加管理员访问权限来响应拒绝。

:::predict 只有金丝雀版本错误增多，基线健康，并且告警周期已完成。下一步是什么？
应用已配置的停止或回滚条件，保留指标和部署 ID，然后验证恢复情况。
:::

:::warning 常见陷阱
- **将 SCP 当作允许策略使用。** SCP 定义组织级限制；应另外添加身份策略或资源策略授予权限。
- **误以为权限边界会授予权限。** 确认身份策略中存在允许规则，并确认权限边界允许该权限。
- **忽略父级 OU。** 应评估所有继承的组织策略，而不只是账户上附加的策略。
- **在工作负载中重复使用开发人员的密钥。** 应附加范围严格受限的角色，并使用临时凭证。
- **只轮换密钥存储中的值。** 目标数据库或服务也必须接受新凭证。
- **选择客户 KMS 密钥时不审查权限。** 确认密钥策略和 IAM 权限允许执行密钥操作。
:::

:::exam-lens 考试重点
- 区分身份策略授予权限、权限边界、SCP 和资源策略。
- 选择权限边界来限制委派的 IAM 角色创建。
- 识别 SCP 的限制及其适用的成员账户范围。
- 为 AWS 工作负载选择基于角色的临时凭证。
- 描述安全自动轮换密钥所需的组成部分。
:::

## 总结

- 有效访问取决于综合策略评估，其中包括显式拒绝。
- 权限边界和 SCP 会限定权限上限，但不会授予权限。
- SCP 适用于成员账户，不管理管理账户主体。
- 工作负载应使用专用 IAM 角色和临时凭证。
- Secrets Manager 轮换必须同时更新已存储的密钥和目标系统中的凭证。
- 在生产环境推出前，应测试访问权限、轮换失败处理和使用方刷新流程。
