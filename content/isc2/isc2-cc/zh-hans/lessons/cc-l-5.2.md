---
id: cc-l-5.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.2]
lang: zh-hans
title: "安全运营：系统加固、补丁管理、配置与变更管理以及日志记录"
summary: "维持系统安全的日常运维工作：使用安全基线进行加固、补丁管理、配置与变更管理，以及日志的收集、保护和审查，并借助 SIEM 整合分析。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/patch_management
    title: "Patch management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/log_management
    title: "Log management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-12-23
    expect: ["enterprise patch management"]
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "Security information and event management (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security information and event management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 未获批准的防火墙修改在高峰期引发故障
一家物流公司因 VPN 设备存在已知严重漏洞而遭到勒索软件攻击，而该漏洞的补丁早在七周前就已发布。在调查过程中，团队发现根本没有人知道该设备运行的是哪个固件版本，有同事在未提交工单的情况下修改了管理员设置，且设备日志每 24 小时就会覆盖轮转，导致攻击初期的关键日志全部丢失。新任安全运营负责人受命夯实基础运维控制，确保下一次攻击要么被提前阻断，要么全程可见。
:::

## 协同推进加固、补丁、变更管理与日志记录

### 系统加固

**加固（Hardening）**旨在缩小系统的**攻击面（attack surface）**，即减少攻击者可能利用的入侵途径。典型措施包括：

- 移除或禁用**不必要的服务、端口、软件和账户**。
- **修改默认密码**和默认配置。
- 应用**安全配置项**，例如禁用老旧协议（SMBv1、TLS 1.0）并启用主机防火墙。
- 限制管理访问权限，并使用独立的管理员账户。
- 启用日志记录和时间同步。

组织会为各类系统制定**安全基线（secure baselines）**，即文档化的最低安全配置要求。行业基准和厂商安全指南有助于构建这些基线。新系统通常基于模板或镜像按基线构建。

### 补丁管理

**补丁管理（Patch management）**是识别、获取、测试、安装并验证补丁（用于修复缺陷或增加功能的更新）的流程。典型步骤包括：

1. **资产清点（Inventory）**：掌握每台系统及其软件版本。
2. **持续监控**：关注厂商安全公告和漏洞情报源。
3. **评估与排序**：依据严重程度、暴露面（面向互联网的系统优先）以及是否存在在野利用来排列优先级。
4. **测试**：尽可能先在非生产环境中进行测试。
5. **部署**：在计划窗口内分阶段部署。
6. **验证**：确认补丁已成功安装，通常配合漏洞扫描完成。
7. **记录**：做好文档归档并妥善处理例外情况。

面向互联网系统的严重漏洞（尤其是正在遭受积极利用的漏洞）可能需要在数天甚至数小时内通过**紧急变更（emergency change）**完成修补。当暂时无法应用补丁时，应采取**补偿性控制（compensating controls）**，例如限制访问范围，同时规划正式修复。

### 配置管理

**配置管理（Configuration management）**在系统整个生命周期内使其保持在已知的、已批准的状态。它包括：

- 为每类系统建立**配置基线（configuration baseline）**。
- 维护**配置管理数据库（CMDB）**或资产清单，记录硬件、软件、版本及负责人。
- **配置漂移检测（Drift detection）**：由工具将实际配置与基线比对并标记差异。

### 变更管理

**变更管理（Change management）**控制如何申请、评估、审批、实施和审查系统变更，以避免变更引发服务中断或安全漏洞。典型步骤包括：

1. **提交申请**：说明变更内容、原因和实施计划。
2. **影响与风险评估**：包含对安全性的影响评估。
3. **审批**：由相应权限机构批准，重大变更通常需经过**变更咨询委员会（CAB）**审批。
4. **测试**并准备**回退计划（rollback plan）**。
5. **实施**：在预定变更窗口内执行。
6. **复核与归档**：更新配置基线和文档。

变更类型分为：**标准变更（standard）**（预先批准的低风险常规变更）、**正常变更（normal）**（需要评估和审批）以及**紧急变更（emergency）**（快速审批的紧急修复，事后补全记录）。未经授权的变更本身就是一种安全事件。

### 日志记录与监控

**日志（Logs）**记录各类事件，包括登录、失败尝试、权限变更、配置修改、网络连接和应用错误。**日志管理（Log management）**涵盖日志的生成、传输、存储、分析和销毁。良好实践包括：

- 记录关键事件（身份认证、管理员操作、安全工具告警）。
- 在各系统间**同步时间**（NTP），以便进行事件关联分析。
- 将日志**集中传输**到源系统之外，使攻击者无法轻易擦除痕迹。
- 通过访问控制和（在必要时）一次写入多次读取存储来**保护日志完整性**。
- 根据调查取证和法律法规要求**留存日志**足够长时间。
- 通过自动化规则和人工方式**定期审查日志**。

**SIEM（安全信息与事件管理）**系统收集来自多个数据源的日志，进行标准化处理和事件关联，触发告警并支撑事件调查。许多 SIEM 还集成了 **SOAR** 功能以自动执行响应步骤。

