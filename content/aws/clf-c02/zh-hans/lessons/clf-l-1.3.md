---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: zh-hans
title: "规划迁移：AWS CAF 与迁移策略"
summary: "迁往 AWS 的收益、AWS CAF 的六大视角、七种常见迁移策略以及用于迁移服务器、数据库和大规模数据的服务。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 18 个月数据中心退租计划
一家医院集团必须在 18 个月租期届满前搬空一座拥有 220 台服务器的老旧数据中心。现有资产包含 60 台 VMware 虚拟机、92 台自研 Linux Java 应用服务器、24 台自管 PostgreSQL 服务器、老旧邮件与 HR 套装软件、6 套直连本地诊所硬件的实验系统以及 18 台连续两年无人登录的遗忘服务器。要顺利完成退租，需要借助 **AWS Cloud Adoption Framework (AWS CAF)** 实现组织对齐，按 **7 R 策略** 为每个应用归类，并选用正确的 AWS 迁移服务。
:::

## AWS Cloud Adoption Framework (AWS CAF) 的六大视角

纯技术迁移计划往往会在预算、培训或风险审批环节受阻。**AWS CAF** 通过四大阶段（**Envision、Align、Launch、Scale**）和**六大视角**（三项**业务**能力和三项**技术**能力）来组织云转型：

| 分组 | CAF 视角 | 典型干系人 | 核心关注点 |
|---|---|---|---|
| **业务（Business）** | **Business** | CEO、CFO、产品负责人 | 确保云投资推动业务成果（收入、风险降低、ESG、运营效率） |
| **业务（Business）** | **People** | HR、团队负责人、员工 | 通过**培训**、技能提升、新角色、文化和组织变革管理连接技术与业务 |
| **业务（Business）** | **Governance** | CIO、项目经理、风险官员 | 云财务管理、组合优先级排序、收益追踪以及风险与合规控制 |
| **技术（Technical）** | **Platform** | 架构师、平台工程师 | 多账号 Landing Zone、网络、可复用架构模式、CI/CD 流水线 |
| **技术（Technical）** | **Security** | CISO、安全工程师 | 身份管理、威胁检测、基础设施与数据保护、事件响应 |
| **技术（Technical）** | **Operations** | 运维与 SRE 团队 | 监控、可观测性、事件管理、补丁更新与韧性 |

## 七种迁移策略（7 R）

完成资产盘点后，根据业务价值、截止期限与改造工作量，将每个应用归入以下七种策略之一：

| 策略 | 别称与含义 | 工作量 | 医院资产组合示例 |
|---|---|---|---|
| **Rehost** | *直接迁移（Lift and shift）*：将服务器原样迁至 EC2 | 低 / 快 | 租期结束前快速迁移 92 台自研 Linux Java 服务器 |
| **Relocate** | *Hypervisor 层直接迁移*：不改动虚拟机直接迁移 VMware 集群至受支持的目标 | 应用改动极低 | 确认目标可用后评估是否将 60 台小型 VMware 虚拟机完整迁移 |
| **Replatform** | *微调迁移（Lift, tinker, and shift）*：在不改核心代码的前提下改用托管服务 | 中 | 将 24 台自管 PostgreSQL 数据库迁至 **Amazon RDS** |
| **Refactor** | *重构（Re-architect）*：采用无服务器或容器重新设计为云原生架构 | 高 | 第 2 阶段重构核心预约接口 API |
| **Repurchase** | *替换采购（Drop and shop）*：用 SaaS 产品替代自研或旧软件 | 中 | 用 SaaS 替代老旧邮件和 HR 套装 |
| **Retain** | *保留（Revisit）*：因硬件绑定或合规原因暂留本地 | 暂不迁移 | 6 套与本地诊所设备直连的实验系统 |
| **Retire** | 经负责人批准后下线闲置系统 | 无需迁移 | 确认依赖和留存要求后下线 18 台闲置报表服务器 |

## 将 AWS 迁移服务与工作负载匹配

- **AWS Transform MGN**（原 *AWS Application Migration Service*）：对物理机、虚拟机或云端服务器进行**持续块级复制**，用于低停机时间、可快速演练切换的 **Rehost** 迁移。
- **AWS Database Migration Service (AWS DMS)**：迁移关系型或 NoSQL 数据库（同构或异构），并在最终切换前保持源库在线。
- **AWS DataSync**：在本地 NFS/SMB 存储与 **Amazon S3**、**Amazon EFS** 或 **Amazon FSx** 之间自动加速在线文件传输。

