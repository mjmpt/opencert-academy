---
id: aip-l-3.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: zh-hans
title: 隐私控制：Bedrock PII 过滤器、Amazon Comprehend、Amazon Macie 与数据保留
summary: 如何借助 Bedrock 敏感信息过滤器、Comprehend PII 检测、Amazon Macie 以及 Bedrock 数据保留模式，保护提示词、响应和 S3 存储库中的敏感数据。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters
  checked: 2026-12-06
  expect:
  - sensitive information filters
  - Amazon CloudWatch log data protection
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities
  checked: 2026-12-06
  expect:
  - English or Spanish text documents
  - asynchronous batch job
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie?
  checked: 2026-12-06
  expect:
  - Automated sensitive data discovery
  - custom data identifiers
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention
  checked: 2026-12-17
  expect:
  - zero data retention
  - set your data retention mode to none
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
一家健康保险公司在其 Amazon S3 文档存储库之上，运行着一个基于 Amazon Bedrock 的理赔助手。在一次隐私合规审计之后，工程团队收到了四项紧急整改事项。第一，审计人员在 CloudWatch 模型调用日志以及工具调用参数中发现了原始的电子邮件地址和社会安全号码，尽管 Bedrock 护栏已配置为遮蔽 PII。第二，存储在 S3 中的 50,000 份历史理赔记录，必须在知识库摄取之前清除 PII。第三，安全团队要求对所有 S3 存储桶进行持续监控，以发现新上传的未加密 PII 或意外公开的存储桶。第四，法务要求在整个 AWS 账户范围内强制执行零数据保留，并通过组织策略强制实施，同时明确具有人工审核要求的较新模型的行为方式。
:::

## 核心知识

### Bedrock Guardrails 敏感信息过滤器

Amazon Bedrock Guardrails 使用**敏感信息过滤器**来检测并处理输入提示词和模型响应中的 PII。它结合了两种检测引擎：一是基于概率、依赖上下文的机器学习模型，涵盖内置类别（通用类，例如 `NAME`、`EMAIL`、`PHONE`、`ADDRESS`；金融类，例如 `CREDIT_DEBIT_CARD_NUMBER`、`PIN`、`SWIFT_CODE`；IT 类，例如 `IP_ADDRESS`、`AWS_ACCESS_KEY`、`AWS_SECRET_KEY`；以及美国、加拿大和英国的政府标识符）；二是自定义正则表达式（`regexesConfig`），用于适配组织特定的格式，例如预订编号或理赔编号。检测同时适用于自然语言和代码领域，能够捕获变量名、注释或字符串字面量中的 PII。

对于每个 PII 实体或正则表达式模式，您需要配置以下操作之一：`BLOCK`（以您的拦截消息替换整个提示词或响应）、`ANONYMIZE`（以实体类型遮蔽所检测到的片段，例如 `{NAME}` 或 `{EMAIL}`），或 `NONE`（仅检测）。您还可以分别设置 `inputAction`/`inputEnabled` 和 `outputAction`/`outputEnabled` 的行为。由于机器学习 PII 检测依赖于周围的上下文，孤立的短词或数字串可能会被漏检或错误分类；提供完整的句子可以提高准确率。自定义正则过滤器不支持正则前后查找（lookaround）匹配。

理解敏感信息过滤器**不**覆盖的内容，有助于解释审计发现的问题：

- **工具使用字段**：在函数调用工作负载中，该过滤器只评估文本内容，不评估 `toolUse.input`（或 `tool_use` 参数）、返回给模型的 `toolResult`，或 `toolSpec` 工具定义。生成到工具调用参数中的 PII 既不会被拦截，也不会被遮蔽。
- **模型调用日志**：启用调用日志记录后，写入 CloudWatch Logs 或 S3 的 `input` 字段始终记录原始的、未经修改的请求，无论护栏是否进行了遮蔽。若要遮蔽或保护日志中的敏感数据，请启用 **Amazon CloudWatch 日志数据保护**。
- **护栏追踪输出**：在 API 追踪中返回的 `GuardrailPiiEntityFilter` 内的 `match` 字段包含未经遮蔽的原始 PII 值，以便您的应用程序逻辑检查匹配的内容。

### Amazon Comprehend 的 PII 检测与编辑

