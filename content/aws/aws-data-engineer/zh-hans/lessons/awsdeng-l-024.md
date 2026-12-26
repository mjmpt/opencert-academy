---
id: awsdeng-l-024
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-1
lang: zh-hans
title: 将 IAM 身份访问与 Lake Formation 数据授权分开
summary: 追踪分析师的请求经过 IAM、Lake Formation、Data Catalog 和已注册的 S3 位置的过程。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/permissions-reference.html
  title: Lake Formation personas and IAM permissions reference
  checked: '2026-12-13'
  expect:
  - Data analyst
  - Has only enough permissions to run queries
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/access-control-underlying-data.html
  title: Underlying data access control
  checked: '2026-12-13'
  expect:
  - permissions always work in combination with AWS Identity and Access Management (IAM) permissions
  - lakeformation:GetDataAccess
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain4.html
  title: 'Content Domain 4: Data Security and Governance'
  checked: '2026-12-13'
  expect:
  - 'Task 4.1: Apply authentication mechanisms'
  - 'Task 4.2: Apply authorization mechanisms'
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
一家区域零售商通过 Athena 向财务分析师开放共享销售数据湖。分析师可以打开查询编辑器，但在选择 Data Catalog 表时收到拒绝访问错误。平台团队需要确定缺少的权限属于 IAM、Lake Formation，还是读取已注册 S3 位置的角色。
:::

## 你需要了解的内容

### 身份验证用于识别主体

身份验证回答的是哪个主体发出了请求。在 AWS 中，工作负载通常使用 IAM 角色会话，而人员可能使用联合身份角色会话或其他受支持的身份。随后，系统会根据请求服务操作所需的权限来评估该主体。成功登录或承担角色，并不代表获准读取所有数据集。

对于数据湖，请明确身份路径。分析师可能通过身份提供商进行身份验证并获得角色会话。Athena 会评估该主体是否可以调用所需的 Athena 操作。Glue Data Catalog 调用和 Lake Formation 授权是额外的检查。不要把能够打开控制台页面当成查询可以读取表数据的证明。

### 授权不止一层

IAM 策略授权 AWS API 操作和资源。Lake Formation 权限授权对 Data Catalog 数据库和表的访问，并且可以通过集成服务控制对底层数据的访问。因此，请求可能通过一层检查，却在另一层失败。最终有效结果受所有适用策略和权限约束，包括显式拒绝以及存在时的资源策略。

要通过 Lake Formation 管理对 S3 数据的访问，主体通常需要适当的目录权限，例如表上的 `SELECT`，以及 IAM 权限 `lakeformation:GetDataAccess`。S3 位置必须在 Lake Formation 中注册。用于注册的角色本身必须具备该位置所需的 S3 访问权限。随后，Lake Formation 可以向集成服务提供受限范围的凭证。这并不意味着每位分析师都应获得直接的 S3 对象权限。

由此可以看出一个重要的诊断区别。缺少 `athena:StartQueryExecution` 权限会阻止提交查询。缺少 `glue:GetTable` 或相关目录访问权限可能会阻止元数据查找。即使查询引擎可用，缺少 Lake Formation `SELECT` 也可能阻止表访问。缺少 `lakeformation:GetDataAccess`、已注册位置角色配置错误或 KMS 授权问题，都可能导致集成服务无法读取文件。在更改策略前，先确定失败的调用和主体。

### 选择范围狭窄的角色和授权

为不同职责使用不同角色。数据分析师需要查询操作权限，以及对指定表的数据权限。数据工程师可能需要创建目录元数据或运行爬网程序。数据湖管理员可以管理 Lake Formation 设置和授权。IAM 管理员负责管理身份和 IAM 策略。这些角色不能互换。IAM 管理员不会自动成为 Lake Formation 管理员，而之后添加的 Lake Formation 管理员也不会自动获得每个现有表上的 `SELECT`。

优先使用工作负载角色和联合身份访问，而非长期凭证。仅授予工作所需的操作、资源、数据库、表和位置。不要为了修复单个被拒绝的查询而附加宽泛的管理员策略。宽泛访问会掩盖缺失的权限层，并增加后续审查难度。在跨账户设计中，还要验证共享配置和接收方授权，不要假定本地授权就足够。

### 直接 S3 路径是单独的访问途径

Lake Formation 通过受支持的集成服务控制访问。其权限模型不会阻止另有 IAM 或存储桶策略权限的主体通过 S3 API 或控制台访问 S3 对象。如果分析师只能通过 Athena 查询，请将直接 S3 权限纳入设计审查。移除不必要的直接访问，或实施适当的存储桶策略。否则，对于能够直接获取对象的用户，表筛选条件或 Lake Formation 表授权可能无法限制其访问。

这一边界在设计和事件响应期间都很有用。首先确定用户采取了哪条服务路径，然后检查该路径的身份和权限。不要推断 Lake Formation 授权可以保护对象免受所有可能的 S3 请求。

## 实际工作方式

平台团队收到一张关于角色 `FinanceAnalyst` 的工单。该角色可以启动 Athena 查询，但针对 `curated.monthly_sales` 的查询失败。应分阶段调查，而不是授予管理员访问权限。

