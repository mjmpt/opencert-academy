---
id: aip-l-3.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: zh-hans
title: 大规模强制执行护栏策略：版本、IAM 条件、组织级强制执行与 SCP
summary: 如何借助不可变的护栏版本、bedrock:GuardrailIdentifier IAM 条件、账户级与组织级护栏强制执行，以及服务控制策略（SCP），在应用、账户和 AWS Organizations 范围内强制执行不可变的 Amazon Bedrock Guardrails。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-permissions-id.html
  title: Enforce the use of specific guardrails in model inference requests
  checked: 2026-12-06
  expect:
  - bedrock:GuardrailIdentifier condition key
  - guardrail input tags
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-enforcements.html
  title: Apply cross-account safeguards with Amazon Bedrock Guardrails enforcements
  checked: 2026-12-06
  expect:
  - PutEnforcedGuardrailConfiguration API
  - call DescribeEffectivePolicy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-versions-create.html
  title: Create a version of a guardrail
  checked: 2026-12-06
  expect:
  - CreateGuardrailVersion request
  - Working draft
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs)
  checked: 2026-12-06
  expect:
  - permission guardrail
  - logical intersection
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
某企业平台团队负责管理 18 个产品团队，这些团队分别在 AWS Organizations 下的独立成员账户中运行。安全负责人要求，在所有成员账户的每一次 Amazon Bedrock 模型调用中，都必须应用一套基线企业护栏（拦截仇恨言论、提示词攻击和 PII 泄露），同时允许产品团队附加更严格的领域专用护栏。此前的一次尝试使用了基于身份的 IAM 策略，检查 `bedrock:GuardrailIdentifier` 条件键，结果导致调用 `RetrieveAndGenerate` 和 `InvokeAgent` 的团队出现故障，并且调用方可以通过输入标记跳过提示词检查。平台工程团队需要一套可扩展的强制执行方案，将不可变的护栏版本、账户级与组织级护栏强制执行，以及服务控制策略（SCP）结合起来。
:::

## 核心知识

### 不可变护栏版本与工作草稿

创建护栏时，Amazon Bedrock 会提供一个可变的**工作草稿**（`DRAFT`），以便您在不影响生产流量的情况下迭代并测试安全防护措施。测试完成后，调用 `CreateGuardrailVersion`（或在控制台中选择创建版本）即可保存一个不可变的数字版本快照，例如版本 `1` 或 `2`。对 `DRAFT` 的编辑在应用引用新版本之前，永远不会改变已部署的应用。

对于任何集中式强制执行机制，始终应发布并引用数字版本，而不是 `DRAFT`。数字版本可以保证，在启用强制执行之后，成员账户或开发人员无法更改护栏配置。此外，若某护栏正被账户级或组织级强制执行配置引用，`DeleteGuardrail` 会阻止删除该护栏。

### 使用 bedrock:GuardrailIdentifier 进行 IAM 条件强制执行