当您需要在文档进入提示词或知识库之前对其进行检查或清理时，**Amazon Comprehend** 可检测英语或西班牙语文本文档中的 PII 实体，并支持两种模式：

- **实时分析（`Locate` PII 实体）**：通过控制台或 API 同步处理最大 100 KB 的单个 UTF-8 文档，并返回一个 `Entities` 列表，其中包含 `Type`、`Score`（置信度）、`BeginOffset` 和 `EndOffset` 字符位置。您的应用程序随后可以利用这些偏移量，应用自定义的遮蔽、令牌化或拒绝规则。
- **异步批量作业（`Redact` PII 实体）**：异步处理 S3 中的文档集合，并输出已编辑的副本，其中检测到的 PII 字符被替换为星号（`*`）。

Amazon Comprehend 涵盖通用实体类型（`NAME`、`ADDRESS`、`CREDIT_DEBIT_NUMBER`、`DATE_TIME`、`AWS_ACCESS_KEY`、`PASSWORD`）以及特定国家/地区的标识符（`SSN`、`BANK_ACCOUNT_NUMBER`、`BANK_ROUTING`、`CA_SOCIAL_INSURANCE_NUMBER`、`IN_AADHAAR`、`UK_NATIONAL_INSURANCE_NUMBER`）。

### 使用 Amazon Macie 发现 S3 中的敏感数据

Comprehend 是在摄取流水线中逐个转换文档，而 **Amazon Macie** 则在您的 Amazon S3 通用存储桶范围内提供持续的安全态势评估和敏感数据发现。启用后，Macie 会构建存储桶清单，并监控访问控制和加密设置；如果某个存储桶变为公开访问或未加密，它会生成**策略发现结果**。

Macie 通过两种互补的选项来发现敏感对象：

- **自动化敏感数据发现**：持续评估您的 S3 清单，并使用抽样技术检查各存储桶中具有代表性的对象，从而提供广泛的持续可见性。
- **敏感数据发现作业**：按需或定期运行的作业，具有有针对性的范围、抽样深度和对象属性过滤器，用于深度合规扫描。

Macie 将内置的**托管数据标识符**（针对 PII、金融数据和凭据的机器学习与模式匹配）与**自定义数据标识符**（您自定义的正则表达式，并可选地包含字符序列和邻近规则，用于专有 ID）以及**允许列表**（例外项，例如测试数据集或公开的公司电话号码）结合使用。发现结果带有严重性评级，并发布到 **Amazon EventBridge**（用于触发 Lambda 修复或 SNS 告警）以及 **AWS Security Hub CSPM**。多个账户可以通过 **AWS Organizations** 进行集中管理。

### 对比 AWS 隐私与数据发现控制

|| 控制项 | 运行位置 | 所采取的操作 | 关键限制或盲区 |
||---|---|---|---|---|
|| Bedrock 敏感信息过滤器 | 实时的基础模型提示词和响应 | `BLOCK`、`ANONYMIZE`（`{TYPE}`）或 `NONE` | 跳过 `toolUse.input`/`toolResult`/`toolSpec`、调用日志以及追踪中的 `match` |
|| Amazon Comprehend PII | 英语和西班牙语文档（同步最大 100 KB，S3 使用批量） | 返回字符偏移量（同步）或 `*` 编辑后的文本（批量） | 文档/文本分析服务；不监控 S3 存储桶的安全态势 |
|| Amazon Macie | Amazon S3 通用存储桶 | 生成策略和敏感数据发现结果，发送至 EventBridge/Security Hub | 发现并告警 S3 对象；不能对基础模型提示词进行内联编辑 |
|| Bedrock 数据保留模式 | 区域账户或项目的推理策略 | 控制 AWS 是否保留输入/输出（`none`、`default`、`aws_review`） | 设置为 `none` 会使需要保留数据的模型不可用（`ValidationException`） |

### Bedrock 数据保留模式与治理

Amazon Bedrock 允许您在区域级别明确控制，是否在 `InvokeModel`、`Converse`、Messages、Chat Completions 和 Responses API 中保留推理的提示词和输出。在当前的任何模式下，Amazon Bedrock 都不会与模型提供商共享客户内容。保留策略遵循一个从最严格到最宽松排列的有序等级：

`none < default < aws_review < provider_data_share`（另外，`inherit` 是默认的未分配值）。

