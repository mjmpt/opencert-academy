---
id: cc-l-4.3
exam: isc2-cc
lang: zh-hans
title: "云安全：服务与部署模型、责任共担与常见风险"
summary: "NIST 对云计算的定义（基本特征、服务模型与部署模型）、责任共担模型下的安全职责划分，以及常见云风险（错误配置、身份安全薄弱、数据暴露、AI 服务）与对应控制措施。"
---

## 场景

一家旅行社在六个月内将其预订系统、电子邮件和文件存储迁移到了云端。随后，一名安全研究人员发来邮件告知：一个存有 80,000 份护照扫描件的存储桶正面向互联网公开访问。云服务商的支持团队回复称平台本身是安全的，存储桶权限设置属于客户自主选择。旅行社总经理十分困惑："我以为安全是由云服务商负责的。"新任安全官受命向管理层解释各方职责边界，并防止此类事件再次发生。

## 核心知识

### 什么是云计算

NIST SP 800-145 将**云计算（cloud computing）**定义为一种模式，能够以按需、便捷的方式通过网络访问共享的可配置计算资源池，且这些资源只需极少管理工作即可快速配置与释放。

### 五项基本特征

1. **按需自助服务（On-demand self-service）**：客户可以自行配置资源，无需与服务商人员交互。
2. **泛在网络接入（Broad network access）**：服务可通过网络从多种类型的设备访问。
3. **资源池化（Resource pooling）**：服务商通过共享资源为多个客户（**多租户 multi-tenancy**）提供服务。
4. **快速弹性（Rapid elasticity）**：资源能够快速（通常是自动地）向外扩展和收缩。
5. **可计量服务（Measured service）**：资源使用量受到计量，客户按实际使用量付费。

### 服务模型

- **基础设施即服务（IaaS）**：服务商提供虚拟机、存储和网络，客户负责管理操作系统、中间件、应用程序和数据。例如在云虚拟机上运行自建服务器。
- **平台即服务（PaaS）**：服务商管理底层基础设施与平台（操作系统、运行时、数据库引擎），客户负责管理应用程序和数据。例如托管数据库或应用托管服务。
- **软件即服务（SaaS）**：服务商交付完整的应用程序，客户负责管理其中的数据、用户和配置。例如在线邮箱和办公套件。

### 部署模型

- **公有云（Public cloud）**：由服务商在共享基础设施上面向社会公众提供的服务。
- **私有云（Private cloud）**：专供单一组织使用，可部署在本地或由第三方托管。
- **社区云（Community cloud）**：由具有共同需求的多个组织共享使用，例如政府机构。
- **混合云（Hybrid cloud）**：将上述两种或多种模型组合在一起，数据和应用程序可以在其间流动。
- **多云（Multicloud）**（并非 NIST 定义的模型，但实践中很常见）：同时使用多家公有云服务商提供的服务。

### 责任共担

在每一种云模型中，安全职责都由服务商与客户**共同承担**：

- **服务商**始终负责物理数据中心、硬件以及核心云基础设施的安全。
- **客户**始终负责其**数据**、**身份与访问控制**，以及如何**配置**所使用的服务。
- 介于两者之间的职责随服务模型而变化：在 IaaS 中客户负责给操作系统打补丁；在 PaaS 中由服务商负责；在 SaaS 中服务商负责整个应用程序的运行与维护。

公开暴露的存储桶属于客户的责任：服务商构建了安全的存储服务，但客户将其权限设置为了公开访问。

### 常见云风险

- **错误配置（Misconfiguration）**：公开存储桶、开放管理端口、关闭日志记录，这是导致云数据泄露的最常见原因。
- **身份与访问管理薄弱**：未启用 MFA、角色权限过于宽泛、访问密钥泄露在代码仓库中。
- **不安全的接口与 API**：对外暴露却缺乏身份认证或速率限制的 API。
- **数据暴露与数据驻留（data residency）**：数据存储在不符合要求的区域或被过度共享。
- **账户劫持**：管理员凭据被盗使攻击者获得整个云环境的控制权。
- **缺乏可见性**：影子 IT（shadow IT）和未被登记的未知资源。
- **供应商锁定与服务商故障**：过度依赖单一服务商的可用性与服务条款。
- **AI 服务风险**：发送给云端 AI 服务的数据可能被超出预期地留存或使用；提示词注入（prompt injection）可能导致 AI 应用泄露数据。

