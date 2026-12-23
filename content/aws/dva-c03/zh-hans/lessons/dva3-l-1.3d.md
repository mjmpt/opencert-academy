---
id: dva3-l-1.3d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: zh-hans
title: 使用 Amazon ElastiCache 和 DynamoDB Accelerator 的缓存策略
summary: 延迟加载、直写和 TTL 策略、ElastiCache 引擎、用于 DynamoDB 的 DAX，以及缓存适用 AWS 的其他场景。
sources:
- url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
  title: Caching strategies (Amazon ElastiCache)
  checked: 2026-12-13
  expect:
  - lazy loading
  - write-through
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
  title: In-memory acceleration with DynamoDB Accelerator (DAX)
  checked: 2026-12-13
  expect:
  - dax
  - microsecond
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
---

:::brief 读密集目录查询在促销期间推高数据库 CPU
一个新闻网站每分钟从数据库中读取相同的 2,000 篇热门文章数千次。数据库 CPU 达到 80%，页面加载时间翻倍。编辑们还抱怨说，在他们修复错别字后，旧文本仍然显示一个小时。缓存将解决负载问题，但错误的策略会带来过时的数据、重启后的冷启动，或者一个被没人阅读的文章填满的缓存。您需要选择缓存策略和对应服务。
:::

## 对比 Amazon ElastiCache 与 DynamoDB Accelerator (DAX)

### 为什么需要缓存

**缓存**将频繁读取的数据保留在靠近应用程序的快速内存中。它减少了数据库的读取负载，将延迟从毫秒降低到微秒或亚毫秒级别，并降低了成本。代价是**数据陈旧性**（缓存可能与数据库不一致）以及额外的移动部件。缓存最适合读取频繁、更改很少且能容忍短暂过时的数据。

### Amazon ElastiCache

Amazon ElastiCache 是一个托管的内存数据存储。它支持兼容 **Valkey** 和 **Redis OSS** 的引擎以及 **Memcached**。在考试上下文中：

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| 数据结构 | 字符串、哈希、列表、集合、有序集合、流 | 简单的键值 |
| 持久性与复制 | 有（副本、多可用区故障转移、快照） | 无 |
| 多线程 | 不是主要重点 | 有，可跨核心扩展 |
| 典型用途 | 会话、排行榜、发布/订阅、丰富缓存 | 简单、大规模的对象缓存 |

如果您需要复制、自动故障转移、备份或诸如有序集合之类的数据结构，请选择兼容 Redis 的引擎。如果您只需要一个简单的、水平分区的对象缓存，Memcached 即可满足需求。ElastiCache 位于您的 VPC 内部。客户端通过集群终端节点连接，且安全组必须允许应用程序访问。

### 缓存策略

ElastiCache 文档描述了以下策略：

1. **延迟加载**（也称为旁路缓存）：应用程序首先检查缓存。如果**命中**，则返回该值。如果**未命中**，则读取数据库，将值写入缓存并将其返回。只有被请求的数据才会进入缓存，并且由于应用会回退到数据库，因此缓存故障是可以承受的。缺点：第一个请求较慢（未命中会产生三次往返），并且数据可能会变陈旧，因为数据库更改时没有任何东西更新缓存。
2. **直写**：每当应用程序写入数据库时，它也会写入缓存。如果两次写入都成功，这种方式可以使两个存储保持一致。如果数据库与缓存写入之间发生故障，仍可能留下过期或缺失的数据。缺点：写入惩罚、大量可能永远不会被读取的数据，并且新启动或重启的缓存节点在写入之前是空的，因此通常将其与延迟加载结合使用。
3. **添加 TTL**（生存时间）：每个缓存的项目在设定的时间后过期。结合延迟加载，它限制了陈旧性：即使缓存未失效，项目也会在 TTL 之后刷新。根据可接受陈旧数据的时长来选择 TTL（价格为秒级，文章文本为小时级）。

常见的组合是延迟加载加上 TTL，并在应用程序更新数据时进行显式**失效**（删除键）。使用带有抖动的 TTL，以便数千个键不会在同一瞬间过期并在数据库上造成**惊群效应** (thundering herd)。

### DynamoDB Accelerator (DAX)

