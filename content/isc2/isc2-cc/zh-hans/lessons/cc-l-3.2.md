---
id: cc-l-3.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-3.2]
lang: zh-hans
title: "逻辑访问控制：最小权限、职责分离、DAC、MAC 与 RBAC"
summary: "限制已认证用户可执行操作的原则（知其所需、最小权限、职责分离），以及主要访问控制模型（自主、强制、基于角色与基于属性）及其适用场景。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/glossary/term/separation_of_duty
    title: "Separation of duty (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["separation of duty"]
  - url: https://csrc.nist.gov/glossary/term/role_based_access_control
    title: "Role-based access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["role-based access control"]
  - url: https://csrc.nist.gov/glossary/term/mandatory_access_control
    title: "Mandatory access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["mandatory access control"]
  - url: https://csrc.nist.gov/glossary/term/discretionary_access_control
    title: "Discretionary access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["discretionary access control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 服务台分析师申请过宽的薪资导出权限
在一家制造企业中，一名应付账款文员既可以创建新供应商，又可以录入发票并审批付款。在 18 个月内，该文员向其虚构设立的假供应商支付了 230,000 欧元。与此同时，工程文件服务器允许每名用户将任何文件夹共享给任何人，导致机密产品设计文件最终被放入了向 "Everyone" 共享的文件夹中。新任安全官受命重新设计逻辑访问控制，确保没有任何单个人能够独自实施欺诈，并确保敏感文件只保留在需要它们的人员手中。
:::

## 应用最小权限、职责分离、DAC、MAC与RBAC

### 逻辑访问与物理访问

**物理访问控制**管理对建筑物和房间的进入权限。**逻辑访问控制**则通过软件管理对系统、应用程序和数据的访问权限，包括账户、权限设置、访问控制列表、组成员身份和策略。用户通过身份认证后，逻辑访问控制将决定其被**授权**执行哪些操作。

### 核心原则

- **知其所需（Need to know）**：仅当工作需要时，人员才能获得特定信息的访问权限，即使其拥有较高的安全许可级别或高级职位也是如此。
- **最小权限（Least privilege）**：用户、程序和进程仅获得在最短必要时间内完成任务所需的最低限度访问权限。NIST 将其描述为将访问权限限制在最低必要范围。例如，服务台坐席人员可以重置密码，但不能修改防火墙规则。
- **职责分离（Separation of duties, SoD）**：将关键任务拆分，使**没有任何单个人**能够从头到尾控制整个流程。例如，创建供应商、审批发票和放行付款分别由不同人员完成。SoD 使欺诈必须依赖两人或多人之间的**串通（collusion）**，从而大幅降低欺诈发生的可能性。
- **双人规则（Two-person rule / 双重控制 dual control）**：对于敏感操作（例如打开金库或批准密钥变更），必须由两名获授权人员共同操作。
- **岗位轮换（Job rotation）**与**强制休假（mandatory vacations）**：让人员在不同岗位间轮换并要求其按期休假，有助于暴露隐藏的欺诈行为，因为在此期间会有其他人接手其工作。

### 特权访问

拥有管理权限的账户应当受到最严格的限制，包括独立管理员账户、MFA、即时提权（just-in-time elevation）、会话录制和定期审查。最小权限在这里最为关键，因为一旦管理员账户遭到攻陷，攻击者就可以绕过或撤销所有其他控制措施。

### 访问控制模型

**自主访问控制（Discretionary access control, DAC）**

- 资源的**所有者（owner）**决定谁可以访问该资源。
- 常见于文件系统中：文件夹的创建者可以将其共享并设置权限。
- 灵活且易于使用，但对敏感数据存在风险：所有者可能出现操作失误，且以用户身份运行的恶意软件会继承该用户的权限。
- 工程文件服务器上的 "Everyone" 共享正是一个典型的 DAC 问题。

**强制访问控制（Mandatory access control, MAC）**

- **系统**根据**标签（labels）**强制执行访问控制：每个主体拥有一个**安全许可（clearance）**，每个客体拥有一个**密级分类（classification）**（例如 Confidential、Secret、Top Secret），通常还伴随类别或隔离区（compartments）。
- 用户无法更改权限，即使是对自己创建的文件也是如此。
- 常用于军事和政府系统，以及部分经过强化的操作系统中。
- 控制严格且一致，但灵活性较差且管理成本较高。

**基于角色的访问控制（Role-based access control, RBAC）**

- 权限被分配给**角色**（例如 "Accounts Payable Clerk" 或 "Payment Approver"），用户再被分配到相应角色。
- 当人员变动岗位时，只需调整其角色，而无需修改数十项单独权限。
- 支持最小权限和职责分离：可以定义同一用户不能同时持有两个相互冲突的角色。
- 这是企业中最常用的访问控制模型。

**基于属性的访问控制（Attribute-based access control, ABAC）**

- 访问决策基于用户（部门、安全许可）、资源（密级、所有者）、操作以及环境（时间、位置、设备健康状况）的**属性**。
- 例如一条规则可以是："R&D 部门的工程师可在工作时间内，从受管设备读取标记为 Internal 的设计文件。"
- 非常灵活，适合云环境和零信任架构设计，但需要高质量的属性数据和周密的策略设计。

