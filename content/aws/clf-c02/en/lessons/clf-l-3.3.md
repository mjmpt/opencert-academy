---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: en
title: "Compute on AWS: EC2, containers, Lambda, Auto Scaling and load balancers"
summary: "EC2 instance families, when to use containers or serverless, how Auto Scaling and Elastic Load Balancing work together, and the simpler platform options."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/create-auto-scaling-group.html
    title: "Create an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-23
    expect: ["target-group-arns", "health-check-grace-period"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Media Platform Compute Modernization
A media company is retiring aging servers hosting three very different workloads: a web front end whose traffic triples every lunchtime and drops near zero overnight, a 2-hour nightly CPU-intensive video transcoding batch, and a short script that resizes editor image uploads a few hundred times a day. Matching each workload to the right **Amazon EC2** family, **Auto Scaling + Elastic Load Balancing**, **Containers/Fargate**, or **AWS Lambda** removes late-night server pages and idle compute spend.
:::

## How Elastic Load Balancing, EC2 Auto Scaling, and Lambda work together

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Pairing Application Load Balancer with EC2 Auto Scaling and event-driven AWS Lambda",
  "caption": "Illustrative media site. An Application Load Balancer checks web targets, an Auto Scaling group maintains capacity, and S3 uploads trigger a Lambda Event Function.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Event Trigger", "label": "S3 Upload Bucket" },
    { "id": "lam", "role": "On-demand Event Function", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "registered targets" },
    { "from": "asg", "to": "s3", "label": "editor uploads image" },
    { "from": "s3", "to": "lam", "label": "event invocation" }
  ],
  "steps": [
    {
      "label": "1. Route HTTP traffic across healthy targets (Elastic Load Balancing)",
      "note": "An Application Load Balancer can route HTTP requests by host or path. It normally routes to healthy targets. If every registered target in a target group fails health checks across the enabled zones, the load balancer can fail open and route to those targets.",
      "activeNodes": ["alb"],
      "states": { "alb": "Health checks active" },
      "badge": "ELB spreads traffic; Auto Scaling changes instance count"
    },
    {
      "label": "2. Scale out at lunchtime and auto-heal failures (EC2 Auto Scaling)",
      "note": "The group launches from a template across two Availability Zones. In this example it has a minimum of two, a maximum of ten and a separately configured CPU target of 50 percent. Group health checks can trigger replacement of unhealthy instances.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 instances" },
      "badge": "Verify that a replacement becomes healthy"
    },
    {
      "label": "3. Resize an image after an S3 upload (AWS Lambda)",
      "note": "The upload notification invokes the configured on-demand Lambda Event Function. Its maximum timeout is 30 minutes. This design uses on-demand request and compute charges, and the image job needs far less than the maximum timeout.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Pay per request & ms" },
      "badge": "The two-hour transcode runs as a separate batch job"
    }
  ]
}
```

## Choosing the right EC2 Instance Family

| EC2 Instance Family | Hardware strength | Classic CLF-C02 workloads |
|---|---|---|
| **General purpose** | Balanced CPU, memory, and networking | Web servers, small databases, dev/test |
| **Compute optimized** | High-performance CPUs | Batch processing, **video transcoding**, game servers, scientific modeling |
| **Memory optimized** | Massive RAM-to-CPU ratio | In-memory databases, real-time big-data analytics |
| **Storage optimized** | High sequential read/write local NVMe/SSD IOPS | Data warehouses, log processing, heavy transactional local DBs |
| **Accelerated computing** | Hardware **GPUs** / specialized accelerators | Machine learning training/inference, 3D graphics rendering |

## Containers, Serverless, and Managed Platform shortcuts

| Service | What it does | Who manages underlying servers? |
|---|---|---|
| **Amazon ECS** | AWS's native container orchestrator | Customer (on EC2) OR AWS (on **Fargate**) |
| **Amazon EKS** | Managed **Kubernetes** control plane | Customer (on EC2) OR AWS (on **Fargate**) |
| **AWS Fargate** | **Serverless compute engine** for containers on ECS and EKS (NOT a separate orchestrator) | **AWS** (you define task CPU/RAM only) |
| **Amazon ECR** | Managed private container image registry | **AWS** |
| **AWS Lambda** | Serverless event-driven functions. On-demand Event Functions can run up to 30 minutes per invocation. | AWS manages on-demand compute infrastructure |
| **AWS Elastic Beanstalk** | Managed PaaS: upload code and AWS provisions EC2, ELB, and Auto Scaling automatically while letting you inspect underlying resources | AWS automates orchestration; underlying resources stay visible |
| **Amazon Lightsail** | Predictable flat-monthly-bundle virtual servers | Simple websites & small apps |
| **AWS Batch** | Managed dynamic batch compute scheduling at scale | AWS provisions/scales compute per batch job |

## Connect a launch template to the web target group

This command adapts the [AWS CLI example that creates a group with a target group](https://docs.aws.amazon.com/cli/latest/reference/autoscaling/create-auto-scaling-group.html#examples). Replace the fictional template, version, subnet IDs and target group ARN with resources in your authorized sandbox. The existing target group needs to belong to the same VPC as the subnets. A load balancer listener must send traffic to that target group before requests reach the new instances. This example creates billable resources if run against AWS. The group has two zones for the scenario, and desired capacity starts at two. Traffic demand can change that desired count later when a scaling policy is configured.

```bash
# Attach a multi-AZ Auto Scaling group to an ALB target group
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name web-asg \
  --launch-template LaunchTemplateName=web-lt,Version=1 \
  --min-size 2 --max-size 10 --desired-capacity 2 \
  --health-check-type ELB --health-check-grace-period 600 \
  --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" \
  --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

