---
id: soa-l-2.2
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.2]
lang: en
title: "Designing multi-AZ resilience for load balancers and databases"
summary: "Spreading subnets, load balancer targets and database standby instances across Availability Zones, and what each layer protects against."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html
    title: "What is an Application Load Balancer"
    checked: 2026-12-08
    expect: ["availability zones", "target group", "listener"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-08
    expect: ["standby", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An internal claims system runs in one Availability Zone. A network fault in that zone last month took the application offline for 47 minutes, and the database did not come back until a manual restart. The architecture review asks for a design that keeps the service available when one zone fails. The change must keep the same endpoint name for users, and the database must keep its data. You are asked to explain each layer of the new design and what it protects against.

## What you need to know

### Availability Zones and the failure they protect against

An **Availability Zone** is one or more physical data centers in a Region, with independent power, cooling and networking. A zone can fail as a whole, for example from a power or network event. A design that runs everything in one zone has one failure domain. A design that runs in two or more zones survives the loss of one zone if each layer has capacity in the others.

Resilience is per layer. A load balancer across two zones does not help if the application runs in one zone. A Multi-AZ database does not help if the only web server is in a zone that fails. Check each tier, including the network path between them.

### Subnets and the VPC

A VPC spans a Region. Each subnet lives in one Availability Zone. To span zones, create at least one subnet per zone for each tier, and place the resources in those subnets. Route tables and security groups apply to the subnets and resources, so a route to the NAT gateway for a private subnet must exist in each zone that runs the application. A common mistake is to build a second zone's subnets without a route for them.

### Application Load Balancers across zones

An **Application Load Balancer** distributes requests across targets in its target groups. It has a **listener** that receives the requests on a port and a protocol, and rules that choose the target group. You enable the load balancer in several Availability Zones by giving it a subnet in each one. The load balancer then runs a node in each zone, and it sends traffic only to healthy targets.

The target group holds the instances, containers or IP addresses. Health checks on the target group decide which targets get traffic. An instance in a failed zone is removed from rotation once its health check fails, and the load balancer keeps serving from the other zones. The layer protects the entry point, so users keep the same DNS name during a zone failure.

### RDS Multi-AZ

Amazon RDS offers a **Multi-AZ deployment**. The primary DB instance replicates to a **standby** in another zone. If the primary fails, RDS performs a **failover** to the standby, so the database keeps running from another zone. In the single-standby configuration, the standby provides failover support but does not serve read traffic. Read replicas are a separate feature for read scaling.

The documentation describes two configurations: one standby DB instance, or two standby DB instances in a cluster deployment. Choose by the recovery need, the write latency and the cost. Multi-AZ protects against a zone failure or instance failure. It does not protect against data corruption or an operator who deletes a table, because the replica receives the same change. Backups address those cases, and they are covered in the backup lessons.

### Designing the resilient claims system

The layers combine like this:

- Users reach one DNS name that points to an Application Load Balancer enabled in two zones.
- The web tier runs in an Auto Scaling group spread across the same two zones, with the load balancer's health check.
- The database runs with Multi-AZ, so the standby takes over if the primary zone fails.
- Each tier has a subnet in both zones, with routes and security groups that match.

## How it works in practice

The architecture review asks for a repeatable check. Start by listing the zones used by each tier, and confirm the load balancer and the database both span two zones.

With the AWS CLI v2:

```bash
# Subnets used by the load balancer, grouped by zone
aws elbv2 describe-load-balancers \
  --names claims-alb \
  --query 'LoadBalancers[0].AvailabilityZones[].{Zone:ZoneName,Subnet:SubnetId}' \
  --output table

# Target health per zone for the claims target group
aws elbv2 describe-target-health \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims/0123456789abcdef

# Confirm the database runs Multi-AZ
aws rds describe-db-instances \
  --db-instance-identifier claims-db \
  --query 'DBInstances[0].{MultiAZ:MultiAZ,Zone:AvailabilityZone,Status:DBInstanceStatus}'
```

Expected output: the load balancer lists two zones, the target health shows targets in both zones, and `MultiAZ` is `true`. If the database shows `MultiAZ: false`, enable it with a modification and schedule the change in a window, because the modification can cause a short interruption.

```bash
aws rds modify-db-instance \
  --db-instance-identifier claims-db \
  --multi-az \
  --apply-immediately
```

The `--apply-immediately` flag asks RDS to apply the change now instead of in the next maintenance window. Use it only in an approved window.

Test the design. During a planned game day, stop the targets in one zone and watch the load balancer stop sending traffic there. For the database, use the RDS reboot with failover option in a non-production copy, then check that the endpoint name resolves to the new primary and the application reconnects. Record the downtime, because the review will ask for it.

### Comparing resilience options

| Layer | Protects against | Does not protect against |
|---|---|---|
| Load balancer across zones | Loss of one zone for the entry point | Application bugs |
| Auto Scaling across zones | Loss of capacity in one zone | Corrupt AMI or config |
| RDS Multi-AZ | Primary instance or zone failure | Data deleted by a bad query |
| Read replica | Read load and reporting | Automatic failover of writes |

## Common pitfalls

1. **Only the load balancer is multi-zone.** The application still fails when its one zone fails. Check every tier.
2. **Subnets without routes.** A second zone's subnet with no route to the NAT gateway fails quietly. Test from that zone.
3. **Assuming the standby serves reads.** In the single-standby configuration it does not. Use a read replica for read scaling.
4. **Treating Multi-AZ as a backup.** A deleted table is replicated. Keep backups with a separate retention policy.
5. **Enabling Multi-AZ during business hours.** Apply the change in an agreed window, so that the team controls when it happens and who is watching.

## Exam focus

- Design a load balancer and an Auto Scaling group that span at least two Availability Zones.
- Explain what a listener, a target group and a health check do in an Application Load Balancer.
- Describe how RDS Multi-AZ fails over and what the standby does and does not serve.
- Check that each tier of an architecture runs in more than one zone with the right routes.
- Separate high availability from backup, and explain what each one protects against.

## Summary

- Resilience applies to every tier, not only to the entry point.
- Each subnet belongs to one zone, so a multi-zone tier needs subnets in several zones with matching routes.
- An Application Load Balancer sends traffic only to healthy targets in its zones.
- RDS Multi-AZ fails over to a standby and keeps the endpoint name.
- The standby is for availability. It is not a backup against bad data.
- Verify with CLI checks and game-day tests, and record the downtime.
