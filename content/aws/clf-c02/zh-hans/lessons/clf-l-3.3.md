---
id: clf-l-3.3
exam: clf-c02
lang: zh-hans
title: "AWS 上的计算服务：EC2、容器、Lambda、Auto Scaling 与负载均衡器"
summary: "EC2 实例系列、何时使用容器或无服务器、Auto Scaling 与 Elastic Load Balancing 如何协同工作，以及更简化的平台选项。"
---

## 场景

一家媒体公司在老旧服务器上运行着三类工作负载。Web 前端每天午间流量增至平时的三倍，夜间则几乎归零。夜间视频转码任务每天需要高性能 CPU 运行约两小时。一段小型代码负责缩放编辑上传的每张图片，每天运行几百次。这批服务器即将到期更换，架构师收到一张工单：“为每类工作负载选择合适的 AWS 计算选项，并确保 Web 前端在单台服务器故障时无需呼叫值班人员即可继续运行。”

## 核心知识

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** 提供称为**实例（instances）**的虚拟服务器。您选择包含操作系统的 **Amazon Machine Image (AMI)**、决定 CPU 和内存的**实例类型**、存储、网络以及安全组。您负责管理操作系统及其上的全部软件。EC2 适用于需要完全控制权、特定操作系统或依赖传统服务器环境的软件。

### 实例系列

实例类型按擅长方向划分为多个系列。

| 系列 | 优势 | 典型工作负载 |
|---|---|---|
| **通用型（General purpose）** | CPU、内存和网络均衡 | Web 服务器、小型数据库、开发环境 |
| **计算优化型（Compute optimized）** | 高性能 CPU | 批处理、视频编码、游戏服务器、科学建模 |
| **内存优化型（Memory optimized）** | 大容量内存，适合驻留内存的数据集 | 内存数据库、实时大数据分析 |
| **存储优化型（Storage optimized）** | 高速本地磁盘 I/O | 数据仓库、日志处理、大型事务数据库 |
| **加速计算型（Accelerated computing）** | GPU 或其他硬件加速器 | 机器学习、图形渲染、视频处理 |

视频转码任务适合计算优化型实例，Web 前端适合通用型实例。

### 容器

容器将应用程序及其依赖库打包在一起，使其在任何环境中运行一致。AWS 提供：

- **Amazon Elastic Container Service (Amazon ECS)**：AWS 自研的容器编排服务。
- **Amazon Elastic Kubernetes Service (Amazon EKS)**：托管 Kubernetes 服务，适合已采用 Kubernetes 或希望使用其生态的团队。
- **AWS Fargate**：面向 ECS 和 EKS 的无服务器容器计算引擎。您只需为每个任务定义 CPU 和内存，无需管理底层 EC2 实例。
- **Amazon Elastic Container Registry (Amazon ECR)**：用于存储容器镜像。

使用 ECS 或 EKS 时，您既可以在自行管理的 EC2 实例上运行容器，也可以在由 AWS 管理服务器的 Fargate 上运行。

### 无服务器计算：AWS Lambda

**AWS Lambda** 无需预置或管理服务器即可运行您的代码。当事件到达时（例如 S3 文件上传、API 调用或定时计划），函数会自动启动。Lambda 通过并行运行更多副本实现扩展，您只需按请求次数和实际消耗的计算时间付费。按需 Lambda Event Functions 单次调用最长 30 分钟。Lambda Managed Instances 的异步调用和符合条件的 event source mapping 最长支持 90 分钟，Amazon MQ 和 Amazon DocumentDB 的映射不适用此延长限制。同步调用最长 30 分钟。图片缩放代码正是典型的 Lambda 场景：每天运行几百次，此处按需函数按请求量和执行时间计费。

### 计算选项对比

| 选项 | 您管理的内容 | 扩展方式 | 最适用于 |
|---|---|---|---|
| **EC2** | 操作系统、补丁、运行时、应用 | Auto Scaling 组 | 完全控制、长期运行的服务器 |
| **ECS 或 EKS on EC2** | 实例与容器 | 集群与服务扩展 | 需要控制底层主机的容器工作负载 |
| **Fargate** | 仅容器 | 按任务扩展 | 无需管理服务器的容器工作负载 |
| **Lambda** | 仅代码 | 按请求自动扩展 | 短时、事件驱动的任务 |

### Amazon EC2 Auto Scaling