**DAX** 是一个专为 DynamoDB 构建的完全托管的内存缓存。它位于您的应用程序和 DynamoDB 之间，以**微秒**级提供最终一致性读取，即使每秒有数百万个请求也是如此。它是 API 兼容的：您只需将 DynamoDB 客户端替换为 DAX 客户端并保持相同的调用即可。它具有**项目缓存**（用于 `GetItem` 和 `BatchGetItem`）和**查询缓存**（用于 `Query` 和 `Scan` 结果）。写入通过 DAX 流向 DynamoDB（直写行为）。强一致性读取和事务性读取会绕过缓存，直接访问 DynamoDB。DAX 对写入繁重的工作负载或需要强一致性的应用程序没有帮助。若要缓存关系数据库或任意计算结果，请改用 ElastiCache。

### AWS 上的其他缓存

- **API Gateway** 缓存（REST API）：每个阶段带 TTL 的缓存，以请求为键，避免调用后端。
- **Amazon CloudFront**：根据缓存键和 TTL，在靠近用户的边缘位置缓存内容（参见优化课程）。
- **应用级缓存**：用于配置等小型、极少更改的数据的本地进程内内存映射，限制是每个实例都有自己的副本。在 Lambda 中，处理程序外部的变量可用作每个环境的缓存。
- **Amazon S3 加 CloudFront** 用于静态资源。

**在共享键下缓存每个用户的数据。** 一个用户会看到另一个用户的数据。将用户或租户包含在键中。

## 应用 cache-aside、write-through 与 TTL 失效模式

实现带有 TTL 和失效机制的延迟加载。以下示例使用 Python 的 `redis` 客户端连接 ElastiCache 终端节点：

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

编辑的错别字修复现在可以立即显示，因为 `update_article` 删除了该键。如果您更喜欢直写，请在数据库写入后将删除操作替换为 `cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))`。

创建集群（带有用于故障转移的副本的 Redis 兼容复制组）：

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

对于由 DynamoDB 支持的产品目录，您应改为创建 DAX 集群并仅更改客户端构造。例如，在 Python 中使用 `amazondax` 包：

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

事后测量：观察缓存命中率、逐出率和数据库读取负载。低命中率意味着 TTL 太短、键过于具体，或者工作集无法装入内存。

:::predict DynamoDB 支撑的商品目录需要以最少代码改动实现微秒级读取延迟，哪种缓存最合适？
DynamoDB Accelerator (DAX) 是专为 DynamoDB 打造的 API 兼容内存缓存。
:::

:::warning 避免盲目缓存频繁变化的强一致性数据
- **没有失效计划。** 用户在 TTL 结束前会看到陈旧数据。在写入时删除或更新键，并选择符合业务容忍度的 TTL。
- **没有 TTL 的缓存。** 缓存会充满陈旧、未使用的数据并逐出有用键。
- **许多键具有相同的 TTL。** 大规模过期会向数据库发送流量峰值。请添加抖动。
- **将 DAX 用于强一致性读取。** 那些读取会绕过缓存，没有任何收益。
- **将缓存作为唯一的副本。** 缓存是可丢弃的。数据库仍然是真实数据源。
- **将 ElastiCache 放在应用程序的网络路径之外。** 它是纯 VPC 的。Lambda 函数需要位于 VPC 内（具有路由到它的路由）才能访问它。
:::

:::exam-lens 在 DynamoDB 微秒读取场景中区分 DAX 与 ElastiCache
- 根据既定需求（新鲜度、写入成本、对缓存故障的弹性）选择延迟加载、直写或 TTL。
- 为读取繁重、最终一致的 DynamoDB 访问选择 DAX，为其他数据库或更丰富的数据结构选择 ElastiCache。
- 根据对复制、持久性和数据类型的需求选择兼容 Redis 的引擎与 Memcached。
- 识别 API Gateway 或 CloudFront 缓存消除后端负载的位置。
- 发现陈旧、缓存冷启动和惊群效应问题。

核心要点：

- 缓存以新鲜度换取速度和数据库缓解。
- 延迟加载按需填充缓存。直写以写入成本保持其最新状态。TTL 限制陈旧性。
- ElastiCache 提供兼容 Valkey 和 Redis OSS 的引擎以及 Memcached。DAX 是特定于 DynamoDB 的、API 兼容的缓存。
- 强一致性读取会绕过 DAX。
- 在写入时失效，向 TTL 添加抖动并正确对缓存键进行命名。
:::
