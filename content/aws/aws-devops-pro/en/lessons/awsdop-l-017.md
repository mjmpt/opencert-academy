---
id: awsdop-l-017
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-1
lang: en
title: Cross-AZ application and database availability
summary: Remove zonal single points of failure in application and database paths while matching design to business
  recovery needs.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions'
  checked: '2026-12-13'
  expect:
  - Configuring applications and related services to support multiple Availability Zones and AWS Regions
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html
  title: What is an Application Load Balancer?
  checked: '2026-12-13'
  expect:
  - Elastic Load Balancing automatically distributes your incoming traffic across multiple targets
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
  title: Configuring and managing a Multi-AZ deployment for Amazon RDS
  checked: '2026-12-13'
  expect:
  - A Multi-AZ DB instance deployment has one standby DB instance that provides failover support, but doesn’t serve
    read traffic
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
  title: Health checks for Application Load Balancer target groups
  checked: '2026-12-13'
  expect:
  - If a target group contains only unhealthy registered targets, the load balancer routes requests to all those
    targets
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
A national retailer operates a checkout API backed by an Amazon RDS database. During a maintenance event in one Availability Zone, customers in that zone experience errors because the application tier and database endpoint were treated as single-AZ components. The service owner needs to meet a four-hour recovery time objective for a zonal failure and keep ordinary traffic available when an individual application host becomes unhealthy. A full multi-Region design is not currently required by the business impact analysis.
:::

## What you need to know

### Translate availability language into failure boundaries

High availability is a design property across components and failure domains. Begin with the business requirement: which failures must be tolerated, how much interruption is acceptable, and what data loss is acceptable? An availability target alone does not specify a recovery design. A single host failure, an Availability Zone impairment, and a Region outage have different scope and cost. Identify the failure boundary before selecting services.

A single point of failure is a component whose failure prevents the required service from working. It may be a host, subnet, load balancer configuration, database writer, network path, or a manual deployment dependency. Redundancy in compute does not help if all instances depend on one unavailable database endpoint or one overloaded queue. Draw the request and data paths, then ask what fails if each node or zone becomes unavailable.

### Spread stateless compute across Availability Zones

An Application Load Balancer can distribute requests across registered targets in multiple enabled Availability Zones and route only to healthy targets. Its target groups define the targets and health checks. Instances in an Auto Scaling group can be registered with a target group, and instances launched or terminated by the group are registered or deregistered automatically. The application must still tolerate replacement and concurrent requests; a load balancer does not make local session files or a single shared disk highly available.

Use a minimum desired capacity that leaves service capacity after losing a zone, and verify that subnets, capacity, quotas, and dependencies exist in each selected zone. A design that normally runs one instance in each of two zones may have insufficient headroom after one zone fails. Validate that the surviving zone can carry the required load. Also ensure health checks represent application readiness. A shallow check that returns success while the database connection pool is exhausted may route customers to a broken target.

### Choose database availability deliberately

Amazon RDS Multi-AZ deployments have different behavior depending on deployment type. A Multi-AZ DB instance deployment has one standby that provides failover support but does not serve read traffic. A Multi-AZ DB cluster deployment has standby instances that provide failover support and can also serve read traffic. Do not select a deployment based only on the phrase “Multi-AZ”; understand whether the workload requires read scaling, failover support, or both.

Multi-AZ addresses availability within a Region. It does not by itself provide a complete recovery plan for a Region-wide outage. Cross-Region replication or backup-based recovery introduces other decisions: replication lag, failover procedure, endpoint changes, application configuration, and validation of the recovered service. If the required failure boundary is one Availability Zone, a multi-Region architecture may add complexity without improving the requirement being tested.

### Health checks are signals, not magic

ALB health checks periodically probe targets. Tune the path and success codes to match a meaningful readiness endpoint, and ensure the endpoint does not expose sensitive details. An unhealthy target is removed from normal routing after the configured threshold. If all registered targets in a target group are unhealthy, the ALB fails open and routes to all targets regardless of health. Therefore, health checks are not a security or isolation mechanism. Preserve at least one genuinely capable target and alert when healthy target count reaches a critical level.

| Requirement | Design choice | Important limitation |
|---|---|---|
| Replace failed web hosts | Auto Scaling group across enabled AZs and ALB target group | Replacement takes time; capacity and application state matter |
| Survive an AZ failure for a relational database | RDS Multi-AZ deployment | A DB instance standby does not serve read traffic |
| Add database read capacity | Multi-AZ DB cluster readers or a read replica pattern as documented for the engine | Read scaling behavior is separate from write failover |
| Survive a Region outage | Cross-Region recovery or serving architecture | Requires explicit data, routing, and operational failover design |
| Detect an unhealthy backend | Application-aware target group health check | If all targets fail, ALB fail-open behavior applies |

## How it works in practice