### 其他日常运营工作

- 按计划开展**漏洞扫描**（将在安全测试课程中详细介绍）。
- **终端防护**管理。
- **备份检查**与恢复测试。
- **账户审查**以及清理僵尸账户。

### 监控安全工具本身

安全工具也可能静默失效：代理程序停止发送日志、扫描器凭据失效、或某条 SIEM 规则在更新后损坏。优秀的运营团队会监控自身工具的健康状态，例如当某个日志源静默超过一小时即触发告警、每周生成扫描覆盖率报告，并核对每台新上线服务器是否已接入 SIEM。攻击者常在入侵初期试图关闭日志功能，因此突然静默的日志源本身就可能是安全事件的征兆。

## 维护基线与集中审计追踪

安全运营负责人的改进方案如下：

```text
Inventory: CMDB of all servers, network devices, appliances, firmware versions
Hardening: baseline per type (Windows server, Linux, network appliance)
  - Defaults changed, unused services off, admin access from jump host only
  - Drift check weekly; alerts to the owner
Patching SLAs
  - Critical + internet-facing or actively exploited: 72 hours (emergency change)
  - Critical internal: 14 days; High: 30 days; others: next monthly cycle
  - Verification scan after each cycle; exceptions need compensating control
Change management
  - All config changes through tickets; CAB weekly; standard changes pre-approved
  - Unauthorized change detected by drift tool = security incident
Logging
  - All appliances, servers and identity systems send logs to the SIEM
  - NTP on every device; 13 months retention; admins cannot delete logs
  - SIEM alerts: VPN logins from new countries, admin changes outside windows
```

### 原本可以改变的结果

有了完整的资产清单，存在漏洞的 VPN 设备就会被准确登记其固件版本。安全公告一旦匹配，作为面向互联网且存在已知利用的设备，它会在 72 小时内完成打补丁。对它的管理配置修改也必须提交变更工单，漂移检测工具会及时发现未经授权的更改。其日志本应在 SIEM 中保留超过一年，而不是仅仅 24 小时。

### 初步成效

两个月后，面向互联网系统的严重漏洞修复时间从 49 天缩短至 3 天。配置漂移工具还发现有 12 台服务器仍启用了旧版 TLS 设置，团队随后通过标准变更完成了修复。

建立可重复的运维节奏，将漏洞发现、补丁测试、基线偏差检查和变更单连在一起。部署有风险的更新前，应验证回滚步骤确实可用，并确认监控能在部署后立即发现意外错误。将身份验证、防火墙和配置变更日志转发到具备防篡改能力的集中平台，并使用同步时间戳，以便调查人员可靠地串联不同主机上的事件。日常加固、补丁和日志纪律可以预防许多事件；在生产时段发生意外故障时，也能显著缩短调查时间。

针对 VPN 设备，安全负责人应依据厂商公告核对实际型号和固件，再安排变更；资产清单中的记录可能已过时。变更单应注明受影响服务、获批维护窗口、已测试备份、恢复步骤、业务责任人和审批人。条件允许时，技术人员先在有代表性的非生产设备上应用更新，再分阶段更新生产设备，并检查 VPN 可用性、管理员访问和身份验证日志。部署后核实报告的固件版本，重新运行组织的漏洞检查，并将设备配置与获批基线比对。确认日志源仍在发送事件，时间戳已同步，且预期测试事件已送达 SIEM。将厂商发布说明、工单、验证输出及任何例外一并保存。NIST SP 800-40 Rev. 4 将企业补丁管理描述为识别、确定优先级、获取、安装和验证补丁的流程；它没有为所有组织规定统一期限。上文的 72 小时、14 天和 30 天是这家公司自行设定的目标，应根据书面风险决策和适用义务进行调整。

:::predict 为何应将安全日志转发至集中系统而非仅保存在本地服务器？
集中日志支持跨系统关联分析，并防止服务器被攻破后日志在本地遭到删除或篡改。
:::

:::warning 避免实施没有回滚方案或记录的紧急变更
- **缺少完整的资产清单**，导致部分系统从未打过补丁。
- **打补丁后不验证**是否真正安装成功。
- **执行紧急变更后未补全记录。**
- **日志仅保存在设备本地**，导致攻击者能够直接删除。
- **收集了大量日志却无人审查。**
:::

:::exam-lens 识别健全的变更管理所能防止的问题
- 描述系统加固和安全基线的作用。
- 描述补丁管理流程及优先级排序依据。
- 解释配置管理与配置漂移检测。
- 描述变更管理的步骤以及不同变更类型。
- 解释日志管理良好实践以及 SIEM 的核心作用。

核心要点:

- 系统加固通过安全基线缩小攻击面。
- 补丁管理需要资产清点、优先级排序、测试、部署和验证。
- 配置管理使系统保持在已批准的基线状态。
- 变更管理对变更进行评估、审批和记录。
- 集中化、时间同步且受完整性保护的日志输入 SIEM，用于安全检测和调查。
:::
