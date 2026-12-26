---
id: awsdop-l-037
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-2
lang: zh-hans
title: 跨账户自动化安全控制
summary: 通过委派管理、AWS Config 和分阶段修复，在整个组织范围内应用安全基准。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Automating the application of security controls in multi-account and multi-Region environments
  - Combining security controls to apply defense in depth
- url: https://docs.aws.amazon.com/config/latest/developerguide/remediation.html
  title: Remediating noncompliant resources with AWS Config
  checked: '2026-12-13'
  expect:
  - AWS Config applies remediation using AWS Systems Manager Automation documents
  - You can also create and associate custom automation documents
- url: https://docs.aws.amazon.com/securityhub/latest/userguide/orgs-policies-and-central-config.html
  title: Declarative policies and central configuration in Security Hub CSPM
  checked: '2026-12-13'
  expect:
  - The two mechanisms are mutually exclusive
  - move from central configuration to declarative policies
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
一家医疗软件提供商已发展到拥有 40 个 AWS 账户，涵盖开发、生产和共享服务。每个账户都有不同的安全基准，新账户有时会在启用必需控制措施之前运行数天。安全团队需要集中分配控制措施、获取资源合规性证据，并安全地纠正一小部分已知错误配置。
:::

## 你需要了解的内容

### 区分部署与评估

安全基准至少有三项任务：配置服务、评估资源以及响应发现结果。AWS Organizations 和 AWS Control Tower 可帮助建立和治理账户。AWS Security Hub CSPM 汇总安全态势发现结果，并应用标准和控制措施。AWS Config 记录受支持资源的配置，并根据规则评估资源。AWS Systems Manager Automation 可执行定义好的修复操作。这些服务协同工作，但彼此不能替代。

Security Hub CSPM 组织策略为账户和组织单位提供集中设置。AWS 文档目前建议在新的组织范围 Security Hub CSPM 管理中使用声明式策略；集中配置是一项正在被替代的旧版功能。不要混用这两种方法。迁移期间，请使用文档说明的导入流程，并在附加声明式策略之前确认账户覆盖范围。部署计划应明确主区域和关联区域、委派管理员、目标账户、已启用的标准以及例外情况。

AWS Config 必须记录所选控制措施所需的资源类型。仅配置 Security Hub CSPM 并不能确保每个 Config 记录器都按要求配置。如果记录器遗漏某种资源类型，某项控制措施可能缺少证据，或无法生成有用的评估结果。在依赖合规性控制面板之前，应先构建基准，以启用记录、传输和规则。在具有代表性的账户和区域中测试覆盖情况。

### 规则与修复

AWS Config 规则会根据期望条件评估配置。规则可以由 AWS 管理，也可以是自定义规则。不合规结果表明资源在评估时违反了规则。这并不能保证所有更改都已被观察到，也不表示对每个工作负载进行自动修复都是安全的。由于评估具有最终一致性，且服务 API 需要处理时间，因此更改与记录结果之间可能存在短暂间隔。

修复操作使用 Systems Manager Automation 文档。托管文档可能涵盖常见的纠正操作。自定义文档可以实现组织特定的操作顺序，例如在应用更改之前通知所有者。只有在目标和更改可预测、可逆且经过测试时，才选择自动修复。对于情况不明确、影响较大的资源，或需要业务决策的发现结果，应保留手动修复。自动化角色只能获得文档所需的操作权限。

自动化可能会在执行到一半时失败。请谨慎定义重试，检查执行状态，并在可行时确保操作可以安全地重复执行。AWS Config 修复可能使用先前的合规性快照，因此在该快照之后发生变化的资源仍可能被选中修复。对于会造成中断的更改，应让操作在更改前立即重新检查当前资源状态。保留执行记录并通知资源所有者。

### 深度防御

安全控制应针对不同的故障模式。安全组限制与弹性网络接口关联的流量。网络 ACL 在子网边界过滤流量。AWS Network Firewall 通过托管防火墙端点检查和过滤 VPC 流量。AWS WAF 为受支持的服务过滤 Web 请求。AWS Shield 提供分布式拒绝服务防护。AWS Config 评估配置，而 Security Hub CSPM 关联控制措施发现结果。分层控制可减少对单一设置的依赖，但必须了解规则之间的重叠，以避免服务中断。

敏感数据发现是另一个防护层。Amazon Macie 可以发现并报告 Amazon S3 中的敏感数据。其发现结果有助于确定访问审查和保护工作的优先级。Macie 发现数据后，并不会自行修复公开访问问题或加密对象。应将检测与访问控制、加密、响应责任归属以及经批准的修复路径结合起来。

| 组件 | 主要用途 | 运行检查 |
|---|---|---|
| Organizations 或 Control Tower | 账户结构和治理 | 新账户继承正确的基准 |
| AWS Config | 配置记录和规则评估 | 记录了所需的资源类型 |
| Security Hub CSPM | 安全标准和发现结果 | 覆盖了相关账户和区域 |
| Systems Manager Automation | 定义好的修复流程 | 角色范围、重试和执行结果 |
| Amazon Macie | 在 S3 中发现敏感数据 | 发现结果有负责人和响应路径 |

## 实际工作方式

