---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Immutable infrastructure, automation, quotas and monitoring for reliability"
summary: "Keep infrastructure consistent with code and automation, manage service quotas, and use monitoring and tracing to detect failures early, including for legacy applications."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is AWS CloudFormation?"
    checked: 2026-11-23
    expect: ["stack", "template"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
    title: "What is AWS X-Ray?"
    checked: 2026-11-23
    expect: ["x-ray", "trace"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-11-23
    expect: ["alarm"]
  - url: https://docs.aws.amazon.com/servicequotas/latest/userguide/intro.html
    title: "What is Service Quotas?"
    checked: 2026-11-23
    expect: ["quota"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-11-23
    expect: ["health"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A software company's production fleet has drifted: three servers run slightly different library versions because engineers patched them by hand. A failed deployment last week took the application down, rollback took two hours, and the monitoring alarm fired only after customers called. In a drill, the standby Region could not launch its instances because the account quota for that instance family was only 5. You are asked to make the platform repeatable, observable and ready to scale in an emergency.

## What you need to know

### Immutable infrastructure

In **mutable** infrastructure you change servers in place: patch, edit, restart. Over time they drift and become unique "snowflakes". In **immutable** infrastructure you never modify a running server. You build a new image, launch new instances from it and delete the old ones. Benefits: identical environments, easy rollback (keep the previous image), no configuration drift and tested artifacts. On AWS this means golden AMIs built with EC2 Image Builder, container images in ECR, and launch templates referenced by Auto Scaling groups. A new version rolls out with an ASG **instance refresh**, with blue/green deployment (CodeDeploy, Elastic Beanstalk, ECS) or with weighted DNS and canary releases. Rolling back means returning to the earlier image.

### Infrastructure as code and automation

**AWS CloudFormation** creates, updates and deletes **stacks** from templates in JSON or YAML. It handles dependencies, supports change sets to preview updates, rollback on failure and **drift detection** to find manual changes. **StackSets** deploy stacks across accounts and Regions. The AWS CDK generates templates from programming languages. Other automation tools: AWS Systems Manager (Automation runbooks, Patch Manager, State Manager, Session Manager), AWS Config remediation, and Auto Scaling self-healing. Automating the build and recovery of infrastructure ensures integrity: environments in primary and DR Regions come from the same template, so they match.

### Service quotas and throttling

Every AWS service has **quotas** (formerly limits) per account and Region, some adjustable and some fixed. Examples: EC2 vCPU quotas by instance family group, VPCs per Region, Elastic IPs, Lambda concurrency. **Service Quotas** lets you view and request increases and set CloudWatch alarms on usage. Services also **throttle** API calls and requests, responding with errors such as HTTP 429 or `ThrottlingException`. Reliable designs request quotas in advance, especially in a standby Region where you expect to scale only during a disaster, use retries with exponential backoff and jitter, and use queues or caching to smooth bursts. AWS SDKs retry automatically with backoff.

### Monitoring and workload visibility

Reliability needs measurements and alerts.

- **Amazon CloudWatch** collects metrics, logs and events and raises **alarms**. Use composite alarms to cut noise, dashboards for operations views, Logs Insights for queries, and metric filters to turn log patterns into metrics. Synthetics **canaries** run scripted checks against endpoints, and RUM and Application Signals add real user and service-level views.
- **AWS X-Ray** traces requests across services, showing a service map, latency per segment and errors. It finds which downstream call is slow. OpenTelemetry-based tracing is also supported.
- **AWS CloudTrail** records API activity. **AWS Config** tracks configuration.
- **AWS Health** and the Health Dashboard show events affecting your resources, such as scheduled maintenance. Trusted Advisor gives checks, including service quotas and fault tolerance recommendations.
- **Metrics based on business goals**: choose indicators that match what the business cares about, such as order success rate, p99 latency, queue age or error budget burn, and not only CPU.

### Improving reliability of legacy applications

When you cannot change the application, wrap it with AWS services:

| Problem | Option |
|---|---|
| Single server cannot be scaled | Auto Scaling group of size 1 with a launch template to self-heal, plus EBS snapshots |
| Needs a fixed IP | Network Load Balancer with Elastic IPs, or an Elastic IP re-associated on failover |
| Needs shared files | EFS or FSx |
| Database connection failures at failover | RDS Proxy |
| No high availability built in | Elastic Disaster Recovery, EC2 auto recovery, or Windows Server Failover Clustering on FSx or EC2 across AZs |
| Hard-coded on-premises dependency | VPN or Direct Connect, Storage Gateway, Route 53 Resolver |

EC2 **auto recovery** restarts an impaired instance on other hardware with the same instance ID, IP addresses and attached EBS volumes. It is configured with a CloudWatch alarm action on the system status check.

## How it works in practice

Make the platform repeatable and observable:

1. Define the VPC, ASG, ALB and alarms in a CloudFormation template stored in Git. Review changes through change sets in the pipeline.
2. Build a golden AMI weekly with EC2 Image Builder. Update the launch template version, then start an ASG instance refresh with a minimum healthy percentage of 90.
3. Use CodeDeploy blue/green for the application. If the new environment fails its health checks, traffic never moves.
4. Turn on drift detection and a Config rule that flags instances launched outside the ASG.
5. In the standby Region, request quota increases for the vCPU family you will need, and add a Service Quotas alarm at 80 percent usage.
6. Add CloudWatch alarms on business metrics (checkout success rate) and ALB 5xx, and X-Ray tracing on the API tier.

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

The last command raises the Running On-Demand Standard instances quota (check the code in the console or with `list-service-quotas`).

## Common pitfalls

- **Patching servers by hand.** They drift. Bake an image and replace the servers.
- **Forgetting quotas in the DR Region.** A recovery that cannot launch instances is no recovery.
- **Alarms on infrastructure only.** Customers feel errors and latency. Alarm on those too.
- **Retries without backoff.** They amplify an outage. Use exponential backoff and jitter.
- **Deploying templates without change sets.** An update can replace a database. Preview changes.
- **No tracing in microservices.** Without it, finding the slow dependency takes hours.

## Exam focus

- Choose immutable deployments (new AMI or image, blue/green) over in-place changes.
- Use CloudFormation, Systems Manager and Config to keep infrastructure consistent.
- Plan quotas and throttling handling for standby environments.
- Choose CloudWatch, X-Ray, CloudTrail and Health for visibility, and define metrics from business needs.
- Improve legacy applications with Auto Scaling of one, auto recovery, EFS, NLB and RDS Proxy.

## Summary

- Immutable infrastructure replaces servers instead of changing them, which gives repeatability and quick rollback.
- CloudFormation and Systems Manager automate creation, patching and drift detection.
- Quotas and throttling must be planned, particularly for recovery Regions.
- CloudWatch alarms, X-Ray traces and AWS Health give early warning.
- Define reliability metrics from business goals.
- Legacy applications gain reliability from wrapping services without code changes.
