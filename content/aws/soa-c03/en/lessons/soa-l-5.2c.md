---
id: soa-l-5.2c
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.2]
lang: en
title: "Configuring Amazon CloudFront and AWS Global Accelerator for content and service delivery"
summary: "CloudFront edge caching with TTL and cache headers, invalidation and versioned files, and Global Accelerator static IP addresses for non-web services that need fixed addresses."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-08
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Expiration.html
    title: "Managing how long content stays in the cache (expiration)"
    checked: 2026-12-08
    expect: ["Minimum TTL", "Cache-Control", "Default TTL"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Invalidation.html
    title: "Invalidate files to remove content"
    checked: 2026-12-08
    expect: ["Pay for file invalidation", "versioned file names"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-08
    expect: ["Global Accelerator", "static IP"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A media company serves product images and a downloadable catalog from an S3 bucket. Users in Asia report that a corrected catalog file still shows the old prices an hour after the fix. The same team also runs a game server, and players want one fixed address that does not change when the service moves between Regions. Your change window is Friday. You must fix the stale cache, set the cache lifetime for each content type, and choose between CloudFront and Global Accelerator for the game server.

This lesson covers content and service delivery in Domain 5.2. Amazon CloudFront is a content delivery network (CDN) that caches content at edge locations close to viewers. AWS Global Accelerator gives you static IP addresses that route traffic over the AWS global network to endpoints in the nearest Region. The two services solve different problems, and the exam often asks which one fits a stated need.
:::

## What you need to know

### How CloudFront serves content

CloudFront delivers your content through a worldwide network of data centers called edge locations. When a user requests content that you serve with CloudFront, the request routes to an edge location. If the content is in that edge location's cache, CloudFront delivers it immediately. If it is not, CloudFront retrieves it from an origin that you define, such as an S3 bucket, a media packaging channel, or an HTTP server. The origin is the source of truth. The cache is a copy that expires.

### Cache lifetime: TTL and headers

The cache lifetime comes from three cache behavior settings: Minimum TTL, Maximum TTL, and Default TTL. The expiration page says you can change the cache duration for all files that match a path pattern by changing these settings for a cache behavior. To set the duration for one file, the origin can add a `Cache-Control` header with the `max-age` or `s-maxage` directive, or an `Expires` header. The page also states that when you do not use a cache policy, the default TTL is 24 hours.

The cache policy is the recommended place to manage duration. A cache policy that sets a short Default TTL on the catalog path shortens the window in which stale content can be served. An origin header can also set the duration for an individual file, so check both places when the team says a fix did not reach users.

### Invalidation and versioned file names

An invalidation removes a file from CloudFront edge caches before it expires. The invalidation page describes two approaches: invalidating files, and using versioned file names. You pay for file invalidation. A versioned file name, such as `catalog-v42.json`, avoids the question entirely, because the new name is a new cache key, and the old file expires on its own. Use versioned names for files that change often, and invalidation for a one-time correction.

### Global Accelerator

AWS Global Accelerator provides static IP addresses that are anycast from the AWS edge network. By default, it gives you two static IPv4 addresses for an accelerator. A standard accelerator directs traffic over the AWS global network to endpoints in the nearest Region for the client. A custom routing accelerator maps traffic to specific destinations. Global Accelerator is not a cache. It suits a client that needs a fixed IP address and routing over the AWS global network, such as a game server. Confirm that the protocol your service uses is supported before you choose it.

### Comparison

| Need | Service | Why |
|---|---|---|
| Cache web content near viewers | CloudFront | Edge cache with TTL and headers |
| Remove a stale file quickly | CloudFront invalidation | Removes the cached copy before expiry |
| Change a file often | CloudFront versioned file names | New name, new cache key |
| Fixed IP address for a non-web service | Global Accelerator | Static anycast IP addresses |
| Logs for each viewer request | CloudFront standard logs | Access logs for each request |

## How it works in practice

Check the current cache settings for the catalog path before you change anything. The command below lists the cache policies in the account, and the distribution configuration shows which policy each behavior uses.

```bash
aws cloudfront list-cache-policies --type custom
aws cloudfront get-distribution-config --id E2EXAMPLE12345 \
  --query 'DistributionConfig.CacheBehaviors.Items[].{Path:PathPattern,Policy:CachePolicyId}'
```

If the catalog path uses a long Default TTL, set a shorter one in a custom cache policy and attach it to that behavior. The change is a configuration update, so it propagates to edge locations over time.

For the stale file, create an invalidation for the one path. The path below is an example. Invalidation applies to the current file, so use it as a one-time fix.

```bash
aws cloudfront create-invalidation \
  --distribution-id E2EXAMPLE12345 \
  --paths "/catalog/catalog.json"
```

Keep the invalidation ID from the output. Check the status with `aws cloudfront get-invalidation --distribution-id E2EXAMPLE12345 --id I2EXAMPLE` until it reports completed.

For the future, change the publishing job so that the catalog file has a version in its name, such as `catalog-2026-12-11-1.json`, and update the link that the site uses. The old files expire on their own. This removes the need for a manual invalidation on each release.

For the game server, create a Global Accelerator accelerator and attach the endpoint group for the Regions that host the servers. The static IP addresses are the values that clients use. This avoids a DNS change when a server moves, because the client keeps the same IP address.

```bash
aws globalaccelerator create-accelerator \
  --name game-servers \
  --ip-address-type IPV4 \
  --enabled
```

Check the static IP addresses in the output and record them in the runbook. Add a listener for the port your game uses and endpoint groups for each Region before you move players.

Finally, turn on CloudFront standard logs for the distribution if they are not on. The access logs record each viewer request, which lets you check whether the old file was served after the invalidation finished.

:::warning Common pitfalls
- **Expecting an invalidation to be the only fix.** An origin header can set a longer lifetime, so check the headers when the stale content returns.
- **Leaving a long Default TTL on a file that changes often.** Use a short TTL or a versioned file name.
- **Using invalidation on every release.** Versioned file names avoid the cost and the wait.
- **Choosing CloudFront for a game server that needs a fixed IP address.** CloudFront caches web content. Global Accelerator gives static IP addresses.
- **Assuming Global Accelerator caches content.** It routes traffic. It does not store copies of your files.
- **Checking the change in one place only.** Check the cache behavior, the cache policy and the origin headers together.
:::

:::predict A CloudFront object remains stale after the origin file was replaced. The object uses a long cache lifetime and no invalidation was requested. Which supported correction fits this incident?
Use a versioned object name for the changed content and update the page to reference it, or submit a targeted invalidation when the existing path must remain. Replacing origin bytes alone does not immediately remove cached copies.
:::

:::exam-lens Exam focus
- Match CloudFront to web content caching and Global Accelerator to fixed IP addresses for non-web services.
- Explain the cache lifetime settings: Minimum, Maximum and Default TTL, plus Cache-Control and Expires headers at the origin.
- Choose invalidation for a one-time correction and versioned file names for content that changes often.
- Know that CloudFront standard logs record each viewer request, which helps confirm what users received.
- Explain that Global Accelerator static IP addresses stay the same when endpoints change Region.
:::

## Summary

- CloudFront caches content at edge locations and fetches missing content from the origin.
- Cache duration comes from TTL settings in the cache behavior and from Cache-Control or Expires headers at the origin.
- Invalidation removes a cached file before it expires, and you pay for file invalidation. Versioned file names avoid it.
- Global Accelerator gives static anycast IP addresses and routes traffic over the AWS global network.
- Standard logs in CloudFront record each viewer request, which is the evidence for a stale-content investigation.
