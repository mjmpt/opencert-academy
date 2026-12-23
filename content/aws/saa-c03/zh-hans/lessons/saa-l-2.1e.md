---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hans
title: "多层设计、缓存、边缘加速与只读副本"
summary: "根据延迟、新鲜度以及共享错误响应的风险，选择合适的边缘、应用或数据库读取路径。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新产品发布使商店读取路径过载
一家零售商通过单个应用层提供商品图片、库存估算和已登录订单页面。国际发布增加了延迟并占满了数据库连接池。变更工单要求加速公开目录读取，同时在结账时保留最新库存并确保每个订单页面仅限对应客户访问。
:::

## 选择重复请求可共享工作的位置

边缘缓存可在靠近用户处返回对象而无需回源。将公开且带版本的目录图片放在配置合适缓存策略与源站的 CloudFront 行为中。应用缓存（如 Amazon ElastiCache）可在重复后端请求间复用数据库结果或昂贵计算。RDS 数据库实例只读副本可在数据库副本上运行查询。这些机制从源站卸下不同类型的工作。请问清是要复用公开 HTTP 响应、计算对象还是完整查询。

| 请求 | 读取路径 | 新鲜度或共享决策 |
|---|---|---|
| 路径中包含版本的目录图片 | 使用 S3 源站的 CloudFront | 在新版本发布前，客户端可共享完全相同的字节 |
| 可容忍短暂陈旧的公开商品详情 | ElastiCache 应用缓存 | 目录变更后失效或等待配置 TTL 过期 |
| 扫描大量订单的内部报表 | RDS 只读副本 | 为报表标注时间戳并确认副本延迟可接受 |
| 确认库存并创建订单 | 主事务数据存储 | 使用当前库存并原子记录预留 |
| 查看已登录客户的订单 | 经认证的应用请求 | 在应用层保留授权并使用禁用缓存的行为 |

独立层级可各自扩缩容。CloudFront 缓存图片后，小型应用工作进程机群即可处理更少请求。内部报表可在只读副本上运行而不占用写入节点的查询算力。库存预留请求仍走事务路径。如果最后一件商品被预留后旧值仍可能显示可用，那么缓存读取不适合作为销售依据。

## 协同设计 CloudFront 缓存键与源站请求

CloudFront 缓存策略定义哪些请求值参与缓存键以及允许的对象生命周期。源站请求策略可将额外值转发至源站而不用于区分缓存响应。如果国家查询参数会改变目录响应，请将其纳入缓存键或改用分国家路径。如果营销活动参数不改变页面，将其排除可避免存储大量相同副本。核对查询字符串、请求头和 Cookie 选择与源站实际响应是否一致。

对于已登录订单状态，请使用禁用缓存的行为并配置认证所需的源站请求转发。仅禁用缓存并不会自动配置转发。检查源站请求策略并确认应用确实收到所需认证信息。同时核实路径匹配，使受保护路由使用预期行为。如果源站返回私有响应，确保路径上其他共享缓存不得跨用户复用。正的最小 TTL 可能会使 CloudFront 在源站要求不缓存时仍进行缓存。

AWS 文档记录了托管 [CachingDisabled 策略](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled) 的 ID。使用只读 [get-cache-policy 命令](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html) 检查该真实厂商策略。请使用具有策略读取权限的 AWS CLI v2 凭证。

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

此策略的三个 TTL 值均为零。请单独检查分配的行为配置以确认实际策略 ID 与目标源站。在沙盒中通过同一 CloudFront 分配重复请求带版本的目录资源，对比边缘缓存状态与源站请求数。请求经过不同节点时，源站日志或指标可提供第二项观测。用两个合成用户检查订单页面：确认各自仅收到自己的记录，请求他人订单时被拒绝。不要在共享练习日志中保留认证头或 Cookie 值。

## 限制冷应用缓存的成本

[ElastiCache Memcached 缓存指南](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) 提供了延迟加载（lazy loading）伪代码示例。此调整版本按市场和 ID 查找公开商品文本。缓存生命周期是可按公开目录新鲜度要求调整的培训值，假设应用已判定哪些条目可公开共享。

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

缓存未命中会同时产生缓存查找和数据库查询开销，并可能增加缓存写入。若商品在 TTL 内很少被请求两次，复用效果有限。替换节点或发布新键版本时冷缓存会导致大量未命中。请限制并发数据库读取，并避免整个热门目录在同一时刻过期。商品描述变化时更新或失效缓存记录，并明确短暂更新失败的影响。加入计时器与可观测未命中率，不要假设失效永远不会失败。

测试一个常见商品和一个冷门商品。先用空培训缓存各读一次，再重复读取并对比数据库查询次数。随后在源端修改常见商品描述，检查缓存剩余寿命及更新或失效后的响应。若业务接受两分钟目录延迟，可评估配置 TTL 与其余响应路径是否满足该窗口。失效时需检查两个市场，因为各市场可能有独立键。

## 卸载数据库查询时保持新鲜度可见

RDS 数据库实例只读副本异步接收变更。请将其用于报表及其他可容忍延迟的读取。刚提交订单的客户可能需要从写入节点读取以立即看到确认，即便其他读取发往副本。请跟踪副本延迟及用户可见记录的年龄。对于仪表盘，显示刷新时间戳并定义最大允许延迟，超出时选择延迟报表或展示带时间戳的上次完成结果。

成功的性能变更应同时报告延迟与正确性。记录沙盒发布前后的源站请求数、应用缓存命中率、数据库写入延迟和只读副本延迟。随后更新一个商品并下达合成订单，同时观察公开目录、已登录订单页与报表，从而解释每层处理了哪类请求以及变更何时可见。

:::exam-lens 将新鲜度需求匹配到应答层
CloudFront 为可复用 HTTP 响应减少回源次数。ElastiCache 避免应用内重复计算或查询。RDS 只读副本从异步复制副本提供查询。当前库存决策请走写入路径，并将个性化行为与公开缓存分开验证。
:::
