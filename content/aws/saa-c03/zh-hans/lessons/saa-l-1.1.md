---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hans
title: "安全访问 AWS 资源: IAM 身份、策略与评估逻辑"
summary: "设计最小权限的 AWS 角色，验证其身份策略，并核实允许和拒绝的操作。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 审计询问谁可以下载财务报告
一家媒体公司在开发人员笔记本电脑上发现了永久性 AWS 凭证，且遗留访问没有明确的所有者。财务部门要求团队为对账任务运行器授予已批准报告的读取权限，并将其他数据保持受限。它还需要证明员工使用临时会话，且新工作负载仅获得其支持工单中列出的权限。
:::

## 在编写权限之前先选择身份

仅在需要账户级任务时使用 AWS 账户根用户。保护其登录安全，强制要求 MFA，并删除所有根访问密钥。为账户保留经授权的恢复流程。在集中管理成员账户根访问的组织中，检查组织对成员根凭证和特权任务的处理方式。日常管理应使用单独分配、具有可识别会话和日志记录的管理角色。

对于访问 AWS 的员工，请使用 IAM Identity Center 等联合身份认证。员工通过已配置的身份提供商登录，并获取具有已批准访问权限的临时会话。将 MFA 关联到已配置的登录流程，并使用专用测试身份进行验证。IAM 用户是一种持久身份，某些已记录的遗留工具可能需要它，但对其所需的任何凭证都应采用最小权限原则以及经所有者审查的计划。IAM 组用于汇总 IAM 用户以分配权限。组本身不能成为资源策略中的主体。

工作负载通过其计算服务支持的 IAM 角色获取权限。角色包含决定谁或什么可以承担该角色的信任策略，以及决定所生成会话可以执行哪些操作的权限策略。将应用程序角色与负责部署的人员分开，使各自仅拥有所需权限。在财务工单中，对账作业需要读取已存储的报告。其部署者可能需要独立的构建和部署权限，但无需同时保留读取报告的权限。

## 将策略评估应用于具体请求

| 策略 | 目的 | 需要核实的问题 |
|---|---|---|
| Identity-based policy | 向用户、组或角色授予选定权限 | 所请求的操作是否被允许用于精确的资源？ |
| Resource-based policy | 控制哪些主体可以访问受支持的资源 | 资源是否信任预期的身份或账户？ |
| Permissions boundary | 限制用户或角色可获得的基于身份的权限 | 被委派的身份是否受限于已批准的权限集合？ |
| Service control policy | 为组织内受覆盖的账户设置最大权限边界 | 防护栏是否允许该成员账户中的活动？ |
| Resource control policy | 为组织内受覆盖的资源设置可用权限 | 资源侧防护栏是否允许所请求的资源操作？ |
| Session policy | 限制临时会话的权限 | 该操作是否符合当前会话范围？ |

从精确的请求开始。记录主体、操作、资源以及策略使用的所有条件值。请求默认没有权限。适用的显式拒绝会覆盖允许。对于通过身份策略获得允许的身份，除该策略外，还需评估其 permissions boundary 和适用的组织控制。在实际配置中，资源策略、跨账户信任以及特定服务的授权要求也可能影响结果。请参考评估文档确认哪些策略适用于该主体和资源，而不要把小型练习当作完整的 AWS 策略模拟器。

在委派角色创建时，应在适用处要求使用已批准的 permissions boundary，并限制谁可以更改边界或信任关系。Permissions boundary 本身不授予任何权限。如果角色需要新的数据路径，请对照预期工作负载审查权限请求，并保留此前正常运行的策略版本。在为整个组附加宽泛的托管策略之前，先评估客户托管策略的复用性和范围。

## 调整厂商的 S3 策略示例

[Amazon S3 基于身份的策略示例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)展示了限制在某个前缀内的对象权限。下面的调整版本适用于在已批准培训前缀中按已知键检索对象的作业运行器。请将其保存为练习目录中的 `reports-read.json`。存储桶名称仅为示例。S3 存储桶列出操作使用存储桶 ARN 和 `s3:ListBucket` 操作。而读取已知对象则使用 `s3:GetObject` 和对象 ARN。运行器的工单只要求读取对象，不需要单独的列出操作。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

[AWS CLI 策略验证示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html)使用 IAM Access Analyzer 的 `validate-policy` 命令。由于该示例面向角色权限，本变体显式选择 `IDENTITY_POLICY`。请在沙盒中使用经授权的 AWS CLI v2 身份运行该命令。它仅分析本地文档，不会附加策略或授予权限。

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

检查验证结果，并将允许的操作和 ARN 与作业工单进行比较。验证会根据 IAM 策略语法和最佳实践检查文档。由于该结果不代表已部署账户中的全部策略和访问条件，请单独核实实际访问情况。在包含合成报告的沙盒中，担任培训角色并读取 `approved/` 中的已知对象。尝试读取另一个测试前缀中的已知对象，并确认访问被拒绝。同时检查写入操作是否仍在允许的操作范围之外。如果已批准的读取失败，请检查精确的主体和请求上下文、角色权限以及存储桶控制。记录观察结果时不要暴露报告内容。

保持作业权限证据处于最新状态。角色所有者会审查已批准的操作列表，并在作业变更时移除多余权限。IAM Access Analyzer 发现、CloudTrail 活动和最后访问数据都可以为审查提供参考。某些操作并不频繁，例如定期恢复。在决定是否可以安全移除看似未使用的权限之前，请先与负责团队核实这些使用场景。审查应区分日常运营所需的访问权限与由单独工作流管理的应急访问权限。

:::exam-lens 将策略类型与访问决策对应起来
确定执行者和精确的请求。信任策略控制谁可以担任角色。身份策略或资源策略提供权限，边界和组织控制在适用处限制范围。经过验证的最小权限设计既包括预期的成功访问，也包括范围外操作被拒绝的证据。
:::

## 工作负载或路径变更时重新测试

使用工作负载实际将使用的同一角色运行策略检查。使用管理配置文件运行命令的开发人员行使的是另一组权限，无法验证部署。在同一个培训存储桶中准备两个对象。一个放在已批准前缀内，另一个放在旁边。允许的读取应返回已批准的对象。相邻读取应返回授权错误。为每次测试记录角色 ARN、存储桶和对象键。不要把对象内容写入工单。

变更所有者随后可以审查常见的后续需求。工作负载需要按日期前缀查找报告。向已批准存储桶添加 `s3:ListBucket` 与向对象 ARN 添加 `s3:GetObject` 是不同的变更。评估预期的前缀筛选条件，并在下次测试中加入对相邻前缀的列出尝试。在整个测试过程中保留之前已部署读取路径的权限。
