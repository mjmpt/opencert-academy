---
id: saa-l-2.1e
exam: saa-c03
lang: zh-hans
title: "多层设计、缓存、边缘加速与只读副本"
summary: "设计多层架构，并在每一层应用缓存、内容分发、只读副本以及合适的存储类型。"
---

## 场景

一家新闻网站为数百万读者提供服务。每次请求都会从运行在 90% CPU 利用率下的关系数据库组装首页。图片存储在 Web 服务器的本地磁盘上，因此每台新服务器都必须先复制图片才能提供服务。亚洲的读者抱怨页面加载缓慢，而服务器位于爱尔兰。您受邀在多个层级应用缓存、将静态内容移至合适的存储，并分担数据库的读取负载。

## 核心知识

### 多层架构

多层设计将职责划分为不同层级：表示层 (Web)、应用层（业务逻辑）和数据层。每一层都可以单独扩展、加固和修改。典型的 AWS 映射架构如下：边缘和入口使用 CloudFront 和 ALB，应用层使用 EC2、容器或 Lambda，数据层使用 RDS、Aurora 或 DynamoDB，并在层间部署缓存。将每一层置于其各自的子网中，并通过安全组引用仅允许上一层建立连接。

### 缓存策略

缓存将数据副本存储在更靠近使用方或速度更快的介质中。缓存可以位于多个层级：

| 层级 | 服务 | 缓存内容 |
|---|---|---|
| 浏览器与边缘 | CloudFront | 全球边缘节点上的静态和动态 Web 内容 |
| API | API Gateway 缓存 | 带 TTL 的 REST API 方法响应 |
| 应用层 | ElastiCache for Redis OSS 或 Valkey、ElastiCache for Memcached | 查询结果、会话数据、计算片段 |
| DynamoDB | DynamoDB Accelerator (DAX) | 无需更改数据模型即可实现 DynamoDB 微秒级读取 |
| 数据库 | 只读副本、Aurora 副本 | 并非缓存，但可分担读取负载 |

需要掌握的策略：

- **延迟加载（旁路缓存）**：应用程序先检查缓存，未命中时读取数据库并回填缓存。仅缓存被请求的数据，但每次未命中需要三次往返，且数据可能会过时。
- **直写**：每次写入都同时写入缓存和数据库，因此缓存始终保持最新，但可能会保存从未被读取的数据。
- **TTL（生存时间）**：使条目过期，以限制数据的过时程度。

ElastiCache 提供 Redis OSS/Valkey（丰富的数据类型、持久化、复制、多可用区故障转移、发布/订阅）和 Memcached（简单、多线程、无复制）。大多数设计请选择兼容 Redis 的引擎，对于简单的水平分区缓存则选择 Memcached。

### 使用 CloudFront 进行边缘加速

Amazon CloudFront 是一种内容分发网络。请求会被路由到最近的边缘站点。它根据缓存键缓存内容，并由缓存策略、TTL 和失效操作控制。它支持 HTTPS、WAF、签名 URL、用于轻量级请求逻辑的 Lambda@Edge 和 CloudFront Functions，以及两个源站之间的源站故障转移。由于连接源站的流量走 AWS 骨干网络，它同样能加速动态内容。对于非 HTTP 或需要静态 IP 的需求，AWS Global Accelerator（将在网络课程中介绍）是替代方案。

### 只读副本

**只读副本**是承担读取流量的数据库副本。RDS 支持 MySQL、MariaDB、PostgreSQL、Oracle 和 SQL Server 的只读副本，包括跨区域副本。复制是异步的，因此副本可能存在延迟，应用程序必须能容忍轻微的陈旧读取。只读副本扩展的是读取能力而非写入能力，且可以提升为独立数据库（一种可能的灾难恢复步骤）。Aurora 拥有共享同一存储卷的 Aurora 副本，这带来了更低的复制延迟，并且它们可作为故障转移目标。应用程序需要使用独立的端点：用于写入的写入器端点和用于均衡读取的读取器端点。**多可用区备用实例**则不同：它用于高可用性，在标准的 RDS 多可用区实例部署中不提供读取服务。

