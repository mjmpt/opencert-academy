---
id: soa-l-2.1
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-2.1]
lang: en
title: "Scaling EC2 with Auto Scaling groups and target tracking"
summary: "Launch templates, minimum, maximum and desired capacity, and target tracking scaling policies with cooldowns and warm-up."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling"
    checked: 2026-12-08
    expect: ["auto scaling group", "launch template", "desired capacity"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-08
    expect: ["target tracking", "target value", "cooldown"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The product team launches a marketing campaign on Friday evening. The web tier runs on six instances at a fixed size, and the last campaign pushed CPU to 95 percent for two hours, with slow pages and some failed requests. The change ticket asks you to make the web tier grow and shrink with demand, keep at least four instances running at all times, never run more than twelve, and avoid a flapping loop where instances are added and removed every minute.
:::

## What you need to know

### Auto Scaling groups and their capacity

An **Auto Scaling group** is a collection of EC2 instances that share one configuration and one set of limits. The group keeps the number of running instances between a minimum and a maximum, and it aims for a **desired capacity** in between. Three numbers define it:

- **Minimum capacity**: the group never runs fewer instances than this, even when the metrics are quiet.
- **Maximum capacity**: the group never runs more instances than this, even under heavy load. It protects the budget and the downstream systems.
- **Desired capacity**: the number the group is currently trying to reach. Scaling policies change it. Health checks and manual changes can change it too.

The group launches new instances from a **launch template**. The launch template records the AMI, the instance type, the security groups, the key pair, the IAM instance profile and the user data. Versioned launch templates let you roll out a new AMI by creating a new version and updating the group. The documentation notes that groups use a launch template (or a launch configuration) as their configuration template. This lesson uses launch templates because they support versions.

### Spreading the group across Availability Zones

A group can span several subnets in several Availability Zones. The group balances instances across the zones and launches replacements in a zone that still has capacity. For a web tier, use at least two zones, and place the subnets behind the load balancer that serves the group. A group limited to one zone loses all its capacity when that zone has a problem.

### Scaling policies

A **scaling policy** tells the group when to change its desired capacity. The common types are:

- **Target tracking**: you choose a metric and a target value, and the group adds or removes instances to keep the metric near the target. This is the simplest policy and the one most teams should start with.
- **Step scaling**: you define steps, such as "add two instances above 70 percent CPU and add four above 90 percent".
- **Simple scaling**: one adjustment per alarm, followed by a cooldown.
- **Scheduled and predictive scaling**: changes that follow a calendar or a forecast. These are covered in the next lesson.

### Target tracking in detail

With target tracking, the group creates the CloudWatch alarms for you. It does not wait for a manual alarm. You pick a predefined metric, such as the average CPU utilization of the group, and a **target value**, such as 50 percent. The policy then adds instances when the metric is above the target and removes them when it is below.

Two settings prevent oscillation:

- **Cooldown**: the time after a scaling action during which the group does not start another scaling action for the same policy. Read the cooldown value of your policy type in the console or the API before you rely on it.
- **Instance warm-up**: the time a new instance needs before its metrics count toward the group's aggregate. Without a warm-up, a new instance that is still booting makes the average look high, and the group adds more instances than it needs.

The Auto Scaling documentation notes that the default instance warm-up falls back to the default cooldown when it is not set. Set the warm-up to the real boot time of your application, so the policy waits for the new instances before it decides again.

## How it works in practice

The change ticket needs an Auto Scaling group named `web-tier` with a target tracking policy. The steps are:

1. Create a launch template `web-tier-lt` with the approved AMI and instance type.
2. Create the group with minimum 4, maximum 12, desired 6, two subnets in different zones, and the target group of the load balancer.
3. Attach a target tracking policy that keeps the average CPU near 50 percent, with a 120-second warm-up.
4. Test the policy before Friday with a load generator, and watch the scaling activity history.

With the AWS CLI v2:

```bash
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name web-tier \
  --launch-template LaunchTemplateName=web-tier-lt,Version='$Latest' \
  --min-size 4 --max-size 12 --desired-capacity 6 \
  --vpc-zone-identifier "subnet-0a1b2c3d,subnet-4e5f6a7b" \
  --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web/0123456789abcdef \
  --health-check-type ELB \
  --health-check-grace-period 120

aws autoscaling put-scaling-policy \
  --auto-scaling-group-name web-tier \
  --policy-name web-cpu-target \
  --policy-type TargetTrackingScaling \
  --estimated-instance-warmup 120 \
  --target-tracking-configuration '{
    "PredefinedMetricSpecification": {"PredefinedMetricType": "ASGAverageCPUUtilization"},
    "TargetValue": 50.0,
    "DisableScaleIn": false
  }'
```

The `--health-check-type ELB` option tells the group to replace instances that the load balancer marks unhealthy, not only instances that EC2 reports as failed. The grace period gives a new instance time to boot before health checks count against it.

Check the result with `aws autoscaling describe-scaling-activities --auto-scaling-group-name web-tier`. Each activity shows the cause, such as a target tracking alarm, and the number of instances launched or terminated.

Now the arithmetic. Suppose the group runs six instances at 80 percent average CPU and the target is 50 percent. A target tracking policy aims for a total that brings the average back to the target. In a simple model, the load needed is 6 times 80, or 480 units of CPU. At a target of 50 percent, the group needs 480 divided by 50, or about 9.6 instances, so it scales out toward 10. Real policies use smoothing and warm-up, but the direction is the same. The maximum of 12 caps the result if the load keeps rising.

### Comparing policy types

| Policy | Decides from | Best for | Watch out for |
|---|---|---|---|
| Target tracking | One metric and a target value | Most web and API tiers | Choose a metric that scales with load |
| Step scaling | Alarm thresholds and steps | Different response sizes at different loads | More alarms to maintain |
| Simple scaling | One alarm and a cooldown | Legacy setups | Slow to react when cooldown is long |

:::warning Common pitfalls
1. **Minimum set to zero for a stateful tier.** The group may terminate every instance when the metric is quiet. Set the minimum to the smallest safe capacity.
2. **No warm-up or a warm-up that is too short.** New instances look busy, so the policy adds more. Measure the boot time and set the warm-up to match.
3. **Relying on EC2 health checks only.** An application that returns errors while its instance is running is not replaced. Use the ELB health check for web tiers.
4. **One zone.** A single-zone group has no spare capacity elsewhere when its zone fails.
5. **Maximum set too high.** A runaway metric can scale to the maximum and cost money. Set the maximum from the budget, not from the largest number you hope to need.
:::

:::exam-lens Exam focus
- Explain minimum, maximum and desired capacity, and how each one limits scaling.
- Build a launch template and use it in an Auto Scaling group across several Availability Zones.
- Choose a target tracking policy for a given metric and target value.
- Use cooldown and instance warm-up to prevent oscillation, and explain the default cooldown.
- Connect the group to a load balancer health check so unhealthy instances are replaced.
:::

### Validate scaling against the service's actual bottleneck

Before the campaign, the web tier has six instances and average CPU reaches 82 percent for 40 minutes during a rehearsal. The target tracking policy targets 50 percent, but the request queue continues to grow after two instances launch. The team suspects the policy is too slow. Other explanations include a long application warm-up, an unhealthy target group, or a downstream database limit that more web instances cannot fix. Inspect scaling activity timestamps, instance lifecycle and warm-up, target health, request latency, and database connection counts in the same interval. If new instances take four minutes to become healthy but the policy evaluates them after two, the configured warm-up may not match reality. If targets are healthy and CPU drops while request latency stays high and database connections rise, the web tier may not be the remaining bottleneck.

Minimum, desired, and maximum capacity are operational boundaries, not promises of performance. A minimum of four protects baseline availability but does not mean four instances can handle peak load. A maximum of twelve caps cost and downstream pressure, but a cap that is too low can leave requests queued. Desired capacity is the current goal. Scaling activity history explains why the group changed that goal and whether launches succeeded. Review failed launches and capacity constraints before raising the maximum. If the subnet lacks addresses or the instance type is unavailable, a larger limit will not create usable capacity.

Target tracking works best when the selected metric changes predictably with demand and additional instances can relieve it. Average CPU is useful for CPU-bound work, but it may be a poor signal for an application limited by request concurrency or a database. Choose a metric that reflects the workload and scales with adding instances. Keep a second operational view of latency and errors so the team can see whether the target value corresponds to user experience. A healthy CPU target with worsening latency can indicate that scaling is addressing the wrong layer.

Warm-up should reflect observed time from launch to meaningful service, including boot, configuration, application startup, and target health. It is not just the operating system boot time. During a controlled rehearsal, record when the instance launches, when it becomes healthy, and when its metrics represent normal work. Set warm-up based on that evidence and review after a deployment changes startup behavior. Cooldown concepts differ by policy type, so verify the relevant setting rather than assuming every policy waits identically. Target tracking manages its own alarms and scaling behavior; avoid adding conflicting manual adjustments without understanding the interaction.

Test scale-out and scale-in behavior under an approved load plan. Confirm the group respects the minimum and maximum, new instances register healthy, and the application can safely drain requests during termination. Check capacity across both selected Availability Zones, and verify launch template version, instance profile, and user data on newly launched instances. If the campaign is predictable, scheduled capacity can provide a baseline before demand arrives, while target tracking handles variation. Keep a rollback plan that restores the prior policy and desired capacity. Record cost bounds and the downstream system's safe connection capacity so the web tier cannot scale beyond what dependent services can support.

:::predict Two instances launch during campaign rehearsal, CPU falls, but latency stays high as database connections rise. What should the operator investigate before raising the Auto Scaling maximum?
Investigate the downstream database connection and latency evidence first. The web tier CPU improved, so more web instances may amplify database pressure without reducing user latency. Confirm target health and database capacity before changing the group maximum.
:::

## Summary

- An Auto Scaling group keeps instance count between a minimum and a maximum and aims for the desired capacity.
- Launch templates define the instances. Use versions to roll out changes.
- Span the group across at least two Availability Zones.
- Target tracking keeps one metric near a target value, and it is the usual starting policy.
- Cooldown and instance warm-up stop the group from scaling in a loop.
- Use the ELB health check for web tiers so that the group replaces instances the application cannot serve.
