---
id: dva3-l-1.3e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-2.1
lang: zh-hans
title: 其他数据存储：S3 对象、关系数据库与搜索
summary: 从代码中使用 Amazon S3（预签名 URL、分段上传、版本控制、生命周期）、RDS 与 Aurora 连接、用于搜索的 OpenSearch，以及根据访问模式选择存储。
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - presigned
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
  title: Amazon S3 multipart upload limits (Amazon S3)
  checked: 2026-12-23
  expect:
  - 48.8 TiB
  - maximum object size
- url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
  title: GetObject byte ranges (Amazon S3 API Reference)
  checked: 2026-12-23
  expect:
  - specified byte range
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
  title: Querying data in place with Amazon S3 Select (Amazon S3)
  checked: 2026-12-23
  expect:
  - no longer available to new customers
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-13
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
  title: Versioning workflows (Amazon S3)
  checked: 2026-12-13
  expect:
  - versioning
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
  title: Amazon RDS Proxy
  checked: 2026-12-13
  expect:
  - connection pool
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service?
  checked: 2026-12-13
  expect:
  - opensearch
---

:::brief 二进制上传导致关系型数据库备份窗口膨胀
一个文档门户网站允许用户上传最大 2 GB 的合同，共享一个有效期为一小时的下载链接，保留旧版本，将一年前的文件移动到更便宜的存储中，并搜索文档中的文本。元数据是关系型的，在客户、合同和发票之间存在联接 (joins)。每个需求都指向不同的数据存储。开发人员考试要求您根据**访问模式**选择存储，并编写使用它的代码。
:::

## 根据数据形态选择 S3、关系型数据库与搜索存储

### 根据访问模式选择存储

| 访问模式 | 适用服务 | 原因 |
|---|---|---|
| 任意规模的键值或文档查找，个位数毫秒级 | DynamoDB | 托管，可水平扩展 |
| 大型文件、图像、备份、日志、静态网站 | S3 | 对象存储，持久性极高 |
| 联接、跨多个表的事务、SQL 报表 | RDS 或 Aurora | 关系型引擎 |
| 全文搜索、模糊匹配、日志分析 | OpenSearch Service | 倒排索引，搜索查询 |
| 热数据的亚毫秒级读取 | ElastiCache 或 DAX | 内存中 |
| 用于许多实例的网络文件共享 | Amazon EFS | POSIX 文件系统 |

### 从代码中使用 Amazon S3

S3 在**存储桶** (buckets) 中存储**对象**（数据加元数据），并通过**键** (key) 进行寻址。没有真正的文件夹，只有包含 `/` 的键。强写后读一致性适用于所有操作。

- **预签名 URL**：带有使用签名者凭证制作的签名的 URL，以便没有 AWS 凭证的人可以在有限时间内 `GET` 或 `PUT` 一个对象。该 URL 的有效期为其配置的过期时间与签署它的凭证的生命周期中的较短者。如果您使用角色的临时凭证进行签名，则当这些凭证过期时，URL 将停止工作。预签名 URL 是让浏览器**直接上传到 S3** 的标准方式，因此大型文件不会经过您的 API 或 Lambda 函数（它们有有效负载限制）。
- **分段上传**：将大对象拆分为并行上传并可独立重试的部件，然后完成。将其用于大文件（建议从 100 MB 左右开始，单个 `PUT` 超过 5 GB 时必需）。SDK 传输管理器会自动完成此操作（boto3 中的 `upload_file`，CLI 中的 `aws s3 cp`）。未完成的上传会继续产生成本，直到中止，因此请添加生命周期规则以**中止未完成的分段上传**。 分段上传的单个对象最大为 48.8 TiB。
- **版本控制**：在存储桶上启用后，每次覆盖或删除都会保留旧版本。删除会添加一个**删除标记**，并且可以恢复以前的版本。版本控制可以防止意外删除和覆盖，并且是复制所必需的。
- **生命周期规则**：在 N 天后自动将对象**转换**为更便宜的存储类（例如 S3 Standard-IA、Glacier 类）、**过期**它们、过期旧的非当前版本以及中止未完成的上传。
- **事件通知**：S3 可以将事件（创建对象、删除对象）发送到 Lambda、SQS、SNS 或 EventBridge，当文件到达时开始处理。
- **加密**默认处于开启状态 (SSE-S3)。SSE-KMS 提供密钥控制和审计跟踪（参见安全课程）。
- **选择您读取的内容**：`Range` 标头读取对象的一部分。GetObject 每次请求可以读取一个字节范围。S3 Select 过滤受支持对象中的记录，已经使用此功能的客户可以继续使用。

### 关系数据库：RDS 和 Aurora

Amazon RDS 运行托管的关系型引擎（PostgreSQL、MySQL、MariaDB、Oracle、SQL Server、Db2）。**Amazon Aurora** 是 AWS 构建的兼容 MySQL 和 PostgreSQL 的引擎，跨三个可用区共享存储，最多支持 15 个只读副本且故障转移速度快。两者都为您提供备份、修补和**多可用区**高可用性。**只读副本**扩展读取（采用异步复制，因此读取可能略微陈旧）。开发人员需处理：