### 存储类型与特性

| 类型 | 服务 | 访问方式 | 典型用途 |
|---|---|---|---|
| 对象存储 | Amazon S3 | HTTP API、无限扩展、按对象访问 | 图片、媒体、备份、数据湖、静态网站 |
| 块存储 | Amazon EBS、实例存储 | 附加到单个实例（有限场景支持 EBS Multi-Attach） | 启动卷、数据库、低延迟随机 I/O |
| 文件存储 | Amazon EFS、Amazon FSx | 通过 NFS 或 SMB 由多个客户端共享 | 共享内容、主目录、直接迁移 (lift-and-shift) 应用 |

将用户图片从实例磁盘移至 S3（并通过 CloudFront 提供服务），可以消除 Web 层的状态并实现自由扩展。

### 专用服务

选择与访问模式相匹配的数据服务：大规模键值访问使用 DynamoDB，内存访问使用 ElastiCache，搜索使用 OpenSearch Service，分析使用 Redshift，图数据使用 Neptune，时间序列使用 Timestream。避免将所有数据都硬塞进同一个关系数据库中。

## 实践运作方式

改进该新闻网站：

1. 在 ALB 前端部署 CloudFront，配置缓存策略将首页缓存 60 秒，图片缓存一天。源站配置：图片使用 S3（配合 OAC），页面使用 ALB。
2. 将图片移至 S3 并更新应用程序使其直接写入 S3。消除对本地磁盘的依赖。
3. 添加 ElastiCache for Redis 集群。应用程序使用延迟加载以 30 秒的 TTL 缓存首页查询结果。
4. 在不同可用区添加两个 RDS 只读副本。将报表和搜索查询发送到副本端点。
5. 将会话存储在 ElastiCache 中，使任何 Web 服务器都能为任何读者提供服务。
6. 监控 CloudFront 中的 `CacheHitRate`、ElastiCache 中的 `CacheHits` 和 `Evictions`，以及 RDS 中的 `ReplicaLag`。

延迟加载代码示例：

```python
def get_article(article_id):
    key = f"article:{article_id}"
    cached = redis.get(key)
    if cached:
        return json.loads(cached)
    row = db.query_one("SELECT * FROM articles WHERE id = %s", article_id)
    redis.setex(key, 300, json.dumps(row))
    return row
```

通过 CLI 创建只读副本：

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## 常见误区

- **使用缓存却没有失效计划。** 用户会看到过时内容。请使用 TTL 和有针对性的失效操作。
- **使用只读副本实现高可用性。** 多可用区用于故障转移，只读副本用于读取扩展（尽管副本可以提升）。
- **假设副本始终是最新的。** 异步复制可能存在延迟。
- **误将个性化页面缓存在边缘。** 请在缓存键中包含正确的标头或 Cookie，或者绕过缓存。
- **将会话保存在本地内存中。** 实例缩容时会丢失会话。
- **用 EFS 来做 S3 更擅长的事情。** 对于静态内容，对象存储更便宜且扩展性更强。

## 考试重点

- 选择合适的缓存层：CloudFront、API Gateway 缓存、ElastiCache 或 DAX。
- 区分延迟加载与直写，以及 Redis 与 Memcached。
- 判断何时由只读副本解决问题，何时需要多可用区或缓存。
- 将存储类型（对象、块、文件）与工作负载需求匹配。
- 设计各层无状态且可独立扩展的多层架构。

## 总结

- 多层设计将 Web、应用和数据层分离，以实现独立扩展与安全控制。
- 在边缘 (CloudFront)、应用层 (ElastiCache)、DynamoDB (DAX) 和 API 层进行缓存。
- 延迟加载按需填充缓存。直写使缓存保持最新。TTL 限制过时时间。
- 只读副本异步扩展读取能力。多可用区提供故障转移。
- 对象、块和文件存储服务于不同的访问模式。
- 优先为每种访问模式选择专用的数据服务。
