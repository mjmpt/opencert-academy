---
id: awsscs-l-034
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: zh-hans
title: 使用 KMS 保护加密密钥和机密值
summary: 应用信封加密、密钥策略控制以及对机密和加密材料的可审计访问。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager re-encrypts
  - Secrets Manager re-encrypts
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/manage_update-encryption-key.html
  title: Change the encryption key for a Secrets Manager secret
  checked: '2026-12-13'
  expect:
  - access the secret from another account
  - access the secret from another account
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: '2026-12-13'
  expect:
  - Key policies are the primary way to control access to KMS keys.
  - Key policies are the primary way to control access to KMS keys.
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
某医疗保健分析团队将 API 令牌和数据库凭证存储在 Secrets Manager 中。安全架构师收到一项要求：对部分机密使用客户托管的 KMS 密钥、审计密钥使用情况，并在受控的密钥迁移期间保持访问能力。团队必须了解 KMS 加密的内容、仍然可见的元数据，以及密钥授权如何阻止原本有效的机密读取请求。
:::

## 需要了解的内容

### 信封加密保护值

Secrets Manager 使用信封加密对静态机密值进行加密。KMS 不会直接加密整个机密值。Secrets Manager 请求 KMS 生成数据密钥，使用明文数据密钥加密机密值，然后尽快从内存中清除明文密钥。加密后的数据密钥与机密元数据一起存储。要向经过授权的调用方返回明文，Secrets Manager 会请求 KMS 解密该数据密钥，然后使用它解密机密值。

这种设计将大批量数据加密与密钥保护分开。KMS 控制对数据密钥的访问，而 Secrets Manager 负责机密版本和值的生命周期。无法满足适用 KMS 授权要求的调用方，无法通过该服务获得可用于解密的数据密钥。这并不意味着机密值在取回后就没有风险。应用程序仍必须保护内存、日志、跟踪记录和响应中的明文。

Secrets Manager 支持使用对称 KMS 密钥加密机密。机密可以使用 AWS 托管密钥 `aws/secretsmanager`，也可以使用客户托管密钥。AWS 托管密钥适用于许多场景。当团队需要自行控制密钥策略、针对特定密钥进行审计，或需要跨账户共享等访问模式时，客户托管密钥会很有用。选择客户托管密钥会增加策略和生命周期管理责任。密钥被禁用、处于待删除状态或无法访问时，可能会中断检索。

### 元数据不是机密值

加密的机密值受数据密钥保护。若干属性仍然可见，包括机密名称和描述、轮换配置、标签以及 KMS 密钥 ARN。避免在这些字段中填写密码、令牌片段、客户标识符或敏感项目名称。静态加密不会隐藏用于发现和管理的元数据。

在策略、日志、部署和支持请求中处理机密 ARN 和名称时也要同样谨慎。描述应有助于明确所有权，但不要包含机密信息。请检查标签，因为其受众范围可能比机密值的受众范围更广。

### KMS 授权有独立的策略层

每个 KMS 密钥都有密钥策略。密钥策略是控制该密钥使用权限的核心。IAM 策略也可以授予权限，但其效果取决于密钥策略和更广泛的策略评估上下文。授权可以委派特定的加密操作。对于使用客户托管密钥加密的机密，请同时检查调用方的 Secrets Manager 访问权限和 KMS 授权。在确定是哪一层策略拒绝请求之前，不要通过添加 `kms:*` 或广泛开放机密访问权限来响应访问拒绝。

密钥策略应在限制加密操作使用权限的同时，保留安全的密钥管理能力。在运营模式允许的情况下，应将密钥管理员与应用程序主体分开。应用程序通常需要通过集成服务路径使用密钥，而不需要管理密钥策略、安排删除或更改别名。只有在集成支持并且已根据当前文档验证时，才应用限制密钥使用范围的条件，例如将使用范围限制为预期服务和加密上下文。条件设置不正确可能会拒绝合法的服务调用。

AWS CloudTrail 可以记录 KMS API 活动，包括 Secrets Manager 代表调用方发出的请求。这些记录有助于将机密读取与密钥使用情况关联起来。监控服务级别的机密访问以及相关 KMS 事件。将其与调用方、机密 ARN、时间和请求上下文关联，但不要记录机密值。

### 密钥变更需要迁移计划

更改机密的 KMS 密钥不只是修改标签。如果能够使用旧密钥解密现有材料，Secrets Manager 会使用新密钥重新加密当前版本、待处理版本和以前的版本。它也会保留使用旧密钥加密的现有版本。如果操作无法使用旧密钥解密，某些版本可能不会被重新加密。请保持旧密钥可用，直到迁移验证完成，并且已考虑所有保留版本和恢复路径。

如果目标是让当前机密版本只能使用新密钥解密，AWS 文档建议使用新密钥创建新的机密版本。这会带来生命周期方面的影响：使用方必须成功检索预期的当前版本，并且回滚需要明确的计划。更改密钥之前，请验证两个密钥的权限、检查密钥状态、暂存策略，并使用实际工作负载身份测试检索。审查保留、复制和恢复要求之前，不要将安排删除旧密钥作为常规清理步骤。

### 比较密钥选项

| 选项 | 控制权和运营用途 | 主要考虑因素 |
|---|---|---|
| AWS 托管 `aws/secretsmanager` 密钥 | AWS 为服务集成管理密钥策略和生命周期 | 客户对密钥策略的控制有限 |
| 客户托管 KMS 密钥 | 客户控制密钥策略，并可定义特定密钥的管理和审计模式 | 配置错误或密钥状态可能会阻止机密解密 |
| 在应用程序配置中直接嵌入加密数据块 | 应用程序负责密文处理和密钥集成 | 重复已有托管服务提供的生命周期和访问控制工作 |

