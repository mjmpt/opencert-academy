---
id: awsdop-l-038
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-2
lang: zh-hans
title: 保护机密、对象和加密密钥
summary: 使用 KMS、Secrets Manager、S3 Object Lock 以及感知生命周期的访问控制来自动化数据保护。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Certificates and public key infrastructure
  - Data management
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager uses envelope encryption with AWS KMS keys and data keys
  - Secrets Manager does not use the KMS key to encrypt the secret value directly
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
  title: Locking objects with Object Lock
  checked: '2026-12-13'
  expect:
  - S3 Object Lock can help prevent Amazon S3 objects from being deleted or overwritten
  - Object Lock works only in buckets that have S3 Versioning enabled
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/configuring-awsconfig-rules.html
  title: Monitor Secrets Manager secrets for compliance by using AWS Config
  checked: '2026-12-13'
  expect:
  - AWS Config to evaluate your secrets
  - secretsmanager-rotation-enabled-check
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
一家薪资服务提供商在 AWS 中存储数据库凭证、员工导出文件和签名审计报告。最近的一次审查发现，加密选择不一致、轮换计划无人监控，并且无法确定管理员能否删除保留中的报告。平台团队需要自动化保护，在确保应用程序能够访问数据的同时，防止审计数据被意外删除。
:::

## 需要了解的内容

### 选择控制措施前先对数据分类

数据保护始于了解存在哪些数据、由谁负责以及数据如何使用。根据敏感程度和业务保留要求对数据分类，然后为每个类别映射存储、访问、加密和恢复控制措施。薪资凭证、客户导出文件和公开发布的构建产物，其暴露风险和保留需求各不相同。对三者一概采用相同的宽泛策略，可能会使敏感数据暴露，也可能阻碍正常操作。

AWS KMS 密钥控制加密操作，并可供集成服务使用。在信封加密中，服务使用数据密钥加密有效载荷，再使用 KMS 密钥保护该数据密钥。Secrets Manager 对每个机密值都使用此模式。KMS 密钥不会直接加密整个机密有效载荷。理解这一区别有助于说明为什么服务权限和 KMS 权限都很重要。

AWS 托管的 Secrets Manager 密钥适用于常见场景。如果组织需要控制密钥策略、跨账户使用密钥，或需要单独审计密钥生命周期，则可使用客户托管的 KMS 密钥。使用客户托管密钥也会带来相应职责。机密读取者必须获准检索机密，并通过服务使用该密钥。删除密钥或更改策略可能导致数据不可用。更改机密使用的密钥前，应检查调用方，再停用先前的密钥。

### 机密轮换与应用程序行为

Secrets Manager 轮换会同时更新机密中的值以及数据库或服务中的凭证。对于受支持的托管机密，可以使用托管轮换。其他轮换模式则使用 Lambda 轮换函数。应用程序仍需采用安全的检索和刷新模式。它应从批准的端点获取当前机密，不要将机密缓存时间延长到运维设计允许的范围之外，并且应妥善处理连接续订，避免将凭证写入日志。

AWS Config 规则可以评估机密是否符合要求，例如是否启用了轮换或是否使用了批准的 KMS 密钥。评估和轮换是不同的控制措施。在某次评估时配置合规，并不能证明最近一次轮换成功的时间符合要求。应选择与控制目标相符的规则，并监控其结果。对轮换失败和证据缺失发出警报。

### 对象保留与证书

S3 Object Lock 使用保留期限或法律保留来保护对象版本。它只能与 S3 Versioning 配合使用。治理模式允许获得特殊授权的用户绕过保留；合规模式则会在受保护版本的保留期内阻止删除或缩短保留期限，即使账户根用户也无法绕过。法律保留没有固定的到期时间，必须明确解除。应根据法律要求和恢复目标选择模式，不要将其当作通用备份替代方案。

对受保护对象发出简单的删除请求时，可能会创建删除标记，而不是移除受保护版本。运维人员必须区分当前键视图和保留的版本历史记录。保留设置保护指定版本，但不会阻止写入新版本。仍需审查存储桶策略、IAM、版本控制、复制和生命周期流程。

证书也属于保护设计的一部分。AWS Certificate Manager 可以为受支持的集成服务配置和管理证书。服务和区域必须支持所需用途。证书生命周期自动化可以减少手动续订工作，但 DNS 验证、域所有权、私钥访问和部署目标仍然很重要。切勿仅为避免配置受支持的集成，就将私钥复制到应用程序代码库中。

| 要求 | 适用机制 | 关键审查问题 |
|---|---|---|
| 保护静态存储的机密值 | 使用 KMS 加密的 Secrets Manager | 哪些工作负载可以检索机密并使用其密钥？ |
| 检测缺少轮换配置的情况 | 针对 Secrets Manager 的 AWS Config 规则 | 该规则是否检查了所需的轮换条件？ |
| 保留确切的对象版本 | S3 Object Lock 保留或法律保留 | 模式和期限是否已获法律批准？ |
| 管理受支持的 TLS 证书 | AWS Certificate Manager 集成 | 服务和区域是否受支持？ |
| 限制数据访问 | IAM、资源策略和密钥策略 | 数据权限和加密权限是否都已限定范围？ |

