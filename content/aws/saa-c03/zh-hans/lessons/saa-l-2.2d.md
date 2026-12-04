---
id: saa-l-2.2d
exam: saa-c03
lang: zh-hans
title: "不可变基础设施、自动化、配额与可靠性监控"
summary: "利用代码与自动化保持基础设施一致性，管理服务配额，并使用监控与追踪技术及早发现故障（包括针对传统应用程序）。"
---

## 场景

一家软件公司的生产服务器集群出现了配置漂移：三台服务器运行着略微不同的库版本，因为工程师曾手动为其打补丁。上周一次失败的部署导致应用程序停机，回滚花费了两小时，且监控告警直到客户打来电话后才触发。在一次演练中，备用 Region 无法启动实例，因为该实例系列的账户配额仅为 5。您受命使该平台具备可重复性、可观测性，并能够在紧急情况下随时扩展。

## 核心知识

### 不可变基础设施

在**可变**基础设施中，您会就地修改服务器：打补丁、编辑配置、重启。久而久之，它们会发生配置漂移并变成独特的“雪花”服务器。在**不可变**基础设施中，您绝不修改正在运行的服务器。您会构建新镜像，使用新镜像启动新实例，然后删除旧实例。其优势包括：环境完全一致、易于回滚（保留之前的镜像）、无配置漂移以及经过测试的构建产物。在 AWS 上，这意味着通过 EC2 Image Builder 构建黄金 AMI、在 ECR 中管理容器镜像，以及使用由 Auto Scaling 组引用的启动模板。新版本可通过 ASG **实例刷新**、蓝绿部署（CodeDeploy、Elastic Beanstalk、ECS）或加权 DNS 与金丝雀发布来推出。回滚则意味着退回到早期的镜像。

### 基础设施即代码与自动化

**AWS CloudFormation** 使用 JSON 或 YAML 模板创建、更新和删除**堆栈**。它能处理依赖关系，支持通过变更集预览更新、失败时自动回滚，以及通过**漂移检测**发现手动更改。**StackSets** 可跨账户和跨 Region 部署堆栈。AWS CDK 则使用编程语言生成模板。其他自动化工具包括：AWS Systems Manager（Automation 运行手册、Patch Manager、State Manager、Session Manager）、AWS Config 修复以及 Auto Scaling 自愈。自动化构建和恢复基础设施能够确保一致性：主 Region 和灾备 Region 的环境源自同一模板，因此保持完全匹配。

### 服务配额与限流

每项 AWS 服务在每个账户和 Region 上都设有**配额**（原称限制），其中部分可调整，部分为固定值。例如：按实例系列组划分的 EC2 vCPU 配额、每个 Region 的 VPC 数量、Elastic IP 数量以及 Lambda 并发数。**Service Quotas** 允许您查看和申请提高配额，并为使用率设置 CloudWatch 告警。服务还会对 API 调用和请求进行**限流**，返回诸如 HTTP 429 或 `ThrottlingException` 等错误。可靠的设计会提前申请配额（尤其是在仅于灾难期间扩展的备用 Region 中），使用带指数退避和抖动的重试机制，并采用队列或缓存来平滑突发流量。AWS SDK 会自动进行带退避的重试。

### 监控与工作负载可见性

可靠性离不开度量与告警。

- **Amazon CloudWatch** 收集指标、日志和事件并触发**告警**。使用复合告警减少干扰，使用仪表板提供运维视图，使用 Logs Insights 进行日志查询，并使用指标筛选器将日志模式转换为指标。Synthetics **金丝雀**对终端节点运行脚本化检查，而 RUM 和 Application Signals 则提供真实用户和服务层面的视图。
- **AWS X-Ray** 跨服务追踪请求，显示服务地图、各分段延迟以及错误情况。它可以定位哪个下游调用变慢。此外也支持基于 OpenTelemetry 的追踪。
- **AWS CloudTrail** 记录 API 活动。**AWS Config** 跟踪配置变更。
- **AWS Health** 与 Health Dashboard 显示影响您资源的事件，例如计划内维护。Trusted Advisor 提供各项检查，包括服务配额和容错建议。
- **基于业务目标的指标**：选择与业务关注点相匹配的指标，例如订单成功率、p99 延迟、队列积压时间或错误预算消耗，而不仅仅是 CPU 利用率。