## 实际工作方式

分析团队首先盘点哪些机密需要使用客户托管密钥以及原因。团队指定密钥管理员组，并确定需要特定机密值的应用程序角色。对于每个应用程序角色，团队都会验证 Secrets Manager 读取权限和 KMS 密钥使用路径。团队将密钥管理与日常检索分开。生产迁移之前，使用暂存机密完整测试整个流程。

服务交互可以表示如下：

```text
应用角色
  -> 对一个密钥调用 Secrets Manager GetSecretValue
  -> Secrets Manager 请求 KMS 解密加密的数据密钥
  -> Secrets Manager 解密密钥值并将其返回
  -> 应用使用该值，但不记录日志也不向外返回
```

迁移期间，团队向服务和预期工作负载授予使用新客户托管密钥所需的访问权限。团队通过 Secrets Manager 支持的工作流程更改机密的加密密钥，然后以应用程序角色身份检索机密。团队会检查与回滚计划相关的当前版本和以前版本行为。操作人员检查 CloudTrail 中预期的 KMS 和 Secrets Manager 事件，但不会将明文复制到变更工单中。如果检索失败，团队会检查机密关联的密钥、密钥状态、密钥策略、身份策略以及任何组织级拒绝策略，然后再更改权限。

对于跨账户访问，所有者会协调配置机密的资源策略和客户托管密钥策略，以允许指定的外部主体和服务使用。接收方账户还需要相应的身份权限。团队使用另一个账户中的特定角色进行测试。团队不会假定仅共享机密 ARN 就能授予访问权限；如果所需的跨账户密钥策略无法针对该使用场景进行配置，也不会使用 AWS 托管密钥。

变更记录会包含密钥标识符、策略审查、版本转换、测试结果和回滚负责人，但不包含机密值。根据保留和恢复需求继续保留旧密钥。删除或禁用密钥可能导致加密数据无法访问。

:::predict 医疗团队必须将选定的密钥迁移到客户管理的 KMS 密钥，同时保持服务可用。切换前应验证什么？
确认目标密钥策略和 Secrets Manager 角色访问权限，然后在更改生产环境引用之前，测试有代表性的密钥检索和轮换流程。
:::

```oca-lab
{
  "id": "awsscs-034-secret-key-branch",
  "type": "branch",
  "title": "将密钥迁移到受管密钥",
  "start": "access",
  "nodes": {
    "access": {
      "prompt": "选定的 Secrets Manager 值必须迁移到客户管理的 KMS 密钥。更改生产环境引用前，团队应检查什么？",
      "choices": [
        {
          "label": "测试目标密钥策略，以及工作负载角色对密钥的检索能力。",
          "verdict": "best",
          "outcome": "应用程序已验证存在获授权的检索路径。",
          "explain": "密钥访问同时取决于服务权限和密钥授权。",
          "next": "cutover"
        },
        {
          "label": "更改密钥设置，并假定现有角色访问权限会自动沿用。",
          "verdict": "avoid",
          "outcome": "更改后生产环境的检索可能会失败。",
          "explain": "新密钥有自己的授权要求。"
        }
      ]
    },
    "cutover": {
      "prompt": "试点已成功检索密钥。全面推广前，下一项安全验证是什么？",
      "choices": [
        {
          "label": "测试轮换工作流，并确认应用程序能够读取轮换后的值。",
          "verdict": "best",
          "outcome": "团队同时验证检索能力和凭证生命周期。",
          "explain": "首次成功读取并不能证明轮换流程正常。"
        },
        {
          "label": "立即为所有密钥停用旧密钥。",
          "verdict": "avoid",
          "outcome": "尚未迁移的依赖项可能会失去访问权限。",
          "explain": "在迁移证据齐备之前，保留已记录的回滚路径。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **声称 KMS 直接加密整个 Secrets Manager 值。** KMS 保护数据密钥；Secrets Manager 使用该数据密钥进行信封加密。
- **假定加密值会隐藏所有详细信息。** 名称、描述、标签、轮换设置和密钥标识符可能仍然可见。
- **只检查 IAM 身份策略。** KMS 密钥策略和组织级控制也可能阻止操作。
- **重新关联密钥后立即移除旧密钥。** 现有版本、回滚和保留的材料可能仍依赖旧密钥。
- **向应用程序授予密钥管理权限。** 应将日常加密操作使用与策略和生命周期管理分开。
- **将 CloudTrail 事件视为安全处理的证明。** 审计访问情况，同时独立防止明文进入应用程序日志或输出。
:::

:::exam-lens 考试重点
- 说明信封加密如何使用 KMS 和数据密钥加密 Secrets Manager 值。
- 区分加密的机密值和可见的机密元数据。
- 梳理 Secrets Manager 权限和 KMS 密钥策略控制中的授权过程。
- 在需要策略控制或受支持的跨账户访问时，选择客户托管密钥。
- 围绕版本、访问测试、回滚和旧密钥生命周期规划密钥变更。
:::

## 总结

- Secrets Manager 使用 KMS 保护数据密钥，并通过信封加密加密机密值。
- 机密名称和其他元数据不会像机密值一样加密。
- 客户托管密钥提供策略控制，但需要谨慎管理。
- 即使调用方能够调用 Secrets Manager，如果缺少 KMS 访问权限，机密检索仍可能失败。
- 在解决版本访问、回滚和保留需求之前，请保持旧密钥可用。