## 实际工作方式

薪资团队将数据库凭证归类为受限运维数据，将签名的月度报告归类为受监管记录。凭证存储在 Secrets Manager 中，并使用客户托管的 KMS 密钥加密，因为安全要求规定要单独管理密钥策略并支持跨账户审计。应用程序角色只能检索指定的机密。密钥策略允许通过 Secrets Manager 执行所需操作，同时将密钥管理人员与负责部署应用程序的开发人员分开。

团队选择数据库集成支持的轮换机制。首先，他们在预发布环境中测试轮换，并确保应用程序连接行为相同。测试会验证新的机密版本，并确认轮换后能够成功连接数据库。团队为轮换失败配置警报，并设置 Config 规则以识别未按要求轮换的机密。他们确认该规则正在记录目标资源，并将不合规情况通知机密负责人。

对于审计报告，团队创建一个启用了 Versioning 和 Object Lock 的新 S3 存储桶。部署前，合规负责人和记录管理负责人会批准保留期限。上传工作流会为每个报告版本应用保留设置，并在审计清单中记录对象版本标识符。运维人员会在非生产存储桶中测试常规列出、检索、生命周期行为和删除尝试。简单的删除标记不会被误认为已移除保留版本。

如果报告涉及正在进行且结束日期未知的调查，获授权的记录管理流程会对该版本应用法律保留。法律保留与保留期限分开跟踪，并指定一名负责人负责解除保留。如果固定的保留规则已足够，则使用保留期限。只有当组织必须在整个期限内阻止删除，包括阻止根用户删除时，才选择合规模式。治理模式更灵活，适用于接受特殊授权覆盖操作的运维恢复时段。

变更流水线会根据分类标准检查 S3 版本控制、Object Lock 配置、KMS 密钥引用和存储桶访问策略。流水线还会检查部署角色是否无法禁用密钥。单独的运维角色会在变更审批下处理计划中的密钥生命周期工作。恢复演练会验证策略变更后读取者仍能解密数据，并确认保留版本在规定的期限内仍可用。

对于 TLS 证书，团队通过 ACM 为应用程序域名申请证书，并使用批准的 DNS 流程验证域所有权。负载均衡器通过受支持的集成配置为使用该证书。部署流水线会在切换流量前检查证书状态。私钥材料不会导出到构建产物中。续订警报和负责人记录会在证书到期影响用户之前，将故障转交给服务团队。

收到数据保护问题后，响应人员在更改策略前会确认资源、分类、负责人和当前应用程序依赖项。KMS 拒绝规则或存储桶锁定既可能中断生产，也可能阻止攻击者。应分阶段更改策略、验证读取路径，并在保留控制允许的情况下保留经审计的回滚计划。合规模式下的 Object Lock 保留期限不能作为普通回滚步骤缩短。

:::predict 检测到一个公开的生产设置，但其负责人未知。应自动修复吗？
不应。先确认账户、区域、资源和责任人，然后执行范围狭窄的已批准修复，或转交审查。
:::

:::warning 常见陷阱
- **认为加密可以消除访问风险。** 除了检查加密状态，还要审查数据策略和 KMS 策略。
- **未测试使用方就进行轮换。** 同时验证数据库更新和应用程序重新连接。
- **混淆已启用轮换与轮换成功。** 监控最近一次成功轮换以及失败情况。
- **将删除标记视为数据擦除。** 检查对象版本及其保留元数据。
- **将合规模式用于可逆测试。** 在强制不可变保留之前，先测试治理模式行为或非生产存储桶。
- **未清点依赖项就禁用或删除 KMS 密钥。** 更改密钥生命周期前，先识别加密数据和服务依赖项。
:::

:::exam-lens 考试重点
- 解释信封加密，以及为什么检索机密时还需要 KMS 授权。
- 选择合适的 Secrets Manager 轮换和 Config 评估模式。
- 比较 S3 Object Lock 的治理、合规和法律保留控制。
- 识别版本控制在 Object Lock 保护中的作用。
- 对受支持的证书端点使用 ACM 集成和托管续订。
- 根据数据分类匹配访问、保留、加密和恢复要求。
:::

## 总结

- 数据分类有助于选择加密、访问、保留和恢复控制措施。
- Secrets Manager 使用受 KMS 保护的数据密钥，并要求具备适当权限。
- 轮换必须更新目标系统，并监控其是否成功。
- AWS Config 可以评估机密配置，但不会自行轮换凭证。
- S3 Object Lock 保护对象版本，并且需要启用版本控制。
- 应慎重选择保留模式，并为每项控制指定负责人。
