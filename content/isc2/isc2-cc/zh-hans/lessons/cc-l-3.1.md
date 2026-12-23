---
id: cc-l-3.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-3.1]
lang: zh-hans
title: "身份生命周期：入职、调岗、离职与访问权限审查"
summary: "身份在其生命周期内如何被创建、核验、配置、变更与移除（入职、调岗、离职），特权账户与服务账户如何管控，以及定期访问审查为何能发现流程遗漏的权限。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/identity_proofing
    title: "Identity proofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["identity proofing"]
  - url: https://csrc.nist.gov/glossary/term/provisioning
    title: "Provisioning (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["provisioning"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "SP 800-63-4, Digital Identity Guidelines (NIST)"
    checked: 2026-11-24
    expect: ["digital identity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 部门调动导致承包商保留过期管理员权限
一家医院的内部审计抽查了 50 个用户账户。结果发现，其中 7 个账户属于数月前就已经离职的人员，甚至包括一名外包人员的 VPN 账户在上周仍有登录记录。一名从急诊科调往放射科的护士依然拥有查看急诊患者记录的完整权限。此外，没人能说清一个名为 `svc_lab_export` 且具备域管理员权限的账户究竟归谁负责。CIO 要求身份管理团队在三个月后的外部审计前，端到端修复整个身份生命周期管理流程。
:::

## 管理入职、转岗、离职及访问复核各阶段

### 什么是身份生命周期

**身份（Identity）**在组织系统中代表一名人员、一台设备或一项服务。它具有完整的生命周期：被创建、使用、变更并最终移除。**身份与访问管理（IAM）**治理着这一生命周期，确保每个身份在正确的时间仅拥有恰当的访问权限，不多也不少。

该生命周期通常概括为 **入职、调岗、离职（Joiner, Mover, Leaver，简称 JML）**。

### 入职（Joiner）：创建身份

1. **申请与审批**：由 HR 或部门经理基于真实的录用或合同事件发起申请。
2. **身份核验（Identity proofing）**：确认申请人确实是其所声称的本人，例如在入职办理时核查政府颁发的身份证件。NIST 数字身份指南定义了不同保障等级的身份核验要求。
3. **注册与凭据签发**：创建带有唯一标识符的账户，并签发认证凭据（密码、MFA 注册、门禁卡、智能卡）。
4. **权限配置（Provisioning）**：授予履行岗位职责所需的系统与数据访问权限。NIST 将权限配置定义为创建并分配访问权限的过程。良好实践是通过**角色**（例如“放射科护士”）统一配置权限，而不是直接复制另一名同事的权限。

**最小权限原则（Least privilege）**从入职第一天起就应当落实：只授予该角色工作所必需的权限。

### 调岗（Mover）：变更角色

当人员更换岗位、团队或办公地点时：

- 授予新角色所需的访问权限。
- **移除新角色不再需要的旧权限。** 这一步经常被遗忘，导致资深员工在多年间不断累积权限，这种现象称为**权限蔓延（Privilege creep）**或访问权限累积。
- 权限变更应当由 HR 系统事件自动触发，而不应指望员工自己记得提交申请。

### 离职（Leaver）：移除访问权限

当人员离开组织时：

- **及时禁用账户**，理想情况下在离职生效的准确时刻立即禁用；对于非自愿离职（辞退），则必须即时禁用。
- 吊销远程访问权限、VPN 证书、令牌和门禁卡。
- 按照策略要求移交文件和邮箱的所有权。
- 根据数据保留规定在日后**删除**账户，并确保记录留存或法律合规所需的数据已事先妥善保存。

外包人员、临时工和实习生必须在创建账户时即设定**到期日期**，使其账户能够自动过期失效。

### 特权账户

**特权账户（Privileged accounts）**（如域管理员、数据库管理员和 root 账户）能够修改系统和安全配置，因此需要额外的严格控制：

- 将管理员账户与日常办公账户分离（管理员收发邮件使用普通账户）。
- 对每一次特权登录强制实施强 MFA。
- **即时（Just-in-time）访问**：仅在执行任务所需的时段内临时授予高权限，任务完成后立即收回。
- 记录并定期审查特权操作日志。
- 部署**特权访问管理（PAM）**工具，用于托管密码并全程录制会话。

### 服务账户与非人类身份

应用程序、脚本和设备同样拥有身份：服务账户、API 密钥、数字证书、自动化机器人和 AI 代理。它们往往权限宽泛且缺乏人类责任人，因此必须做到：

- 指定一名**明确的责任人（Named owner）**对其负责。
- 仅授予服务运行所必需的最小权限。
- 安全存储凭据并定期轮换。
- 定期审查，并在服务下线时一并移除。

### 访问权限审查（权限再认证）

即便流程完善，权限仍可能随时间推移而偏离预期。**定期访问权限审查（Periodic access reviews）**要求部门经理或数据所有者逐一确认每位人员是否仍需要其名下权限。常见周期为特权及敏感访问每季度一次、其余权限每年一次。凡未获确认的权限一律收回。此类审查同时也为审计人员提供了关键的合规**证据**。

### 自动化

**身份治理（Identity governance）**工具可以将 HR 系统与目录服务及业务应用连接起来，使入职、调岗和离职事件自动触发账户变更。自动化能够大幅减少人为延迟与步骤遗漏，而这两者正是孤儿账户产生的主要根源。

### 需要纳入台账的账户类型

身份清单应当覆盖所有账户类型，因为每种类型都有各自的生命周期：

- 面向正式员工的**标准用户账户**。
- 面向系统管理员的**特权账户**。
- 面向合作伙伴和外包人员的**来宾及外部账户**，须设置到期时间。
- **共享账户**：由于会破坏问责制，应尽量避免；在确实无法避免的场景（例如紧急破窗账户）下，必须将其纳入凭据保险库托管，并记录每一次使用。
- 应用程序使用的**服务账户、API 密钥与证书**。
- 代表用户或系统执行操作的 **AI 代理与自动化机器人**。

每季度生成一份包含各类账户数量及责任人的报告，能够迅速揭示未经规划的账户膨胀。

## 防范人员与非人类身份的权限蔓延

身份管理团队制定的整改方案如下：

```text
Joiner
  - HR system is the source of truth; new hire event creates account
  - Identity proofing at onboarding desk (photo ID checked, recorded)
  - Role-based access packages: "ED nurse", "Radiology nurse", "Lab tech"
Mover
  - HR job change event: add new role package, remove old one after 14 days
Leaver
  - HR termination event: disable account, VPN and badge within 1 hour
  - Contractors: end date mandatory; accounts expire automatically
Privileged
  - Separate admin accounts, MFA, PAM vault, quarterly review
Service accounts
  - Inventory; owner assigned; svc_lab_export reduced from domain admin
    to read access on the lab export share
Access reviews
  - Quarterly for clinical systems and admins; yearly for others
```

### 清理历史遗留问题

在自动化流程上线前，团队开展了一次全面清理。他们将所有活跃账户与 HR 在职名单进行比对，发现 312 个账户没有对应的在职员工。经与各部门经理核实，其中 280 个账户被立即禁用，另外 32 个确认为服务账户并补充指定了责任人。至于那名前外包人员的 VPN 登录记录，则已移交安全事件响应团队调查。

### 审计人员看到的成效

在外部审计中，团队展示了由 HR 事件驱动的自动化工作流、历史账户清理报告以及首次附带经理签字确认的季度访问审查记录。对 10 名离职人员的抽样检查显示，所有账户均在离职后 1 小时内完成禁用。

:::predict 员工从财务部调到市场部时，其原有财务权限应如何处理？
在开通市场部权限的同时应及时撤销不再需要的财务权限，防止权限蔓延。
:::

:::warning 避免只添加新角色权限而不回收旧权限
- **为新入职员工直接复制同事的访问权限**，这会不断扩散过剩权限。
- **人员调岗时忘记移除旧权限。**
- **离职处理滞后**，尤其是外包人员的账户清理不及时。
- **服务账户既没有责任人，又拥有管理员权限。**
- **把访问权限审查当作走过场式的盖章确认。**
:::

:::exam-lens 发现岗位变更和离职阶段的生命周期缺口
- 描述身份生命周期的各个阶段：身份核验、权限配置、权限变更与去配置（移除）。
- 解释入职、调岗、离职（JML）流程以及权限蔓延的概念。
- 描述针对特权账户和服务账户的控制措施。
- 解释定期访问权限审查的目的。

核心要点:

- 身份会经历创建、核验、配置、变更和移除的完整生命周期。
- 最小权限原则应从入职第一天开始执行。
- 调岗人员必须收回不再需要的旧权限，离职人员账户必须及时禁用。
- 特权账户和服务账户需要明确责任人、强 MFA、权限限制与定期审查。
- 访问权限审查与 HR 驱动的自动化机制共同确保权限始终准确。
:::
