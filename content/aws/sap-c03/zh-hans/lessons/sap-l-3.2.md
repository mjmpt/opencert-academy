---
id: sap-l-3.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.2
lang: zh-hans
title: 优化数据传输和网络成本：出口路径、NAT 与端点
summary: 路径比量本身更决定价格。 网关端点使 S3 流量避开 NAT 和互联网路径。 NAT 按小时加每 GB 处理收费。 CloudFront 把重复出口转为边缘缓存命中。 跨可用区和跨 Region 流各有自己转移计量。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
  title: What is AWS Global Accelerator (AWS)
  checked: 2026-12-10
  expect:
  - global accelerator
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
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
一个工作负载每月从 S3 向客户移出 60 TB，私有子网 Web 服务器经 NAT 网关取补丁，财务看到无人能解释的区域转移、NAT 处理和互联网出口分开收费。一项好意设计把所有 S3 流量经每区 NAT 网关路由。您需要数据路径设计，让每流走最便宜正确路由。
:::

## 核心知识

### 转移收费实际发生何处

AWS 收费因路径不同。转到互联网带出口定价，CloudFront 可对可分发内容同时减少源站出口成本和延迟。同 Region 不同可用区 EC2 实例间转移带跨可用区收费，因此跨区间拆分的话多层间为区穿越流量付费。跨 Region 转移按 GB 带 Region 出口定价，因此复制和备份副本按距离和量定价。经 VPC 端点在 AWS 网络上到 AWS 服务的流量避开互联网出口路径，S3 和 DynamoDB 网关端点在路由表模型内无小时端点收费。经 NAT 和 Direct Connect 的私有连接改变混合路径出口待遇，考试仔细考查。

场景错误是路径无知：私有子网 S3 流量经 NAT 网关路由，付 NAT 小时和处理费加可能互联网出口待遇，而路由表中 S3 网关 VPC 端点把该流量留在 AWS 网络，无 NAT 穿越。接口端点按小时加每 GB 处理收费，因此其根据是隐私和政策需求，而非对有网关端点服务的普遍节省。成本答案必须写明每流路径：源、目标、路由表项、穿越网关或端点、应用计量。

流清单质量决定转移重设计能否持久。VPC Flow Logs 抽样网络对话，可按子网、NAT 网关和目的地查询，成本报告按计量为结果路径定价，两视图联结可区分昂贵意外路径与合法出口量。S3 服务器访问日志和 CloudFront 分发报告补齐对象服务路径图景，缓存命中率解释出口下降是因为内容移到边缘还是需求下降。季节分析防止安静月把峰值月将惩罚的重设计验证为好，因此路径变更应在含月末批处理的有代表性流量周期内测量。话多跨区调用值得特别注意，因为它们很少以工程师可认出的具名行项出现，却按调用量和载荷比例累积在跨可用区转移收费内。按区共置层或合并调用减少往返的放置变更，直接攻击该计量。专业习惯是季度流评审：按成本列出前转移路径，定价，并由需求证明或重设计，路径退化时最先移动的计量告警。

### NAT 网关和出口架构

NAT 网关给私有子网用于补丁、包仓库和第三方 API 的出站互联网访问。它们按网关按小时并按处理每 GB 收费，因此每区一个 NAT 网关以可预测成本实现可用性，共享单个 NAT 网关则省小时成本并增加故障点加跨区收费。中心化出口设计迫使所有区和账户经中心 VPC 中 NAT，简化检查和政策，却集中处理费并可能昂贵发夹流量。考试期待考生权衡检查需求与处理成本和故障耦合，而不是默认中心化。

减少 NAT 处理量常大于优化小时数。私有子网容器镜像拉取、OS 更新和第三方 API 调用都经 NAT 处理。VPC 内镜像仓库、缓存包下载、用 VPC 端点连接 AWS 服务，可缩小 NAT 流量。为客户下载到互联网的出口属于 CloudFront 或为此设计公共层，不应意外推经私有 NAT 路径。仅出站 IPv6 网关在双栈设计中免 IPv6 出站流的 NAT 处理费。每项减少都是流日志和成本报告中可见的路由和放置决定。

### 面向转移成本的内容分发和区域放置

Amazon CloudFront 在用户附近边缘位置缓存内容，源站取回陡降，AWS 定价待遇内源站到 CloudFront 的 S3 出口可能比直达每客户互联网出口更便宜。动态响应仍达源站，因此 CloudFront 对可缓存资产、媒体和软件下载最有帮助。AWS Global Accelerator 把流量引导到 AWS 主干到选定端点，改善延迟并可改变转移路径，不过主要是性能和可用性机制而非纯出口折扣工具。把计算和存储放在与用户和数据同 Region，可从热点路径移除跨 Region 转移。

复制设计遵循同样账目。为持久性和灾难恢复的跨 Region 复制，对复制量和目的存储付出口，这是恢复目标要求时正确、备份恢复以更低持续成本满足目标时浪费。Direct Connect 上 DataSync 对混合转移待遇不同于互联网转移，因此大批量混合搬运设计包括链路选择。专业转移答案清点流，为每路径定价，先重设计昂贵意外路径：AWS 服务流量的 NAT 穿越、跨区话多、未缓存公共下载和超出恢复需求的复制量。