- **`none`**：零数据保留（ZDR）。AWS 不会将任何请求或响应数据写入持久存储。在 Responses API 上，`store` 默认为 `false`，且 `store=true` 会被拒绝。
- **`default`**：应用每个模型的标准保留行为（AWS 可能出于安全和防滥用的目的保留数据，且绝不与提供商共享）。请注意，仅在 Responses API 上传递 `store=false` **不能**保证零数据保留；您必须将 保留模式 设置为 `none`。
- **`aws_review`**：在 AWS 边界内最多保留输入和输出 30 天，以便 AWS 对那些提供商要求人工审核作为访问条件的模型执行自动或人工审核（除非某些可信访问计划，例如 Anthropic EFS/EDC 或 OpenAI PSP，改变了存储或审核人员）。内容不会离开 AWS 交给提供商。
- **`provider_data_share`（旧版）**：为向后兼容而保留；其行为与 `aws_review` 相同，因为目前不支持与提供商共享数据。

有效模式按请求解析，取 `(project -> account -> model default)` 中第一个非 `inherit` 的值。每个模型都声明了 `allowed_modes`；如果您的有效模式低于模型所要求的模式，该模型在 `bedrock-mantle` 上会显示为 `unavailable`，在 `bedrock-runtime` 上则会返回 `ValidationException`。在项目级别设置 `aws_review` 不会导致允许 `none` 的模型保留数据。请注意，在发布时，数据保留没有控制台界面；您需要通过 API、CLI（`aws bedrock update-project`）或 SDK 进行配置。组织可以使用 IAM 或 SCP 并结合 `bedrock:DataRetentionMode` 和 `bedrock-mantle:DataRetentionMode` 条件键进行集中强制执行，并确保涵盖 `PutAccountDataRetention`、`CreateProject` 和 `UpdateProject`，因为项目设置会覆盖账户设置。

## 实践运作方式

要在提示词和响应中清除 PII，同时捕获自定义的理赔编号，请使用 `sensitiveInformationPolicyConfig` 配置 `CreateGuardrail` 的请求载荷：

```json
{
  "name": "claims-pii-guardrail",
  "description": "Masks standard PII and internal claim identifiers",
  "blockedInputMessaging": "Your input contains restricted personal information.",
  "blockedOutputsMessaging": "The response was blocked due to sensitive information policy.",
  "sensitiveInformationPolicyConfig": {
    "piiEntitiesConfig": [
      {
        "type": "EMAIL",
        "action": "ANONYMIZE",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      },
      {
        "type": "US_SOCIAL_SECURITY_NUMBER",
        "action": "BLOCK",
        "inputAction": "BLOCK",
        "inputEnabled": true,
        "outputAction": "BLOCK",
        "outputEnabled": true
      }
    ],
    "regexesConfig": [
      {
        "name": "ClaimNumber",
        "pattern": "CLM-[0-9]{8}",
        "action": "ANONYMIZE",
        "description": "Eight digit internal claim identifier",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      }
    ]
  }
}
```

接下来，使用 AWS CLI 为专用的 Bedrock 项目（`proj_abcdefghijklmnopqrst`）强制执行零数据保留，并验证该项目的配置：

```bash
aws bedrock update-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --data-retention mode=none \
  --region us-east-1

aws bedrock get-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --region us-east-1
```

将此项目级别的 `none` 保留设置与一条拒绝 `bedrock:DataRetentionMode` 取值为 `none` 以外任何值的 SCP、调用日志组上的 CloudWatch 日志数据保护、在 S3 知识库摄取之前进行的 Comprehend 批量编辑，以及对 S3 存储桶的 Macie 自动化发现相结合，即可弥补审计中提出的每一项隐私缺口。

:::predict 证据：审计发现复制到 S3 知识库的源文档中包含敏感字段，而组织要求将保留的 Bedrock 数据设置为 none。应修正哪些事项？
应用组织的保留限制，并验证每个相关 Region 中的有效设置。在文档进入 S3 知识库之前，先遮盖敏感字段，然后审查处理后的源数据和 invocation logging 配置。保留控件不会移除摄取源中已经存在的敏感值。
:::