### 提升传统应用程序的可靠性

当您无法修改应用程序代码时，请使用 AWS 服务对其进行包装：

| 问题 | 选项 |
|---|---|
| 单台服务器无法扩展 | 设置容量为 1 的 Auto Scaling 组配合启动模板实现自愈，外加 EBS 快照 |
| 需要固定 IP | 带 Elastic IP 的 Network Load Balancer，或在故障转移时重新关联 Elastic IP |
| 需要共享文件 | EFS 或 FSx |
| 故障转移时数据库连接失败 | RDS Proxy |
| 未内置高可用性 | Elastic Disaster Recovery、EC2 自动恢复，或在跨 AZ 的 FSx 或 EC2 上部署 Windows Server 故障转移群集 |
| 硬编码的本地环境依赖 | VPN 或 Direct Connect、Storage Gateway、Route 53 Resolver |

EC2 **自动恢复**会在其他硬件上重启受损实例，并保留相同的实例 ID、IP 地址和挂载的 EBS 卷。它通过在系统状态检查上配置 CloudWatch 告警操作来实现。

## 实践运作方式

使平台具备可重复性与可观测性：

1. 在存储于 Git 中的 CloudFormation 模板内定义 VPC、ASG、ALB 和告警。在流水线中通过变更集审查更改。
2. 每周使用 EC2 Image Builder 构建一个黄金 AMI。更新启动模板版本，然后启动最小健康百分比为 90 的 ASG 实例刷新。
3. 对应用程序采用 CodeDeploy 蓝绿部署。如果新环境未通过健康检查，流量将完全不会切换。
4. 开启漂移检测，并配置一条 Config 规则来标记在 ASG 之外启动的实例。
5. 在备用 Region 中，为您所需的 vCPU 系列申请提高配额，并在使用率达到 80% 时添加 Service Quotas 告警。
6. 为业务指标（结账成功率）和 ALB 5xx 添加 CloudWatch 告警，并在 API 层启用 X-Ray 追踪。

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

最后一条命令用于提高 Running On-Demand Standard instances 配额（可在控制台中或使用 `list-service-quotas` 查看代码）。

## 常见误区

- **手动为服务器打补丁。** 这会导致配置漂移。请制作镜像并替换服务器。
- **忘记灾备 Region 的配额。** 无法启动实例的恢复形同没有恢复。
- **仅针对基础设施设置告警。** 客户感知到的是错误和延迟。请同时为这些指标设置告警。
- **不带退避策略的重试。** 这会放大故障影响。请使用指数退避和抖动。
- **不使用变更集直接部署模板。** 更新可能会替换数据库。请先预览更改。
- **微服务中缺少追踪。** 没有追踪，定位缓慢的依赖项将耗费数小时。

## 考试重点

- 优先选择不可变部署（新 AMI 或镜像、蓝绿部署），而非就地变更。
- 使用 CloudFormation、Systems Manager 和 Config 保持基础设施一致性。
- 为备用环境规划配额和限流处理机制。
- 选择 CloudWatch、X-Ray、CloudTrail 和 Health 提高可见性，并根据业务需求定义指标。
- 使用容量为 1 的 Auto Scaling 组、自动恢复、EFS、NLB 和 RDS Proxy 改善传统应用程序。

## 总结

- 不可变基础设施通过替换而非修改服务器，提供可重复性与快速回滚能力。
- CloudFormation 和 Systems Manager 可自动化实现资源创建、打补丁与漂移检测。
- 必须提前规划配额与限流，特别是针对灾备恢复 Region。
- CloudWatch 告警、X-Ray 追踪与 AWS Health 可提供早期预警。
- 根据业务目标定义可靠性指标。
- 传统应用程序无需修改代码即可通过外围包装服务获得可靠性提升。
