---
id: clf-l-2.1
exam: clf-c02
lang: zh-hans
title: "AWS 责任共担模型：云本身的安全与云中的安全"
summary: "AWS 负责保护哪些内容、客户负责保护哪些内容、责任边界如何在 Amazon EC2、Amazon RDS、AWS Lambda 与 Amazon S3 之间移动，以及哪些控制措施属于共担控制。"
---

## 场景

在一次启动会议上，审查一家金融科技初创公司的审计员提出了三个问题：谁负责为您的 EC2 Web 服务器安装操作系统补丁？谁负责为 Amazon RDS 实例底层的数据库引擎打补丁？谁决定存放客户对账单的 S3 存储桶是否公开？初创公司的安全负责人有一周时间提交书面答复，而且审计员明确表示，“AWS 负责安全”不能算作答案。安全负责人必须针对公司使用的每项服务，清晰划定 AWS 与初创公司之间的责任边界。

## 核心知识

### 同一模型的两个方面

AWS 将安全与合规划分为两部分：

- **AWS 负责云本身的安全（Security of the Cloud）。** 这涵盖运行所有 AWS 服务的基础设施：数据中心设施、物理主机、网络、虚拟化层，以及运行各项服务托管部分的软件。
- **客户负责云中的安全（Security in the Cloud）。** 这涵盖您放入 AWS 的内容以及您的配置方式：您的数据、身份与访问设置、您自行管理的操作系统、网络规则、应用代码以及加密选择。

该模型减轻了客户的工作量，因为 AWS 承担了物理层和基础设施层的工作，但并未免除客户的责任。即使运行在 AWS 硬件上，配置错误的存储桶依然是客户的问题。

### AWS 负责的范围

- **数据中心的物理安全**：门禁控制、保安、监控摄像头、环境控制。
- **硬件与基础设施**：服务器、存储设备、网络设备及其维护与报废处理。
- **全球基础设施**：Regions、Availability Zones 和边缘站点。
- **虚拟化层**：将不同客户的实例彼此隔离的虚拟化管理程序（hypervisor）。
- **托管服务软件**：例如 Amazon RDS 上的数据库引擎补丁或 AWS Lambda 上的运行时。

### 客户负责的范围

- **客户数据**：存储哪些数据、谁可以读取以及是否加密。
- **身份与访问管理**：用户、角色、策略、MFA。
- **由您管理的实例上的来宾操作系统**及软件，包括补丁管理。
- **网络与防火墙配置**：安全组、网络 ACL、路由。
- **客户端与服务器端加密选择**，以及网络流量保护。

### 责任边界随服务类型移动

AWS 托管的程度越高，其承担的技术栈部分就越多，但客户侧的责任永远不会降为零。

| 服务 | AWS 负责 | 客户负责 |
|---|---|---|
| **Amazon EC2**（基础设施即服务） | 物理主机、虚拟化管理程序、网络 | 来宾操作系统补丁、已安装软件、安全组、IAM、数据 |
| **Amazon RDS**（托管数据库） | 主机、操作系统、数据库引擎补丁、自动备份 | 数据库用户与权限、网络访问、加密设置、数据 |
| **AWS Lambda**（无服务器） | 服务器、操作系统、运行时补丁、扩缩容 | 函数代码、函数权限、函数处理的数据 |
| **Amazon S3**（对象存储） | 存储基础设施、持久性 | 存储桶策略、Block Public Access 设置、加密选择、数据 |

### 共担控制

某些控制措施在双方各自承担一部分。AWS 将其称为共担控制：

- **补丁管理**：AWS 为基础设施打补丁；您为来宾操作系统和应用程序打补丁。
- **配置管理**：AWS 配置其基础设施设备；您配置您的操作系统、数据库和应用程序。
- **意识与培训**：AWS 培训其员工；您培训您的员工。

此外还有**继承控制**，即客户完全从 AWS 继承的控制措施，例如物理与环境控制。客户无需自行测试数据中心门锁，而是依赖 AWS 合规报告来证明这些控制有效。

### 始终属于客户的责任

无论使用何种服务，有三件事始终属于客户：**数据**、谁拥有数据**访问权限**，以及在服务提供选项时决定是否**加密**。这是记忆该模型最简洁的方法。

## 实践运作方式

安全负责人将对审计员的答复整理成一张责任矩阵。

```text
Responsibility matrix: statements platform

Control                         EC2 web tier   RDS database   S3 statements
Physical datacenter security    AWS            AWS            AWS
Host hardware and hypervisor    AWS            AWS            AWS
Operating system patching       Startup        AWS            n/a
Database engine patching        n/a            AWS            n/a
Maintenance window choice       n/a            Startup        n/a
Network rules (security groups) Startup        Startup        n/a
Public access to data           Startup        Startup        Startup
Encryption at rest setting      Startup        Startup        Startup
IAM users, roles, MFA           Startup        Startup        Startup
Data classification             Startup        Startup        Startup
```

### 逐一回答三个问题

1. **EC2 操作系统补丁**：由初创公司负责。团队采用自动化补丁基线和每周变更窗口，并保留报告作为审计证据。
2. **RDS 引擎补丁**：由 AWS 在初创公司选定的维护窗口内应用。初创公司的职责是选择窗口并保持数据库引擎处于受支持的版本。
3. **S3 存储桶访问**：由初创公司负责。账户级别已开启 Block Public Access，且存储桶策略仅允许对账单应用角色读取。

### 检查 S3 设置

S3 控制台在账户和存储桶级别均显示 Block Public Access 状态。负责人通过 CLI 导出账户级设置存入证据目录：

```text
aws s3control get-public-access-block --account-id 111122223333
```

输出显示四项设置均为 true。开启这些设置是客户的决策，这一条命令便直观体现了责任共担模型。

### 使用 AWS 证据证明 AWS 侧控制

针对矩阵中属于 AWS 的部分，负责人从 AWS Artifact 下载相关 AWS 合规报告并附上。审计员认可这些报告用于证明从 AWS 继承的物理与基础设施控制。

## 常见误区

- **以为 AWS 会为 EC2 来宾操作系统打补丁。** 在 EC2 上，操作系统由您管理。AWS 仅修补物理主机和虚拟化管理程序。
- **以为采用托管服务就把数据责任转移给了 AWS。** 在每项服务中，数据、访问权限和加密选择都始终由客户负责。
- **把 S3 公共访问当作 AWS 的设置。** 存储桶策略和 Block Public Access 属于客户配置。
- **忽略共担控制。** 补丁管理、配置管理和培训都同时包含 AWS 部分和客户部分。
- **认为所有服务的职责划分完全相同。** 边界是动态的：EC2 留给您的工作多于 RDS，而 RDS 又多于 Lambda。

## 考试重点

- 将具体任务归属到 AWS 或客户，例如将物理安全归给 AWS，将安全组规则归给客户。
- 说明责任如何在 EC2、RDS、Lambda 和 S3 之间变化。
- 识别补丁管理和配置管理等共担控制。
- 掌握客户数据、IAM 与加密选择始终归客户负责。
- 准确使用“云本身的安全（security of the cloud）”与“云中的安全（security in the cloud）”两个表述。

## 总结

- AWS 负责云本身的安全：设施、硬件、网络、虚拟化管理程序以及托管服务软件。
- 客户负责云中的安全：数据、身份、配置、来宾操作系统与应用代码。
- 服务托管程度越高，AWS 承担的越多，但绝不接管客户的数据或访问决策。
- 补丁管理、配置管理和培训属于共担控制。
- AWS Artifact 中的 AWS 合规报告覆盖了客户从 AWS 继承的控制措施。
