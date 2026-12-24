---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: zh-hans
title: "AWS 责任共担模式：云本身的安全与云中的安全"
summary: "AWS 负责保护什么、客户负责保护什么、责任边界如何在 Amazon EC2、Amazon RDS、AWS Lambda 与 Amazon S3 之间移动，以及哪些控制属于共担控制。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 金融科技安全审计启动
外部审计师向一家金融科技初创公司提出三个尖锐问题：*谁负责给 Amazon EC2 Web 服务器上的 Linux 操作系统打补丁？谁负责给 Amazon RDS 上的 PostgreSQL 引擎打补丁？谁控制客户对账单所在的 Amazon S3 存储桶是否公开？* 回答“AWS 负责安全”会立刻失分；每个答案都直接源自 **AWS Shared Responsibility Model（责任共担模式）**。
:::

## 云本身的安全（AWS）与云中的安全（客户）

AWS 将云安全清晰地划分为两半：
- **AWS 负责云本身的安全（Security OF the Cloud）**：物理数据中心门禁与环境控制、服务器/磁盘/路由器硬件、全球基础设施（Regions、AZs、Edge locations）、虚拟化 hypervisor 以及托管服务软件层。
- **客户负责云中的安全（Security IN the Cloud）**：客户数据分类与加密选择、**IAM** 用户/角色/MFA、网络防火墙规则（Security Groups 和 Network ACLs）、EC2 客户机操作系统、应用代码以及公开访问设置。

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "云本身的安全与云中的安全如何随 AWS 服务变化",
  "caption": "从 Amazon EC2 到 RDS、Lambda 再到 S3，AWS 承担的底层栈越来越多，但客户数据、IAM 访问控制和加密选择始终由客户负责。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "ec2", "role": "基础设施（IaaS）", "label": "Amazon EC2" },
    { "id": "rds", "role": "托管数据库", "label": "Amazon RDS" },
    { "id": "lam", "role": "无服务器", "label": "AWS Lambda" },
    { "id": "s3", "role": "抽象存储", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS 接管 OS 与 DB 引擎" },
    { "from": "rds", "to": "lam", "label": "AWS 接管运行时与扩缩" },
    { "from": "lam", "to": "s3", "label": "AWS 接管存储层" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2：客户负责客户机 OS 补丁与 Security Groups 配置",
      "note": "AWS 保护物理数据中心、宿主机硬件和 hypervisor。客户负责更新 Linux/Windows 客户机操作系统、配置 Security Groups、管理 IAM 并加密数据。",
      "activeNodes": ["ec2"],
      "states": { "ec2": "客户机 OS = 客户" },
      "badge": "灵活性最高，客户承担的运维份额也最大"
    },
    {
      "label": "2. Amazon RDS：AWS 在您选定的窗口内更新宿主机 OS 和 DB 引擎",
      "note": "AWS 负责引擎更新和已启用的自动备份。客户需要检查维护窗口与备份保留期，测试恢复，并管理数据库用户、Security Groups、加密设置和数据。",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "DB 引擎 = AWS" },
      "badge": "数据库防火墙规则、加密与用户仍由客户负责"
    },
    {
      "label": "3. AWS Lambda：AWS 维护平台与托管运行时",
      "note": "AWS 运营底层主机。该函数使用 Auto 模式的托管运行时；若为容器函数，负责人需基于更新镜像重新构建并部署。代码、依赖、IAM 与数据仍归客户负责。",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "代码与 IAM = 客户" },
      "badge": "无需给服务器打补丁，但代码和 IAM 权限依然属于您"
    },
    {
      "label": "4. Amazon S3：客户负责 Bucket Policies、Block Public Access 与数据",
      "note": "AWS 运行存储基础设施并对新对象执行默认静态加密。客户负责核查 S3 Block Public Access 和 bucket policies、选择所需 AWS KMS 密钥并分类数据。",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "数据与访问 = 始终归客户" },
      "badge": "数据、访问控制（IAM）和加密选择永远不会转移给 AWS"
    }
  ]
}
```

## 继承控制、共担控制与客户专属控制

| 控制类别 | 含义 | AWS 考试典型示例 |
|---|---|---|
| **继承控制（Inherited controls）** | 客户 100% 从 AWS 继承的控制项（通过 **AWS Artifact** 报告证明） | 物理数据中心门禁工牌、安保人员、空调系统、物理介质销毁 |
| **共担控制（Shared controls）** | AWS 与客户各自在其负责层面上执行的控制项 | **补丁管理**（AWS 修补宿主机；您修补 EC2 客户机 OS）、**配置管理**、**安全意识与培训** |
| **客户专属控制（Customer-specific controls）** | 完全由客户在自身应用和账号内负责的控制项 | 数据分类、S3 Block Public Access、IAM 策略、应用代码安全 |

验证账号级 S3 阻止公开访问设置以作为审计证据：

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict 先预测再查看：工程师部署了一台运行 Ubuntu 的 **Amazon EC2** 实例和一个运行 PostgreSQL 的 **Amazon RDS** 实例。谁负责为 EC2 安装 Linux 安全补丁？谁负责为 RDS 安装 PostgreSQL 引擎补丁？
**1. 客户**负责修补 **Amazon EC2** 上的 Ubuntu 客户机操作系统（云*中*的安全）。**2. AWS** 负责在客户选定的维护窗口内为 **Amazon RDS** 安装 PostgreSQL 引擎补丁（云*本身*的安全）。
:::

:::warning 责任共担模式常见考试陷阱
- **认为 AWS 会修补 EC2 客户机操作系统**：在 EC2 上 AWS 的职责止于 hypervisor；客户机 OS 补丁始终归客户负责。
- **把 S3 公开访问风险推给 AWS**：bucket policy 和 Block Public Access 完全属于客户配置。
- **遗忘三大共担控制**：**补丁管理**、**配置管理**以及**安全意识与培训**始终横跨 AWS 与客户双方。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.1）检查点
- 牢记精准表述：**AWS = 云本身的安全（Security OF the Cloud）**（物理设施、硬件、全球基础设施、hypervisor、托管服务层）；**客户 = 云中的安全（Security IN the Cloud）**（数据、IAM、客户机 OS、Security Groups/NACLs、加密选择）。
- 熟记**三大共担控制**：**补丁管理**、**配置管理**和**安全意识与培训**。
- 牢记在所有 AWS 服务中，**客户数据**、**IAM 访问控制**和**加密选择**始终由客户负责。
:::


## 将责任边界落实到四项具体服务

请结合工作负载与服务类型定位责任边界，服务名称本身并不能免除客户任务。

| 审计项 | AWS 责任 | 客户责任 | 有效验收证据 |
|---|---|---|---|
| Amazon EC2 | 物理设施、宿主机硬件、网络与虚拟化 | Linux/Windows 客户机补丁、应用包、Security Group、IAM 访问和数据 | 最新补丁清单、获批入站规则、工作负载角色和数据加密设置 |
| Amazon RDS | 底层基础设施、宿主机操作系统和托管数据库引擎维护 | 数据库用户与授权、数据、网络规则、加密选择及维护窗口设定 | 引擎版本和维护窗口、数据库主体审查、安全组范围和加密状态 |
| AWS Lambda | 底层服务器、操作系统和托管执行平台 | 函数代码、触发器配置、执行角色权限、应用数据和相关设置 | 触发器范围、角色策略、代码发布记录及输入输出测试 |
| Amazon S3 | 存储服务基础设施和持久性机制 | 数据分类、对象访问、bucket policy、Block Public Access 和加密配置 | bucket policy 与公开访问审查、加密状态及获批对象访问路径 |

这张表是决策辅助，而非责任免除。对于 RDS，客户仍需管理数据库级用户和内容；维护窗口只是计划时间，不是忽略更新的许可。对于 Lambda，“无服务器”仅说明 AWS 负责底层服务器，并不意味着代码、过宽的执行角色权限或输出数据变成 AWS 的责任。对于 S3，底层持久性不决定对象是否应公开，数据分类和访问权限仍由客户决策。

在金融科技审计前，请按资源和负责人列出每项控制。只读检查命令的范围也有局限：`get-public-access-block` 仅返回账号级配置，不代表每个存储桶策略或访问点都已安全。记录账号、Region、资源 ID、观察时间和复核人后，才能完整区分运营失误与责任归属缺失。AWS 的物理和虚拟化控制由 AWS Artifact 证明，客户侧证据则必须来自客户自身账号与流程。

### 在不超过证据范围的前提下审查变更

在下一个季度控制审查中，服务负责人导出获批资源清单并每类服务抽取一个样本。基础设施团队签核 EC2 客户机补丁记录并确认入站规则收紧；数据库负责人记录 RDS 引擎版本、维护窗口、用户审查与加密设置；应用负责人确认 Lambda 版本、触发器与执行角色权限；数据负责人核查 S3 bucket policy 和 Block Public Access。发现缺口时，先定位对应层级的负责人，再用同一范围和时段的证据闭环。
