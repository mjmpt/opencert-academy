---
id: cc-l-2.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-2.1]
lang: zh-hans
title: "规划治理、风险与合规（GRC）"
summary: "组织如何将治理、风险与合规规划为一个整体项目：界定角色与范围、选择框架、将法律与合同要求映射至控制措施、评估差距并为审计追踪证据。"
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-24
    expect: ["risk assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新AI助手引发跨部门GRC评审
一家中型在线药店在同一季度面临三项要求：监管机构宣布将对患者处方的保护情况进行检查；银行卡支付处理商发来了年度合规表格；而董事会在看到竞争对手的数据泄露新闻后问道：“我们如何确定自己已经足够安全？”目前，安全、法务和 IT 团队各自维护着自己的电子表格，同一项控制措施竟然有三种不同的描述。新任 GRC 分析师受命规划一套统一的计划，同时满足这三方面的要求。
:::

## 将治理、风险与合规融入日常运营

### GRC 的含义

**GRC** 代表**治理（Governance）、风险（Risk）与合规（Compliance）**。这三部分之所以必须统筹规划，是因为它们彼此依赖：

- **治理**：领导层确定方向、角色分工、策略制度以及决策方式。
- **风险管理**：组织识别、评估并在自身风险偏好范围内处置风险。
- **合规**：组织履行来自法律、法规、合同及自身策略的义务，并且能够**提供证明**。

没有治理，就无人对风险决策负责；没有风险管理，合规会沦为流于形式的勾选打钩，从而遗漏真正的威胁；没有合规，即便组织本身相当安全，也可能面临罚款、失去合同或遭遇诉讼。

### 第 1 步：确定范围与角色

一份 GRC 计划首先明确以下要素：

- **范围（Scope）**：哪些业务部门、系统、场所和数据纳入计划。该药店可以从在线商城、处方数据库和支付流程开始。
- **角色（Roles）**：谁承担**最终问责（Accountable）**（通常是高级管理人员）、谁负责推进项目（CISO 或 GRC 负责人）、谁**拥有**每项风险和控制措施，以及谁提供独立审查（内部审计）。
- **治理机构**：定期召开会议并作出决策的指导委员会或风险委员会。

一张简明的 **RACI 矩阵**（负责 Responsible、问责 Accountable、咨询 Consulted、知情 Informed）有助于厘清权责边界。

### 第 2 步：梳理合规义务

下一步是列出组织必须遵守的所有要求：

- **法律与法规**：数据保护法、医疗健康信息规则、数据泄露通知法定期限。
- **合同与行业标准**：支付卡行业数据安全标准（PCI DSS）、包含安全条款的客户合同。
- **内部策略**：组织自身的规章制度，一旦获得批准同样构成必须履行的义务。

每项义务都要拆解为具体的**要求（Requirements）**，例如“对静态存储的处方数据进行加密”或“在法定期限内报告数据泄露事件”。

### 第 3 步：选择框架与控制集

组织不必为每一项义务单独构建控制措施，而是选择一套**框架（Framework）**和**通用控制集（Common control set）**：

- **NIST Cybersecurity Framework (CSF)** 在 Govern、Identify、Protect、Detect、Respond 与 Recover 六大职能下提供了成果结构。
- 控制目录（例如 ISO/IEC 27001 Annex A 或 NIST SP 800-53）提供了具体的控制措施清单。

每项合规要求都会**映射（Mapped）**到一个或多个控制措施。一项控制措施往往能够同时满足多项义务。例如，“为所有远程访问启用 MFA”可以同时满足银行卡标准、医疗健康规则以及客户合同的要求。这正是 GRC 带来的核心效率提升：**一次测试，多处合规**。

### 第 4 步：评估风险与差距

- **风险评估**识别出最关键的风险，以确定优先顺序。
- **差距评估（Gap assessment）**将每项控制的当前状态与目标状态进行对比。控制措施可能处于缺失、部分落实或已到位但缺乏文档记录的状态。

评估结果会录入**风险登记册**和**整改计划**，并明确责任人与完成日期。

### 第 5 步：监控、留存证据与报告

合规必须有据可查，而不能仅靠口头宣称。整个计划需要做到：

- 为每项控制收集**证据（Evidence）**：截图、配置导出文件、日志、已签署的策略、培训记录。
- 由控制责任人或内部审计按计划开展**控制测试（Control testing）**。
- 向领导层报告**指标（Metrics）**，例如控制措施有效率以及未关闭的高风险数量。
- 为**外部审计**与检查（例如监管机构审查）做好准备。

### 持续改进

威胁态势、法律法规与业务状况都在不断变化。GRC 计划按年度循环运行：复核范围与义务、更新风险评估、重新测试控制措施并向上汇报。发生重大事件（如上线新产品或发生安全事件）时，还需触发额外审查。

### AI 与 GRC

新的 AI 法规以及客户对 AI 使用情况的询问构成了新的合规义务。GRC 计划将其与其他义务一视同仁：列出具体要求、映射到控制措施（AI 使用策略、模型清单、人工复核）、评估差距并收集证据。

### 第三方风险

供应商和云服务提供商同样会带来义务与风险。GRC 计划应当包含签约前的供应商评估、合同安全条款以及对关键供应商的定期审查。

## 跟踪例外审批、责任人与合规证据

GRC 分析师制定的计划如下：

```text
Scope (year 1): online store, prescription DB, payment flow, support desk
Roles: CEO accountable; CISO runs program; system owners own controls;
       internal audit tests twice a year; risk committee meets monthly
Obligations register:
  - Health data rules (regulator)      -> 18 requirements
  - Card industry standard (processor) -> 40 requirements
  - Data protection law                -> 12 requirements
  - Client contract clauses            -> 9 requirements
Common control set: 65 controls mapped to NIST CSF 2.0
  Example: C-12 "MFA on all remote and admin access"
           satisfies 6 requirements across 3 obligations
Gap assessment: 41 in place, 15 partial, 9 missing
Remediation: 24 items, owners and dates, tracked monthly
Evidence: shared repository per control, refreshed each quarter
```

### 回应三方需求

面对监管机构，分析师导出映射到医疗健康数据规则的控制措施及其对应证据；面对支付处理商，同一份证据库即可生成银行卡标准所需的合规表格；面对董事会，一页纸的仪表盘清晰展示了控制措施有效率、前五大风险及整改进度。三项需求，一套控制体系即可应对。

### 团队工作的变化

过去，IT 团队每年需要用三种不同格式三次回答关于加密的同一问题。如今，他们只需为控制编号 C-07 维护一份证据并每季度刷新一次。节省下来的时间则投入到修复那 15 项部分落实的控制措施上。

:::predict 组织通过了年度合规审计，但新的影子AI工具却泄露了客户记录。这反映了什么差距？
合规只验证特定时间点是否满足基线，不能确保针对新兴风险和未批准工具的全面防护。
:::

:::warning 避免将合规清单等同于完整安全
- **把合规等同于安全。** 通过审计并不意味着组织就能抵御自身面临的真实威胁。
- **为每项义务单独维护电子表格**，导致重复劳动并产生相互矛盾的答案。
- **没有明确的控制与风险责任人。**
- **仅在审计前临时收集证据**，导致证据陈旧且过程仓促混乱。
- **梳理合规义务时遗漏合同条款。**
:::

:::exam-lens 区分治理监督与日常执行职责
- 解释治理、风险管理与合规三者之间的关系。
- 描述规划 GRC 项目的步骤：范围与角色、合规义务、框架与控制、评估、监控。
- 解释控制映射的概念，以及为何一项控制可以满足多项要求。
- 认识证据、测试和报告在合规中的作用。

核心要点:

- GRC 将治理、风险管理与合规整合为统一的计划。
- 起点是明确范围、角色以及合规义务清单。
- 基于框架将各类要求映射到通用控制集。
- 评估风险与差距，随后在明确责任人与期限的前提下推进整改。
- 保持证据实时更新，定期测试控制措施并向领导层汇报。
:::
