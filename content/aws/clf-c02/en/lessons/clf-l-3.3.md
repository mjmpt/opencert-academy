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
  "caption": "ELB routes web traffic only to healthy instances across AZs while Auto Scaling adjusts capacity automatically, and S3 uploads invoke serverless AWS Lambda with zero idle cost.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Event Trigger", "label": "S3 Upload Bucket" },
    { "id": "lam", "role": "Serverless (<=15m)", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "healthy targets only" },
    { "from": "asg", "to": "s3", "label": "editor uploads image" },
    { "from": "s3", "to": "lam", "label": "event invocation" }
  ],
  "steps": [
    {
      "label": "1. Route HTTP traffic across healthy targets (Elastic Load Balancing)",
      "note": "An Application Load Balancer (Layer 7 HTTP/HTTPS) routes by host/path only to healthy EC2 targets across multiple AZs. Use Network Load Balancer (Layer 4 TCP/UDP) for ultra-high performance/static IPs, or Gateway Load Balancer for third-party network appliances.",
      "activeNodes": ["alb"],
      "states": { "alb": "Health checks active" },
      "badge": "ELB spreads traffic; Auto Scaling changes instance count"
    },
    {
      "label": "2. Scale out at lunchtime and auto-heal failures (EC2 Auto Scaling)",
      "note": "Defined from a Launch Template across 2+ AZs (min 2, max 10), target-tracking CPU at 50% adds instances during lunchtime peaks, removes them overnight, and replaces unhealthy servers automatically.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 instances" },
      "badge": "Nobody gets paged when one EC2 server fails"
    },
    {
      "label": "3. Run short event-driven tasks with zero servers (AWS Lambda)",
      "note": "Every uploaded editor photo triggers AWS Lambda automatically. Lambda scales per request, runs up to 15 minutes per invocation, needs zero OS patching, and bills $0 when idle.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Pay per request & ms" },
      "badge": "Jobs exceeding 15 minutes belong on EC2, Fargate, or AWS Batch"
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
| **AWS Lambda** | Serverless event-driven functions (**15-minute max** per invocation) | **AWS** (you provide code only) |
| **AWS Elastic Beanstalk** | Managed PaaS: upload code and AWS provisions EC2, ELB, and Auto Scaling automatically while letting you inspect underlying resources | AWS automates orchestration; underlying resources stay visible |
| **Amazon Lightsail** | Predictable flat-monthly-bundle virtual servers | Simple websites & small apps |
| **AWS Batch** | Managed dynamic batch compute scheduling at scale | AWS provisions/scales compute per batch job |

```bash
# Attach a multi-AZ Auto Scaling group to an ALB target group
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name web-asg \
  --launch-template LaunchTemplateName=web-lt \
  --min-size 2 --max-size 10 --desired-capacity 2 \
  --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" \
  --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

:::predict Predict before checking: a team wants to run containerized microservices using **Amazon ECS** without provisioning, patching, or right-sizing underlying EC2 host instances. Which AWS compute engine should they pair with ECS?
**AWS Fargate.** Fargate is the **serverless compute engine** for containers running on **Amazon ECS** or **Amazon EKS**: you specify container CPU and memory per task and AWS manages all host infrastructure underneath.
:::

:::warning Common compute exam traps
- **Putting a 45-minute video encode into one AWS Lambda call**: Lambda caps single invocations at **15 minutes**; use Compute-Optimized EC2, Fargate, or AWS Batch.
- **Confusing Auto Scaling with Elastic Load Balancing**: **Auto Scaling** adds/removes/replaces instances; **ELB** distributes incoming traffic across healthy instances.
- **Calling Fargate an orchestrator**: **ECS** and **EKS** orchestrate containers; **Fargate** is the serverless compute engine that runs their containers without EC2 hosts.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.3) checkpoints
- Match all **five EC2 families**: General purpose, Compute optimized, Memory optimized, Storage optimized, Accelerated computing (GPUs).
- Distinguish **ECS** (AWS container orchestrator), **EKS** (managed Kubernetes), **Fargate** (serverless container compute engine), **ECR** (image registry), and **Lambda** (serverless code, <=15 min).
- Separate **Application Load Balancer** (L7 HTTP/HTTPS), **Network Load Balancer** (L4 TCP/UDP, static IPs), and **Gateway Load Balancer** (third-party inspection appliances), plus **Elastic Beanstalk**, **Lightsail**, and **AWS Batch**.
:::