```oca-lab
{
  "id": "privacy-ingestion",
  "type": "branch",
  "title": "保护知识库输入",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "团队在 S3 知识库摄取前的文档中发现客户账号号码。接下来正确的步骤是什么？",
      "choices": [
        {
          "label": "保持文档原样进行摄取，并依赖 Bedrock 保留设置。",
          "verdict": "avoid",
          "outcome": "敏感值仍会留在知识库源数据中。",
          "explain": "保留设置管理的是保留的推理数据，不是现有源文档。"
        },
        {
          "label": "在摄取前遮盖敏感字段，并检查处理后的源文档。",
          "verdict": "best",
          "outcome": "知识库接收经过审查的内容。",
          "explain": "保留设置不会从源语料中移除敏感值。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "脱敏后的语料已准备就绪。启用应用前，团队应验证什么？",
      "choices": [
        {
          "label": "确认组织的保留限制在每个相关 Region 中均已生效，并审查日志访问权限。",
          "verdict": "best",
          "outcome": "部署符合数据处理要求。",
          "explain": "有效配置和日志访问权限都与审计有关。",
          "next": ""
        },
        {
          "label": "在一个 Region 中设置限制后，就假定它会全局生效。",
          "verdict": "avoid",
          "outcome": "不同 Region 可能使用不同的保留配置。",
          "explain": "本课程中的控件要求检查适用的 Regions。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **假定 Bedrock 的 PII 遮蔽可以保护 CloudWatch 调用日志或工具调用**：调用日志会记录未经修改的输入，追踪中的 `match` 字段包含原始 PII，而工具字段（`toolUse.input`、`toolResult`、`toolSpec`）不会被敏感信息过滤器评估。
- **依赖 Responses API 中的 `store=false` 来实现零数据保留**：除非明确将 保留模式 设置为 `none`，否则某些模型仍会为安全审查而保留数据。
- **在数据保留 SCP 中遗漏 `CreateProject` 和 `UpdateProject`**：由于项目模式会覆盖账户模式，仅限制 `PutAccountDataRetention` 会留下通过项目绕过的漏洞。
- **在 `regexesConfig` 中使用正则前后查找语法**：护栏自定义正则过滤器不支持前后查找匹配，并会验证失败。
- **用单个词语测试 Bedrock 的 PII 检测**：机器学习检测器依赖上下文；没有周围文字的单个词或裸数字会降低检测准确率。
:::

:::exam-lens 考试重点
- 了解 **Bedrock 敏感信息过滤器**的确切盲区：`toolUse.input`/`toolResult`/`toolSpec`、CloudWatch 模型调用日志（应使用 CloudWatch 日志数据保护），以及追踪中的 `match` 字段。
- 了解何时使用 **Amazon Comprehend PII**（英语/西班牙语文档检测，同步最大 100 KB 并返回偏移量，或以 `*` 进行异步批量 S3 编辑）与 **Amazon Macie**（S3 存储桶安全态势，自动化抽样发现与有针对性的作业，带邻近规则的自定义数据标识符，以及 EventBridge/Security Hub 发现结果）之间的区别。
- 牢记 **Bedrock 数据保留的优先级**（`project -> account -> model default` 中第一个非 `inherit` 的值）以及模式顺序（`none < default < aws_review < provider_data_share`）。
- 了解 **`aws_review`** 仅在模型要求的情况下，于 AWS 内部最多保留 30 天以供 AWS 审核，绝不与模型提供商共享内容；而设置为 `none` 时，需要保留数据的模型会以 `ValidationException` 被阻止。
:::

## 总结

- Bedrock 敏感信息过滤器会在自然语言和代码中，对内置 PII 实体和自定义正则模式进行拦截或遮蔽（`{TYPE}`），但会跳过工具载荷和调用日志。
- Amazon Comprehend 可实时定位 PII 偏移量（最大 100 KB），并通过批量作业异步编辑英语或西班牙语文档集合。
- Amazon Macie 会清点 S3 存储桶中的访问和加密风险，并通过持续或定期的发现作业检测敏感对象，将发现结果路由到 EventBridge 和 Security Hub CSPM。
- Bedrock 数据保留按区域通过 API/CLI/SDK 在账户或项目级别进行配置（`none`、`default`、`aws_review`、`inherit`），并借助 `bedrock:DataRetentionMode` 的 IAM/SCP 条件在组织范围内强制执行。