**Auto Scaling 组**负责维持指定数量的健康实例运行。您可以设置最小值、最大值和所需容量。如果某个实例未通过健康检查，该组会自动替换它。**扩展策略**负责增减实例，例如将平均 CPU 利用率保持在 50% 左右。**启动模板（launch template）**告诉该组使用哪个 AMI、实例类型和安全组。

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** 将入站流量分发到多个 Availability Zones 中的健康目标上。

| 负载均衡器 | 层级 | 用途 |
|---|---|---|
| **Application Load Balancer** | HTTP 和 HTTPS（第 7 层） | Web 应用；按路径或主机名路由 |
| **Network Load Balancer** | TCP 和 UDP（第 4 层） | 超高性能、静态 IP、非 HTTP 协议 |
| **Gateway Load Balancer** | 面向网络设备的流量 | 第三方防火墙和流量检测设备 |

Auto Scaling 与 ELB 成对协作：Auto Scaling 组负责增加和替换实例，负载均衡器则仅向健康实例发送流量。

### 更简化的平台选项

- **AWS Elastic Beanstalk**：您只需上传应用代码，它会自动预置并管理实例、负载均衡器和 Auto Scaling。您仍可查看和调整底层资源。
- **Amazon Lightsail**：按月固定套餐计费的简易虚拟服务器，适合小型网站和简单应用。
- **AWS Batch**：以任意规模运行批处理计算作业，并为您自动管理底层计算资源。

## 实践运作方式

架构师制定了如下计算方案。

```text
Workload            Choice                                Why
Web front end       EC2 general purpose in an Auto        Lunchtime peak, must survive
                    Scaling group, min 2, max 10,          an instance or AZ failure
                    behind an Application Load Balancer
Video transcoding   EC2 compute optimized, started by     Two hours of heavy CPU a night
                    schedule, terminated after the job
Image resize        AWS Lambda triggered by S3 upload     Short, event driven, idle most of the day
```

### 构建 Web 层

1. 使用 Web AMI、通用型实例类型和 Web 安全组创建启动模板。
2. 跨两个 Availability Zones 创建 Auto Scaling 组，最小值设为 2，所需容量设为 2，最大值设为 10。
3. 添加目标跟踪策略：将平均 CPU 保持在 50%。
4. 在公有子网中创建 Application Load Balancer，并关联该组的目标组。

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

午间 CPU 升高时，策略自动增加实例，新实例通过健康检查后负载均衡器即开始分发流量。夜间该组自动缩容回两台。如果单台实例故障，该组会自动替换，无需惊动值班人员。

### 图片处理函数

Lambda 函数通过 S3 事件通知与上传存储桶相连。每次上传都会触发一次函数执行。没有需要打补丁的服务器，月度费用仅为几百次短暂调用的成本。

## 常见误区

- **在常年运行的 EC2 实例上执行短时、事件驱动的代码。** AWS 管理 Lambda 服务器。启用 Provisioned Concurrency 会产生单独的费用。
- **在单次调用中执行两小时的视频转码。** 应改用 EC2、Fargate、AWS Batch 或拆分任务。
- **混淆 Auto Scaling 与负载均衡。** Auto Scaling 调整实例数量。ELB 在实例之间分发流量。
- **以为 Fargate 是独立的容器编排器。** Fargate 是供 ECS 和 EKS 使用的无服务器计算引擎。
- **把所有实例放在同一个 Availability Zone 中。** 应将 Auto Scaling 组分布在至少两个 AZ 中以实现高可用。

## 考试重点

- 将工作负载匹配到正确的 EC2 实例系列。
- 根据需求在 EC2、ECS/EKS 容器、Fargate 与 Lambda 之间做出选择。
- 解释 Auto Scaling 组如何提供弹性并替换故障实例。
- 说明 Elastic Load Balancing 的作用，以及何时选择 Application Load Balancer 或 Network Load Balancer。
- 识别 Elastic Beanstalk 和 Lightsail 是更简化的应用运行方式。

## 总结

- EC2 提供虚拟服务器，分为通用型、计算优化型、内存优化型、存储优化型和加速计算型系列。
- ECS 和 EKS 运行容器；Fargate 无需管理服务器即可运行容器。
- Lambda 运行事件驱动代码。检查所用调用类型的最长运行时间。
- Auto Scaling 调节并自愈实例数量；ELB 将流量分发给健康目标。
- 当不需要底层完全控制时，Elastic Beanstalk 和 Lightsail 可简化应用部署与运维。
