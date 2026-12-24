---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: zh-hans
title: "AWS 全球基础设施：Regions、Availability Zones 与 Edge Locations"
summary: "AWS 在全球的布局方式、如何选择 Region、Availability Zones 如何实现高可用性，以及何时选用 Edge Locations、Local Zones、Wavelength 或 Outposts。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 德国在线银行基础设施决策
一家德国数字银行在 AWS 上部署客户门户，需同时满足三项严格要求：客户记录必须留在欧盟境内、门户必须在单个数据中心发生火灾时无需人工介入继续运行，以及巴西客户加载静态图片与公开手册时不再等待数秒。正确选择 **Region**、**Multi-AZ** 布局和 **Edge Location** 分发即可满足全部三项要求且不破坏欧盟数据驻留。
:::

## 按优先级顺序选择 AWS Region

**AWS Region**（如欧洲法兰克福 `eu-central-1`）是地理隔离的数据中心集群。请按以下四个精确步骤评估候选 Region：

1. **合规与数据驻留（第一筛选条件）**：法律或监管要求（如欧盟驻留）会立即排除不合格的 Region。
2. **邻近度 / 延迟**：在合规候选中选择最接近大多数用户的 Region。
3. **服务与功能可用性**：确认所需的全部 AWS 服务和 EC2 系列均已在该 Region 上线。
4. **定价**：只有在满足合规、延迟与服务要求后，再比较区域单价。

## 对比 Availability Zones、Edge Locations、Local Zones、Wavelength 与 Outposts

| 基础设施层级 | 物理形态 | 主要用途 | 银行/企业用例 |
|---|---|---|---|
| **Availability Zone (AZ)** | Region 内一个或多个独立数据中心，拥有独立电力、制冷与低延迟私有网络 | 通过跨**两个或更多 AZ** 部署实现 Region 内**高可用性** | 在 `eu-central-1a/1b/1c` 运行 EC2 Auto Scaling + RDS Multi-AZ 以抵御数据中心火灾 |
| **Edge Location** | 分布远超 Region 数量的城市级全球缓存与边缘站点网络 | 支撑 **Amazon CloudFront**（CDN）、**Route 53** 与 **AWS Global Accelerator** | 在巴西用户附近缓存公开图片/脚本，未缓存的欧盟账户数据仍留在法兰克福 |
| **AWS Local Zones** | 直接部署在大型都市圈内的 AWS 计算与存储 | 为都市媒体、游戏或实时工作负载提供个位数毫秒延迟 | 特定大城市的低延迟交易或渲染 |
| **AWS Wavelength** | 嵌入在**电信运营商 5G 网络**内的 AWS 基础设施 | 为移动与 5G 联网设备提供超低延迟 | 实时 5G 车联网或移动 AR |
| **AWS Outposts** | 安装在**您自有本地数据中心内**的 AWS 托管硬件机架/服务器 | 使用原生 AWS API 与服务实现本地数据处理与驻留 | 必须物理留在厂区或医院内部的系统 |

AZ 名称与 AZ ID 用途不同。在某些历史 Region 与旧账号下，`us-east-1a` 等逻辑名称可能在不同账号映射至不同物理可用区，而 `use1-az1` 等 AZ ID 在跨账号间始终指向同一个物理可用区：

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## 对比 Single-AZ、Multi-AZ 与 Multi-Region 韧性

| 模式 | 可抵御故障 | 典型场景 |
|---|---|---|
| **Single-AZ** | 仅单进程重启 | 低成本开发/测试环境 |
| **Multi-AZ** | 整个数据中心 / AZ 火灾或断电 | **生产环境默认**（Auto Scaling + RDS Multi-AZ） |
| **Multi-Region** | 罕见的整个 Region 级事件；同时降低全球用户延迟 | 愿意承担跨 Region 复制与故障转移成本的关键全球应用 |

:::predict 先预测再查看：一家医院必须将敏感患者遥测数据物理保留在自家大楼内，同时继续通过标准 AWS API 配置 EC2 与 EBS；另一家电信初创公司需要在运营商 5G 网络内部获得超低延迟。哪两项 AWS 基础设施扩展适用？
**1. AWS Outposts**（安装在医院自有数据中心内的 AWS 托管硬件）。**2. AWS Wavelength**（嵌入电信运营商 5G 网络内部的 AWS 计算与存储）。
:::

:::warning 全球基础设施考试陷阱
- **先按最低价格选 Region 而忽略合规**：**合规与数据驻留**永远排第一。
- **混淆 Availability Zones 与 Edge Locations**：工作负载运行在 Region 内的 **AZ** 中；**Edge Locations** 负责缓存与加速流量（CloudFront、Route 53、Global Accelerator）。
- **混淆 Local Zones、Wavelength 与 Outposts**：**Local Zones** = 大都市圈；**Wavelength** = 5G 运营商边缘；**Outposts** = 自有数据中心内的 AWS 机架。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.2）检查点
- 熟记四大 **Region 选择因素**：**合规/驻留 -> 延迟 -> 服务可用性 -> 定价**。
- 牢记 **Multi-AZ**（2 个及以上具备独立电力与网络的 AZ）是 Region 内高可用的标准设计。
- 准确匹配边缘/混合扩展：**CloudFront Edge Locations**（CDN 缓存）、**Local Zones**（都市个位数 ms）、**Wavelength**（5G 电信网络）、**Outposts**（本地机房 AWS 机架）。
:::


## 将位置请求转化为证据并使用 AZ ID

Region 选择应从法务批准的驻留清单开始，记录确切的 Region 代码（例如 `eu-central-1`），并确认备份、日志、支持导出和跨 Region 副本的存储位置。在跨账号需要严格对齐物理可用区时，应优先使用稳定 AZ ID（例如 `use1-az1`）。AWS 文档明确指出：在历史独立映射的 Region（如 US East N. Virginia、US West N. California/Oregon、Europe Ireland、Tokyo、Singapore、Sydney、São Paulo 等）中，2025 年 11 月前创建的账号可能看到不同的字母映射，2025 年 11 月起创建的账号及所有其他 Region 则采用统一映射。

两个 AZ 仅提供高可用机会，并非自动高可用：应用必须在各区运行独立容量，数据层支持故障转移，健康检查能及时摘除异常节点。对于混合仓库，Site-to-Site VPN 适合快速建立初始加密隧道，Direct Connect 适合需要可预测私有带宽的场景，而 Client VPN 仅用于个人远程员工接入。