- **连接**：客户端使用 DNS 终端节点、用户名和密码（或 IAM 数据库身份验证，或来自 Secrets Manager 的密文）。请将密码保留在代码之外。
- **连接池**：每个 Lambda 环境都会打开自己的连接，数百个并发环境可能会耗尽数据库的连接限制。**Amazon RDS Proxy** 维护一个连接池并在其上多路复用您的客户端。它还可以强制实施 IAM 身份验证并缩短故障转移时间。
- **模式更改和迁移**属于您的部署管道，而不属于应用程序的启动代码。
- **Aurora Serverless** 和 **RDS Data API** 允许您通过 HTTPS 运行 SQL 而无需管理连接，这从 Lambda 中非常有用。

### Amazon OpenSearch Service

Amazon OpenSearch Service 是一个托管的搜索和分析引擎（开源 OpenSearch 项目）。您将 JSON 文档发送到**索引**中，并使用全文、模糊、过滤和聚合查询对其进行查询。它用于搜索框、日志和指标分析以及可观测性。它**不是**主数据库：将其用作派生存储，从记录系统保持同步，例如通过读取 DynamoDB Streams 并为每个更改建立索引的 Lambda 函数。访问受到 IAM 签名请求、精细访问控制和 VPC 放置的限制。

### 数据生命周期

在每个存储中规划数据生命周期：DynamoDB **TTL** 用于使项目过期，S3 **生命周期**规则用于转换和过期对象，RDS 具有保留期和快照的**自动备份**，以及 OpenSearch 索引轮换或**索引状态管理**以删除旧索引。

**在写入后立即从副本读取。** 复制延迟可能会显示陈旧数据。当您需要自己的写入时，请从写入者处读取。

## 将大对象存放在 S3 并在数据库仅保留元数据

门户网站的流程：

1. 浏览器向 API 请求上传 URL。API 返回预签名的 `PUT`。
2. 浏览器将 2 GB 文件直接上传到 S3。
3. S3 发出 `ObjectCreated` 事件，启动 Lambda 函数以提取文本并在 OpenSearch 中为其建立索引，并将元数据写入 Aurora。
4. 共享链接是另一个预签名 URL，这次是有效期为一小时的 `GET`。

使用 boto3 创建预签名 URL：

```python
import boto3
from botocore.config import Config

s3 = boto3.client("s3", config=Config(signature_version="s3v4"))

upload_url = s3.generate_presigned_url(
    "put_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf",
            "ContentType": "application/pdf"},
    ExpiresIn=900,                      # 15 minutes
)

share_url = s3.generate_presigned_url(
    "get_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf"},
    ExpiresIn=3600,                     # one hour
)
```

使用 CLI v2，快速生成预签名下载链接：

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

启用版本控制和生命周期策略，以移动旧文件并进行清理：

```bash
aws s3api put-bucket-versioning --bucket contracts-prod \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod \
  --lifecycle-configuration '{
    "Rules": [{
      "ID": "age-out",
      "Status": "Enabled",
      "Filter": {"Prefix": ""},
      "Transitions": [{"Days": 365, "StorageClass": "GLACIER"}],
      "NoncurrentVersionExpiration": {"NoncurrentDays": 90},
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }]
  }'
```

通过 RDS Proxy 从 Lambda 连接到 Aurora，使用密文而不是硬编码密码（参见密文课程）。在处理程序外部创建连接以重用它，并让代理吸收连接数。

最后，保持搜索索引同步：表流上或 S3 事件上的函数使用 SigV4 签名请求调用 OpenSearch 的 `_bulk` 或索引 API。如果索引丢失，请从记录系统重建它。

:::predict 为何使用 S3 预签名 URL 直传文件，而不是让大文件穿过 API Gateway 和 Lambda？
预签名 URL 允许客户端凭借受限临时权限直传 S3，避免载荷大小限制与额外计算成本。
:::

:::warning 避免把大型媒体 BLOB 直接写入事务表
- **通过 API Gateway 或 Lambda 流式传输大型上传。** 有效负载限制和成本会导致失败。请从客户端使用预签名 URL 或分段上传。
- **由短生命周期凭证签署的预签名 URL。** 当角色会话结束时，链接会失效，这比 `ExpiresIn` 更早。
- **用于共享的公共存储桶。** 使用预签名 URL 或 CloudFront 签名 URL。保持阻止公共访问处于启用状态。
- **永不中止分段上传。** 孤立的部件会产生费用。请添加生命周期规则。
- **Lambda 实例群直接连接到 RDS。** 大规模连接耗尽。请使用 RDS Proxy。
- **将 OpenSearch 用作主存储。** 它是派生数据。将真实数据源保留在别处。
:::

:::exam-lens 按访问模式选择恰当的 AWS 数据存储
- 将访问模式匹配到存储，包括将 OpenSearch 用于搜索需求，以及将 Aurora 或 RDS 用于关系需求。
- 在 S3 场景中正确使用预签名 URL、分段上传、版本控制和生命周期规则。
- 识别 RDS Proxy 作为解决 Lambda 连接耗尽问题的方案。
- 了解只读副本用于读取扩展，多可用区用于高可用性。
- 规划数据生命周期：TTL、生命周期规则、备份保留。

核心要点：

- 根据访问模式选择存储：DynamoDB、S3、RDS 或 Aurora、OpenSearch、内存缓存。
- 面向开发人员的 S3 特性：预签名 URL、分段上传、版本控制、生命周期、事件。
- RDS Proxy 为无服务器客户端池化连接。副本扩展读取，多可用区提供故障转移。
- OpenSearch 是一个由真实数据源提供支持的搜索引擎。
- 每个存储都需要保留和生命周期计划。
:::
