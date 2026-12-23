---
id: dva3-l-1.3e
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.3, dva3-2.1]
lang: en
title: "Other data stores: S3 objects, relational databases and search"
summary: Using Amazon S3 from code (presigned URLs, multipart upload, versioning, lifecycle), RDS and Aurora connections, OpenSearch for search, and choosing a store by access pattern.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
    title: "Sharing objects with presigned URLs (Amazon S3)"
    checked: 2026-12-13
    expect: ["presigned"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits (Amazon S3)"
    checked: 2026-12-23
    expect: ["48.8 TiB", "maximum object size"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
    title: "GetObject byte ranges (Amazon S3 API Reference)"
    checked: 2026-12-23
    expect: ["specified byte range"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select (Amazon S3)"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-12-13
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
    title: "Versioning workflows (Amazon S3)"
    checked: 2026-12-13
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-13
    expect: ["connection pool"]
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
    title: "What is Amazon OpenSearch Service?"
    checked: 2026-12-13
    expect: ["opensearch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Binary uploads bloat the relational database backup window
A document portal lets users upload contracts of up to 2 GB, share a download link that works for one hour, keep old versions, move files older than a year to cheaper storage, and search inside document text. The metadata is relational, with joins between customers, contracts and invoices. Each need points at a different data store. The developer exam expects you to pick the store from the **access pattern**, and to write the code that uses it.
:::

## Match S3, relational databases, and search stores to data shapes

### Choosing a store from the access pattern

| Access pattern | Fits | Why |
|---|---|---|
| Key-value or document lookups at any scale, single-digit millisecond | DynamoDB | Managed, scales horizontally |
| Large files, images, backups, logs, static sites | S3 | Object storage, very durable |
| Joins, transactions across many tables, SQL reporting | RDS or Aurora | Relational engine |
| Full-text search, fuzzy matching, log analytics | OpenSearch Service | Inverted index, search queries |
| Sub-millisecond reads of hot data | ElastiCache or DAX | In-memory |
| Network file share for many instances | Amazon EFS | POSIX file system |

### Amazon S3 from code

S3 stores **objects** (data plus metadata) in **buckets**, addressed by a **key**. There are no real folders, only keys with `/` in them. Strong read-after-write consistency applies to all operations.

- **Presigned URLs**: a URL that carries a signature made with the credentials of the signer, so someone without AWS credentials can `GET` or `PUT` one object for a limited time. The URL is valid for the shorter of its configured expiry and the lifetime of the credentials that signed it. If you sign with a role's temporary credentials, the URL stops working when those credentials expire. A presigned URL is the standard way to let a browser **upload directly to S3**, so large files do not pass through your API or Lambda function (which have payload limits).
- **Multipart upload** splits an object into parts that can be uploaded in parallel and retried individually. A single `PUT` accepts up to 5 GB. AWS lists a maximum object size of 48.8 TiB for multipart uploads. The SDK transfer managers can choose multipart automatically (`upload_file` in boto3, `aws s3 cp` in the CLI). Incomplete uploads keep costing storage until aborted, so configure an appropriate lifecycle rule to **abort incomplete multipart uploads**.
- **Versioning**: when enabled on a bucket, every overwrite or delete keeps the old version. A delete adds a **delete marker** and the previous version can be restored. Versioning protects against accidental deletion and overwrite, and it is required for replication.
- **Lifecycle rules**: automatically **transition** objects to cheaper storage classes (for example S3 Standard-IA, Glacier classes) after N days, **expire** them, expire old non-current versions and abort incomplete uploads.
- **Event notifications**: S3 can send events (object created, removed) to Lambda, SQS, SNS or EventBridge, which starts processing when a file arrives.
- **Encryption** is on by default (SSE-S3). SSE-KMS gives key control and an audit trail (see the security lessons).
- **Choose what you read.** `GetObject` with `Range` can read one byte range per request. S3 Select filters records inside a supported object and remains available to customers already using it.

### Relational databases: RDS and Aurora

Amazon RDS runs managed relational engines (PostgreSQL, MySQL, MariaDB, Oracle, SQL Server, Db2). **Amazon Aurora** is the AWS-built MySQL and PostgreSQL compatible engine with shared storage across three Availability Zones, up to 15 read replicas and fast failover. Both give you backups, patching and **Multi-AZ** high availability. **Read replicas** scale reads (with asynchronous replication, so reads may be slightly stale). Developers handle:

- **Connections**: a client uses a DNS endpoint, user and password (or IAM database authentication, or a secret from Secrets Manager). Keep the password out of the code.
- **Connection pooling**: each Lambda environment opens its own connection, and hundreds of concurrent environments can exhaust the database's connection limit. **Amazon RDS Proxy** maintains a pool of connections and multiplexes your clients over it. It also can enforce IAM authentication and reduce failover time.
- **Schema changes and migrations** belong to your deployment pipeline, not the application's startup code.
- **Aurora Serverless** and the **RDS Data API** let you run SQL over HTTPS without managing connections, useful from Lambda.

### Amazon OpenSearch Service

Amazon OpenSearch Service is a managed search and analytics engine (the open-source OpenSearch project). You send JSON documents into an **index** and query them with full-text, fuzzy, filtered and aggregated queries. It is for search boxes, log and metric analysis, and observability. It is **not** a primary database: use it as a derived store, kept in sync from the system of record, for example by a Lambda function reading DynamoDB Streams and indexing each change. Access is restricted by IAM-signed requests, fine-grained access control and VPC placement.

### Data lifecycle

Plan data lifecycle in every store: DynamoDB **TTL** to expire items, S3 **lifecycle** rules to transition and expire objects, RDS **automated backups** with a retention period and snapshots, and OpenSearch index rotation or **index state management** to delete old indices.

**Reading from a replica right after a write.** Replication lag can show stale data. Read from the writer when you need your own write.

## Store large objects in S3 and keep metadata in the database

The portal's flow:

1. The browser asks the API for an upload URL. The API returns a presigned `PUT`.
2. The browser uploads the 2 GB file straight to S3.
3. S3 emits an `ObjectCreated` event that starts a Lambda function to extract text and index it in OpenSearch, and writes metadata to Aurora.
4. A share link is another presigned URL, this time a `GET` valid for one hour.

Create the presigned URLs with boto3:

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

With the CLI v2, a quick presigned download link:

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

Turn on versioning and a lifecycle policy that moves old files and cleans up:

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

Connect to Aurora from Lambda through RDS Proxy, using a secret rather than a hard-coded password (see the secrets lesson). Create the connection outside the handler to reuse it, and let the proxy absorb the connection count.

Finally, keep the search index in sync: a function on the table's stream or on the S3 event calls the OpenSearch `_bulk` or index API with a SigV4-signed request. If the index is lost, rebuild it from the system of record.

:::predict Why use an S3 presigned URL for user file uploads instead of routing large files through API Gateway and Lambda?
Presigned URLs let clients upload directly to S3 with scoped temporary permissions, avoiding payload size limits and extra compute cost.
:::

:::warning Avoid storing large media blobs directly inside transactional tables
- **Streaming large uploads through API Gateway or Lambda.** Payload limits and cost make that fail. Use presigned URLs or multipart upload from the client.
- **Presigned URL signed by short-lived credentials.** The link dies when the role session ends, earlier than `ExpiresIn`.
- **Public bucket for sharing.** Use presigned URLs or CloudFront signed URLs. Keep Block Public Access on.
- **Never aborting multipart uploads.** Orphaned parts cost money. Add the lifecycle rule.
- **A Lambda fleet connecting straight to RDS.** Connection exhaustion at scale. Use RDS Proxy.
- **Using OpenSearch as the primary store.** It is derived data. Keep the source of truth elsewhere.
:::

:::exam-lens Select the right AWS data store for each access pattern
- Match the access pattern to the store, including OpenSearch for search and Aurora or RDS for relational needs.
- Use presigned URLs, multipart upload, versioning and lifecycle rules correctly in S3 scenarios.
- Recognize RDS Proxy as the answer to Lambda connection exhaustion.
- Know read replicas are for read scaling and Multi-AZ for availability.
- Plan data lifecycle: TTL, lifecycle rules, backup retention.

Key takeaways:

- Choose the store from the access pattern: DynamoDB, S3, RDS or Aurora, OpenSearch, in-memory caches.
- S3 features for developers: presigned URLs, multipart upload, versioning, lifecycle, events.
- RDS Proxy pools connections for serverless clients. Replicas scale reads, Multi-AZ provides failover.
- OpenSearch is a search engine fed from the source of truth.
- Every store needs a retention and lifecycle plan.
:::