对于直接调用 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse` 或 `ConverseStream` 的单账户工作负载，IAM 策略可以使用 `bedrock:GuardrailIdentifier` 条件键强制指定某个护栏。您需要将一条 `Allow` 语句与一条显式的 `Deny` 语句配对使用，前者可匹配特定的数字版本（使用 `StringEquals`）、不带版本后缀的 `DRAFT`、任意数字版本（使用 `ArnLike` 配合 `...guardrail-id:*`），或包括 `DRAFT` 在内的所有版本（使用 `...guardrail-id*`），后者则使用 `StringNotEquals` 或 `ArnNotLike`，以确保其他 IAM 策略无法绕过该限制。同时，还需要对护栏 ARN 授予 `bedrock:ApplyGuardrail` 权限。

然而，`bedrock:GuardrailIdentifier` 有三个重要的局限，这解释了它为何在复杂或多账户平台中会失效：

- **与编排型 API 不兼容**：对于启用 `bedrock:GuardrailIdentifier` 的角色，在调用 `RetrieveAndGenerate`、`InvokeAgent` 或 `InvokeInlineAgent` 时会返回 `AccessDenied`，因为这些 API 会代表用户进行多次内部 `InvokeModel` 子调用，且不会附加护栏。
- **通过护栏输入标记绕过提示词**：调用方可以使用护栏输入标记跳过输入侧的提示词评估，尽管护栏始终会对模型响应运行。
- **组织边界**：跨账户共享护栏仅在同一个 AWS Organization 内受支持。

### 账户级与组织级护栏强制执行

Amazon Bedrock **Guardrails 强制执行**通过在 Bedrock 服务层自动为所有模型调用应用指定的护栏，从而解决编排和绕过方面的缺口，且无需调用方在每次 API 调用中都传入护栏 ID：

- **账户级强制执行**：在单个账户中按区域通过 `PutEnforcedGuardrailConfiguration` 进行配置（可通过 `ListEnforcedGuardrailsConfiguration` 核实）。
- **组织级强制执行**：从 AWS Organizations 管理账户通过 `BEDROCK_POLICY` 声明式策略类型集中管理（`EnablePolicyType`、`CreatePolicy`、`AttachPolicy`），并可附加到组织根、OU 或单个账户。您必须在每个计划强制执行的区域创建护栏及其数字版本，在护栏上附加基于资源的策略，向组织或成员账户授予 `bedrock:ApplyGuardrail` 权限，并为成员账户的 IAM 角色授予对管理账户护栏的 `bedrock:ApplyGuardrail` 权限。

需要理解策略在两个方向上的组合方式：

- **跨层级的分层保护（并集）**：当一次请求同时存在组织强制执行的护栏、账户强制执行的护栏以及应用提供的护栏时，三者在运行时均会执行。其最终效果是它们的**并集**，对于重叠的策略，以限制最严格的控制为准。配额消耗按所应用的每个护栏 ARN 计算（例如，1,000 个字符若由 3 个护栏评估，则每个护栏每项安全防护消耗 3 个文本单元）。
- **在 AWS Organizations 中附加多个 `BEDROCK_POLICY`（继承，而非并集）**：由于 `BEDROCK_POLICY` 是声明式策略类型，而非 SCP，因此在根上附加一个 `BEDROCK_POLICY`、在 OU 上再附加另一个时，会通过声明式继承运算符（例如 `@@assign`）解析为每个账户一个有效策略。不要假设两者会同时生效；请使用 `DescribeEffectivePolicy` 核实任一账户最终生效的护栏。

强制执行配置中有两项控制可以避免运维意外。第一，**选择性内容防护**将 `system` 和 `messages` 设置为 `comprehensive`（更安全的默认值：无论调用方的输入标记如何，都会评估全部内容）或 `selective`（尊重调用方的防护内容标记；未标记时，`system` 跳过评估，而 `messages` 评估所有内容）。第二，**模型强制执行**使用 `included_models`（具体 ID 或 `ALL`）和 `excluded_models` 来设定例外（例如嵌入模型）；若某模型同时出现在两个列表中，则排除规则生效。最后，**切勿在强制执行的护栏中包含自动推理策略**：它不受护栏强制执行支持，并会导致运行时故障。

### 强制执行机制对比

| 机制 | 范围 | 能否配合 `InvokeAgent` / `RetrieveAndGenerate` 使用 | 能否阻止调用方的输入标记绕过 | 多个策略如何组合 |
|---|---|---|---|---|
| IAM `bedrock:GuardrailIdentifier` | 单个 IAM 用户或角色 | 否（内部 `InvokeModel` 调用会失败） | 否（提示词标记可跳过输入检查；输出始终会运行） | 标准 IAM Allow 加显式 Deny |
| 账户级强制执行 | 每个区域的单个 AWS 账户 | 是（由 Bedrock 自动应用） | 当 `selective_content_guarding` 为 `comprehensive` 时可以 | 与组织级及请求级护栏取并集 |
| 组织级 `BEDROCK_POLICY` | Organizations 中的根、OU 或账户 | 是（需要 `ApplyGuardrail` 资源及 IAM 策略） | 当 `selective_content_guarding` 为 `comprehensive` 时可以 | 继承后解析为单一组织策略；与账户级及请求级取并集 |
| 服务控制策略（SCP） | Organizations 中的成员账户 | 控制 API 权限，不注入护栏 | 可拒绝 `DeleteGuardrail` 或未经批准的 API | 从根到账户取逻辑交集 |

### AWS Organizations 中的服务控制策略（SCP）

**服务控制策略（SCP）**在启用了所有功能的组织（而非仅合并计费）中，充当成员账户的**权限护栏**。SCP **从不授予权限**，而是定义可用权限的上限。成员账户中 IAM 主体的有效权限，等于 SCP、资源控制策略（RCP）、任何权限边界，以及基于身份或基于资源的策略三者的**逻辑交集**。即使成员账户附加了 `AdministratorAccess`，如果某个操作不在允许的 SCP 中，或被 SCP 显式拒绝，它依然会被阻止，成员账户的根用户同样如此。

考试需要掌握 SCP 的四个关键边界：

- **管理账户豁免**：SCP 从不限制管理账户中的用户或角色，但会对被指定为委托管理员的成员账户生效。
- **服务关联角色与外部主体**：SCP 无法限制服务关联角色，也不会限制组织外部的账户通过基于资源的策略访问资源。
- **测试与 `FullAWSAccess`**：在未于预发布 OU 中测试之前，切勿直接将新 SCP 附加到组织根；除非用显式允许列表替换，否则切勿移除 `FullAWSAccess`，否则所有成员账户的 AWS 调用都会失败。请使用 IAM 服务最后访问数据和 CloudTrail 来优化最小权限 SCP。
- **与 `BEDROCK_POLICY` 配合使用**：使用 SCP 阻止成员账户禁用 `PutModelInvocationLoggingConfiguration`、移除账户级强制执行、调用未经批准的区域，或更改 `bedrock:DataRetentionMode`。

## 实践运作方式

在管理账户中，启用 `BEDROCK_POLICY` 策略类型，并附加一条组织级护栏策略：该策略在 `us-east-1` 中对除嵌入模型以外的所有模型强制执行企业护栏的版本 `1`，并对 `messages` 启用 `comprehensive` 防护，使调用方无法通过输入标记绕过提示词过滤：

```json
{
  "bedrock": {
    "guardrail_inference": {
      "us-east-1": {
        "config_1": {
          "identifier": {
            "@@assign": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
          },
          "selective_content_guarding": {
            "system": {
              "@@assign": "selective"
            },
            "messages": {
              "@@assign": "comprehensive"
            }
          },
          "model_enforcement": {
            "included_models": {
              "@@assign": [
                "ALL"
              ]
            },
            "excluded_models": {
              "@@assign": [
                "amazon.titan-embed-text-v2:0",
                "cohere.embed-english-v3"
              ]
            }
          }
        }
      }
    }
  }
}
```

对于直接调用 `InvokeModel` 并且必须在 IAM 层锁定到单个数字护栏版本的独立应用角色，可将 `StringEquals` 与 `StringNotEquals` 结合用于 `bedrock:GuardrailIdentifier`：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "InvokeFoundationModelStatement1",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "InvokeFoundationModelStatement2",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringNotEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "ApplyGuardrail",
      "Effect": "Allow",
      "Action": [
        "bedrock:ApplyGuardrail"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id"
      ]
    }
  ]
}
```

