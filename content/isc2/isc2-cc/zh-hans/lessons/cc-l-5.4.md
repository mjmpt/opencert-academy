---
id: cc-l-5.4
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.4]
lang: zh-hans
title: "资产保护：资产清点、所有权、物理安全与安全处置"
summary: "组织如何保护自身资产：建立并维护资产清单、指定资产所有者、评估资产价值与分类、实施物理防护（场地、机房、设备）以及从采购到报废的全程安全管控。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/asset
    title: "Asset (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["asset"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 退役服务器硬盘等待安全销毁
一家工程咨询公司无法回答客户在审计中提出的问题："究竟有多少台笔记本电脑存有我们的项目数据，它们现在在哪里？"财务部门有一份采购清单，IT 部门有一份电脑目录，而行政设施团队另有一份门禁卡名单。在审计期间，有人在出租车上捡到一台笔记本电脑却查不到属于谁，而机房的门还被一个灭火器顶着保持敞开。总经理要求安全官立即将资产保护工作纳入规范管理。
:::

## 通过资产清册、责任人、物理控制与处置保护资产

### 什么是资产

**资产（Asset）**是指对组织具有价值的任何事物，包括硬件（笔记本电脑、服务器、手机、网络设备）、软件及许可证、数据、云资源、设施、人员甚至声誉。如果连自己拥有什么都不清楚，就无从谈起保护，因此资产管理是众多其他安全控制措施的基础。NIST 网络安全框架将资产管理置于**识别（Identify）**功能的最前端。

### 资产清单

**资产清单（Inventory）**记录资产的关键信息，包括：

- 唯一标识符（资产标签号、序列号）。
- 类型、型号与配置。
- **所有者（Owner）**（承担问责责任的个人或团队）以及**使用人（user）**（日常实际使用该资产的人员）。
- 位置（物理地点或云区域）。
- 所存数据的密级分类及其关键程度。
- 状态（库存、在用、维修中、已处置）及相关日期。

资产清单应尽可能利用发现工具、终端管理系统和云 API 实现**自动化**维护，并定期与采购记录和网络扫描结果进行**对账核查**。网络上的未知设备或未经批准的云服务等**影子 IT（shadow IT）**都是显著风险。

### 所有权与资产价值

每项资产都必须指定一名**所有者**，负责确定其分类级别、审批访问权限并接受剩余风险。资产的价值取决于其对业务的重要性（重置成本、丢失或暴露造成的影响）。资产的价值和分类级别共同决定了它应获得多大强度的保护。

### 物理安全

物理控制措施保护资产免遭盗窃、损坏和未经授权的物理接触：

- **场地与周界**：围栏、照明、大门、保安、警示标识（威慑作用）。
- **建筑入口**：门禁读卡器、前台接待、访客登记与陪同、用于防止尾随的**双门互锁通道（mantraps）**（两扇门一次只能打开其中一扇）。
- **安全区域**：对服务器机房和档案室上锁，仅限指定人员进入，记录进出日志，安装监控摄像头并在门长时间未关时触发门磁告警。
- **环境控制**：适用于电子设备的火灾探测与灭火系统、温湿度控制、漏水传感器、UPS 不间断电源及备用发电机。
- **设备安全**：防盗锁链、带锁机柜、桌面清理政策（clean desk policy）、屏幕防窥膜，以及人员离开时锁定屏幕。

物理安全还涵盖**人身安全**：生命安全永远优先，因此在紧急情况下门禁必须允许人员逃生（故障安全 fail-safe，断电开锁），而部分高安全区域门禁则在断电时保持锁定（故障锁定 fail-secure）。

### 资产全生命周期的安全管理

1. **采购（Acquisition）**：从可信供应商采购，检查完整性，并在投入使用前登记入库。
2. **部署（Deployment）**：按安全基线配置，启用加密，指定所有者和日常使用人。
3. **使用与维护（Use and maintenance）**：及时打补丁、持续监控、跟踪维修过程。维修厂商必须遵守数据处理规定，必要时提前拆下或擦除驱动器。
4. **流转（Movement）**：跟踪资产在人员与地点之间的转移，敏感介质应采用安全运输方式。
5. **丢失或被盗（Loss or theft）**：立即报告，执行远程锁定或擦除，并评估数据暴露风险。
6. **退役与报废（Retirement）**：清理或销毁存储介质，更新资产清单，并留存销毁证明。

### 移动设备与远程办公

笔记本电脑和手机经常被带出办公场所。**移动设备管理（MDM）**可以强制执行设备加密、屏幕锁定和系统更新，并在设备丢失时进行定位与远程擦除。员工应当清楚如何快速报告设备遗失。

### 介质管理

可移动介质（U 盘、移动硬盘、备份磁带）应标注其密级分类、实施加密、妥善存放并在流转时登记日志。许多组织通过管理制度和技术手段限制或禁止使用 USB 存储设备。

### 关键资产清单

并非所有资产的重要性都相同。组织会维护一份简明的**关键资产清单**：一旦损失就会导致业务停摆或造成严重危害的系统与数据。对该咨询公司而言，这可能包括项目文件服务器、电子邮件服务和财务系统。关键资产会获得最强的安全控制、业务影响分析中最短的恢复目标，以及事件发生时的最高响应优先级。这份清单将资产管理与业务连续性规划及风险评估紧密连接起来。

