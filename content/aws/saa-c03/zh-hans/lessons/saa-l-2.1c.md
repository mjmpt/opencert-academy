---
id: saa-l-2.1c
exam: saa-c03
lang: zh-hans
title: "AWS 上的容器：ECS、EKS、Fargate、ECR 与应用容器化迁移"
summary: "判断何时使用容器，使用 ECS 或 EKS 编排容器，并规划将现有应用程序迁移到容器中的方案。"
---

## 场景

一家银行在一对大型 EC2 实例上运行一个 Java 应用程序。每次发布都需要耗费一整个周末，实例有 70% 的时间处于闲置状态，而且曾因测试服务器与生产服务器存在差异，导致一次依赖项升级弄垮了生产环境。架构团队希望将应用程序打包为容器，并排运行多个服务，单独扩展每个服务，并避免管理服务器机群。部分开发人员已经熟悉 Kubernetes。

## 核心知识

### 为什么使用容器

容器将应用程序及其依赖库打包在一起，并在共享操作系统内核上作为隔离进程运行。容器可在几秒钟内启动，开销比虚拟机更小，在任何环境中都能保持一致运行，并允许您在一台主机上打包运行多个服务。它们天然适合微服务架构：小型、可独立部署的服务，每个服务都有自己的扩展和发布周期。容器镜像是不可变的。部署意味着用新镜像替换正在运行的容器，这支持了**不可变基础设施**。

### Amazon ECR

Amazon Elastic Container Registry 用于存储、扫描和管理容器镜像。它支持私有和公共存储库、镜像扫描（与 Inspector 集成）、用于过期旧镜像的生命周期策略、不可变标签以及跨区域和跨账户复制。ECS、EKS、Fargate 和 Lambda 容器镜像都可以从中拉取镜像。

### Amazon ECS

Amazon Elastic Container Service 是 AWS 原生的容器编排器。核心概念包括：

- **任务定义**：蓝图（镜像、CPU、内存、端口、环境变量、IAM 角色、日志记录）。
- **任务**：任务定义的运行实例。**服务**会保持所需数量的任务持续运行，替换故障任务，并与负载均衡器和 Application Auto Scaling 集成。
- **集群**：任务和服务的逻辑分组。
- **启动类型与容量**：**Fargate**（无服务器，无需管理实例）、**EC2**（由您管理容器实例，从而能够控制实例类型、GPU、Spot 和预留定价）以及用于本地服务器的 ECS Anywhere。
- **任务角色**赋予容器访问 AWS 的权限。**任务执行角色**允许 ECS 拉取镜像和写入日志。
- `awsvpc` 网络模式为每个任务提供各自的网络接口和安全组。

### Amazon EKS

Amazon Elastic Kubernetes Service 运行托管的 Kubernetes 控制平面。您可以在托管节点组 (EC2)、Fargate 或为您管理节点的 EKS Auto Mode 上将工作负载作为 Pod 运行。当您需要 Kubernetes API、现有清单和 Helm Chart、与其他云或本地集群的可移植性或 Kubernetes 生态系统时，请选择 EKS。EKS Distro 和 EKS Anywhere 可在 AWS 之外运行相同的发行版。IAM roles for service accounts 或 EKS Pod Identity 为各个 Pod 提供独立的 AWS 权限。

### ECS 与 EKS、Fargate 与 EC2 的对比

| 问题 | 选择 |
|---|---|
| 最简单的路径、仅限 AWS、小型团队 | ECS |
| 具备 Kubernetes 技能、多云或混合云可移植性 | EKS |
| 无需管理服务器、负载波动较大 | Fargate（配合 ECS 或 EKS） |
| 稳定高利用率、GPU、Spot 定价、特定实例类型 | EC2 容量 |
| 配置最少的简短单容器 Web 应用 | AWS App Runner |

### 将应用程序迁移到容器中

实用的迁移路径如下：