The retailer maps the API path from client to ALB, target group, EC2 Auto Scaling group, and RDS endpoint. It marks each dependency as zonal or regional and records the business impact if unavailable. The four-hour objective applies to zonal failure, so the first change is to deploy application capacity in at least two Availability Zones, enable both zones on the ALB, and confirm the database deployment uses Multi-AZ.

The application team removes local session dependence by moving session state to an appropriate shared service or using stateless signed tokens. They confirm that the connection retry behavior handles database failover and that the application resolves the database endpoint again after reconnection. These are application design checks, not properties supplied automatically by the load balancer.

The ALB target group checks a readiness endpoint that returns success only when the process can serve the intended request class. Engineers test a failed host in a controlled environment and verify that traffic shifts to healthy targets. They also test that Auto Scaling replaces the failed capacity and that remaining targets can support expected peak load. CloudWatch alarms cover healthy host count and service-level error rate, so an operator sees both infrastructure and customer impact.

For the database, the team selects the required Multi-AZ deployment type based on engine support and workload behavior. The console identifies the deployment shape. A Multi-AZ DB instance deployment provides a standby for failover, not read scaling. If the service needs read capacity as well, the team evaluates a Multi-AZ DB cluster and confirms the application can use reader endpoints appropriately. The change plan includes a failover exercise and verifies recovery time against the four-hour objective.

Before approval, the owner checks remaining-zone quotas, subnets, security groups, routing, and dependencies. A design is not resilient if only the compute instances span zones while the required database, file share, or outbound dependency remains tied to one zone. Document which controls are automatic and which require operator action. That distinction makes the recovery estimate honest.

:::predict The application load balancer reports healthy targets in both Availability Zones, but the RDS database is configured for a single Availability Zone during planned maintenance. Does the healthy target count meet the stated zonal recovery goal?
No. Target health describes the application endpoints, not database availability. Confirm the database deployment and failover behavior against the recovery objective, and test that the application reconnects through the database endpoint after a failover. Review connection retry behavior and end-to-end request health during the maintenance exercise. The service owner should count the recovery goal as met only when the full request path remains available or recovers within the agreed window.
:::
```oca-lab
{
  "id": "awsdop-017-zonal-branch",
  "type": "branch",
  "title": "Verify zonal service recovery",
  "start": "health-signal",
  "nodes": {
    "health-signal": {
      "prompt": "During zonal maintenance, load balancer targets remain healthy but checkout requests fail when the database endpoint is unavailable. What should the operator conclude?",
      "choices": [
        {
          "label": "Declare recovery successful because the load balancer has healthy targets.",
          "verdict": "avoid",
          "outcome": "The customer-facing failure is excluded from the availability assessment.",
          "explain": "The service objective concerns completed requests, not only target status."
        },
        {
          "label": "The target health signal does not prove the database path is available.",
          "verdict": "best",
          "outcome": "The recovery check now includes the dependency affecting checkout.",
          "explain": "A healthy application target can still fail when its database is unavailable.",
          "next": "recovery-test"
        }
      ]
    },
    "recovery-test": {
      "prompt": "The database has a Multi-AZ failover configuration. What evidence should the service owner collect in the exercise?",
      "choices": [
        {
          "label": "Measure end-to-end request recovery and confirm clients reconnect through the database endpoint.",
          "verdict": "best",
          "outcome": "The exercise measures the application and database recovery path.",
          "explain": "Failover configuration needs validation against observed service behavior."
        },
        {
          "label": "Record only that the standby database exists.",
          "verdict": "avoid",
          "outcome": "The record does not show whether checkout recovered in time.",
          "explain": "A configured standby alone does not demonstrate the recovery objective."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a load balancer as application redundancy.** Ensure healthy targets exist in independent zones and the app does not depend on host-local state.
- **Assuming Multi-AZ standby capacity serves reads.** Confirm the RDS deployment type and its reader behavior.
- **Ignoring surviving-zone capacity.** Test peak load after removing one zone from service.
- **Using an endpoint that checks only process liveness.** Make the health check reflect whether the target can serve requests.
- **Assuming Multi-AZ covers a Region outage.** Match the architecture to the failure boundary in the business requirement.
- **Treating all-unhealthy health checks as traffic isolation.** ALB fails open when all registered targets are unhealthy.
:::

:::exam-lens Exam focus
- Translate the stated recovery and availability needs into a failure boundary.
- Identify single points of failure across compute, data, and network dependencies.
- Distinguish RDS Multi-AZ DB instance and Multi-AZ DB cluster behavior.
- Configure cross-AZ load balancing with meaningful target health checks.
- Recognize when a Region-level design is required and what it adds operationally.
:::

## Summary

- Start with the failures the business needs to tolerate, then trace each dependency.
- Run stateless compute across multiple enabled Availability Zones with enough surviving capacity.
- RDS Multi-AZ deployment types differ in whether standby instances serve reads.
- Health checks need an application-relevant signal, and ALB fails open if every target is unhealthy.
- Multi-AZ improves zonal resilience but does not define a complete Region recovery plan.
