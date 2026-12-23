---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Multi-tier design, caching, edge acceleration and read replicas"
summary: "Choose an edge, application or database read path based on latency, freshness and the risk of sharing the wrong response."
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

:::brief A product launch overloads the store's read path
A retailer serves product photos, inventory estimates and a signed-in order page through one application tier. An international launch increases latency and fills the database's connection pool. The change ticket asks for faster public catalog reads while preserving the newest inventory at checkout and keeping every order page scoped to its customer.
:::

## Choose where repeated requests can share work

An edge cache can return an object near the user without a trip to the origin. Put public, versioned catalog images on a CloudFront behavior with a suitable cache policy and origin. An application cache, such as Amazon ElastiCache, can reuse a database result or an expensive computation for repeated backend requests. An RDS DB instance read replica can run queries against a copy of the database. Those mechanisms remove different work from the origin. Ask whether the public HTTP response, the computed object or the full query needs to be reused.

| Request | Read path | Freshness or sharing decision |
|---|---|---|
| A catalog image with a version in its path | CloudFront with an S3 origin | Clients can share exactly the same bytes until a new version is published |
| Public product details that tolerate brief staleness | Application cache on ElastiCache | Invalidate or let a configured TTL expire after a catalog change |
| An internal report scanning many orders | RDS read replica | Timestamp the report and confirm the replica lag is acceptable |
| Confirm inventory and create an order | Primary transactional data store | Use current stock and record the reservation atomically |
| View the signed-in customer's order | Authenticated application request | Keep authorization at the application and use a behavior with caching disabled |

Independent tiers can scale separately. For example, a small fleet of application workers can serve fewer requests after CloudFront caches the image objects. An internal report can run on a read replica without sharing the writer's query execution capacity. The request to reserve inventory still goes to the transaction path. A read from a cache is a poor basis for selling an item if that value can remain available after the last unit is reserved.

## Design a CloudFront cache key and origin request together

A CloudFront cache policy defines which request values participate in the cache key and the allowed object lifetime. An origin request policy can forward additional values to the origin without using them to distinguish cached responses. If a country query parameter changes the catalog response, include it in the cache key for that behavior or use separate paths for country variants. If a marketing campaign parameter does not change the page, excluding it from the key avoids storing many copies of identical data. Check query string, header and cookie choices against the origin's actual response.

For signed-in order status, use a behavior with caching disabled and configure the required origin request handling for authentication. Disabling caching does not configure forwarding by itself. Check the behavior's origin request policy and verify that the application actually receives the necessary authentication information. Also check path matching so the protected route uses the intended behavior. If the origin serves a private response, make sure no other shared cache on the path is allowed to reuse it across users. A positive minimum TTL on a cache policy can cause CloudFront to cache objects even when the origin requests no caching. Use a policy whose limits and behavior match the application.

AWS documents the ID of the managed [CachingDisabled policy](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled). Inspect that actual vendor policy using the read-only [get-cache-policy command](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html). Use configured AWS CLI v2 credentials with permission to read the policy. This retrieves the policy definition independently of which distribution behavior uses it.

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

All three TTL values for this policy are zero. Examine the distribution's behavior configuration separately to confirm the actual policy ID and target origin. In a sandbox, request a versioned catalog asset repeatedly through the same CloudFront distribution and compare the edge cache status and origin request count. Origin logs or metrics give a second observation when requests go through different locations. Use two synthetic users to check the order page. Verify that each receives only its own records, with a rejection if it requests someone else's sample order. Do not retain authentication headers or cookie values in shared exercise logs.

## Bound the cost of a cold application cache

The [ElastiCache Memcached caching guide](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) gives a lazy loading pseudocode example. This adaptation looks up public product text by market and ID. The cache's lifetime is a training value that the business can adjust to its public catalog freshness requirement. It assumes the application has already decided which items can be shared publicly.

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

A miss costs both a cache lookup and a database query, and may add a cache write. If products are rarely requested twice within their TTL, there may be little reuse. A cold cache causes many misses when replacing a node or releasing a new key version. Cap concurrent database reads and avoid setting the expiry of a whole hot catalog at exactly the same instant. When a product description changes, either update or invalidate the cached record and define what a short failure in that cache update means. Include timers and observable miss rates rather than assuming an invalidation can never fail.

Test one common product and one rarely requested product. First read each with an empty training cache. Repeat the reads and compare database query counts. Then change the common product description at the source, check its remaining lifetime in the cache and inspect the response after the chosen update or invalidation. If the business accepts a two-minute catalog delay, the team can estimate whether the configured TTL and the rest of the response path meet that window. Check both markets when invalidating a product because each market can have a distinct key.

## Keep freshness visible when offloading database queries

An RDS DB instance read replica receives changes asynchronously. Use it for reporting and other reads that can tolerate lag. A customer who just submitted an order may need to read from the writer to see confirmation immediately, even when other reads go to a replica. Track replica lag and the age of the record visible to the user. For a dashboard, display a refresh timestamp and define the maximum allowable delay. Choose a response if lag exceeds it, such as delaying a report or presenting the last completed result with its timestamp.

A successful performance change should report both latency and correctness. Record the origin request count, application cache hit rate, database write latency and read replica lag before and after the sandbox rollout. Then update one product and place a synthetic order while observing the public catalog, the signed-in order page and the report. The resulting evidence allows the team to explain which layer served each request and when a change became visible.

:::exam-lens Match the freshness requirement to the layer that answers
CloudFront removes trips to the origin for reusable HTTP responses. ElastiCache avoids repeated computation or queries in the application. An RDS read replica serves read queries from an asynchronously replicated copy. Use the write path to make the current inventory decision and verify personalized behavior separately from public caching.
:::