### 供应链与硬件完整性

资产在送达组织之前就可能遭到篡改。从授权供应商采购软硬件、检查包装封条是否完好，以及通过官方公布的哈希值或数字签名验证软件下载包，能够有效降低设备被植入恶意组件或遭受恶意更新的风险。

### 软件与许可证资产

软件同样属于资产。跟踪已安装软件及其许可证有助于及时发现不再获得安全更新的未经授权或已停止支持的程序，同时避免因使用无证软件带来的法律风险。

```oca-lab
{
  "id": "cc-l-5-4-asset-disposal",
  "type": "branch",
  "title": "为退役存储介质选择安全处置路径",
  "prompt": "财务团队退役三块曾存放机密薪资记录的加密硬盘。请决定处置方案。",
  "trademark": "依据 ISC2 Certified in Cybersecurity (CC) 考试大纲构建的浏览器模拟。ISC2 与 Certified in Cybersecurity 为 ISC2, Inc. 的商标。OpenCert Academy 与 ISC2 无关联。",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "硬盘含机密数据且不再复用。处置步骤应遵循什么？",
      "choices": [
        {
          "label": "依据数据分类策略执行经批准的净化或物理销毁并保留证明",
          "next": "inventory",
          "verdict": "best",
          "outcome": "机密数据变为不可恢复并形成可审计记录",
          "explain": "处置强度必须匹配数据敏感度并产生可核验凭据。"
        },
        {
          "label": "快速格式化硬盘后放入普通办公回收箱",
          "verdict": "avoid",
          "outcome": "机密薪资记录仍可能被恢复",
          "explain": "普通格式化无法安全净化敏感存储介质。"
        }
      ]
    },
    "inventory": {
      "prompt": "销毁服务商已出具销毁证明。如何闭环资产生命周期？",
      "choices": [
        {
          "label": "更新资产清册记录并附上销毁证明留档备查",
          "verdict": "best",
          "outcome": "资产归属、处置状态与合规证据保持一致",
          "explain": "准确的清册证明退役资产不再暴露或失控。"
        },
        {
          "label": "在清册表格中继续将其标记为使用中",
          "verdict": "avoid",
          "outcome": "审计人员无法核对物理资产与书面记录",
          "explain": "资产清册必须在整个退役过程中反映真实状态。"
        }
      ]
    }
  }
}
```

## Match sanitization method to media sensitivity and reuse

The security officer's plan:

```text
Inventory
  - Single asset register; endpoint management feeds laptops automatically
  - Asset tags on all hardware; monthly reconciliation: purchases vs register
    vs devices seen on network
  - Cloud resources listed via provider APIs; owner tag required
Ownership: every asset has owner + user; project data classification noted
Physical
  - Server room: badge access for 4 named people, entry log, camera,
    door alarm if held open > 30 s (extinguisher removed)
  - Reception sign-in, visitor badges, escorts; clean desk checks monthly
Devices
  - MDM on laptops and phones: encryption, PIN, remote wipe, locate
  - Lost device: report to IT within 1 hour; remote wipe; incident ticket
Retirement: certified wipe or shredding; certificate linked to asset record
```

### 回应客户审计问询

两个月后，统一资产登记系统显示共有 142 台笔记本电脑，其中 37 台同步了该客户的项目文件夹，且均清晰记录了使用人及最近签入时间。在出租车上遗失的那台电脑也通过序列号匹配到了一名离职员工；由于其硬盘已启用全盘加密，该事件最终被认定为资产遗失但未发生数据泄露并予以关闭。

### 发现影子 IT

通过每月对账核查，团队在网络上发现了 9 台未登记在册的设备，其中包括某个项目组私自购买用于共享大文件的个人 NAS。团队随后将其替换为受管且经批准的文件共享服务。

:::predict 捐赠退役办公笔记本电脑前，为何只清空回收站是不够的？
简单删除通常仍会在存储介质上保留可恢复数据，复用或废弃前必须执行净化或物理销毁。
:::

:::warning 避免仅凭简单文件删除就丢弃退役设备
- **财务、IT 和行政各保留一套互不匹配的清单。**
- **资产没有明确的责任所有者。**
- **在资产盘点中遗漏云资源和软件资产。**
- **数字控制严密但物理防护松懈**，例如机房门长期敞开。
- **每年仅更新一次资产清单。**
:::

:::exam-lens 为每类资产选择合适的物理控制和处置方式
- 说明为什么资产清单是安全基础，以及它应记录哪些字段。
- 描述资产所有权、价值评估和分类分级机制。
- 描述覆盖场地、机房和设备的物理安全控制措施。
- 描述资产全生命周期（含丢失和报废处置）的安全管理要求。

核心要点:

- 资产涵盖硬件、软件、数据、云资源、设施和人员。
- 准确、自动化且定期对账的资产清单是其他控制措施的基石。
- 资产所有者负责决定密级分类并承担剩余风险。
- 物理控制层层递进，覆盖周界、出入口、安全区域、环境和终端设备。
- 从采购到经过验证的清理销毁，全程对资产实施安全管控。
:::
