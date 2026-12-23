---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hans
title: "高可用性基础: 区域、可用区、Route 53 与消除单点故障"
summary: "利用多 AZ、负载均衡、健康检查和 Route 53 路由设计能够承受组件和可用区故障的架构。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 理赔门户失去了唯一的可用区
一家保险公司在单台 EC2 实例上运行其门户和 MySQL 数据库。一次电力故障使门户离线五小时。变更工单要求在单个可用区故障时客户仍能继续提交理赔。业务目标是 99.95% 的年度可用性。理赔员还需要明确判断故障前后提交的理赔是否已成功记录。
:::

## 从浏览器到持久存储追踪理赔请求

一个区域包含多个可用区（AZ）。EC2 实例和单 AZ EBS 卷各自位于一个 AZ。子网只属于一个 AZ，因此选择同一 AZ 的两个子网只是在同一故障边界内获得两个网段。Application Load Balancer（ALB）和 EC2 Auto Scaling 组可以横跨不同 AZ 的子网。在数据路径上，RDS Multi-AZ 数据库实例部署可在另一 AZ 提供备用实例。请使用数据库端点而不是硬编码当前实例地址。将上传文件保存在跨 AZ 冗余存储的合适 S3 存储类中。对于依赖块存储的自管服务，EBS 在受支持配置下也提供 Multi-AZ 卷。请将计算和应用恢复与卷故障转移分开规划。

门户必须在理赔事务级别保持存活，包括文档上传与对应的数据库记录。数据库提交后丢失 HTTP 响应的客户可能会重试。客户端生成的提交 ID 可让应用查询首次尝试而非创建重复理赔。会话状态也必须承受目标变更。如果浏览器可能重连到任意实例，该实例必须能从共享存储找到现有会话或基于客户端请求验证会话。

排查浏览器到数据库明显路径之外的依赖。例如门户可能需要调用外部地址校验服务。若使用可用区级公有 NAT gateway，请为每个 AZ 配置独立网关和本地路由。或者在适合设计时使用 Regional NAT gateway，通过单个区域级网关 ID 提供跨 AZ 出站。自动模式下网关会扩展到存在工作负载的 AZ。[VPC 用户指南](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) 说明了两种模式及路由布局。从每个存活子网测试出站调用，并考虑下游的任何源地址允许列表。

## 在故障发生前预留容量

假设负载测试显示理赔提交峰值为每秒 180 请求，三个 AZ 中每个 AZ 的目标可安全承载每秒 90 请求。机群平时每个 AZ 承载每秒 60 请求。单个 AZ 停止服务时，健康的两 AZ 各承载 90，在假设条件下刚好覆盖峰值。请为流量不均、同时部署和数据库连接争用增加余量。目标是在受损 AZ 退出时由现有健康容量继续服务，因为启动新实例可能超过应用容忍时间。

99.95% 的年度可用性在 365 天中的示例预算约为 4 小时 23 分钟。五小时故障已超出该预算。对 Web 层 99.99% 与数据库层 99.95% 的独立串联依赖粗略估算，整体约为 99.94%。这说明如果恢复最慢的是数据库，改善很少失败的层级效果有限。产品 SLA 依自身条款衡量。追踪门户目标时，请通过外部探针和生产遥测统计成功的理赔交易。

:::predict 三 AZ 机群峰值需要 180 请求/秒，每个 AZ 可承载 75。它能在峰值承受单 AZ 故障吗？
存活的两个 AZ 合计只能承载每秒 150 请求。请增加每个 AZ 的预置容量、降低峰值负载，或允许将需求压到容量内的降级模式。
:::

## 变更期间检查目标组

为沙盒中的理赔监听器调整第一个 [AWS CLI target-health 示例](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples)。该命令为只读操作。请替换为沙盒目标组 ARN 并使用其区域。示例账号和标识符仅供演示。

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

下面的模拟输出从响应模式中投影出目标 ID、状态和原因。健康目标没有原因代码。第二个目标返回了超出所配成功匹配器范围的响应码。

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

如果新部署目标在健康检查路径上全部返回重定向，请核实探针端口、路径以及匹配器接受的状态码。确认该路径确实测试了处理请求的能力。请单独探测完整理赔交易，以便运维人员仍能看到数据库故障。如果启用 AZ 内的目标组所有目标均不健康，ALB 可能执行 fail open 并继续向它们路由流量。因此全机群故障期间看到请求到达不健康目标是可能的。请诊断响应码本身，不要为了面板变绿而盲目放宽匹配器。

## 为每个端点选择 DNS 决策

目标检查回答 ALB 是否应将请求发往特定后端；Route 53 选择 DNS 答案。当 Route 53 别名指向 ALB 并启用 `EvaluateTargetHealth` 时，每个包含已注册目标的关联目标组都必须有健康目标，而没有注册目标的关联目标组会被视为不健康。发布期间关联目标组前，请评估空组对别名的影响。对于故障转移对，请保持健康备用端点，并独立于 ALB 单个目标测试其健康配置。

Route 53 更改选择后，递归解析器仍可能返回先前缓存的答案。应用还需处理重试与现有连接。演练期间请同时从常规解析器客户端和全新 DNS 查询进行测量。维护端点应告知客户是否可以接受理赔。健康的维护页可减少区域中断时的困惑，而达成提交目标则需要可用的恢复栈。

| DNS 需求 | Route 53 策略 | 运维决策 |
|---|---|---|
| 主端点不健康时使用备用端点 | Failover | 验证主端点故障行为，包括备用端点同时故障的情况 |
| 变更期间转移部分 DNS 响应 | Weighted | 确认实际请求率，因为 DNS 缓存会使权重与流量分离 |
| 优先选择对用户延迟更低的区域 | Latency | 在候选区域部署就绪的应用栈 |
| 按地理位置将用户映射到端点 | Geolocation | 为无更精确匹配的位置提供默认记录 |

## 运行单 AZ 验收测试

在隔离环境中执行经批准的演练，将单个 AZ 的应用目标下线。记录各 AZ 健康目标数、理赔成功率、恢复时间和测试理赔 ID。比对每笔已接受理赔的上传与数据库结果。纳入一次出站验证调用，以发现架构审查中遗漏的路由依赖。随后恢复该 AZ 并确认健康容量回归后再测试下一个故障。区域级灾难恢复需要带有独立验收标准的专门演练。

:::exam-lens 将部署边界匹配到故障范围
单个 AZ 内的多台实例可提高实例冗余。承受 AZ 丢失需要在另一 AZ 拥有就绪容量与存活数据路径。ALB 健康控制目标选择，Route 53 健康控制 DNS 选择。针对题目描述的故障选择相应的路由策略和恢复机制。
:::