```text
医院 4 波次迁移顺序：
- 第 1 波（Retire）：                核实 18 台候选服务器的依赖、数据留存与负责人审批后下线
- 第 2 波（Rehost + Relocate）：     使用 AWS Transform MGN 迁移 92 台 Java 服务器；确认支持的目标后再处理 60 台 VMware VM
- 第 3 波（Replatform + Repurchase）：AWS DMS -> Amazon RDS 迁移 24 个 PostgreSQL 库 + SaaS 替换邮件/HR
- 第 4 波（Refactor + Retain）：     退租后现代化改造预约 API；保留 6 套硬件绑定实验系统
```

## 用可衡量证据规划可逆的首波切换

VMware 虚拟机数量表明这是一个 Relocate 候选对象，但迁移团队在将其排入正式日程前必须先确认目标平台。AWS 已停止通过 AWS 渠道销售新的 VMware Cloud on AWS 订阅及续约。对于现有受支持安排，请核查供应商条款、目标容量与网络连接；若 Relocate 路径不可用，则改为评估单台 Rehost 或其他合适策略。

首个迁移应用应当足够小以便总结经验，同时又足够有代表性以验证迁移流程。团队可先核实 92 台 Linux Java 服务器中的某个低风险内部报表服务不属于待下线清单。在变更窗口前记录请求量、错误率、响应时间、数据库延迟和最近一次成功备份作为基线，并准备检查服务健康、代表性读取、测试写入及下游集成的验证清单。

例如，变更委员会可以设定 30 分钟稳定运行、第 95 百分位延迟低于 500 毫秒、错误率增幅不超过 0.5 个百分点以及一笔测试交易成功作为验收门槛。若未达标，立即停止切入更多生产流量，留存日志与复制状态并按审批方案回滚。需要注意的是，一旦新旧两个系统同时接受写入，仅靠切回 DNS 可能导致数据分叉，因此必须事先明确如何暂停写入、对账或丢弃测试数据并确定权威副本。

切换完成后不要立即关停源服务器。保留一段观察期并完成一次恢复演练后，再安全释放旧容量。CAF 六大视角确保切换不只是复制服务器：Platform 验证着陆区和网络，Security 验证身份与加密，Operations 更新告警与手册，Business/Governance 确认目标、预算与风险，People 确保运维团队熟悉新流程。

:::predict 先预测再查看：一位迁移负责人计划将 60 台 VMware 集群直接迁往 **VMware Cloud on AWS** 而不修改客户机操作系统或应用，同时计划将一台自管 MySQL 服务器迁往 **Amazon RDS** 而不改动应用代码。请准确写出对应的两种 7 R 策略。
**1. Relocate**（在 hypervisor 层将整个 VMware 集群迁往 VMware Cloud on AWS）。**2. Replatform**（做有针对性的云端优化，例如将自管数据库迁至 Amazon RDS，而不重写核心应用代码）。
:::

:::warning 迁移策略常见陷阱
- **混淆 Rehost 与 Relocate**：**Rehost** 将单台服务器迁往 EC2（常借助 AWS Transform MGN）；**Relocate** 在基础设施/hypervisor 层迁移 VMware 或容器平台（如 VMware Cloud on AWS）。
- **遗忘 People 视角**：技能培训、新云角色以及组织变革管理归属于 **People** 视角（Business 分组）。
- **忽视 Retire 与 Retain**：关闭闲置服务器可立即省钱，而保留受硬件约束的系统同样是合理且有意的架构决策。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.3）检查点
- 区分**三项 CAF 业务视角**（**Business、People、Governance**）与**三项技术视角**（**Platform、Security、Operations**）。
- 将每个场景准确对应到全部 **7 R**：**Rehost**、**Relocate**、**Replatform**、**Refactor**、**Repurchase**、**Retain** 和 **Retire**。
- 匹配迁移工具：**AWS Transform MGN**（持续块级复制迁移服务器）、**AWS DMS**（最小停机迁移数据库）以及 **AWS DataSync**（向 S3/EFS/FSx 在线传输文件）。
:::
