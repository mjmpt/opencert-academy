---
id: soa-l-5.2
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.2]
lang: en
title: "Choosing Route 53 routing policies and health checks for failover and traffic control"
summary: "Simple, failover, weighted, latency, geolocation and multivalue routing in Amazon Route 53, and how health checks decide which answer is returned."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-08
    expect: ["Failover routing policy", "Latency routing policy", "Weighted routing policy"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover in Amazon Route 53"
    checked: 2026-12-08
    expect: ["DNS failover", "health check"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover-determining-health-of-endpoints.html
    title: "Determining the health of endpoints for DNS failover"
    checked: 2026-12-08
    expect: ["health check"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail site runs in two AWS Regions. The primary Region serves all users. When the primary database failed in October, the team had to change the DNS record by hand, and the outage lasted forty minutes because the old answer stayed in caches. The next change must send users to the secondary Region automatically when the primary fails, and it must send European users to the European endpoint in normal operation. Your change window is Thursday. You must choose the routing policies, add health checks, and set the record TTL so that a failover completes in a predictable time.

This lesson covers Amazon Route 53 routing policies and health checks. Routing policies decide which DNS answer a client gets. Health checks decide whether an endpoint can receive traffic. The exam asks you to match the policy to the requirement, and to explain how a health check affects the answer.
:::

## What you need to know

### The routing policies

A routing policy is set on each record or set of records in a hosted zone. The current Route 53 documentation lists several policies, and each answers a different question.

A simple routing policy returns one resource, or several values in random order when you list more than one.

A failover routing policy is active-passive. You create a primary record and a secondary record. Route 53 returns the primary while it is healthy, and the secondary when it is not. This is the policy for a primary Region and a standby Region.

A weighted routing policy sends traffic to several resources in proportions that you set. Use it for gradual migrations, such as moving 10 percent of traffic to a new version.

A latency routing policy routes users to the AWS Region with the lowest latency among the resources you have in several Regions. Use it when the goal is speed for users spread around the world.

A geolocation routing policy routes traffic by the location of the user. Use it when a rule must apply by country or continent, for example to keep European users on a European endpoint for data reasons.

A geoproximity routing policy routes traffic by the location of your resources and, optionally, a bias. It is not the same as geolocation, which uses the user's location.

A multivalue answer routing policy returns up to eight healthy records, chosen at random. It adds health checking to a simple setup, and it is not a load balancer.

### Health checks

A Route 53 health check monitors an endpoint, such as an IP address, a domain name, or the state of another health check. A failover record uses its health check to decide whether the primary is healthy. If the health check fails, Route 53 returns the secondary record. The documentation on DNS failover describes this model, and it names the failover records as the way to set up active-passive failover. For application-level control, Amazon Application Recovery Controller provides routing control health checks, which the DNS failover page mentions.

A health check has an interval, a protocol, and a failure threshold. The health check result affects only the records that reference it. A health check does not change the TTL on the record.

### TTL and the cache

The time to live (TTL) on a record tells resolvers how long they may cache the answer. A long TTL slows the switch to the secondary because clients keep the old answer until the TTL ends. A very short TTL speeds the switch, but it increases the number of queries. For a failover that must complete in a few minutes, choose a TTL in that range, and test the actual client behavior, because some clients cache longer than the record says.

### Comparison

| Requirement | Policy | Health checks | Note |
|---|---|---|---|
| One endpoint, no logic | Simple | Not part of the policy | Returns one value |
| Primary Region with standby | Failover | Required on the primary | Active-passive |
| Move a share of traffic gradually | Weighted | Optional | Set the weights |
| Lowest latency across Regions | Latency | Optional | Based on the user's network path |
| Users in a country go to a specific endpoint | Geolocation | Optional | Based on the user's location |
| Several healthy answers, random order | Multivalue answer | Yes, per record | Up to eight healthy records |

## How it works in practice

Start by creating the health check for the primary endpoint. The health check below monitors an HTTPS endpoint on the primary load balancer. The caller reference must be unique for each health check.

```bash
aws route53 create-health-check \
  --caller-reference primary-web-2026-12-10 \
  --health-check-config '{
    "Type": "HTTPS",
    "FullyQualifiedDomainName": "primary.shop.example.com",
    "ResourcePath": "/health",
    "Port": 443,
    "RequestInterval": 30,
    "FailureThreshold": 3
  }'
```

The domain name and path are examples. The response includes the health check ID, which you need for the record.

Next, create the failover pair. The change batch below sets a primary record that references the health check, and a secondary record that Route 53 returns when the primary fails. Save the change batch to a file and apply it with the hosted zone ID.

```json
{
  "Changes": [
    {
      "Action": "UPSERT",
      "ResourceRecordSet": {
        "Name": "www.shop.example.com",
        "Type": "CNAME",
        "SetIdentifier": "primary",
        "Failover": "PRIMARY",
        "TTL": 60,
        "HealthCheckId": "11111111-2222-3333-4444-555555555555",
        "ResourceRecords": [{ "Value": "primary.shop.example.com" }]
      }
    },
    {
      "Action": "UPSERT",
      "ResourceRecordSet": {
        "Name": "www.shop.example.com",
        "Type": "CNAME",
        "SetIdentifier": "secondary",
        "Failover": "SECONDARY",
        "TTL": 60,
        "ResourceRecords": [{ "Value": "secondary.shop.example.com" }]
      }
    }
  ]
}
```

```bash
aws route53 change-resource-record-sets \
  --hosted-zone-id Z0EXAMPLE123456 \
  --change-batch file://failover-www.json
```

The hosted zone ID and health check ID are placeholders. The TTL of 60 seconds is a choice for a fast switch. It increases query volume, so record the decision and the cost trade-off in the change ticket.

For the European users, add a geolocation record set with its own `SetIdentifier`, and keep a default record for all other locations. The policy takes the user's location, so the default record matters for users whose location does not match any other record.

Finally, test. Query the record from a resolver in each location, then confirm the answer. Simulate a failure by pointing the health check at a path that returns an error, and check that the answer changes to the secondary after the failure threshold is reached. Restore the health check, and record the result.

:::warning Common pitfalls
- **Using a health check with a simple policy and expecting failover.** Failover needs the failover routing policy. A simple record does not switch.
- **Choosing geolocation when you need latency.** Geolocation follows the user's location in a rule, and latency follows measured network latency.
- **Setting a long TTL on a failover record.** Clients keep the old answer until the TTL ends.
- **Forgetting the default geolocation record.** Users whose location matches no rule may get no answer.
- **Reusing a caller reference when you create a health check.** The caller reference must be unique for each request.
- **Treating multivalue answer as a load balancer.** It returns several healthy records. It does not balance connections.
:::

:::predict Two Route 53 records have equal weights, but one is marked unhealthy by its associated health check. Which record should be returned to a new DNS query?
The healthy record should be eligible while the unhealthy record is excluded from the response. Confirm the health check status and remember that resolver caches may continue using an earlier answer until its TTL expires.
:::

:::exam-lens Exam focus
- Match each requirement to a routing policy: failover for active-passive, weighted for gradual change, latency for performance, geolocation for location rules.
- Explain how a failover record uses a health check to choose between primary and secondary.
- Explain that the TTL controls how long resolvers keep an old answer, and why it affects the switch time.
- Distinguish geolocation (user location) from geoproximity (resource location and bias).
- Troubleshoot a failover that did not switch by checking the routing policy, the health check and the TTL, in that order.
:::

## Summary

- Route 53 routing policies include simple, failover, weighted, latency, geolocation, geoproximity and multivalue answer.
- Failover is active-passive and uses a health check on the primary record.
- Health checks monitor endpoints and feed the routing decision. They do not change TTL.
- A short TTL speeds a switch but increases query volume. Test real client behavior.
- Always include a default geolocation record when you use geolocation.