附加 `BEDROCK_POLICY` 之后，请从某个成员账户使用 `DescribeEffectivePolicy` 核实最终生效的策略，并确认管理账户护栏的基于资源的策略以及成员账户角色中均存在 `ApplyGuardrail` 权限。

:::predict 证据：成员账户继承了组织 Bedrock 策略，但团队无法确定哪项策略生效，也不知道应用能否调用防护机制。管理员应验证什么？
从成员账户调用 DescribeEffectivePolicy，以检查解析后的策略。检查成员角色是否具有所需的 ApplyGuardrail 权限，并确认防护机制资源策略允许该成员账户。先使用获授权的非生产请求进行验证，再依赖该策略执行控制。
:::

```oca-lab
{
  "id": "policy-resolution",
  "type": "branch",
  "title": "验证继承的策略",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "成员账户继承了 Bedrock 策略，但应用报告防护机制调用被拒绝。管理员应首先检查什么？",
      "choices": [
        {
          "label": "检查 DescribeEffectivePolicy，并验证角色和防护机制资源权限。",
          "verdict": "best",
          "outcome": "团队可以区分策略解析问题与授权失败。",
          "explain": "有效策略和权限是两项独立检查。",
          "next": "second"
        },
        {
          "label": "不检查解析后的策略，直接再附加一项组织策略。",
          "verdict": "avoid",
          "outcome": "有效结果和拒绝原因仍然未知。",
          "explain": "更改策略附加项之前，先检查继承结果。"
        }
      ]
    },
    "second": {
      "prompt": "有效策略正确，但角色缺少 ApplyGuardrail 权限。接下来应采取什么行动？",
      "choices": [
        {
          "label": "授予所需的限定范围权限，并使用获授权的测试请求进行验证。",
          "verdict": "best",
          "outcome": "验证后，应用即可使用预期的防护机制。",
          "explain": "角色需要相应权限，资源策略也必须允许该调用。",
          "next": ""
        },
        {
          "label": "禁用防护机制，让应用请求成功。",
          "verdict": "avoid",
          "outcome": "预期的控件将被移除。",
          "explain": "解决授权问题，同时保留已批准的防护机制。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在强制执行的护栏中包含自动推理策略。** 强制执行的护栏不支持自动推理策略，若附加了此类策略，运行时会失败。
- **在智能体或知识库角色上使用 `bedrock:GuardrailIdentifier` IAM 条件。** `RetrieveAndGenerate`、`InvokeAgent` 和 `InvokeInlineAgent` 会在不附加护栏的情况下进行内部 `InvokeModel` 调用，从而导致 `AccessDenied` 错误。
- **以为 Organizations 中的两个 `BEDROCK_POLICY` 附加都会执行。** 与组织、账户和请求级护栏形成的并集不同，父级与子级 `BEDROCK_POLICY` 文档会通过继承解析为单一有效策略；请使用 `DescribeEffectivePolicy` 进行核实。
- **忘记成员 IAM 或基于资源的 `bedrock:ApplyGuardrail` 权限。** 除非管理账户护栏授予跨账户访问权限，且成员角色允许 `bedrock:ApplyGuardrail`，否则组织级强制执行会在运行时失败。
- **以为 SCP 能限制管理账户或服务关联角色。** SCP 只限制成员账户（包括委托管理员），且从不适用于管理账户或服务关联角色。
:::

:::exam-lens 考试重点
- 掌握 **`bedrock:GuardrailIdentifier`** IAM 条件的确切约束：它会阻止 `RetrieveAndGenerate`、`InvokeAgent` 和 `InvokeInlineAgent`，允许通过输入标记绕过提示词（输出始终会运行），并且要求在同一 Organization 内共享。
- 区分**跨层级并集**（组织、账户和请求级护栏全部运行，以限制最严格者为准）与**同一 Organization 内 `BEDROCK_POLICY` 继承**（解析为单一策略，可通过 `DescribeEffectivePolicy` 核实）。
- 掌握 **`selective_content_guarding`**（默认的 `comprehensive` 可防止调用方通过输入标记绕过；`selective` 则尊重标记）以及 **`model_enforcement`**（排除的模型优先于包含的模型）。
- 了解 **`CreateGuardrailVersion`** 创建的不可变数字版本与可变 `DRAFT` 的区别，以及对已强制执行护栏的 `DeleteGuardrail` 保护。
- 掌握 **SCP 基础知识**：权限护栏（从不授予权限）、逻辑交集、管理账户与服务关联角色的豁免，以及在将其附加到根之前先在预发布 OU 中测试。
:::

## 总结

- 通过 `CreateGuardrailVersion` 创建的不可变数字护栏版本，可防止生产环境漂移，并防止强制执行配置被篡改。
- `bedrock:GuardrailIdentifier` IAM 条件可在直接调用 `InvokeModel` 和 `Converse` 时强制使用护栏，但对 `RetrieveAndGenerate` 和 `InvokeAgent` 会失效。
- 账户级（`PutEnforcedGuardrailConfiguration`）与组织级（`BEDROCK_POLICY`）强制执行会在运行时自动应用护栏，但不包括自动推理策略。
- 组织、账户和请求级护栏以并集方式组合，而多个 `BEDROCK_POLICY` 附加则通过声明式继承解析。
- 服务控制策略为成员账户（不包括管理账户和服务关联角色）设定最大权限边界，并与 `BEDROCK_POLICY` 治理相辅相成。