**基于规则的访问控制（Rule-based access control）**应用全系统范围的规则，例如防火墙规则或"23:00 至 05:00 之间禁止登录"，无论用户身份如何均适用。

### 访问控制列表与组

**访问控制列表（ACL）**列出了哪些用户或组对某个客体拥有哪些权限（读取、写入、执行、删除）。通过**组**而非单个用户来管理权限，可以使 ACL 保持精简且易于审计。

### 默认拒绝

访问控制应从**隐式拒绝（implicit deny）**出发：如果没有任何规则授予访问权限，则拒绝访问。这能确保出现配置失误时仍处于安全一侧。

```oca-lab
{
  "id": "cc-l-3-2-rbac-policy",
  "type": "policy",
  "title": "RBAC最小权限与职责分离检查",
  "prompt": "配置最小规则，使 payroll_clerk 可准备薪资批次，finance_approver 可批准付款，且两者都不能拥有冲突职责或导出原始SSN数据。",
  "trademark": "依据 ISC2 Certified in Cybersecurity (CC) 考试大纲构建的浏览器模拟。ISC2 与 Certified in Cybersecurity 为 ISC2, Inc. 的商标。OpenCert Academy 与 ISC2 无关联。",
  "rules": [
    {
      "id": "allow-clerk-prepare",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-clerk-approve-legacy",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-approver-approve",
      "effect": "ALLOW",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": false
    },
    {
      "id": "deny-clerk-ssn-export",
      "effect": "DENY",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "payroll_clerk 准备薪资批次",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "允许准备操作使文员能够履行本职工作。"
    },
    {
      "label": "payroll_clerk 尝试批准付款",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "DENY",
      "explain": "禁用 allow-clerk-approve-legacy 以落实职责分离。"
    },
    {
      "label": "finance_approver 批准薪资批次",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "启用 allow-approver-approve 以由独立角色完成审批。"
    },
    {
      "label": "payroll_clerk 尝试导出原始SSN数据",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "expect": "DENY",
      "explain": "启用 deny-clerk-ssn-export 以阻止导出敏感个人身份信息。"
    }
  ]
}
```

## Evaluate role permissions before approving access changes

The security officer's redesign:

```text
Finance (RBAC + SoD):
  Roles: Supplier Maintainer, AP Clerk, Payment Approver, Treasury Releaser
  SoD rule: no user may hold two of these roles
  Payments > 10,000 EUR: dual approval (two Payment Approvers)
  Mandatory 2-week vacation per year for finance staff; duties covered by others
Engineering files (from DAC to RBAC/ABAC):
  Remove "Everyone" permissions; shares only through groups
  Group per project, owner approves membership
  Files labelled Confidential readable only from managed devices (ABAC rule)
Admins: separate admin accounts, just-in-time elevation, MFA, quarterly review
Quarterly access review: managers confirm role membership
```

### 欺诈如何被阻止

在新设计下，文员可以录入发票，但无法创建供应商或审批付款。若要向虚假供应商付款，该文员必须拉拢一名供应商维护人员和一名审批人员共同参与。强制休假还意味着会有另一名文员连续两周处理这些发票，从而有可能发现陌生的供应商。

### 发现权限冲突

安全官导出角色分配情况并运行 SoD 检查，发现有四名员工因过往紧急情况而持有相互冲突的角色。对于每项冲突，团队均予以移除；若因人员数量限制确实无法拆分，则将其记录为风险例外，并配以补偿性控制：由财务总监每月对所有付款进行一次审查。

:::predict 哪项原则确保同一人不能既创建供应商记录又批准向该供应商付款？
职责分离（Separation of Duties）将敏感流程拆分给多个角色，以降低舞弊与失误风险。
:::

:::warning 避免为日常工单授予长期管理员权限
- **"临时"授予宽泛权限**却从未收回。
- **混淆最小权限与知其所需。**最小权限限制的是操作权限与行为范围；知其所需限制的是可接触的具体信息。
- **认为 SoD 能阻止所有欺诈。**它使欺诈需要多人串通，从而降低风险，但并不能完全消除风险。
- **对高度敏感的数据使用 DAC**，导致所有者可以自由共享。
- **直接向个人分配权限**，而不是通过角色或组进行管理。
:::

:::exam-lens 为组织需求匹配合适的访问控制模型
- 将最小权限、知其所需和职责分离原则应用于具体场景。
- 识别双重控制、岗位轮换和强制休假的作用。
- 区分 DAC、MAC、RBAC、ABAC 和基于规则的访问控制。
- 为不同场景选择合适的模型，例如涉密数据选择 MAC，业务岗位管理选择 RBAC。

核心要点:

- 逻辑访问控制决定已认证用户可以执行哪些操作。
- 最小权限和知其所需分别限制操作权限和信息范围。
- 职责分离拆分关键任务，使欺诈必须依赖串通。
- DAC 由所有者决定；MAC 使用标签；RBAC 使用角色；ABAC 使用属性。
- 通过角色和组管理访问权限，并定期进行审查。
:::
