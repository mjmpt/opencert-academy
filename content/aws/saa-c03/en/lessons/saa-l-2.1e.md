---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Multi-tier design, caching, edge acceleration and read replicas"
summary: "Design multi-tier architectures and apply caching, content delivery, read replicas and the right storage type for each layer."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-11-23
    expect: ["edge location"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache?"
    checked: 2026-11-23
    expect: ["elasticache"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with DB instance read replicas"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/AmazonEBS.html
    title: "Amazon EBS"
    checked: 2026-11-23
    expect: ["ebs"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Welcome.html
    title: "What is Amazon S3?"
    checked: 2026-11-23
    expect: ["object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A news website serves millions of readers. The home page is assembled on every request from a relational database that is running at 90 percent CPU. Images are stored on the web servers' local disks, so a new server has to copy them before it can serve. Readers in Asia complain of slow pages while the servers sit in Ireland. You are asked to apply caching at several layers, move static content to the right storage and take read load off the database.

## What you need to know

### Multi-tier architecture

A multi-tier design separates responsibilities into layers: presentation (web), application (business logic) and data. Each tier can scale, be secured and be changed separately. Typical AWS mapping: CloudFront and ALB at the edge and entry, EC2, containers or Lambda in the application tier, and RDS, Aurora or DynamoDB in the data tier, with caches between them. Put each tier in its own subnets and let only the tier above it connect, using security group references.

### Caching strategies

Caching stores a copy of data closer to the consumer or in a faster medium. Caching can sit at several layers:

| Layer | Service | What it caches |
|---|---|---|
| Browser and edge | CloudFront | Static and dynamic web content at edge locations worldwide |
| API | API Gateway cache | Responses of REST API methods, with a TTL |
| Application | ElastiCache for Redis OSS or Valkey, ElastiCache for Memcached | Query results, session data, computed fragments |
| DynamoDB | DynamoDB Accelerator (DAX) | Microsecond reads for DynamoDB without changing the data model |
| Database | Read replicas, Aurora replicas | Not a cache, but offloads reads |

Strategies to know:

- **Lazy loading (cache-aside)**: the application checks the cache, and on a miss reads the database and fills the cache. Only requested data is cached, but a miss costs three trips and data can become stale.
- **Write-through**: every write goes to the cache and the database, so the cache stays current but holds data that may never be read.
- **TTL (time to live)**: expires entries to bound staleness.

ElastiCache offers Redis OSS/Valkey (rich data types, persistence, replication, Multi-AZ failover, pub/sub) and Memcached (simple, multithreaded, no replication). Choose Redis-compatible engines for most designs and Memcached for simple, horizontally partitioned caches.

### Edge acceleration with CloudFront

Amazon CloudFront is a content delivery network. Requests are routed to the nearest edge location. It caches content by cache key, controlled by cache policies, TTLs and invalidations. It supports HTTPS, WAF, signed URLs, Lambda@Edge and CloudFront Functions for lightweight request logic, and origin failover between two origins. It accelerates dynamic content too, because connections to the origin travel on the AWS network. AWS Global Accelerator (covered in the network lessons) is the alternative for non-HTTP or static-IP needs.

### Read replicas

A **read replica** is a copy of a database that serves read traffic. RDS supports read replicas for MySQL, MariaDB, PostgreSQL, Oracle and SQL Server, including cross-Region replicas. Replication is asynchronous, so replicas can lag, and an application must tolerate slightly stale reads. Read replicas scale reads, not writes, and they can be promoted to standalone databases (a possible disaster recovery step). Aurora has Aurora Replicas that share the same storage volume, which gives lower replication lag, and they act as failover targets. The application needs separate endpoints: the writer endpoint for writes and a reader endpoint that balances reads. A **Multi-AZ standby** is different: it is for availability and does not serve reads in a standard RDS Multi-AZ instance deployment.

### Storage types and characteristics

| Type | Service | Access | Typical use |
|---|---|---|---|
| Object | Amazon S3 | HTTP API, unlimited scale, per-object | Images, media, backups, data lakes, static websites |
| Block | Amazon EBS, instance store | Attached to one instance (EBS Multi-Attach in limited cases) | Boot volumes, databases, low-latency random IO |
| File | Amazon EFS, Amazon FSx | Shared by many clients over NFS or SMB | Shared content, home directories, lift-and-shift apps |

Moving user images from instance disks to S3 (and serving them through CloudFront) removes state from the web tier and allows free scaling.

### Purpose-built services

Pick the data service that matches the access pattern: DynamoDB for key-value at scale, ElastiCache for in-memory, OpenSearch Service for search, Redshift for analytics, Neptune for graphs, Timestream for time series. Avoid forcing everything into one relational database.

## How it works in practice

Improve the news site:

1. Put CloudFront in front of the ALB with a cache policy that caches the home page for 60 seconds and images for a day. Origin: S3 for images (with OAC) and ALB for pages.
2. Move images to S3 and update the application to write there. Remove local disk dependence.
3. Add an ElastiCache for Redis cluster. The application caches the home page query result with a 30 second TTL using lazy loading.
4. Add two RDS read replicas in different AZs. Send report and search queries to the replica endpoints.
5. Store sessions in ElastiCache, so any web server can serve any reader.
6. Monitor `CacheHitRate` in CloudFront, `CacheHits` and `Evictions` in ElastiCache and `ReplicaLag` in RDS.

A lazy loading snippet:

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

Create a read replica from the CLI:

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## Common pitfalls

- **Caching without an invalidation plan.** Users see stale content. Use TTLs and targeted invalidations.
- **Using read replicas for high availability.** Multi-AZ is for failover. Replicas are for read scale (though they can be promoted).
- **Assuming replicas are always current.** Asynchronous replication can lag.
- **Caching personalized pages at the edge by mistake.** Include the right headers or cookies in the cache key, or bypass the cache.
- **Keeping sessions in local memory.** A scaled-in instance loses them.
- **Choosing EFS for what S3 does better.** Object storage is cheaper and scales further for static content.

## Exam focus

- Choose the caching layer: CloudFront, API Gateway cache, ElastiCache or DAX.
- Differentiate lazy loading and write-through, and Redis versus Memcached.
- Decide when read replicas help, and when Multi-AZ or caching is the answer.
- Match storage types (object, block, file) to workload needs.
- Design multi-tier architectures where tiers are stateless and separately scalable.

## Summary

- Multi-tier designs separate web, application and data layers for independent scaling and security.
- Cache at the edge (CloudFront), in the application (ElastiCache), for DynamoDB (DAX) and at the API.
- Lazy loading fills the cache on demand. Write-through keeps it current. TTL bounds staleness.
- Read replicas scale reads asynchronously. Multi-AZ provides failover.
- Object, block and file storage serve different access patterns.
- Prefer purpose-built data services for each access pattern.
