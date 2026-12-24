---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: zh-hans
title: "企业迁往 AWS 的原因：云计算的六大优势"
summary: "可变成本、规模经济、告别容量猜测、速度与敏捷性、无需维护数据中心以及全球化部署，外加高可用性、弹性和敏捷性如何对应真实业务决策。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 硬件更新决策简报
一家区域性零售商在租用的托管机柜中用六台老旧服务器运行网上商店。每年十一月假日促销期间，结账页面都会在高峰流量下超时；而到了每年二月，这几台相同的服务器 CPU 利用率却只有 10%。在签署一份为期四年的硬件更新报价前，财务总监希望获得关于 AWS **云计算六大优势**的清晰说明，并用具体指标验证迁往 AWS 是否能带来真实业务价值。
:::

## 将 AWS 云计算的六大优势对应到真实决策

CLF-C02 考试经常测试您能否将简短的业务场景对应到 *Overview of Amazon Web Services* 白皮书中的具体 AWS 优势：

| AWS 云计算优势 | 实际运营含义 | 对零售商决策的影响 |
|---|---|---|
| **1. 用可变费用替代固定费用** | 将前期采购服务器（**CapEx**）替换为按使用量计费（**OpEx**） | 用十一月和二月所有保留或按量计费资源的估算替代硬件采购报价 |
| **2. 受益于大规模的规模经济** | AWS 将采购和运营成本分摊给海量客户 | 将 AWS 报价费率与支持需求同零售商自身成本进行对比 |
| **3. 停止猜测容量** | 随需求变化动态调整算力，而不是为单一峰值提前购买 | 验证扩容能否改善十一月结账体验，以及缩容能否避免二月的空闲算力支出 |
| **4. 提高速度和敏捷性** | 在几分钟内创建测试和生产环境，而不是等待数周审批采购单 | 当天下午即可搭建预发布商店，并以低成本删除失败实验 |
| **5. 停止在运行和维护数据中心上花钱** | 将上架、布线、电力、制冷和故障硬盘更换交给 AWS | 工程师可以将时间投入到提升结账转化率，而不是硬件维护 |
| **6. 几分钟内实现全球化部署** | 点击几下即可在全球 AWS Regions 部署工作负载，无需租赁海外机房 | 以低延迟服务国际客户，同时将数据留在所选 Region 中 |

请注意考试中常考的一个细微区别：**大规模的规模经济**解释了 AWS 为何能够提供更低的单位价格，而 **right-sizing**（关闭空闲服务器或缩小过度配置的实例）则是您自己的成本优化习惯。

## 区分高可用性、弹性、可扩展性和敏捷性

这四项云端收益听起来相近，但回答的是完全不同的架构问题：

| 收益 | 核心问题 | AWS 架构如何实现 |
|---|---|---|
| **高可用性（High availability）** | 单台服务器或数据中心发生故障时，商店是否仍在线？ | 在负载均衡器后将多台实例分布到**两个或更多 Availability Zones**，并搭配 Multi-AZ 数据库备用节点 |
| **可扩展性（Scalability）** | 架构能否扩展以处理更大工作负载？ | 随着业务增长纵向或横向扩容资源（甚至可以手动完成） |
| **弹性（Elasticity）** | 容量能否随实时需求**自动**增长和缩减？ | **Amazon EC2 Auto Scaling** 在十一月高峰期增加实例，在一月自动移除多余实例 |
| **敏捷性（Agility）** | 团队能以多快速度测试、发布或放弃新想法？ | 按需自助服务、托管服务和可重复使用的 Infrastructure as Code |

每个弹性系统都具备可扩展性，但每年手动调整一次容量的系统只具备可扩展性，并不具备弹性。同理，仅在单个 Availability Zone 中运行一台 EC2 实例，并不会因为运行在 AWS 上就自动获得高可用性。

## 验证弹性，不要将其与全球覆盖混淆

