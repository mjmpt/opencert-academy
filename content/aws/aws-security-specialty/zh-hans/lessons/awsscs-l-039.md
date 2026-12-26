---
id: awsscs-l-039
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: zh-hans
title: 使用 AWS Config 评估资源合规性
summary: 使用 AWS Config 规则和一致性包，根据安全要求评估资源配置。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/evaluate-config.html
  title: Evaluating resources with AWS Config rules
  checked: '2026-12-13'
  expect:
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs
  checked: '2026-12-13'
  expect:
  - conformance pack
  - AWS Config rules and remediation actions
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
一家区域性医疗服务公司收到一项审计发现，指出多个 S3 存储桶允许公开访问。安全团队需要一种可重复的方法，用于识别受影响的资源、区分当前违规与证据缺失，并说明控制措施何时通过。每季度导出一次的电子表格无法证明存储桶在导出后是否发生了变化。
:::

## 需要了解的内容

### 合规性是评估结果，而非一般性的安全评分

AWS Config 会记录受支持资源类型的配置项，并根据规则对其进行评估。规则描述所需的属性，例如要求启用加密或禁止公开读取访问。规则结果适用于特定资源和规则。`COMPLIANT` 表示评估的配置符合该规则。`NON_COMPLIANT` 表示不符合。`NOT_APPLICABLE` 表示该规则不适用于该资源。`INSUFFICIENT_DATA` 表示 Config 无法根据可用信息确定结果。将后两种状态视为通过，会掩盖证据缺口。

规则可以由 AWS 管理，也可以编写为自定义规则。托管规则提供 AWS 定义的参数。根据规则类型，自定义规则使用 Lambda 或 Guard 策略语言。选择能准确表达控制要求的最简单规则。名为 `encrypted-volumes` 的规则并不能证明它会检查所要求的加密密钥或每种卷类型。在将其结果用作审计证据之前，请阅读其范围、触发条件和参数。

### 评估时间会影响结果的含义

配置更改可以触发评估，有些规则也可以定期运行。定期评估有助于检测那些虽未发生变化但仍必须检查的资源。变更触发的评估可在收到相关配置项后更快地响应。这两种机制都不意味着结果会即时生成。记录和评估都需要时间，控制负责人应定义可接受的证据延迟。

Config 规则评估资源配置。它们不能证明应用程序行为安全、人员遵循了审批流程或不存在漏洞。合规的规则结果只是评估历史中某个时点对某一项明确属性的证据。如果要求涉及身份、运行时行为、数据分类或运维流程，应结合其他证据进行评估。

### 范围是控制措施的一部分

规则的资源类型和范围决定了它评估的内容。针对 S3 存储桶的规则无法说明未记录的资源类型。对于区域性服务，需要关注 AWS 区域。组织级要求可能需要在每个相关账户和区域中部署规则，并在中央位置汇总结果。中央视图的完整程度取决于源账户、区域、记录配置和汇总设置。

一致性包将规则和可选的修正操作组合成可部署的程序包。它们有助于在多个账户和区域中提供一致的基准，但不能免去检查每条规则的适用性和参数的必要性。程序包即使成功部署，也可能仍报告不合规，包含范围之外的资源，或因记录器未捕获必要的资源类型而缺少数据。

### 将检测与纠正分开

规则会报告配置是否符合要求。修正是单独的操作，可以手动执行，也可以自动执行。对于范围明确且可逆的设置，自动纠正可能合适。如果在不了解资源用途的情况下更改资源，也可能干扰工作负载。对于影响重大的控制措施，应从通知开始，并指定有记录的负责人。对于风险较低且结果确定的发现，应先在非生产账户中测试修正，并保留变更记录。

在支持的情况下，规则还可以在检测模式或主动模式下进行评估。检测评估使用已记录的资源来识别当前配置。如果相关服务和规则支持相应工作流，主动评估会在部署前检查拟议的资源配置。不要假设每条托管规则都支持主动评估。根据控制点选择模式，并确认其支持的资源类型。

## 实际运作方式

安全团队提出一项要求：S3 存储桶不得允许公开读取访问。首先，团队检查每个范围内账户和区域中的 AWS Config 是否正在记录相关资源类型。随后，团队部署合适的托管规则，并根据组织对公开访问的定义审查参数。部署前，必须在当前的 Config 规则参考中核实确切的规则标识符和参数选择。

运作步骤如下：