1. 确认查询使用的角色会话身份。检查请求或 CloudTrail 事件中的调用方和账户。验证分析师承担了预期角色，并确认查询位于预期区域。
2. 确认 IAM 允许 Athena 查询工作流和所需的目录读取操作。不要自动添加 `s3:GetObject`。预期的 Lake Formation 路径可以通过已注册位置角色提供数据访问权限。
3. 在 Lake Formation 中检查主体对数据库 `curated` 和表 `monthly_sales` 的授权。确认必要的 `SELECT` 权限，以及财务数据预期使用的任何数据筛选条件。
4. 确认已注册的 S3 位置涵盖表的实际前缀。检查注册角色的信任关系和 S3 权限。如果对象使用 SSE-KMS，请确认该角色能够按需使用密钥。
5. 在集成查询路径要求时，确认查询主体具有 `lakeformation:GetDataAccess`。使用受控查询重试，并保留结果和审计事件。

目标权限在概念上可拆分如下。此策略仅作示例，其资源范围必须替换为账户中的确切资源，并根据服务工作流进行验证。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["athena:StartQueryExecution", "athena:GetQueryExecution"],
      "Resource": "*"
    },
    {
      "Effect": "Allow",
      "Action": ["lakeformation:GetDataAccess"],
      "Resource": "*"
    }
  ]
}
```

仅有 IAM 权限并不等于获得表授权。在 Lake Formation 中，仅对获准的表授予 `SELECT`；如果分析师的视图需要更窄的范围，则关联数据筛选条件。已注册位置角色提供服务所需的底层存储访问权限。明确区分这三项职责，以便审查时确定每个边界由哪个团队负责。

使用控制台时，检查所选主体和资源对应的 **Lake Formation, Data permissions**。然后检查 **Data lake locations**，确认 S3 路径和角色。在 IAM 中，检查所承担角色附加的策略和内联策略、权限边界、会话策略，以及任何相关的显式拒绝。使用 CloudTrail 事件确定被拒绝的 API 操作和主体。在理解失败的检查项之前，避免修改生产权限。

| 控制层 | 授权内容 | 常见审查问题 |
| --- | --- | --- |
| 身份提供商或角色承担 | 哪个主体获得会话 | 分析师是否在正确账户中承担了预期角色？ |
| IAM | AWS API 操作和资源访问 | 主体能否调用查询和目录 API？ |
| Lake Formation | 目录数据权限和筛选条件 | 主体是否拥有此表上的 `SELECT`？ |
| 已注册位置角色 | 服务对后端 S3 位置的访问 | 该角色是否涵盖正确的前缀和加密密钥？ |
| S3 策略和 IAM S3 访问权限 | 直接对象 API 访问 | 用户能否绕过预期的分析路径？ |

:::predict 分析人员在目录中能看到一张表，但无法通过 Athena 读取获批的行。在授予任何额外权限前，管理员应比较什么？
确认当前主体、失败操作和资源。将 IAM 权限、Lake Formation 授权以及查询结果位置与一条有效的授权路径进行比较。能看到元数据不代表有权访问数据。
:::

```oca-lab
{
  "id": "awsdeng-024-review",
  "type": "branch",
  "title": "追踪分析人员的访问拒绝",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "查询可以读取源数据，但在写入结果时失败。负责人应检查哪里？",
      "choices": [
        {
          "label": "授予对更多源列的访问权限。",
          "verdict": "avoid",
          "outcome": "结果写入仍然失败。",
          "explain": "增加列权限不会改变目标位置的访问权限。"
        },
        {
          "label": "检查已配置的结果位置及其写入权限。",
          "verdict": "best",
          "outcome": "审查针对的是失败的操作。",
          "explain": "源数据读取已经成功。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "限定范围的修正允许获批报表运行。哪项验证可以完成审查？",
      "choices": [
        {
          "label": "使用管理员账户再次测试。",
          "verdict": "avoid",
          "outcome": "分析人员的访问限制仍未经过测试。",
          "explain": "不同身份具有不同权限。"
        },
        {
          "label": "检查同一主体是否仍无法访问被排除的数据。",
          "verdict": "best",
          "outcome": "该测试验证了预期边界。",
          "explain": "报表成功只能证明获准的操作可以执行。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- 将 `s3:GetObject` 添加到分析师角色作为第一步修复。这可能会创建绕过 Lake Formation 控制的直接路径。应先诊断集成服务路径。
- 认为成功登录控制台就意味着获得数据授权。身份验证用于建立身份；IAM 和 Lake Formation 仍会评估操作。
- 因查询失败而向用户授予 `AdministratorAccess`。这会掩盖缺少的权限，并造成不必要的访问。
- 授予数据库访问权限，却忽略表授权或数据筛选条件。检查确切的目录资源和权限类型。
- 将注册角色和分析师角色视为同一身份。它们承担不同工作，应分别审查。
- 假定所有分析师都通过 Lake Formation 访问。应确认 S3 存储桶策略和直接 IAM 权限，因为它们可能形成另一条访问途径。
:::

:::exam-lens 考试重点
- 区分身份验证与授权。主体即使通过了身份验证，仍可能被拒绝执行数据操作。
- 区分 IAM API 权限与 Lake Formation 数据权限。
- 追踪集成访问经过目录、Lake Formation 和已注册 S3 位置角色的过程。
- 对分析师、工程师和管理员职责采用最低权限原则。
- 认识到直接 S3 访问是单独的途径，Lake Formation 表授权不会自动消除该途径。
:::

## 总结

- 身份验证用于识别调用方；授权决定该主体可以执行哪些操作。
- Lake Formation 授权不能替代服务 API 调用所需的 IAM 权限。
- 集成数据访问可能需要 `lakeformation:GetDataAccess` 和配置正确的已注册位置角色。
- 分析师、数据工程师、Lake Formation 管理员和 IAM 管理员承担不同职责。
- 必须将直接 S3 权限与 Lake Formation 表权限分开审查。
- 更改访问策略前，先诊断被拒绝的操作和主体。