零售商可以让十一月的目标变得可测试。假设普通工作日每分钟处理 1,200 次结账请求，两台 Web 实例将第 95 百分位响应时间保持在 450 毫秒以下。假日促销预测在三小时窗口内需求会升至每分钟 4,800 次请求。工程团队可以通过负载测试和受控扩容演练，检验服务能否在响应时间超标前新增容量，并在流量回落后移除容量。四倍请求增长只是场景输入，并不保证四倍实例数永远足够。CPU、内存、数据库连接数和缓存命中率都可能在 Web 层之前成为瓶颈。

请记录初始和最终实例数量、从触发需求信号到实例恢复健康所需的时间、失败结账次数以及第 95 百分位延迟。例如，测试可以接受在八分钟内从两台扩容至六台健康实例，并将失败结账率控制在 0.2% 以下。这些都是零售商自行设定的服务目标，而非 AWS 默认值。如果 CPU 上升但数据库连接池已经饱和，继续增加 Web 实例反而可能加剧故障。团队应逐层验证并设定回滚触发条件，例如支付错误超过上限时立即暂停负载测试。

同样，这组证据也能清晰区分六大优势。可变费用意味着账单跟随实际配置的资源变化；规模经济描述的是提供商层面的采购和运营规模。停止猜测容量表示团队可以根据实测证据配置容量。速度和敏捷性体现在开发人员可以快速创建临时测试栈并在实验后删除。无需维护数据中心将硬件维护工作移交给 AWS，但并未免除应用运维责任。全球化部署意味着团队可以按业务需求选择另一个 Region，并不代表服务或数据会自动出现在其他 Region。

可移植性也需要结合业务进行测试。在将迁移视为可逆前，零售商应盘点所有依赖项：数据库扩展、操作系统软件包、支付服务商白名单、DNS TTL 和备份都可能影响回迁计划。容器镜像或 Infrastructure as Code 能让部署更可重复，但不能保证数据格式或托管服务特性在其他平台完全一致。使用小型非生产工作负载作为可移植性试点，比直接切换结账系统更安全。请将部署步骤、恢复时间和数据导出结果与现有运维手册对比，并记录哪些依赖阻碍快速迁移。

## 将优势转化为首年可衡量的指标

```text
零售商 AWS 方案（单 Region，2 个 Availability Zones）：
- 基础 Web 层：  Elastic Load Balancing 后部署 2 台 EC2 实例（每个 AZ 1 台）
- 十一月高峰：   Auto Scaling 自动扩容至最多 8 台 -> 一月自动缩回 2 台
- 数据库：       托管 RDS Multi-AZ，自动备用故障转移
- 可衡量 KPI：   每笔订单月度成本 | 结账停机分钟数 | 搭建预发布环境耗时 | 硬件维护工时 = 0
```

使用简短的 CLI 查询验证所选 Region 中可用的故障域：

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

:::predict 先预测再查看：一家初创公司声称将单台 Web 服务器迁往 AWS 后，应用就自动具备高可用性，而且数据会自动复制到全球。这句话里存在哪两个误解？
**1. 高可用性需要跨多个 Availability Zones 进行设计**（单个 AZ 中的单台 EC2 实例仍然是单点故障）。**2. “几分钟内实现全球化部署”是一项可选能力，而非自动复制**；除非您主动配置跨 Region 复制，否则数据始终严格留在所选的 **AWS Region** 中。
:::

:::warning 云计算概念常见考试陷阱
- **将规模经济与 right-sizing 混淆**：AWS 通过规模降低单价；您需要通过检查使用率并在获批后移除空闲容量来减少浪费。
- **将弹性与高可用性混淆**：弹性自动匹配需求变化；高可用性抵御硬件或 AZ 故障。
- **假设云端一定更便宜**：如果全年 24x7 运行按峰值配置的实例，费用可能高于本地硬件。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.1）检查点
- 将业务线索准确匹配到 **AWS 六大优势**：可变费用（CapEx -> OpEx）、大规模规模经济、停止猜测容量、速度与敏捷性、停止运营数据中心以及几分钟内全球化部署。
- 区分**高可用性**（跨 AZ 抵御故障）、**弹性**（随需求自动扩缩容）、**可扩展性**（增长能力）和**敏捷性**（快速低成本实验）。
- 牢记客户数据永远不会自动离开所选的 **AWS Region**。
:::