1. **评估**应用程序。它是无状态的吗？它在哪里存储会话数据、文件和配置？有状态部分必须移出容器：会话移至 ElastiCache 或 DynamoDB，文件移至 S3 或 EFS，配置移至 Parameter Store 或 Secrets Manager。
2. **容器化**：编写 Dockerfile、构建镜像并推送到 ECR。AWS App2Container 可以分析服务器上的 Java 和 .NET 应用程序，并生成容器镜像和部署构件。
3. **部署**到 Application Load Balancer 后端的 ECS 或 EKS 上，采用滚动部署或蓝绿部署（CodeDeploy 支持 ECS 上的蓝绿部署）。
4. **扩展**：使用服务自动扩展，依据 CPU、内存或每个目标的请求数进行扩展。
5. **可观测性**：使用 CloudWatch Container Insights 和 X-Ray。

有状态工作负载也是可行的：EFS 卷可以挂载到 ECS 和 EKS（包括 Fargate）以共享文件，EBS 卷也可以挂载到 ECS 任务和 EKS Pod。数据库通常仍保留在 RDS 等托管服务上。

### 微服务设计原则

每个服务拥有自己的数据，并公开 API 或事件。服务应尽可能保持**无状态**，这样任何副本都能处理任何请求，且替换成本很低。它们通过负载均衡器、队列或事件（见前几课）进行通信，并独立部署和扩展。需要时可使用服务网格或 AWS Cloud Map 进行服务发现，或在 ECS 内部使用 ECS Service Connect 进行简单的服务发现。

## 实践运作方式

将银行的应用程序容器化：

1. 编写将 JAR 包构建到精简运行时镜像中的 Dockerfile。构建并推送镜像：

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. 注册一个包含 1 个 vCPU 和 2 GB 内存的任务定义、一个允许读取单个密钥的任务角色，以及一个用于 CloudWatch Logs 的日志驱动程序。
3. 在 Fargate 上创建 ECS 服务，在三个可用区的私有子网中运行三个任务，置于配置了健康检查的 ALB 目标组后端。
4. 附加基于 ALB 每个目标请求数的目标跟踪扩展策略。
5. 将会话存储移至 ElastiCache，将上传的文件移至 S3，使任务保持无状态。
6. 使用 CodeDeploy 蓝绿部署，以便在发布出现问题时自动回滚。

希望使用 Kubernetes 的团队可以在配备 Fargate 配置文件的 EKS 上遵循相同的步骤，此时 Deployment 清单将替代任务定义。

## 常见误区

- **将状态存储在容器内部。** 当任务被替换时，状态会随之消失。
- **在一个巨型容器中运行多个进程。** 请按职责拆分，以便每个部分都能独立扩展和容错。
- **在没有 Kubernetes 技能的情况下选择 EKS。** 当不需要可移植性时，ECS 更简单。
- **混淆或遗漏角色。** 任务角色供应用程序使用，执行角色供 ECS 本身使用。
- **在公有子网中为任务分配公有 IP。** 请使用私有子网和 ALB。
- **以 root 身份运行容器并使用可变的 `latest` 标签。** 请固定版本并使用不可变标签。

## 考试重点

- 判断工作负载是否适合使用容器，以及在 ECS 与 EKS 之间做选择。
- 无需服务器管理时选择 Fargate；在稳定负载下需要精细控制或优化成本时选择 EC2。
- 解释如何迁移应用程序：外置状态、构建镜像到 ECR、部署在负载均衡器后端。
- 应用任务角色和私有网络以保障安全。
- 通过队列、事件和负载均衡器连接容器以实现松耦合。

## 总结

- 容器打包应用程序以实现一致、快速且高密度的部署，非常适合微服务。
- ECR 存储镜像。ECS 是 AWS 原生编排器。EKS 运行托管的 Kubernetes。
- Fargate 免除了节点管理。EC2 容量提供了更多控制和成本选项。
- 迁移意味着在容器化之前先将状态和配置外置。
- 任务角色和私有子网保护容器安全。
- 不可变镜像支持安全的上线和回滚。
