---
id: awsdop-l-017
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-1
lang: zh-hans
title: 跨可用区的应用程序和数据库可用性
summary: 消除应用程序和数据库路径中的可用区单点故障，同时使设计符合业务恢复需求。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions'
  checked: '2026-12-13'
  expect:
  - Configuring applications and related services to support multiple Availability Zones and AWS Regions
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html
  title: What is an Application Load Balancer?
  checked: '2026-12-13'
  expect:
  - Elastic Load Balancing automatically distributes your incoming traffic across multiple targets
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
  title: Configuring and managing a Multi-AZ deployment for Amazon RDS
  checked: '2026-12-13'
  expect:
  - A Multi-AZ DB instance deployment has one standby DB instance that provides failover support, but doesn’t serve read traffic
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
  title: Health checks for Application Load Balancer target groups
  checked: '2026-12-13'
  expect:
  - If a target group contains only unhealthy registered targets, the load balancer routes requests to all those targets
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家全国性零售商运营着一个由 Amazon RDS 数据库支持的结账 API。在某个可用区发生维护事件期间，该可用区的客户遇到错误，因为应用程序层和数据库端点被视为单可用区组件。服务负责人需要满足可用区故障时四小时的恢复时间目标，并在单个应用程序主机变得不健康时保持普通流量可用。根据业务影响分析，业务目前不要求完整的多区域设计。
:::

## 你需要了解的内容

### 将可用性要求转化为故障边界

高可用性是跨组件和故障域的一种设计属性。首先明确业务需求：必须容忍哪些故障，可接受多长时间的中断，以及可接受多少数据丢失？仅有可用性目标并不能确定恢复设计。单台主机故障、可用区受损和区域中断的范围与成本各不相同。在选择服务之前，先确定故障边界。

单点故障是指其发生故障会导致所需服务无法运行的组件。它可能是主机、子网、负载均衡器配置、数据库写入器、网络路径，也可能是手动部署依赖项。如果所有实例都依赖一个不可用的数据库端点或一个过载队列，那么计算层冗余也无济于事。绘制请求路径和数据路径，然后逐一检查每个节点或可用区不可用时会发生什么。

### 将无状态计算分布到多个可用区

Application Load Balancer 可以将请求分发到多个已启用可用区中注册的目标，并且只将流量路由到运行状况良好的目标。其目标组定义目标和运行状况检查。Auto Scaling 组中的实例可以注册到目标组，由该组启动或终止的实例会自动注册或取消注册。不过，应用程序仍必须能够处理替换和并发请求；负载均衡器无法让本地会话文件或单个共享磁盘变得高可用。

设置最低所需容量，使服务在失去一个可用区后仍有足够容量，并确认所选的每个可用区中都具备子网、容量、配额和依赖项。通常在两个可用区各运行一个实例的设计，在失去一个可用区后可能缺少足够的余量。验证剩余可用区能否承载所需负载。还要确保运行状况检查能够反映应用程序是否已准备就绪。如果数据库连接池已耗尽，但浅层检查仍返回成功，负载均衡器就可能把客户请求路由到故障目标。

### 有针对性地选择数据库可用性方案

Amazon RDS Multi-AZ 部署会因部署类型不同而表现各异。Multi-AZ DB instance 部署有一个提供故障转移支持的备用实例，但不处理读取流量。Multi-AZ DB cluster 部署有提供故障转移支持且也能处理读取流量的备用实例。不要只根据“Multi-AZ”这个说法来选择部署；要了解工作负载需要读取扩展、故障转移支持，还是两者都需要。

Multi-AZ 可解决区域内的可用性问题，但本身并不提供应对整个区域中断的完整恢复计划。跨区域复制或基于备份的恢复会带来其他决策：复制延迟、故障转移流程、端点变更、应用程序配置，以及对恢复后服务的验证。如果所需的故障边界是单个可用区，那么多区域架构可能增加复杂性，却无法改善当前考查的需求。

### 运行状况检查是信号，不是万能方案

ALB 会定期探测目标。调整路径和成功代码，使其符合有意义的就绪端点，同时确保该端点不会泄露敏感信息。达到配置的阈值后，不健康的目标会从正常路由中移除。如果目标组中所有已注册目标都不健康，ALB 会采用失效开放行为，无论目标的运行状况如何，都会将流量路由到所有目标。因此，运行状况检查不是安全或隔离机制。至少保留一个真正具备服务能力的目标，并在健康目标数量达到临界水平时发出警报。

| 需求 | 设计选择 | 重要限制 |
|---|---|---|
| 替换发生故障的 Web 主机 | 跨已启用可用区的 Auto Scaling 组和 ALB 目标组 | 替换需要时间；容量和应用程序状态也很重要 |
| 关系数据库在可用区故障时继续运行 | RDS Multi-AZ 部署 | DB instance 备用实例不处理读取流量 |
| 增加数据库读取容量 | Multi-AZ DB cluster 读取器，或采用引擎文档中说明的只读副本模式 | 读取扩展行为与写入故障转移是两回事 |
| 在区域中断时继续运行 | 跨区域恢复或服务架构 | 需要明确的数据、路由和运维故障转移设计 |
| 检测运行状况不佳的后端 | 感知应用程序状态的目标组运行状况检查 | 如果所有目标都发生故障，将应用 ALB 的失效开放行为 |

## 实际工作方式

