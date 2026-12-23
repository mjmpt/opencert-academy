---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "High availability foundations: Regions, Availability Zones, Route 53 and removing single points of failure"
summary: "Design architectures that survive component and Availability Zone failures using multiple AZs, load balancing, health checks and Route 53 routing."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A claims portal lost its only Availability Zone
An insurer runs its portal and MySQL database on one EC2 instance. A power incident takes the portal offline for five hours. The change ticket asks the team to keep customers submitting claims if a single Availability Zone fails. The business targets 99.95 percent annual availability. Adjusters also need a clear way to tell whether a claim submitted around the time of a failure was recorded.
:::

## Follow the claim from the browser to durable storage

A Region contains multiple Availability Zones (AZs). An EC2 instance and a single-AZ EBS volume each live in one AZ. A subnet belongs to one AZ, so choosing two subnets from the same AZ gives two network ranges inside the same fault boundary. An Application Load Balancer (ALB) and an EC2 Auto Scaling group can cover subnets in different AZs. On the data path, an RDS Multi-AZ DB instance deployment provides a standby in another AZ. Use the database endpoint rather than storing the current instance address. Keep uploads in an appropriate S3 storage class that redundantly stores data across AZs. For a self-managed service that relies on block storage, EBS also offers Multi-AZ volumes in supported configurations. Plan compute and application recovery separately from the volume failover.

The portal has to survive at the level of a claim, including a document upload and the corresponding database record. A customer who loses the HTTP response after the database commits may try again. A client-generated submission ID lets the application look up the first attempt instead of opening a duplicate claim. Session state also needs to survive a change of target. If a browser can reconnect to any instance, that instance must find the existing session in a shared store or validate the session from the client's request.

Look for dependencies that sit outside the obvious browser-to-database path. The portal may have to reach an external address verification service, for example. With zonal public NAT gateways, give each AZ its own gateway and a route to the local gateway. Alternatively, where Regional NAT gateway fits the design, one Regional gateway ID can provide egress across AZs. In automatic mode the gateway expands to AZs with workload presence. The [VPC user guide](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) explains both modes and their routing layouts. Test outbound calls from each surviving subnet and account for any downstream allowlist of source addresses.

## Reserve capacity before the fault

Suppose load testing shows that claim submissions peak at 180 requests per second and that the team can safely use 90 requests per second from the targets in each of three AZs. The fleet normally carries 60 requests per second per AZ. When one AZ stops serving, the two healthy AZs can each handle 90. That covers the peak exactly under the assumptions. Add margin for uneven traffic, a simultaneous deployment and database connection contention. Aim to keep serving from existing healthy capacity while the impaired AZ stops contributing. A new instance launch could take longer than the application can tolerate.

At 99.95 percent annual availability, the illustrative budget is about 4 hours and 23 minutes in a 365-day year. The five-hour incident already exceeds it. A rough calculation for independent series dependencies with 99.99 percent web-tier availability and 99.95 percent database-tier availability gives about 99.94 percent overall. Those numbers illustrate why improving a tier that rarely fails can have little effect if the slowest recovery is the database. A product service level agreement is measured under its own terms. To track the portal target, count successful claim transactions from an external probe and production telemetry over the defined measurement period.

:::predict A three-AZ fleet needs 180 requests per second at peak. Each AZ can handle 75. Can it lose one AZ at peak?
The surviving two AZs can handle a combined 150 requests per second. Increase pre-provisioned capacity per AZ, reduce the peak load or allow a defined degraded mode that brings demand within capacity.
:::

## Inspect the target group during the change

Adapt the first [AWS CLI target-health example](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples) for a claims listener in a sandbox. The command is read-only. Substitute the target group ARN from the sandbox and use its Region. The training account number and resource identifiers are illustrative.

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

The simulated output below projects the target ID, state and reason from the response schema. Healthy targets have no reason code. The second target returned a response code outside the configured success matcher.

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

If newly deployed targets all return a redirect on the health path, check whether you are probing the intended port and path and which status codes the matcher accepts. Confirm that the path tests readiness to handle a request. Probe the complete claim transaction separately so a database fault remains visible to operators. If every target in a target group is unhealthy across the enabled AZs, ALB can fail open and route to those targets. Seeing requests arrive on an unhealthy target during a fleet-wide failure is therefore possible. Diagnose the response codes rather than widening the matcher simply to get a green dashboard.

## Choose a DNS decision for each endpoint

Target checks answer whether an ALB should send a request to a specific backend. Route 53 selects a DNS answer. When a Route 53 alias points to an ALB and enables `EvaluateTargetHealth`, each associated target group with registered targets must have a healthy target, and an associated target group with no registered targets is unhealthy. Before attaching a target group during a rollout, review the alias consequences of any empty group. For a failover pair, keep a healthy secondary and test its health configuration separately from the ALB's individual targets.

A recursive resolver may continue returning a previously cached answer after Route 53 changes its choice. The application also needs to handle retries and existing connections. Measure from both a client using its normal resolver and a fresh DNS lookup during the exercise. A maintenance endpoint must tell the customer whether claims can be accepted. A healthy page with that message can reduce confusion during a Regional outage, while meeting the claim submission objective requires a working recovery stack.

| DNS requirement | Route 53 policy | Operational decision |
|---|---|---|
| Use a backup endpoint when the primary becomes unhealthy | Failover | Verify behavior when the primary fails, including what happens if the secondary also fails |
| Shift a share of DNS answers during a change | Weighted | Confirm actual request rates because DNS caching separates answer weights from request volume |
| Prefer the Region with lower latency from the user's location | Latency | Deploy ready application stacks in the candidate Regions |
| Map users to an endpoint by geographic location | Geolocation | Provide a default record for locations without a more specific match |

## Run the one-AZ acceptance test

Use an approved exercise in an isolated environment to take the application targets in one AZ out of service. Record healthy targets by AZ, the claim success rate, the time to recover and the identifiers of the test claims. Compare upload and database results for each accepted claim. Include an outbound verification call so the test detects a route dependency that survived the architecture review. Then restore the AZ and confirm that healthy capacity returns before testing the next fault. Regional disaster recovery needs a separate exercise with its own acceptance criteria.

:::exam-lens Match the deployment boundary to the outage
Several instances in one AZ improve instance redundancy. Surviving an AZ loss requires ready capacity and a surviving data path in another AZ. ALB health controls target selection while Route 53 health controls DNS selection. Choose the routing policy and recovery mechanism for the failure described in the question.
:::