1. 根据审计要求定义账户和区域范围。
2. 确认 AWS Config 已启用，并正在记录规则所需的资源类型。
3. 选择托管规则或经过测试的自定义规则，确保其逻辑符合控制声明。
4. 配置规则参数，并记录其含义。
5. 等待评估完成，然后按规则和资源检查合规性。
6. 调查 `NON_COMPLIANT` 资源，并单独处理 `INSUFFICIENT_DATA` 发现。
7. 记录评估时间、规则版本或参数、受影响资源标识符、负责人和修正证据。
8. 更改后重新评估，并保留新结果。

一致性包可以打包相关控制措施，例如存储加密、经批准的网络暴露和所需的日志记录。部署应进行版本控制或以其他方式留存记录，以便审查人员将结果与生成该结果的基准关联起来。如果程序包发生变化，请记录变更日期，并确定过去的证据是否仍可比较。如果不同时间段的规则、参数或范围发生了变化，仅比较数量可能会产生误导。

| 评估方法 | 适用情形 | 证据问题 |
|---|---|---|
| 托管 Config 规则 | 内置规则能够表达所需属性 | 其参数和资源范围是否符合控制要求？ |
| 自定义 Lambda 规则 | 控制要求需要托管规则无法提供的逻辑 | 代码是否经过测试、得到维护并遵循最小权限原则？ |
| 基于 Guard 的规则 | 策略式表达适用于资源配置 | 是否已确认支持的资源类型和评估模式？ |
| 一致性包 | 多项控制需要一致部署 | 包含哪些账户、区域、规则版本和参数？ |
| 手动审查 | 证据取决于规则无法获取的上下文 | 由谁执行了审查？哪些材料可作为支持证据？ |

:::predict S3 公有访问规则对两个存储桶报告 NON_COMPLIANT，对第三个报告 INSUFFICIENT_DATA。审计报告应如何表述？
报告两项已评估的违规和一个尚未解决的证据缺口；在记录和评估产生可用证据之前，不要将第三个存储桶计为合规。
:::

```oca-lab
{
  "id": "awsscs-039-config-evidence-branch",
  "type": "branch",
  "title": "解决合规证据问题",
  "start": "status",
  "nodes": {
    "status": {
      "prompt": "公有访问规则发现两个不合规存储桶和一个数据不足的存储桶。分析人员应如何分类结果？",
      "choices": [
        {
          "label": "在负责人回复之前，将三个存储桶都计为合规。",
          "verdict": "avoid",
          "outcome": "报告掩盖了违规和缺失的证据。",
          "explain": "缺少评估结果不能作为通过的依据。"
        },
        {
          "label": "分别跟踪两项违规和一个证据缺口。",
          "verdict": "best",
          "outcome": "报告保留了已评估状态和未知状态。",
          "explain": "数据不足不能证明配置合规。",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "未知存储桶的记录器配置已修正。怎样才能弥补证据缺口？",
      "choices": [
        {
          "label": "等待评估完成，然后记录其状态和时间戳。",
          "verdict": "best",
          "outcome": "报告采用了明确的评估结果。",
          "explain": "记录功能可用后，还需要规则评估才能形成证据。"
        },
        {
          "label": "沿用上一季度电子表格中的状态。",
          "verdict": "avoid",
          "outcome": "当前资源状态仍未得到验证。",
          "explain": "过期的导出文件无法证明最新配置。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **将 `INSUFFICIENT_DATA` 视为合规。** 解决记录或评估证据缺失的问题，并在结果产生之前报告该缺口。
- **假设规则涵盖所有账户和区域。** 根据控制清单核实部署和记录范围。
- **将规则名称当作行为证明。** 检查其逻辑、参数、资源类型和触发条件。
- **首次检测到问题时就自动更改生产资源。** 启用自动修正之前，先测试操作并评估对工作负载的影响。
- **比较基准发生变化后的合规百分比。** 记录范围和规则版本，以便使用可比较的资源群体生成趋势报告。
:::

:::exam-lens 考试重点
- 当要求根据规则评估已记录的资源配置时，选择 AWS Config。
- 区分规则结果、总体安全评估和应用程序行为证明。
- 理解合规、不合规、不适用和数据不足结果的含义。
- 使用一致性包一致地打包和部署相关的 Config 规则。
- 将评估与修正分开，并考虑范围、区域和证据延迟。
:::

## 总结

- AWS Config 规则根据定义的要求评估资源配置。
- 每个结果都属于特定规则、资源和评估上下文。
- 证据缺失不代表通过；应调查数据不足和范围之外的资源。
- 一致性包有助于在多个环境中一致地部署相关控制措施。
- 修正独立于评估，需要进行影响审查。
- 将范围、参数、时间戳、负责人和后续结果保存为审计证据。
