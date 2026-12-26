---
id: awsscs-l-018
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: en
title: Protect origins and control abusive request rates
summary: Combine edge rate controls with origin access restrictions so public clients
  cannot bypass the intended inspection point.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - exceed a specified number of requests in a single minute
  - you can associate it with your resources to begin providing protection for them
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - origin server stores the original, definitive version
  - keeping objects private and controlling who accesses them
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A ticketing company sees automated bursts against its search API during a popular event sale. CloudFront serves the public hostname, AWS WAF is associated with the distribution, and an Application Load Balancer still has a public DNS name. The security team needs to reduce abusive request pressure while ensuring that clients cannot reach the origin without passing through the edge controls.
:::

## What you need to know

### Rate controls are request controls

AWS WAF supports rules that count or block requests that meet matching criteria and exceed a specified request rate in a single minute. A rate-based rule is useful for detecting high-volume behavior against a whole application or a narrower route. The rate threshold is a control input, not a universal definition of abuse. A busy search page may have a different normal rate from a login endpoint. Set thresholds from observed traffic, business behavior, and incident requirements.

The aggregation criteria affect what the rule treats as a requester. If traffic is grouped too broadly, many users behind shared network infrastructure can be treated together. If grouping is too narrow, an abusive client may spread activity across many identities or request shapes. Select criteria based on the architecture and the trusted source of client identity. Do not trust a client-supplied forwarding header unless the edge overwrites or validates it as designed.

Rate limiting is not authentication, authorization, or complete DDoS mitigation. It can help manage application-layer request patterns, but sophisticated distributed traffic may vary source addresses, and large network-layer attacks require appropriate DDoS protections and service architecture. A block action can affect real users, so test in count mode and examine the clients and paths that would be affected.

### Keep the origin behind the edge

CloudFront uses an origin as the definitive source when content is not available in a suitable edge cache. If that origin is directly reachable, a client can send traffic to it without traversing CloudFront and the associated WAF. An edge ACL then covers only one route into the application. Security design must verify that the origin accepts requests only through the intended distribution or from explicitly approved sources.

For an Amazon S3 origin, private content controls and CloudFront origin access mechanisms can limit direct object access. For a custom origin such as a load balancer, restrict inbound reachability and validate the origin request path. The exact design depends on whether the service is internet-facing, how health checks operate, and which administrative paths must remain available. Avoid controls that trust a reusable public header value as the only proof of CloudFront origin, since clients can forge ordinary headers unless the design protects that secret and rotates it.

### Understand caching and dynamic routes

CloudFront caching can reduce requests that reach an origin, but cache behavior must match the data and application semantics. Public static assets are often cacheable. Personalized responses, authenticated APIs, and rapidly changing records may need different cache policies or no caching. A WAF rule evaluates requests at the protected resource; it is not replaced by a cache hit. Do not assume a cached response means the request was never evaluated by edge controls.

Protecting only a high traffic path can leave other routes exposed. Inventory hostnames, behaviors, API paths, alternate origins, and direct origin records. Consider whether a second distribution or legacy hostname bypasses the intended ACL. A DNS change alone does not close an origin that remains publicly addressable.

| Design element | Security purpose | Validation |
|---|---|---|
| WAF rate-based rule | Detect or limit high request rates matching defined criteria | Compare count-mode matches with normal peak traffic |
| CloudFront association | Apply the selected web ACL to the distribution | Confirm the intended distribution and scope |
| Origin access restriction | Prevent direct traffic from bypassing the edge | Attempt controlled direct-origin access from an approved test source |
| Cache behavior | Reduce origin load for suitable content | Confirm that private or dynamic responses are not shared incorrectly |
| Shield protections | Address DDoS threats beyond a single application rule | Confirm the service and response plan match the threat model |

## How it works in practice

The security engineer first lists the storefront distribution, API behaviors, load balancer, and any DNS records that resolve directly to the origin. They review the load balancer security group and listener path, then create a controlled test from an approved network to determine whether direct access succeeds. They do not test against unrelated production tenants. If direct reachability exists, they plan an origin restriction that permits CloudFront-originated traffic and required health checks while removing broad public access.

For the API rate rule, the team begins with a count action and a threshold based on known peak traffic. They scope the rule to the search path and relevant methods, and evaluate aggregation based on a validated client identity. They compare WAF matches with application metrics and customer behavior. If legitimate event traffic crosses the threshold, they adjust the scope or capacity plan rather than increasing a threshold without analysis. They then test the revised rule in staging and count mode in production.

Before enforcement, the team verifies all alternate paths: the primary domain, API hostname, old hostname, origin DNS name, and operational health checks. They use logs to confirm which route handled each request. When the origin restriction is deployed, the security team checks that distribution traffic still succeeds and direct requests fail as intended. Monitoring covers blocked counts, origin errors, and application latency. The change record documents the rollback steps for both the ACL and origin network policy.

An operational sequence is:

1. Inventory each public hostname, distribution, behavior, and origin.
2. Verify that every supported request path uses the intended distribution and ACL.
3. Restrict direct origin access using controls appropriate to the origin type.
4. Observe rate rule matches in count mode during representative traffic.
5. Test customer workflows and approved health checks before enabling blocks.
6. Monitor edge decisions and origin health after propagation.

The sequence matters because an aggressive origin restriction can produce an outage even when the WAF is correct. Conversely, a tuned WAF is ineffective for requests that enter through an unprotected origin route. Change the ACL and origin policy as coordinated changes, with clear ownership and rollback criteria.

:::predict Search traffic is bursting, but the ALB still has a public DNS name that bypasses CloudFront. Should the team rely on a WAF rate rule alone?
No. First establish a path that restricts direct origin access to the intended CloudFront distribution, then verify both the public edge route and direct origin behavior. A rate rule can reduce matching request pressure at the associated web ACL, but it does not close an independent route to the ALB. Set a path specific threshold from observed normal traffic, evaluate it before blocking, and monitor legitimate search requests as well as origin load after enforcement.
:::

:::warning Common pitfalls
- **Treating a rate threshold as universal.** Establish normal rates per path and client behavior before enforcement.
- **Trusting arbitrary forwarded client IP headers.** Use only identity values established by a trusted proxy path.
- **Leaving the origin publicly reachable.** Test the origin directly and restrict bypass access.
- **Assuming DNS removal closes access.** Verify network reachability and origin listeners independently.
- **Caching personalized content as public.** Review cache keys, headers, and behavior for authenticated or dynamic responses.
- **Using WAF rate controls as the only DDoS plan.** Match application controls with suitable DDoS protection and capacity response.
:::

:::exam-lens Exam focus
- Use a rate-based WAF rule to count or block matching requests above a defined rate.
- Evaluate aggregation criteria and false-positive risk for shared clients.
- Ensure origin access cannot bypass CloudFront and its web ACL.
- Distinguish application request filtering from caching and DDoS mitigation.
- Validate all hostnames and origin paths during a security change.
:::

## Summary

- Rate-based rules address high request rates that match specified criteria.
- Thresholds and aggregation choices must fit real application traffic.
- CloudFront origins remain a separate security boundary that must be restricted.
- Cache behavior should reflect whether responses are public, personalized, or dynamic.
- Test both edge and direct-origin paths, then monitor after deployment.
