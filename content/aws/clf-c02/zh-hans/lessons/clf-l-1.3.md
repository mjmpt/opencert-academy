---
id: clf-l-1.3
exam: clf-c02
lang: zh-hans
title: "规划迁移：AWS CAF 与迁移策略"
summary: "迁移至 AWS 的优势、AWS CAF 的六个视角、七种常见迁移策略，以及用于迁移服务器、数据库和大规模数据集的服务。"
---

## 场景

一家医院集团在一个老旧数据中心中运行着 220 台服务器，该数据中心的合同将在 18 个月后到期。部分应用是按年付费的供应商软件包，部分是运行在 Linux 上的自研 Java 应用。一个 VMware 集群运行着约 60 台小型虚拟机。还有少数系统已经多年无人登录。CIO 要求制定一份涵盖人员、预算和风险而不仅仅是服务器的迁移计划，并希望在下月指导委员会开会前，将每个应用清晰地归入对应类别。

## 核心知识

### 为何要迁移

考试不仅考查迁移的操作机制，还要求您理解迁移至 AWS 的业务价值。AWS 列出的云采用优势包括降低业务风险、改善环境、社会与治理（ESG）表现、增加收入以及提高运营效率。在医院集团的案例中，数据中心合同到期只是触发因素，而真正的商业理由是更快交付新的患者服务、减少宕机时间以及减少员工花在硬件上的工时。

### AWS Cloud Adoption Framework (AWS CAF)

**AWS CAF** 将 AWS 针对云转型的指导整理为**六个视角**。每个视角汇总了一组能力，并对应特定的利益相关方。如果迁移计划只关注技术层面，往往会在预算、技能或治理上受阻。

| 视角 | 利益相关方 | 示例关注点 |
|---|---|---|
| **业务** | CEO、CFO、业务负责人 | 云支出与业务成果挂钩 |
| **人员** | HR、团队负责人、员工 | 培训、新岗位、文化与变更管理 |
| **治理** | CIO、项目群经理、风险官 | 项目组合、预算、收益跟踪、风险与合规 |
| **平台** | 架构师、工程师 | 着陆区、网络、环境、架构模式 |
| **安全** | CISO、安全团队 | 身份管理、威胁检测、数据保护、事件响应 |
| **运营** | 运维与支持团队 | 监控、事件处理、补丁管理、容量管理 |

业务、人员和治理属于业务能力视角。平台、安全和运营属于技术能力视角。CAF 还描述了转型领域（技术、流程、组织和产品）以及四个阶段：构想（envision）、对齐（align）、启动（launch）和规模化（scale）。

### 七种迁移策略

AWS Prescriptive Guidance 列出了七种常见迁移策略，通常称为 7R。您需要在评估每个应用的价值、成本和风险后为其选择一种策略。

| 策略 | 具体做法 | 典型工作量 |
|---|---|---|
| **Rehost**（直接迁移） | 将服务器按原样迁移到 Amazon EC2 | 低；路径最快 |
| **Relocate**（重定位） | 将整个 VMware 环境迁移到 VMware Cloud on AWS，无需修改虚拟机 | 低 |
| **Replatform**（变更平台） | 进行小幅调整以使用托管服务，例如将数据库迁至 Amazon RDS | 中 |
| **Refactor**（重构） | 重新设计应用以采用无服务器或容器等云原生特性 | 高；长期收益最大 |
| **Repurchase**（重新采购） | 用 SaaS 产品替换原有应用 | 中；涉及许可证与数据迁移 |
| **Retain**（保留） | 暂时留在原地，通常因为存在依赖或近期刚投入资金 | 当前无 |
| **Retire**（退役） | 直接下线，因为已无人使用 | 最低；立即节省成本 |

### 用于迁移工作负载与数据的服务

- **AWS Transform MGN**（原名 AWS Application Migration Service）对源服务器执行持续块级复制至 AWS。您可以先启动测试实例进行验证，再执行切换。它是 Rehost 的主力服务。较早的学习资料仍使用其原名称。
- **AWS Database Migration Service (AWS DMS)** 可在极短停机时间内迁移数据库，支持同构或异构数据库引擎。迁移期间源数据库保持在线。
- **AWS DataSync** 通过网络将本地存储中的文件数据复制到 Amazon S3 和 Amazon EFS 等 AWS 存储服务。

## 实践运作方式

迁移负责人完成资产发现后，将 220 台服务器整理到组合清单中。

```text
Application portfolio (220 servers)

Bucket       Count  Examples                          Tool
Retire         18   Old reporting servers, no logins   none, archive data first
Retain          6   Lab system tied to local devices   stays, revisit in year 2
Relocate       60   VMware cluster (small VMs)         VMware Cloud on AWS
Rehost         92   In-house Java apps on Linux        AWS Transform MGN
Replatform     24   Self-managed PostgreSQL servers    Amazon RDS, AWS DMS
Repurchase     12   Old email and HR packages          SaaS products
Refactor        8   Appointment booking API            serverless redesign, phase 2

Wave plan
  Wave 1: retire (frees licenses and rack space)
  Wave 2: rehost and relocate (meets the contract deadline)
  Wave 3: replatform and repurchase
  Wave 4: refactor after the datacenter exit
```

### Rehost 服务器的切换流程

针对每台 Java 服务器，团队安装复制代理。AWS Transform MGN 将磁盘持续复制到目标账户的暂存区。团队启动测试实例验证应用，并在变更窗口内安排切换。切换时，复制追平最新数据，团队启动最终实例、更新 DNS，并将源服务器关机但保留一段时间以备回滚。

### 落实人员与治理层面

借助“人员”视角，HR 和团队负责人在第 2 波之前为运维人员安排培训。“治理”视角为每一波迁移设定预算和可跟踪收益，例如补丁管理节省的工时。“安全”视角在第一台服务器迁移之前就定义了账户结构和日志策略。这正是 CIO 所说的“不仅仅是服务器”。

## 常见误区

- **默认对所有系统都采用 Rehost。** Rehost 速度很快，但部分应用更适合退役或替换，那样能节省更多成本。
- **混淆 Relocate 与 Rehost。** Relocate 将整个 VMware 环境迁往 VMware Cloud on AWS，无需触动虚拟机。Rehost 是将单台服务器迁移至 EC2。
- **只规划技术视角。** 缺少培训和预算归属与技术故障一样，经常导致迁移停滞。
- **弄混各类迁移服务。** 服务器复制使用 AWS Transform MGN。数据库迁移使用 AWS DMS。通过网络传输文件数据使用 AWS DataSync。
- **忽略 Retain。** 将某个应用暂时留在本地是一种合理且需要记录在案的决策。

## 考试重点

- 说出 AWS CAF 的六个视角，并区分业务视角与技术视角。
- 将简短描述匹配到七种迁移策略之一。
- 识别 AWS 列出的云采用优势，例如降低业务风险和提高运营效率。
- 为迁移服务器、数据库或文件数据选择正确的服务。
- 明确“人员”视角涵盖培训、角色与变更管理。

## 总结

- AWS CAF 将云采用指导分为六个视角：业务、人员、治理、平台、安全和运营。
- 七种迁移策略为 Rehost、Relocate、Replatform、Refactor、Repurchase、Retain 和 Retire。
- 需结合价值、工作量和风险为每个应用单独选择策略。
- AWS Transform MGN 通过持续块级复制实现服务器 Rehost；AWS DMS 以极低停机时间迁移数据库。
- 完整的迁移计划不仅包含服务器，还涵盖人员、预算与治理。