提供商创建一个沙盒 OU，并接入一个非生产账户。基准会配置委派的 Security Hub CSPM 管理员，选择组织批准的策略方法，启用所需区域，并将基准关联到沙盒 OU。它还会配置 AWS Config，以记录已启用控制措施所需的资源类型。在扩展到生产账户之前，团队会检查服务配置和实际发现结果。

某条 Config 规则发现一个 S3 存储桶违反了加密要求。首次推出时采用手动修复。所有者审查存储桶的工作负载，验证客户端行为，并通过标准部署流水线应用更改。安全团队将下一次评估结果与 CloudTrail 和部署记录进行比较。这证明规则能够检测该情况，并且计划的更改会产生预期结果。

在多次安全修复成功后，团队会针对范围狭窄且充分了解的情况启用自动修复。Systems Manager Automation 文档接收存储桶标识符，检查账户和标签是否与预期环境相符，应用已批准的设置，并记录结果。自动化角色可以修改所需的 S3 设置，但不能删除存储桶或更改无关策略。团队还配置了重试次数上限和失败告警。在更广泛地对某个 OU 启用该操作之前，团队会测试评估数据过时和 API 失败的情形。

账户创建工作流会在应用团队获得生产访问权限之前应用安全控制措施。工作流会等待账户加入正确的 OU，确认 Config 正在记录，确认 Security Hub CSPM 关联已建立，并运行合规性检查。任何前置条件失败都会阻止该账户获得生产就绪状态。例外情况必须注明负责人、原因和到期审查日期，不能成为永久且未跟踪的排除项。

对于 Macie 产生的发现结果，事件队列会将存储桶和对象上下文转交给数据所有者。所有者确认这些数据是否符合预期，检查存储桶和身份访问权限，并应用组织的加密和保留标准。安全自动化可以修复已知的公开访问设置，但不应仅凭分类器结果删除或移动敏感对象。此决策需要结合工作负载和保留策略的上下文。

扩展到新区域时，团队会验证服务可用性和账户启用状态，配置所选区域，并确认组织策略涵盖该区域。随后团队验证 Config 记录器状态和发现结果聚合情况。主区域控制台显示绿色状态，并不足以证明关联区域和新建账户已获得相同控制措施。应使用账户和区域矩阵，然后抽样检查实际资源评估结果。

:::predict 新账户缺少基线和 Config 合规记录。聚合器视图为空能证明合规吗？
不能。检查源账户中的注册、分配、记录和规则部署，然后验证交付。
:::
```oca-lab
{
  "id": "awsdop-37-branch-01",
  "type": "branch",
  "title": "验证账户入驻",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "新账户没有分配基线或 Config 数据。首先做什么？",
      "choices": [
        {
          "label": "确认注册和基线分配，然后检查源账户中的记录和规则。",
          "verdict": "best",
          "outcome": "从源头检查入驻缺口。",
          "explain": "聚合器会报告数据，但不会部署控制。",
          "next": "second"
        },
        {
          "label": "将聚合器视图为空视为合规证明。",
          "verdict": "avoid",
          "outcome": "未观测到账户，就没有合规证据。",
          "explain": "数据缺失时应检查源端。"
        }
      ]
    },
    "second": {
      "prompt": "基线已分配，记录也已开始。什么能证明聚合正常工作？",
      "choices": [
        {
          "label": "将账户和区域中最新规则评估与相应聚合器条目进行匹配。",
          "verdict": "best",
          "outcome": "操作员验证了源端及其报告路径。",
          "explain": "匹配特定评估结果可以确认新证据到达中央视图。"
        },
        {
          "label": "依赖组织中出现账户名称这一事实。",
          "verdict": "avoid",
          "outcome": "合规报告仍未验证。",
          "explain": "账户隶属关系不能证明规则已运行或结果已聚合。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **把安全控制面板当作整个控制平面。** 应分别验证 Config 记录、组织分配和资源覆盖范围。
- **未经测试后果就启用自动修复。** 先采用手动修复，然后再自动化范围狭窄且可逆的情况。
- **忽略过时的合规性数据。** 对可能造成中断的操作，应在执行前重新检查目标。
- **向自动化授予广泛的管理员访问权限。** 将其角色限制在文档所需的 API 操作范围内。
- **混用 Security Hub 管理模式。** 遵循迁移路径，不要假设旧版集中配置和声明式策略可以共存。
- **假设 Macie 会修复检测到的数据暴露。** 将发现结果转交给负责人，并将数据发现与明确的访问和保护控制结合起来。
:::

:::exam-lens 考试重点
- 为多账户组织选择集中式账户和区域控制措施。
- 区分 Security Hub CSPM 发现结果与 AWS Config 记录和评估。
- 根据风险和可预测性选择手动或自动修复。
- 识别 Systems Manager Automation 如何执行 Config 修复。
- 将网络、配置和数据发现控制结合起来，实现深度防御。
:::

## 总结

- 账户基准必须配置控制措施、收集证据并路由发现结果。
- Security Hub CSPM 和 AWS Config 的职责相关但不同。
- 新的 Security Hub 组织部署应考虑使用声明式策略。
- Config 修复使用 Systems Manager Automation 文档。
- 分阶段进行修复，限制角色权限，并考虑评估结果可能过时。
- Macie 负责发现敏感数据；保护工作由所有者和其他控制措施完成。
