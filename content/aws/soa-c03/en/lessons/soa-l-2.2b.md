---
id: soa-l-2.2b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.2]
lang: en
title: "Route 53 failover routing and health checks"
summary: "Health checks, primary and secondary failover records, and how DNS failover changes traffic when an endpoint fails."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy-failover.html
    title: "Configuring failover in a private or public hosted zone"
    checked: 2026-12-08
    expect: ["failover", "primary", "healthy"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover-determining-health-of-endpoints.html
    title: "Determining the health of endpoints using Route 53 health checks"
    checked: 2026-12-08
    expect: ["health check", "healthy", "endpoint", "every 10 seconds or every 30 seconds"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A public status website runs in two regions. The primary region serves all customers, and a standby region is ready but idle. During a regional incident last quarter, the team switched traffic by hand, and it took 40 minutes because someone had to find the right DNS records and change them under pressure. The change ticket asks for automatic failover: when the primary endpoint fails its health check, DNS should send users to the standby without manual steps. You must also explain what the health check sees, and what it cannot see.
:::

## What you need to know

### How Route 53 failover works

Amazon Route 53 is the DNS service in AWS. A **failover routing policy** lets you create two records with the same name and type: a **primary** record and a **secondary** record. Route 53 answers DNS queries with the primary record while the primary is healthy. When the primary fails its health check, Route 53 answers with the secondary record instead.

Failover works only through DNS answers, so its speed depends on the DNS time to live (TTL) and on how the resolvers cache answers. Users with an older cached answer continue to reach the failed endpoint until the TTL expires. Choose a short TTL for records that must fail over quickly, and remember that a very short TTL means more DNS queries.

### Health checks

A **Route 53 health check** is a separate object that monitors an endpoint. It can check an IP address, a domain name, or the state of other health checks and CloudWatch alarms. For an HTTP or HTTPS check, the checker requests a path and expects a success status. The documentation says you can set the interval to either 10 seconds or 30 seconds. Health checkers run from several locations, and they do not coordinate with each other, so one checker can see a failure that another does not.

Route 53 treats an endpoint as healthy or unhealthy based on a threshold of consecutive successes or failures. Read the health check settings in the console before you rely on the timing, because the failover delay is the health check interval multiplied by the failure threshold, plus the DNS TTL.

### Health checks attached to records

A failover record refers to a health check. The primary record should reference the health check of the primary endpoint. The secondary record can have no health check, which means Route 53 always answers with it when the primary is down. If the secondary also needs a check, Route 53 can still return it, but you must design the response for the case where both endpoints are unhealthy.

Route 53 can also use a **calculated health check**, which combines several child checks with an AND or OR rule. Use a calculated check when a service is healthy only if several components are healthy, for example a web tier and a database.

### What a health check cannot see

A health check tests one path from outside. A page that returns 200 OK while its database is broken looks healthy unless the check requests a path that exercises the database. Choose a health endpoint that tests the real dependencies, and keep it light so it does not overload the application. A health check also cannot see a problem that only affects some customers, such as one country or one browser.

## How it works in practice

The status site uses a primary record `status.example.com` in the primary region and a secondary record in the standby region. The plan:

1. Create a health check for the primary endpoint, with path `/healthz`, interval 10 seconds, and a failure threshold of 3.
2. Create the primary failover record that references the health check.
3. Create the secondary failover record with no health check.
4. Set a 60-second TTL so resolvers pick up the change quickly.

With the AWS CLI v2:

```bash
aws route53 create-health-check \
  --caller-reference status-primary-2026-12-08 \
  --health-check-config '{
    "Type": "HTTPS",
    "FullyQualifiedDomainName": "primary.status.example.com",
    "ResourcePath": "/healthz",
    "RequestInterval": 10,
    "FailureThreshold": 3
  }'
```

The command returns a health check ID. Use it in the primary record. The change batch below creates both records. Replace the placeholders with your values.

```json
{
  "Comment": "Failover pair for status site",
  "Changes": [
    {
      "Action": "UPSERT",
      "ResourceRecordSet": {
        "Name": "status.example.com",
        "Type": "A",
        "SetIdentifier": "primary",
        "Failover": "PRIMARY",
        "TTL": 60,
        "HealthCheckId": "HEALTH-CHECK-ID",
        "ResourceRecords": [{"Value": "203.0.113.10"}]
      }
    },
    {
      "Action": "UPSERT",
      "ResourceRecordSet": {
        "Name": "status.example.com",
        "Type": "A",
        "SetIdentifier": "secondary",
        "Failover": "SECONDARY",
        "TTL": 60,
        "ResourceRecords": [{"Value": "198.51.100.20"}]
      }
    }
  ]
}
```

Apply it with `aws route53 change-resource-record-sets --hosted-zone-id Z0123456789EXAMPLE --change-batch file://failover.json`. Check the health check status with `aws route53 get-health-check-status --health-check-id HEALTH-CHECK-ID`, and confirm the health checker reports the endpoint as healthy.

Estimate the failover time before the drill. Using the numbers above, the health check needs about 30 seconds to reach its threshold of three failures at a 10-second interval. Add the 60-second TTL for resolvers that cached the old answer. The expected worst case is about 90 seconds before most clients reach the standby. The drill confirms the real number.

Test the failover in a planned window. Make the primary health endpoint return an error, watch the health check status change, and resolve the name from a client to confirm the secondary IP appears. Restore the endpoint and confirm that traffic returns to the primary when the check is healthy again.

### Comparing DNS routing options

| Policy | Chooses records by | Best for |
|---|---|---|
| Failover | Health of the primary record | Active-passive disaster recovery |
| Weighted | Relative weights | Gradual traffic shifts and canaries |
| Latency | Lowest measured latency | Users spread across regions |
| Simple | Only one record | Single endpoint with no health logic |


## Interpreting a failover health alarm

A regional service desk reports that the primary application endpoint is slow. Route 53 health checks mark the primary unhealthy, and the failover record now answers with the secondary endpoint. The secondary returns HTTP 200 for its health path, but the customer workflow still fails because its product catalog is four hours behind. Two explanations compete: DNS failover did not occur, or the secondary application is reachable but not ready to serve the business function. The resolver logs show new answers for the secondary record, so the first explanation is not supported. The health path only tested the web process, not catalog freshness.

This distinction matters because a health check is a defined probe, not a general statement that a site is healthy. A TCP check can show a port accepts connections. An HTTP check can show a path returns an accepted status. Neither automatically validates database replication, required dependencies, or the customer transaction. Choose a health path that reflects the service behavior that should trigger routing, while keeping it reliable enough that a transient dependency blip does not cause repeated endpoint changes.

For this incident, the operator should confirm the secondary’s replication lag and application readiness before considering it a valid destination. Preserve the current DNS record evidence and the health check status timeline. If the secondary cannot serve current catalog data, route policy alone cannot make it ready. The recovery plan may require restoring replication and validating a representative transaction. After the incident, update the health endpoint design so its documented signal matches the failover requirement. Review TTL and resolver behavior as part of the timeline, but do not mistake cached answers for proof that the authoritative health decision failed.

:::predict Route 53 answers with the secondary after the primary check fails. The secondary health path returns HTTP 200, but catalog replication is four hours behind and customer workflows fail. What should the operator conclude?
DNS failover occurred, but the secondary is not functionally ready for this workload. Check replication and transaction readiness, then adjust the health signal and recovery procedure so a passing probe represents the required service condition.
:::

:::warning Common pitfalls
1. **A health check on the wrong path.** A check on the home page can pass while the API is broken. Use a path that tests the service.
2. **A long TTL.** Resolvers keep the old answer for the full TTL. Set a short TTL on the failover records.
3. **Forgetting the secondary.** A failover pair with no working secondary turns an outage into a total outage. Test the secondary too.
4. **Assuming instant failover.** The delay is the check interval times the threshold, plus caching. Measure it in a drill.
5. **Health check that cannot reach the endpoint.** A security group or firewall that blocks the Route 53 checkers marks a healthy service as failed. Allow the checker addresses.
:::

:::exam-lens Exam focus
- Configure a failover routing policy with a primary and a secondary record.
- Create an HTTP or HTTPS health check with the right path, interval and threshold.
- Explain how TTL and resolver caching affect the time to failover.
- Choose between failover, weighted and latency routing for a given need.
- Decide what a health check can and cannot detect, and design the health endpoint accordingly.
:::

## Summary

- Failover routing answers with the primary record while it is healthy, and with the secondary when it is not.
- Health checks run from several locations and can use calculated checks for groups of components.
- Failover time depends on the check interval, the failure threshold and the DNS TTL.
- Use a health endpoint that exercises the real dependencies.
- Test the secondary and measure the failover time in a drill.
