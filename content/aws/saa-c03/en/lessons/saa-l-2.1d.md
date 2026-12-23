---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Scaling and load balancing: Auto Scaling, ELB types and scaling strategies"
summary: "Choose a scaling signal and load balancer, then verify that new capacity arrives before a ticket sale needs it."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket demand arrives before new servers are ready
A concert ticket site stops responding at the start of a sale. Its single EC2 instance is saturated. The release ticket asks for multiple instances and enough capacity before customers arrive. The same company also runs a TCP game service whose partners need fixed addresses. The teams must choose a load balancer for each workload and test the scaling behavior against arrival times.
:::

## Scale where a new copy can accept work

Increasing an instance's size gives one server more CPU or memory. That can help a workload requiring a single process or a larger memory space. It leaves the instance as a single failure boundary. A stateless web tier can scale horizontally, adding targets across different AZs. Keep sessions or other state in shared services if a user must be able to move between targets. Check the downstream systems before increasing the maximum fleet size. More web instances can create more concurrent database connections and calls to the ticket inventory service.

An EC2 Auto Scaling group manages instance count between its minimum and maximum capacities. It tries to reach the desired capacity using the selected subnets and launch configuration. Use a launch template to define the AMI, instance type and configuration. Attach a target group to register instances with the load balancer, and enable the appropriate additional health checks if the group should replace instances that fail ELB health checks. Setting desired capacity to twelve is a request to bring the fleet there. It takes time to launch and prepare the instances, and AWS can encounter constraints such as capacity, quotas and unavailable subnet addresses.

| Need | Policy or action | What to measure |
|---|---|---|
| Maintain traffic per target near a tested level | Target tracking | Requests per target and request success as targets arrive |
| Add more capacity for larger alarm breaches | Step scaling | Alarm thresholds, adjustment sizes and time to recover |
| Start preparing for a sale at a known time | Scheduled scaling | Ready targets before customers arrive |
| Prepare for a recurring load pattern based on history | Predictive scaling | Forecast quality, with dynamic controls for unexpected demand |

## Match the load balancer to the traffic

Use an Application Load Balancer for an HTTP checkout that routes requests by hostname or path. It can forward checkout and inventory requests to different target groups. Use a Network Load Balancer for the TCP game traffic that requires stable addresses. An internet-facing NLB can use an Elastic IP address per enabled AZ. For a virtual network appliance which requires a Gateway Load Balancer integration, evaluate GWLB separately from the application and TCP service. Classic Load Balancer is a legacy option for existing deployments.

Cross-zone load balancing changes which targets an individual load balancer node can select. When it is disabled, that node only selects registered targets in its AZ. ALB enables cross-zone load balancing at the load balancer level, with target group settings that can override it for applicable groups. For NLB, inspect the setting and ensure availability and capacity in each enabled AZ. In either design, test the failure of one AZ at the traffic level the remaining targets must carry. Use the normal service DNS name for the test so the observed client path includes DNS and caching behavior.

## Apply a request count policy in a training group

Example 3 in the [AWS CLI scaling policy guide](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) uses `ALBRequestCountPerTarget` and disables scale-in for that policy. This adaptation uses a training target of 500 requests per minute per target. Use a load test to determine the appropriate value for the actual application. Save the JSON as `ticket-target-tracking.json` and replace the sample load balancer and target group parts in `ResourceLabel` with the corresponding ARN suffixes from the same existing ALB attachment.

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

The following command creates or updates the policy in a sandbox. Use a group that already has the target group attached. Keep a cleanup or rollback record for the policy if the group is shared with another exercise.

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

The ResourceLabel identifies the load balancer and its target group. A total request count cannot fall simply because the group doubled in size. Requests per target can fall when the group adds targets while total demand stays the same, which makes the metric suitable for target tracking when request work is reasonably uniform. If few requests are cheap and a small set performs expensive seat searches, compare how the metrics correlate with latency before choosing one. For queue workers, the age of the oldest job measures user wait while a metric such as backlog per running worker can reflect scaling pressure.

Compare the target value with a capacity estimate. With a steady arrival rate of 6,000 requests per minute and twelve equally loaded, healthy targets, the average is 500 requests per minute per target. If three targets become unavailable, the remaining nine receive about 667 requests per minute each under the same simplifying assumptions. Choosing a target count of twelve therefore covers the average normal case. If the use case must survive three targets failing at the same time while keeping each surviving target near 500, provision at least fifteen before the failure. Check the estimate against observed distribution across AZs and the latency of the busiest endpoints.

## Measure readiness before and after the peak

This walkthrough is an illustrative sale rehearsal based on EC2 Auto Scaling target tracking and scheduled scaling. It shows a pre-sale capacity change followed by a response to actual demand.

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "Arrive at the on-sale time with ready targets",
  "caption": "Simulated timeline using the AWS Auto Scaling scheduled scaling and target tracking guides.",
  "trademark": "Amazon EC2 and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {"id": "schedule", "label": "Schedule", "sub": "08:30 UTC"},
    {"id": "ready", "label": "Verify healthy targets", "sub": "08:37 UTC"},
    {"id": "sale", "label": "Tickets go on sale", "sub": "09:00 UTC"},
    {"id": "drain", "label": "Drain after the sale", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "Raise planned capacity", "note": "The scheduled action raises minimum and desired capacity before the known surge.", "activeNodes": ["schedule"]},
    {"label": "Verify traffic readiness", "note": "The team confirms the warm targets can handle a synthetic checkout, then checks the capacity across AZs.", "activeNodes": ["ready"]},
    {"label": "Track actual demand", "note": "The request metric can trigger additional scale-out up to the configured group limit.", "activeNodes": ["sale"]},
    {"label": "Restore baseline carefully", "note": "The example policy only scales out. Lower the scheduled floor and use the planned capacity reduction after demand subsides.", "activeNodes": ["drain"]}
  ]
}
```

A target can pass its health check before it has completed every startup activity. Measure time from launch to stable performance, then set the default instance warmup accordingly. Grace periods and warmup cover different concerns. The health check grace period protects a new instance from premature replacement after entering service. Warmup affects how dynamic scaling incorporates new instances and can protect against premature scale-in. Confirm that targets become healthy and that the checkout stays within its latency budget during the transition.

When the surge ends, verify that the scale-in plan preserves active work. A target group deregistration delay gives in-flight traffic time to finish. Check long connections and any background operations the server owns. Since the sample policy disables scale-in, the team needs a separate capacity reduction plan after the event. Changing the minimum later permits reduction. It does not by itself force the current fleet back to that minimum. Record who or what will set the new desired capacity and attend the post-sale checks.

In the rehearsal record, include the requested desired capacity, the number of registered healthy targets and the result of a completed ticket transaction. These observations distinguish a delayed instance launch from an unhealthy application target and from a saturated downstream inventory service. Capture them at the same timestamps during scale-out and after the planned reduction. Change one scaling setting at a time so the next run shows whether it improved the readiness interval or the customer response.

:::exam-lens Choose a scaling signal, a timing model and a protocol
A schedule prepares for a known event. Target tracking adjusts to observed demand per unit of capacity. Select ALB for HTTP routing and NLB for the stated static-address TCP requirement. Verify usable targets, surviving AZ capacity and a completed customer request before deciding the design solved the incident.
:::
