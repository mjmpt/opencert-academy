---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hans
title: "扩缩容与负载均衡: Auto Scaling、ELB 类型与扩缩策略"
summary: "选择合适的扩缩容信号和负载均衡器，并核实新容量能在售票开始前就绪。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 售票需求在新服务器就绪前涌入
一家演唱会票务网站在开售时停止响应。其单台 EC2 实例已饱和。发布工单要求在客户抵达前准备多台实例与足够容量。同一家公司还运行着需要固定地址的 TCP 游戏服务。团队必须为每个工作负载选择合适的负载均衡器，并结合到达时间测试扩缩容行为。
:::

## 在新副本能够承接工作的地方扩展

增大实例规格能给单台服务器更多 CPU 或内存，这对需要单进程或大内存空间的工作负载有效，但仍保留单点故障边界。无状态 Web 层可通过在不同 AZ 添加目标实现水平扩展。如果用户需要在目标间切换，请将会话或其他状态保存在共享服务中。提高最大机群规模前先检查下游系统。更多 Web 实例会带来更多并发数据库连接和对票务库存服务的调用。

EC2 Auto Scaling 组在最小与最大容量之间管理实例数量，并尝试利用所选子网和启动配置达到期望容量。使用启动模板（launch template）定义 AMI、实例类型与配置。关联目标组以将实例注册到负载均衡器，如果组需要替换未通过 ELB 健康检查的实例，请启用合适的附加健康检查。将期望容量设为 12 是一项扩容请求。启动和准备实例需要时间，AWS 也可能遇到容量、配额或子网可用地址不足等限制。

| 需求 | 策略或操作 | 需要衡量的指标 |
|---|---|---|
| 将每目标流量维持在测试水平附近 | Target tracking | 新目标上线时的每目标请求数与成功率 |
| 针对更严重的告警阈值增加更多容量 | Step scaling | 告警阈值、调整步长与恢复时间 |
| 在已知时间前开始为售票做准备 | Scheduled scaling | 客户抵达前已就绪的目标数 |
| 基于历史为周期性负载模式做准备 | Predictive scaling | 预测质量，并配合动态控制应对突发需求 |

## 根据流量类型匹配负载均衡器

对于按主机名或路径路由请求的 HTTP 结账，请使用 Application Load Balancer。它可将结账和库存请求转发到不同目标组。对于需要稳定地址的 TCP 游戏流量，请使用 Network Load Balancer。面向互联网的 NLB 可在每个启用的 AZ 中使用一个 Elastic IP 地址。对于需要 Gateway Load Balancer 集成的虚拟网络设备，请独立于应用与 TCP 服务单独评估 GWLB。Classic Load Balancer 是面向现有部署的遗留选项。

跨可用区负载均衡（cross-zone load balancing）会改变单个负载均衡器节点可选取的目标范围。禁用时，该节点仅选择其所在 AZ 内的已注册目标。ALB 在负载均衡器级别启用跨可用区负载均衡，适用目标组可通过组级设置覆盖。对于 NLB，请检查该设置并确保每个启用 AZ 均有可用容量。在任一设计中，都应按剩余目标需承载的流量水平测试单个 AZ 故障。测试时使用常规服务 DNS 名称，以纳入 DNS 与缓存行为。

## 在培训组中应用请求计数策略

[AWS CLI 扩缩容策略指南](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) 的示例 3 使用了 `ALBRequestCountPerTarget` 并为该策略禁用了缩容（scale-in）。此调整版本使用每目标每分钟 500 请求的培训目标。请通过负载测试确定实际应用的合适取值。将 JSON 保存为 `ticket-target-tracking.json`，并用同一现有 ALB 关联对应的 ARN 后缀替换 `ResourceLabel` 中的示例部分。

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

以下命令在沙盒中创建或更新该策略。请使用已关联目标组的组。如果该组与其他练习共用，请保留清理或回滚记录。

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` 标识负载均衡器及其目标组。总请求数不会因为组扩大一倍而下降。而在总需求不变时增加目标，每目标请求数会下降，因此当单个请求开销相对均匀时，该指标适合用于 target tracking。如果少数请求开销极高（例如复杂选座搜索），请先对比指标与延迟的相关性再做选择。对于队列工作进程，最旧任务年龄衡量用户等待时间，而每运行进程积压量可反映扩容压力。

将目标值与容量估算对比。当稳定到达速率为每分钟 6,000 请求且有 12 个负载均衡的健康目标时，平均每目标每分钟 500 请求。在相同简化假设下，若 3 个目标不可用，剩余 9 个平均每目标需承接约 667 请求/分钟。因此 12 仅覆盖正常平均情况。若需同时承受 3 个目标故障且保持存活目标接近 500，请在故障前至少置备 15 个目标。用观测到的 AZ 分布及最繁忙端点延迟核对该估算。

## 在峰值前后衡量就绪情况

下面的演练是基于 EC2 Auto Scaling target tracking 与 scheduled scaling 的售票彩排示例，展示开售前的容量变更及随后对实际需求的响应。

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "带着已就绪的目标迎接开售时间",
  "caption": "基于 AWS Auto Scaling scheduled scaling 与 target tracking 指南的模拟时间线。",
  "trademark": "Amazon EC2 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关。",
  "nodes": [
    {"id": "schedule", "label": "定时计划", "sub": "08:30 UTC"},
    {"id": "ready", "label": "验证健康目标", "sub": "08:37 UTC"},
    {"id": "sale", "label": "门票开售", "sub": "09:00 UTC"},
    {"id": "drain", "label": "售票后排空", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "提高计划容量", "note": "定时操作在已知高峰前提高最小容量和期望容量。", "activeNodes": ["schedule"]},
    {"label": "核实流量就绪度", "note": "团队确认预热目标能完成合成结账，并检查各 AZ 容量。", "activeNodes": ["ready"]},
    {"label": "跟踪实际需求", "note": "请求指标可在组上限内触发额外向外扩容。", "activeNodes": ["sale"]},
    {"label": "谨慎恢复基线", "note": "示例策略仅执行扩容。需求回落后下调定时下限并执行计划缩容。", "activeNodes": ["drain"]}
  ]
}
```

目标可能在完成所有启动活动之前就通过健康检查。请测量从启动到性能稳定所需时间，并据此设置 default instance warmup。宽限期与预热期关注不同问题。健康检查宽限期防止新实例刚投入服务就被过早替换；预热期影响动态扩缩容如何计入新实例，并可防止过早缩容。确认过渡期内目标保持健康且结账延迟处于预算范围内。

高峰结束后，核实缩容计划是否保护活跃工作。目标组取消注册延迟可为进行中的流量提供完成时间。检查长连接以及服务器承担的后台操作。由于示例策略禁用了 scale-in，团队在活动后需要单独的缩容计划。之后调低最小值仅允许缩容，并不会自动将当前机群缩回该最小值。记录将由谁或什么设置新的期望容量并跟踪售票后检查。

在演练记录中包含请求的期望容量、已注册健康目标数以及一笔已完成票务交易的结果。这些观察可将实例启动延迟、应用目标不健康与下游库存服务饱和区分开来。在扩容期间及计划缩容后按相同时间戳记录。每次只修改一项扩缩容设置，以便下次运行明确显示就绪区间或客户响应是否得到改善。

:::exam-lens 选择扩缩容信号、时机模型与协议
定时计划用于应对已知事件，target tracking 依据每单位容量的实测需求进行调整。HTTP 路由选 ALB，明确的固定地址 TCP 需求选 NLB。在认定设计已解决故障之前，先核实可用目标、存活 AZ 容量和一笔已完成的客户请求。
:::