### 云安全控制措施

- **强化的 IAM**：启用 MFA、遵循最小权限原则分配角色、避免使用长期有效的静态密钥、定期开展权限审查。
- **加密**：对静态数据和传输中数据实施加密，并做好密钥管理（服务商托管密钥或客户自主管理密钥）。
- **安全配置基线**与**云安全态势管理（CSPM）**工具，用于自动检测错误配置。
- **日志与监控**：记录管理操作与数据访问行为。
- **网络控制**：使用私有终结点、安全组，默认禁止公开访问。
- **合同与保障**：服务级别协议（SLA）、数据处理条款、服务商审计报告（如 SOC 2 或 ISO/IEC 27001 证书）、审计权以及退出方案。
- **备份**：独立于单一云账户或单一区域的备份策略。

### 云退出规划

合同中应明确当组织停止使用该服务商时，数据应如何返还与彻底删除，以免退出过程本身演变为新的数据风险。

## 实践运作方式

安全官的应对措施如下：

```text
Immediate
  - Block public access on the bucket; enable account-wide "block public access"
  - Review access logs: who downloaded what, when (breach assessment)
  - Notify the data protection officer for breach notification decisions
Responsibility map (shared with management)
  Booking system (IaaS VMs): agency patches OS, configures firewall, data, IAM
  Email (SaaS): provider runs app; agency manages users, MFA, sharing settings
  File storage (PaaS object storage): provider runs service; agency sets access
Ongoing controls
  - MFA for all cloud admins; remove 14 unused access keys
  - CSPM tool: daily scan, alerts for public storage or open ports
  - Encryption at rest with customer-managed keys for passport scans
  - Logging of all data access to a separate security account
  - AI policy: no passport or customer data into public AI tools
  - Review provider SOC 2 report yearly
```

### 向总经理说明职责划分

安全官绘制了一张简明的表格：服务商负责的行（机房建筑、硬件设备、平台软件）与旅行社负责的行（数据、用户、安全配置）。公开暴露的存储桶清晰地落在旅行社负责的行内。总经理由此明白，迁往云端只是转移了硬件运维工作，并未转移保护客户数据的义务。

### 防止问题复发

CSPM 工具在启用第一周又发现了两处高风险配置：一个带有公网 IP 地址的数据库，以及某个区域关闭了日志记录。这两项问题均在一天内得到修复。

## 常见误区

- **认为云服务商负责所有安全。**数据、访问控制和配置安全始终归客户负责。
- **混淆不同服务模型。**在 IaaS 中客户需要给操作系统打补丁，而在 PaaS 和 SaaS 中不需要。
- **在存储和数据库上保留默认或公开访问设置。**
- **将访问密钥硬编码保存在代码中。**
- **选择服务商时忽视合同条款与退出计划。**

## 考试重点

- 熟记 NIST 定义的云计算基本特征。
- 区分 IaaS、PaaS、SaaS 以及各类云部署模型。
- 将责任共担模型应用到具体场景中。
- 识别常见云风险及对应的控制措施。

## 总结

- 云计算具备按需自助、泛在网络接入、资源池化、快速弹性和可计量服务特征。
- IaaS、PaaS 和 SaaS 依次将更多管理职责交由服务商承担。
- 公有云、私有云、社区云和混合云是 NIST 定义的部署模型。
- 客户始终对自身的数据、身份和配置负有责任。
- 错误配置和薄弱的 IAM 是首要云风险，CSPM、MFA、加密和日志记录可有效降低这些风险。
