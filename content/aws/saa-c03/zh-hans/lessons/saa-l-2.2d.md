---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hans
title: "面向可靠性的不可变基础设施、自动化、配额与监控"
summary: "发布可复现的机群，并验证替换过程、备用区域容量和应用健康状态。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 无人能够复现生产结账机群
工程师分别给三台结账服务器打补丁，导致运行着不同版本的库。一次发布因需重建旧软件包版本而在两小时后才完成回滚。在另一演练中，备用区域无法启动计划的替换机群。下次变更必须证明部署可重复、备用容量可达，且结账告警能检测客户影响。
:::

## 让实例可替换并记录变更

从版本化配方构建 Amazon Machine Image（AMI），完成测试后记录其镜像 ID 与构建清单。可用 EC2 Image Builder 管理构建。对于 Auto Scaling 组，将带编号的启动模板版本指向该 AMI。将应用配置与持久数据同实例镜像分离。替换实例应能获取正确环境设置而不会继承遗忘的本地修改。保留此前健康的启动模板和 AMI 即可重建该版本。数据库架构变更需有独立回滚计划，因为替换应用实例不会回滚事务或架构。

将网络、负载均衡器、组与告警放入 CloudFormation，便于审查者对比声明堆栈与变更请求。执行更新前使用变更集（change set）查看资源是新增、修改、删除还是需要替换。数据库或网络组件的替换需单独检查停机与数据处理影响。变更集只做预览，执行期间仍需关注堆栈事件和应用健康。

使用偏移检测（drift detection）识别与预期值不同的受支持资源属性。显式设置关键属性并核实覆盖范围。`NOT_CHECKED` 表示检测未确定该资源的当前配置。操作系统软件包属于另一层，请将其实际版本或清单与已批准镜像对比。紧急手动修复后，更新源定义并构建替换镜像以保留变更。

## 为替换设置停止条件

EC2 Auto Scaling instance refresh 会按批次替换实例。期望配置可锁定新的启动模板版本。最小与最大健康百分比控制刷新期间保留或新增多少容量。实例预热期（instance warmup）让新目标有时间在继续前稳定下来，应根据注册、启动和缓存加载实测设置。关联有意义的 CloudWatch 告警并确认其收到最新数据。自动回滚需要兼容的期望配置和受支持的启动模板版本。[instance refresh 步骤](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) 说明了配置与前提条件。

例如，十个目标在全部预热时九个即可承载峰值，则最小健康百分比 90 代表九个。若变更期间另一实例故障，将无富余容量。请选择低风险窗口或提前预置余量。检查最大健康百分比对额外启动和子网可用 IP 的影响，并先在小批实例上验证代表性结账请求。

将 ALB 目标健康与业务告警分开。目标健康决定某个目标是否接收新请求。结账金丝雀检查外部客户端能否登录、添加培训商品并记录订单。健康检查通过但结账失败说明存在冒烟测试未覆盖的依赖问题。使用专用测试身份与沙盒数据以免生成真实订单。

## 读取备用区域的已应用配额

[AWS CLI Service Quotas 示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) 使用了 EC2 Standard On-Demand 配额代码和 `get-service-quota`。在恢复账户和恢复区域（培训为爱尔兰）运行此只读版本。若使用其他实例类别或购买选项，先查找对应配额代码。

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

下面展示沙盒投影示例。配额按 vCPU 计算，`Value` 是已应用配额，当前用量需单独测量。

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

假设现有实例已占用 40 vCPU，演练需在该类别额外启动 8 台 4 vCPU 实例（32 vCPU）。剩余配额仅 24，因此缺口为 8 vCPU，并应为刷新峰值或第二工作负载预留余量。经批准的配额提升可增加允许用量。若需在特定 AZ 获得有保障的 EC2 容量，请评估容量预留，并一并检查空闲子网 IP、负载均衡器配额与依赖容量。

演练前夕使用同一账户和区域重复检查配额。主环境可能积累了新恢复环境尚不具备的配额提升。若发布期间新旧目标并行运行，请将两者均计入峰值计算。跟踪配额提升请求 ID 直至验证已应用值。

## 从告警追查到依赖

* 使用 Amazon CloudWatch 指标与告警检测结账错误上升、延迟增加或成功交易缺失，并包含区分生产服务和区域的维度。
* 使用 CloudWatch Logs Insights 与分布式追踪定位引起延迟的操作。新插桩可使用 OpenTelemetry 将追踪发送至 AWS X-Ray。X-Ray SDK 与守护进程已于 2026 年 2 月进入维护模式，因此新插桩应采用 AWS 描述的受支持迁移路径。
* 使用 AWS CloudTrail API 活动和 CloudFormation 堆栈事件查找告警前后的变更，使用 AWS Health 事件检查相关服务事件或账户计划变更。
* 对于正常流量下的配额限流，使用带抖动的退避策略并将重试时长限制在业务截止时间内。可异步处理的独立工作请求应通过队列分散。

仅允许单台活跃服务器的遗留应用仍可用大小为 1 的 Auto Scaling 组从已知镜像启动替换。受支持的 EC2 实例还可使用针对底层硬件故障的自动恢复。AWS 区分了简化自动恢复与配置为 CloudWatch 操作的恢复，二者均面向实例级故障；AZ 丢失仍需他处的容量与数据。演练中分别测量告警时间、替换时间和首次成功结账时间。

在发布记录中保存镜像 ID、启动模板版本、时间戳和合成订单 ID，并凭该记录测试回滚。

:::exam-lens 将每种工具与其产生的证据对应起来
用变更集检查计划中的 CloudFormation 变更，用偏移检测对比受支持的已部署属性，用可重复镜像替换应用节点。恢复演练前检查目标区域的已应用配额与实际用量。用客户工作流指标证明恢复，用追踪或事件证据解释耗时。
:::
