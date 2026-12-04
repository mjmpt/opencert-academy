---
id: clf-l-3.2
exam: clf-c02
lang: zh-hans
title: "AWS 全球基础设施：Regions、Availability Zones 与边缘站点"
summary: "AWS 在全球的布局方式、如何选择 Region、Availability Zones 如何提供高可用性，以及边缘站点、Local Zones、Wavelength 和 Outposts 的适用场景。"
---

## 场景

一家德国在线银行计划在 AWS 上构建新的客户门户。法务团队要求客户数据必须留在欧盟境内。董事会希望在某座数据中心发生火灾或断电时门户仍能继续运行。营销团队则反馈，巴西（银行在当地有少量业务）的客户加载图片和对账单需要等待数秒。架构师必须在设计评审前敲定三项决策：选择哪个 Region、使用多少个 Availability Zones，以及如何在不把数据移出欧盟的前提下为远距离用户加速内容访问。

## 核心知识

### Regions（区域）

**Region** 是 AWS 在全球范围内拥有一组数据中心集群的物理位置，例如 Europe (Frankfurt)，代码为 `eu-central-1`。每个 Region 在设计上都与其他 Region 相互隔离，以限制故障的影响范围。除非您主动选择复制或迁移，否则您存储在某个 Region 中的数据就会留在该 Region。大多数服务属于区域级服务：EC2 实例、RDS 数据库或 VPC 都位于单个 Region 内。

### 如何选择 Region

AWS 指南列出了四个主要因素，请按以下顺序评估：

1. **合规性与数据驻留。** 法律、监管机构或合同可能要求数据必须留在特定国家或地区。这项筛选排在首位，因为它会直接排除不合规选项。
2. **延迟。** 选择离大多数用户最近的 Region。
3. **服务与功能可用性。** 新服务和新功能不会同时上线所有 Region。需确认所需功能在目标 Region 可用。
4. **定价。** 同一服务在不同 Region 的价格可能存在差异。

### Availability Zones（可用区）

**Availability Zone (AZ)** 是单个 Region 内一个或多个拥有独立冗余电力、网络和连接的离散数据中心。每个 Region 包含多个 AZ。它们在物理上彼此隔离（通常相距数公里），因此一个 AZ 发生火灾、洪水或断电不会影响其他 AZ。同一 Region 内的各个 AZ 通过高带宽、低延迟网络互联，使应用程序能够将其作为一个整体运行。将应用程序副本部署在**两个或更多 AZ** 中是实现高可用性的标准做法。

诸如 `eu-central-1a` 这样的 AZ 名称在不同账户中映射到的物理可用区各不相同。AWS 还提供 **AZ ID**（例如 `euc1-az1`），该标识对所有账户保持一致。

### 边缘站点与 Amazon CloudFront

**边缘站点（Edge locations）** 是 AWS 分布在全球各地的站点，其覆盖城市数量远超 Region 数量。内容分发网络（CDN）**Amazon CloudFront** 将图片、视频、文件和网页缓存在边缘站点，使用户能就近获取内容。未命中缓存的请求会回源至**源站（origin）**，例如银行所在 Region 中的 S3 存储桶或负载均衡器。Route 53 DNS 和 AWS Global Accelerator 也使用边缘网络。

### 更靠近用户或本地数据中心的基础设施

| 选项 | 含义 | 适用场景 |
|---|---|---|
| **AWS Local Zones** | 部署在靠近用户的大型都市圈内的 AWS 计算、存储及其他服务 | 为该城市的媒体、游戏或实时应用提供个位数毫秒级延迟 |
| **AWS Wavelength** | 嵌入电信运营商 5G 网络内部的 AWS 基础设施 | 为移动终端和联网设备提供超低延迟 |
| **AWS Outposts** | 安装在您自己数据中心内的 AWS 托管机柜或服务器 | 必须留在本地但希望使用 AWS API 和服务的工作负载 |

### 高可用性架构模式

| 模式 | 防御范围 | 成本与工作量 |
|---|---|---|
| **单 AZ** | 仅限于单实例故障，无法抵御可用区故障 | 最低；适合测试环境 |
| **多 AZ（Multi-AZ）** | 单个数据中心或可用区故障 | 适中；生产环境的默认选择 |
| **多 Region（Multi-Region）** | 整个 Region 级故障；同时服务其他大洲的用户 | 最高；需要数据复制与故障转移设计 |

## 实践运作方式

架构师编写了如下基础设施决策记录。

```text
Decision record: customer portal infrastructure

Region:            eu-central-1 (Frankfurt)
  Reason:          EU data residency (legal), close to most customers,
                   all required services available
Availability:      Multi-AZ, three AZs
  Web tier:        Auto Scaling group across eu-central-1a, 1b, 1c
  Database:        Amazon RDS Multi-AZ, standby in a second AZ
Content delivery:  Amazon CloudFront in front of the portal
  Cached:          images, scripts, public PDFs
  Not cached:      account data (served from Frankfurt, encrypted)
Not chosen:        Multi-Region (cost; revisit if regulator requires)
```

### 查看 Region 内的可用区

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

表格会列出每个可用区的名称和 ID。架构师在设计中使用 AZ ID，确保不同团队对应到相同的物理可用区。

### 验证方案能否回答董事会的问题

如果某个 AZ 中的数据中心发生故障，负载均衡器会停止向该 AZ 的实例发送流量，Auto Scaling 会在其余 AZ 中启动替代实例，RDS 会自动故障转移到备用实例。客户在数据库切换期间可能只感知到短暂暂停，随后门户恢复正常。

### 解决巴西用户的图片加载缓慢问题

CloudFront 从南美的边缘站点提供缓存图片。当地城市的首次请求访问 Frankfurt，后续请求直接由边缘站点返回。客户账户数据不被缓存且始终留在欧盟境内，既满足了法务要求，又解决了加载缓慢的问题。

## 常见误区

- **先按延迟而非合规性选择 Region。** 数据驻留规则排在第一位，它会直接剔除不符合条件的 Region。
- **混淆 Availability Zones 与边缘站点。** AZ 在 Region 内运行您的工作负载。边缘站点用于缓存内容和运行边缘服务。
- **认为单个 AZ 对生产环境已经足够。** 单 AZ 在数据中心层面构成单点故障。
- **以为所有服务在所有 Region 中都可用。** 在定案前务必核实服务可用性。
- **为追求某个城市的低延迟而选择 Outposts。** Outposts 把 AWS 放进您自己的数据中心；Local Zones 才是把 AWS 放在都市圈附近。

## 考试重点

- 描述 Regions、Availability Zones 和边缘站点及其相互关系。
- 依据合规性、延迟、服务可用性和价格选择 Region。
- 解释多 AZ 如何提供高可用性，以及何时需要采用多 Region。
- 掌握 CloudFront 利用边缘站点在靠近用户处缓存内容。
- 将 Local Zones、Wavelength 和 Outposts 匹配到各自适用场景。

## 总结

- Region 是一个独立的地理区域，包含多个 Availability Zones。
- Availability Zones 是拥有独立电力和网络的数据中心集群，之间通过高速网络相连。
- 选择 Region 应先看合规性，再看延迟、服务可用性和价格。
- 生产环境应跨至少两个 AZ 部署；多 Region 适用于抵御区域级故障或服务全球用户。
- CloudFront 边缘站点就近缓存内容；Local Zones、Wavelength 和 Outposts 将 AWS 延伸至更靠近业务的位置。