After creating a group, read its live state with `aws autoscaling describe-auto-scaling-groups --auto-scaling-group-names web-asg`. Check its subnet list, desired capacity and instance lifecycle states in the [describe command response](https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html#output). Then use the target group's health view to verify registration and application health. An EC2 instance can be running while the web application is still starting. When every registered target fails health checks, the load balancer can fail open. Keep a separate application alarm so the team has evidence that users can successfully reach the web endpoint during deployment or a failure.

The health check type enables the group to use the load balancer's health information as well as EC2 health. The grace period gives a new instance time to initialize before the group uses those health failures for replacement. It is a scenario choice taken from the vendor example. Evaluate the time the actual application needs to boot and become ready. A grace period does not force the load balancer to send traffic to a target that has yet to pass its initial checks. The CPU target in the walkthrough would be a separate target-tracking policy. Creating the group and setting minimum and maximum sizes does not install that policy.

## Set the function timeout for the image workload

The [AWS Lambda timeout guide](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) sets the limit for an on-demand Event Function invocation at 1,800 seconds. The configured timeout and the maximum are different. Choose a timeout after testing typical files and the largest inputs you expect to accept. Leave time for a slow S3 read or a larger image, and check error and duration metrics after deployment. A synchronous caller can have its own shorter response timeout. A setting that lets the function keep running does not extend an upstream connection. This image scenario uses asynchronous S3 notifications, so it avoids making the uploader wait for the resized file.

AWS documents up to 90 minutes for asynchronous invocations and eligible event source mappings on Lambda Managed Instances. The longer limit excludes Amazon MQ and Amazon DocumentDB event source mappings, and synchronous invocations remain subject to the 30-minute maximum. The two-hour transcode exceeds both limits. A managed batch job suits that workload when its input is durable and processing can be separately scheduled. Keep the image consumer and the nightly transcode separate so a long batch can neither delay a new upload's processing nor influence the web tier's scaling signal.

The image function in this example uses ordinary on-demand compute. Request counts and compute duration contribute to its charges. Provisioned Concurrency has a separate charge while it is configured. Other resources such as S3 can incur costs regardless of how often the function runs. Include the whole pipeline when comparing the cost of the old media server with the proposed layout.

Write resized images to a separate destination bucket in this design. If the function writes back to the same bucket and its writes match the notification filter, that output can invoke the function again. The [AWS guide to S3 notifications](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) documents this risk and also describes filtering event notifications to a specific input prefix.

:::predict Predict before checking: a team wants to run containerized microservices using **Amazon ECS** without provisioning, patching, or right-sizing underlying EC2 host instances. Which AWS compute engine should they pair with ECS?
**AWS Fargate.** Fargate is the **serverless compute engine** for containers running on **Amazon ECS** or **Amazon EKS**: you specify container CPU and memory per task and AWS manages all host infrastructure underneath.
:::

:::warning Common compute exam traps
- **Putting the two-hour transcode into a single Event Function invocation.** Use a batch job or divide the work into shorter resumable units.
- **Confusing Auto Scaling with Elastic Load Balancing**: **Auto Scaling** adds/removes/replaces instances; **ELB** distributes incoming traffic across healthy instances.
- **Calling Fargate an orchestrator**: **ECS** and **EKS** orchestrate containers; **Fargate** is the serverless compute engine that runs their containers without EC2 hosts.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.3) checkpoints
- Match all **five EC2 families**: General purpose, Compute optimized, Memory optimized, Storage optimized, Accelerated computing (GPUs).
- Distinguish **ECS** (container orchestration), **EKS** (managed Kubernetes), **Fargate** (serverless container compute), **ECR** (image registry), and **Lambda** (event-driven functions).
- Separate **Application Load Balancer** (L7 HTTP/HTTPS), **Network Load Balancer** (L4 TCP/UDP, static IPs), and **Gateway Load Balancer** (third-party inspection appliances), plus **Elastic Beanstalk**, **Lightsail**, and **AWS Batch**.
:::