这家零售商梳理了 API 路径，从客户端经过 ALB、目标组、EC2 Auto Scaling 组到 RDS 端点。团队将每项依赖标记为区域级或可用区级，并记录其不可用时的业务影响。由于四小时目标针对的是可用区故障，第一项变更是在至少两个可用区部署应用程序容量，在 ALB 上启用这两个可用区，并确认数据库采用 Multi-AZ 部署。

应用程序团队通过将会话状态迁移到合适的共享服务，或使用无状态签名令牌，来消除对本地会话的依赖。团队确认连接重试行为能够处理数据库故障转移，并确认应用程序在重新连接后会再次解析数据库端点。这些属于应用程序设计检查，并非负载均衡器自动提供的特性。

ALB 目标组会检查一个就绪端点。只有当进程能够处理预期类型的请求时，该端点才会返回成功。工程师在受控环境中测试主机故障，并验证流量会转移到健康目标。他们还会测试 Auto Scaling 是否能替换故障容量，以及剩余目标能否支持预期峰值负载。CloudWatch 警报会监控健康主机数量和服务级错误率，使运维人员能够同时看到基础设施状态和客户影响。

对于数据库，团队会根据引擎支持情况和工作负载行为选择所需的 Multi-AZ 部署类型。控制台会显示部署形态。Multi-AZ DB instance 部署提供用于故障转移的备用实例，而不提供读取扩展。如果服务还需要读取容量，团队会评估 Multi-AZ DB cluster，并确认应用程序能够适当地使用读取器端点。变更计划会包含故障转移演练，并验证恢复时间是否符合四小时目标。

在批准之前，负责人会检查剩余可用区中的配额、子网、安全组、路由和依赖项。如果只有计算实例跨可用区部署，而必需的数据库、文件共享或出站依赖项仍绑定在一个可用区，那么该设计就没有弹性。记录哪些控制会自动执行，哪些需要运维人员采取行动。这一区别能让恢复时间估算更可靠。

:::predict 应用程序负载均衡器报告两个可用区中的目标均健康，但计划维护期间，RDS 数据库配置为单可用区。健康目标数量符合既定的可用区恢复目标吗？
不符合。目标健康状态描述的是应用端点，不是数据库可用性。依据恢复目标确认数据库部署和故障转移行为，并测试故障转移后应用是否通过数据库端点重新连接。维护演练期间还要检查连接重试行为和端到端请求健康状况。只有完整请求路径保持可用，或在约定时间内恢复，服务负责人才能认定恢复目标达成。
:::
```oca-lab
{
  "id": "awsdop-017-zonal-branch",
  "type": "branch",
  "title": "验证可用区服务恢复",
  "start": "health-signal",
  "nodes": {
    "health-signal": {
      "prompt": "可用区维护期间，负载均衡器目标仍健康，但数据库端点不可用时，结账请求失败。操作员应得出什么结论？",
      "choices": [
        {
          "label": "因为负载均衡器目标健康，所以宣布恢复成功。",
          "verdict": "avoid",
          "outcome": "面向客户的故障被排除在可用性评估之外。",
          "explain": "服务目标关注已完成的请求，而不只是目标状态。"
        },
        {
          "label": "目标健康信号并不能证明数据库路径可用。",
          "verdict": "best",
          "outcome": "恢复检查现在包括影响结账的依赖项。",
          "explain": "数据库不可用时，健康的应用目标仍可能无法工作。",
          "next": "recovery-test"
        }
      ]
    },
    "recovery-test": {
      "prompt": "数据库配置了 Multi-AZ 故障转移。服务负责人在演练中应收集什么证据？",
      "choices": [
        {
          "label": "测量端到端请求恢复情况，并确认客户端通过数据库端点重新连接。",
          "verdict": "best",
          "outcome": "演练测量应用程序和数据库的恢复路径。",
          "explain": "需要依据观察到的服务行为验证故障转移配置。"
        },
        {
          "label": "只记录备用数据库存在。",
          "verdict": "avoid",
          "outcome": "记录没有表明结账是否及时恢复。",
          "explain": "仅配置备用数据库并不能证明恢复目标已实现。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **把负载均衡器当作应用程序冗余。** 确保独立可用区中存在健康目标，并确保应用程序不依赖主机本地状态。
- **假设 Multi-AZ 备用容量会处理读取请求。** 确认 RDS 部署类型及其读取器行为。
- **忽略剩余可用区的容量。** 在一个可用区退出服务后测试峰值负载。
- **使用只检查进程存活状态的端点。** 让运行状况检查反映目标是否能够处理请求。
- **假设 Multi-AZ 能应对区域中断。** 使架构符合业务需求中定义的故障边界。
- **把全部运行状况检查失败当作流量隔离。** 所有已注册目标都不健康时，ALB 会采用失效开放行为。
:::

:::exam-lens 考试重点
- 将所述恢复和可用性需求转化为故障边界。
- 识别计算、数据和网络依赖项中的单点故障。
- 区分 RDS Multi-AZ DB instance 和 Multi-AZ DB cluster 的行为。
- 配置跨可用区负载均衡，并设置有意义的目标运行状况检查。
- 判断何时需要区域级设计，以及这种设计会增加哪些运维工作。
:::

## 总结

- 从业务需要容忍的故障入手，然后追踪每项依赖。
- 将无状态计算部署到多个已启用的可用区，并确保故障后仍有足够容量。
- 不同类型的 RDS Multi-AZ 部署在备用实例是否处理读取请求方面有所不同。
- 运行状况检查需要与应用程序相关的信号；所有目标都不健康时，ALB 会采用失效开放行为。
- Multi-AZ 能提高抵御可用区故障的能力，但并未定义完整的区域恢复计划。
