---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: zh-hans
title: "AWS 计算服务：EC2、容器、Lambda、Auto Scaling 与负载均衡器"
summary: "EC2 实例系列、何时选用容器或无服务器、Auto Scaling 与 Elastic Load Balancing 如何协同工作，以及更简化的平台选项。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 媒体平台计算现代化
一家媒体公司正在淘汰承载三类截然不同工作负载的老旧服务器：每天午间流量增至三倍、夜间几乎归零的 Web 前端；每晚耗时 2 小时、CPU 密集的视频转码批处理；以及每天被触发数百次的编辑图片缩放脚本。将每类负载准确匹配到合适的 **Amazon EC2** 实例系列、**Auto Scaling + Elastic Load Balancing**、**容器/Fargate** 或 **AWS Lambda**，即可消除深夜运维告警和空闲算力支出。
:::

## Elastic Load Balancing、EC2 Auto Scaling 与 Lambda 如何协同

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "将 Application Load Balancer 与 EC2 Auto Scaling 和事件驱动 AWS Lambda 结合",
  "caption": "说明性媒体站点。Application Load Balancer 检查 Web 目标，Auto Scaling group 维持容量，S3 上传触发 Lambda Event Function。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "alb", "role": "第 7 层 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "最小 2 / 最大 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "事件触发器", "label": "S3 上传存储桶" },
    { "id": "lam", "role": "按需 Event Function", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "已注册目标" },
    { "from": "asg", "to": "s3", "label": "编辑上传图片" },
    { "from": "s3", "to": "lam", "label": "事件调用" }
  ],
  "steps": [
    {
      "label": "1. 将 HTTP 流量分发给健康目标（Elastic Load Balancing）",
      "note": "Application Load Balancer 可按主机或路径路由 HTTP 请求。正常情况下仅转发至健康目标；若启用可用区内的全部目标都失败健康检查，负载均衡器可能会 fail open 继续转发。",
      "activeNodes": ["alb"],
      "states": { "alb": "健康检查已启用" },
      "badge": "ELB 分发流量；Auto Scaling 增减实例数"
    },
    {
      "label": "2. 午间扩容并自动修复故障（EC2 Auto Scaling）",
      "note": "该组跨两个 Availability Zones 从模板启动实例。本例中最小为 2、最大为 10，并单独配置了 50% 的 CPU 目标策略。组健康检查可触发替换异常实例。",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 台实例" },
      "badge": "务必确认替换实例恢复健康"
    },
    {
      "label": "3. S3 上传后缩放图片（AWS Lambda）",
      "note": "上传通知触发按需 Lambda Event Function，最大超时时间为 30 分钟。本设计按请求和计算时长计费，图片处理所需时间远低于上限。",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "按请求与毫秒计费" },
      "badge": "两小时转码作为独立批处理作业运行"
    }
  ]
}
```

## 选择合适的 EC2 实例系列

| EC2 实例系列 | 硬件优势 | 典型 CLF-C02 工作负载 |
|---|---|---|
| **General purpose（通用型）** | CPU、内存与网络均衡 | Web 服务器、小型数据库、开发/测试 |
| **Compute optimized（计算优化型）** | 高性能 CPU | 批处理、**视频转码**、游戏服务器、科学建模 |
| **Memory optimized（内存优化型）** | 超高内存 CPU 比 | 内存数据库、实时大数据分析 |
| **Storage optimized（存储优化型）** | 本地 NVMe/SSD 高顺序读写 IOPS | 数据仓库、日志处理、重型本地事务数据库 |
| **Accelerated computing（加速计算型）** | 硬件 **GPU** / 专用加速器 | 机器学习训练与推理、3D 图形渲染 |

## 容器、无服务器与托管平台选项

| 服务 | 作用 | 谁管理底层服务器？ |
|---|---|---|
| **Amazon ECS** | AWS 原生容器编排器 | 客户（在 EC2 上）或 AWS（在 **Fargate** 上） |
| **Amazon EKS** | 托管 **Kubernetes** 控制平面 | 客户（在 EC2 上）或 AWS（在 **Fargate** 上） |
| **AWS Fargate** | 面向 ECS 和 EKS 容器的**无服务器计算引擎**（不是独立编排器） | **AWS**（仅需定义任务 CPU/内存） |
| **Amazon ECR** | 托管私有容器镜像仓库 | **AWS** |
| **AWS Lambda** | 无服务器事件驱动函数。按需 Event Functions 单次最长运行 30 分钟。 | AWS 管理按需计算基础设施 |
| **AWS Elastic Beanstalk** | 托管 PaaS：上传代码后自动配置 EC2、ELB 与 Auto Scaling，同时保留底层资源可见性 | AWS 自动编排；底层资源仍可查看 |
| **Amazon Lightsail** | 月费固定的简洁虚拟服务器套餐 | 简单网站与小型应用 |
| **AWS Batch** | 大规模动态托管批处理调度 | AWS 按批处理作业动态配置与扩缩计算 |

## 分别检查 Web 容量与目标健康状态

媒体团队的沙箱中已经存在名为 `web-asg` 的 Auto Scaling group。请使用已确认的训练账号和 `eu-west-1` 执行以下两条只读查询。第一条命令显示容量设置、实例生命周期状态以及关联的目标组；第二条使用预期目标组的 ARN 检查负载均衡器能否将流量发送到每台实例。

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

工单预期的期望容量为 2、最小为 2、最大为 10。假设第一条查询显示两台实例均处于 `InService`，但第二条查询显示其中一台为 `healthy` 且原因为空，另一台为 `unhealthy` 且原因为 `Target.ResponseCodeMismatch`，则就绪检查失败。批准发布前请先核查健康检查路径与应用的 HTTP 响应状态码。若第一条查询返回空结果，请先检查账号、Region 与名称是否正确。当所有已注册目标都失败健康检查时，负载均衡器可能会 fail open 继续转发，因此请另用独立应用请求检查用户实际体验。

启用 Elastic Load Balancing 健康检查后，Auto Scaling 可以同时依据负载均衡器健康状态和默认 EC2 健康检查来判断是否需要替换实例。本沙箱设置 600 秒宽限期（grace period）以便应用有充足时间初始化；在真实环境中请根据实测启动时间设置该值。宽限期不会让负载均衡器在目标通过首次检查前就转发流量，走查中的 CPU 扩容目标也需要单独配置 target-tracking policy。

## 为图片任务设置函数超时时间

[AWS Lambda 超时指南](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html)将常规按需 Event Function 单次调用的上限设为 1,800 秒（30 分钟）。已配置的超时时间与平台上限并不相同：请在测试常见文件及预期最大输入后再确定超时时间，为缓慢的 S3 读取留出余量，并在上线后关注错误率与时长指标。同步调用方可能有更短的上游响应超时，延长函数超时并不能延长上游连接。本图片场景采用异步 S3 事件通知，因此上传方无需等待缩放完成。

AWS 另记录了在 Lambda Managed Instances 上，异步调用与适用事件源映射最高可达 5,400 秒（90 分钟），但排除 Amazon MQ 与 Amazon DocumentDB 映射，且同步调用仍受限于 30 分钟上限。两小时视频转码超出这两个上限，因此更适合由 AWS Batch 按计划调度执行，将耗时批处理与图片消费者和 Web 层扩容信号隔离。

图片函数采用普通按需计算模式，费用由请求次数和执行时长决定；若启用 Provisioned Concurrency，则会单独计费。请将缩放后的图片写入独立目标存储桶：遵循 [AWS S3 通知指南](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html)，若写回同一存储桶且匹配触发过滤器，输出会再次触发函数造成无限循环。

## 用小型验收检查验证计算选型

对于媒体前端，Application Load Balancer 是请求入口，Auto Scaling group 拥有 EC2 容量。组负责跨两个可用区启动与注册实例、替换异常实例并在最小与最大值之间调整容量；ALB 自身不会创建 EC2 容量，Auto Scaling group 也不会按主机名或路径路由 HTTP 请求。Launch template 提供实例配置，目标组记录监听器应转发到的目标位置，请在工单中将这两类职责分开描述。

部署到沙箱前，请确认目标组与 Auto Scaling group 处于同一账号、同一 VPC 和同一 Region，确认监听器指向该目标组，并确认实例安全组放行来自负载均衡器的监听端口与健康检查端口。EC2 状态健康不等于应用目标健康：实例进入 `InService` 后请记录目标注册与健康状态；若仍不健康，先排查应用启动与健康检查路径，再考虑调整网络规则。

期望容量 2 只是初始基线，并非自动 CPU 扩容策略。没有单独配置扩容策略与冷却时间时，即使最大值设为 10，组也不会自动扩到 8。午间流量上升时请同时检查实例数与健康目标数；夜间缩容时确认不会移除所有可用容量。两小时视频转码是边界清晰的批处理任务，单次常规 Lambda 调用（30 分钟上限）及 Lambda Managed Instances 异步例外（90 分钟上限）都无法容纳，AWS Batch 是更合适的概念选择。

对于每天分散发生的数百次图片上传，S3 事件按需触发 Lambda 无需常驻轮询的 EC2 服务器。请分离输入与输出存储桶（或配置前缀过滤），结合真实大文件设定超时并使用幂等输出命名以应对重试。变更前用只读 `describe` 命令核对配置，上线验收时仅上传一张无害测试图片确认输出结果，并始终把两小时转码证据与事件驱动图片测试分开存档。

CLF-C02 考试区分的是职责与适用场景：EC2 提供完整的虚拟机控制权并要求客户管理客户机 OS；容器打包应用，ECS/EKS 编排任务或 Pod；Fargate 提供无服务器容器计算而非编排；Lambda 无须管理服务器即可按事件运行代码；Elastic Beanstalk 自动部署常见平台并保留底层资源可见性；Lightsail 提供简单月付套餐；AWS Batch 调度批处理作业。请选择满足运行时间、事件模式、控制需求与空闲时长约束的最简选项。

:::predict 先预测再查看：团队希望用 **Amazon ECS** 运行容器化微服务，但不想配置、打补丁或调整底层 EC2 宿主机。应将哪项 AWS 计算引擎与 ECS 搭配使用？
**AWS Fargate。** Fargate 是面向 **Amazon ECS** 或 **Amazon EKS** 容器的**无服务器计算引擎**：您只需为每个任务指定 CPU 和内存，AWS 负责管理全部底层宿主机基础设施。
:::

:::warning 计算服务常见考试陷阱
- **将两小时转码放进单次 Event Function 调用**：请改用批处理作业或拆分为更短的可恢复单元。
- **混淆 Auto Scaling 与 Elastic Load Balancing**：**Auto Scaling** 负责增减/替换实例；**ELB** 负责在健康实例间分发流量。
- **把 Fargate 称为编排器**：**ECS** 与 **EKS** 负责编排容器；**Fargate** 是运行这些容器的无服务器计算引擎。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.3）检查点
- 熟记全部**五大 EC2 系列**：General purpose、Compute optimized、Memory optimized、Storage optimized、Accelerated computing（GPU）。
- 区分 **ECS**（容器编排）、**EKS**（托管 Kubernetes）、**Fargate**（无服务器容器计算）、**ECR**（镜像仓库）和 **Lambda**（事件驱动函数）。
- 区分 **Application Load Balancer**（L7 HTTP/HTTPS）、**Network Load Balancer**（L4 TCP/UDP、静态 IP）与 **Gateway Load Balancer**（第三方检测设备），外加 **Elastic Beanstalk**、**Lightsail** 和 **AWS Batch**。
:::