## 实践运作方式

先修路由表：S3 和 DynamoDB 网关端点、NAT 只用于真互联网出口、客户下载用 CloudFront。命令块创建 S3 网关 VPC 端点。

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Gateway --service-name com.amazonaws.us-east-1.s3 --route-table-ids rtb-0123456789abcdef0 --region us-east-1
```

步骤 1：从 VPC Flow Logs 和成本报告按路径清点流：私有子网 S3 访问、经 NAT 补丁下载、S3 客户下载、跨可用区层调用、跨 Region 复制。按账单计量为每路径定价。

步骤 2：对私有路由表添加 S3 和 DynamoDB 网关端点，移除仍捕获该流量的 NAT 路由。在测试子网撤下 NAT 路由后确认私有实例 S3 访问成功。

步骤 3：客户下载放 CloudFront 后，S3 作源，缓存政策匹配资产可变性。动态 API 路径保持直达，并测量前后源站出口。

步骤 4：每区保留一 NAT 网关用于真出口，以内部包镜像缩小 NAT 量，对 NAT 处理 GB 和跨可用区转移告警，使路径退化数天内在账单出现。

### 对比

| 流 | 昂贵意外路径 | 成本感知路径 |
| --- | --- | --- |
| 私有子网到 S3 | 经 NAT 网关处理 | 路由表中的网关 VPC 端点 |
| 客户媒体下载 | 每请求 S3 直接互联网出口 | S3 源的 CloudFront 边缘缓存 |
| 私有服务器补丁 | 经 NAT 反复全量下载 | 内部镜像和计划更新窗口 |
| 跨区话多层 | 每调用跨可用区转移 | 区本地放置或合并层 |
| 跨 Region 备份副本 | 默认持续全量复制 | 与恢复目标匹配的备份副本 |

:::predict 私有应用程序实例通过 NAT 网关反复从 S3 检索相同对象，客户下载静态文件也反复产生源站传输。哪两项路径变更能对应这些证据？
将私有 S3 访问改走 S3 网关 VPC 端点，让这些请求避开 NAT 路径。可缓存的客户下载通过 CloudFront 提供并以 S3 为来源，之后检查缓存命中率与传输费用以确认设计。
:::

```oca-lab
{
  "id": "sap-l-3.2-branch",
  "type": "branch",
  "title": "追查私有 S3 路径",
  "prompt": "阅读各决策点的证据，选择符合证据的行动。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "私有子网络通过 NAT 检索 S3 对象，账单显示处理字节数偏高。架构师应评估哪种路由设计？",
      "choices": [
        {
          "label": "在相关路由表使用 S3 网关 VPC 端点，并确认应用程序路径与 NAT 使用量。",
          "verdict": "best",
          "outcome": "S3 请求可以改走网关端点而非 NAT 路径，直接处理已测得的处理字节数问题。",
          "explain": "确认路由表关联，并比较变更后的 NAT 处理字节数，同时确认应用程序仍能读取对象。",
          "next": "second"
        },
        {
          "label": "增加 NAT 容量，让相同的 S3 流量继续走公开出口路径。",
          "verdict": "avoid",
          "outcome": "增加 NAT 容量仍会让 S3 请求使用相同的计费路径。",
          "explain": "问题是 S3 流量反复经过 NAT；增加容量不会移除该路径或其处理费用。"
        }
      ]
    },
    "second": {
      "prompt": "静态下载文件持续由 S3 提供给多个地点的客户。团队应测量哪项交付路径变更？",
      "choices": [
        {
          "label": "继续直接从 S3 提供静态文件，等源站传输量进一步增加后再变更交付路径。",
          "verdict": "avoid",
          "outcome": "没有测试缓存路径，客户重复下载仍会连到来源。",
          "explain": "对于在多个地点重复提供的内容，测量边缘缓存是否能减少源站传输并改善交付。"
        },
        {
          "label": "以 S3 为来源使用 CloudFront，并在推出后检查缓存命中与源站传输量。",
          "verdict": "best",
          "outcome": "此部署可测试边缘缓存命中是否会减少重复的 S3 源站传输。",
          "explain": "在限定范围推出后，比较该静态内容的缓存命中率与来源字节数。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 私有子网默认路由指向那里，就把 S3 流量经 NAT 网关路由。
- 网关端点已够用，却为 S3 和 DynamoDB 建接口端点。
- 为检查中心化 NAT，不为处理集中定价。
- 每请求把可缓存下载自源站直供远方客户。
- 计划备份已满足恢复目标，却持续跨 Region 复制。
:::

:::exam-lens 考试重点
- 重设计路由前按路径和计量清点每流。
- 私有子网 S3 与 DynamoDB 流量用网关端点。
- CloudFront 削减可分发内容的源站出口。
- 区级 NAT 留给真出口并缩小其处理量。
- 复制量与恢复目标匹配，而不是默认最大值。
:::

## 总结

- 路径比量本身更决定价格。
- 网关端点使 S3 流量避开 NAT 和互联网路径。
- NAT 按小时加每 GB 处理收费。
- CloudFront 把重复出口转为边缘缓存命中。
- 跨可用区和跨 Region 流各有自己转移计量。
