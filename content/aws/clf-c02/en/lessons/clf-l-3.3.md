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

## Scenario

A media company runs three workloads on old servers. A web front end has traffic that triples every day at lunchtime and falls to almost nothing at night. A nightly video transcoding job needs strong CPUs for about two hours. A small piece of code resizes each image that editors upload, a few hundred times a day. The servers are due for replacement, and the architect has a ticket: "Pick the right AWS compute option for each workload, and make the web front end survive a server failure without anyone being paged."

## What you need to know

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** gives you virtual servers called **instances**. You choose an **Amazon Machine Image (AMI)** with the operating system, an **instance type** with the CPU and memory, storage, a network and a security group. You manage the operating system and everything on it. EC2 fits workloads that need full control, a specific OS, or software that expects a server.

### Instance families

Instance types are grouped into families by what they are good at.

| Family | Strength | Typical workloads |
|---|---|---|
| **General purpose** | Balance of CPU, memory and network | Web servers, small databases, development |
| **Compute optimized** | High CPU performance | Batch processing, video encoding, game servers, scientific modelling |
| **Memory optimized** | Large memory for data sets held in memory | In-memory databases, real-time big data analytics |
| **Storage optimized** | High, fast local disk I/O | Data warehouses, log processing, large transactional databases |
| **Accelerated computing** | GPUs or other hardware accelerators | Machine learning, graphics rendering, video processing |

The transcoding job fits a compute optimized instance. The web front end fits general purpose.

### Containers

A container packages an application with its libraries so it runs the same everywhere. AWS offers:

- **Amazon Elastic Container Service (Amazon ECS)**: AWS's own container orchestration service.
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: managed Kubernetes, for teams that already use Kubernetes or want its ecosystem.
- **AWS Fargate**: a serverless compute engine for containers on ECS and EKS. You define CPU and memory for each task and do not manage the EC2 instances underneath.
- **Amazon Elastic Container Registry (Amazon ECR)**: stores container images.

With ECS or EKS you can run containers on EC2 instances you manage, or on Fargate where AWS manages the servers.

### Serverless compute: AWS Lambda

**AWS Lambda** runs your code without provisioning or managing servers. A function starts when an event arrives, such as a file upload to S3, an API call or a schedule. Lambda scales by running more copies in parallel, and you pay for the number of requests and the compute time used. A single invocation can run for up to 15 minutes, so Lambda suits short tasks rather than long jobs. The image resize code is a classic Lambda case: it runs a few hundred times a day and costs nothing when idle.

### Comparing compute options

| Option | You manage | Scaling | Best for |
|---|---|---|---|
| **EC2** | OS, patches, runtime, app | Auto Scaling groups | Full control, long-running servers |
| **ECS or EKS on EC2** | Instances and containers | Cluster and service scaling | Containers with control over hosts |
| **Fargate** | Containers only | Per task | Containers without servers to manage |
| **Lambda** | Code only | Automatic, per request | Short, event-driven tasks |

### Amazon EC2 Auto Scaling

An **Auto Scaling group** keeps a set number of healthy instances running. You set a minimum, a maximum and a desired capacity. If an instance fails a health check, the group replaces it. **Scaling policies** add or remove instances, for example to keep average CPU near 50 percent. A **launch template** tells the group which AMI, instance type and security group to use.

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** spreads incoming traffic across healthy targets in several Availability Zones.

| Load balancer | Layer | Use |
|---|---|---|
| **Application Load Balancer** | HTTP and HTTPS (layer 7) | Web apps; routing by path or host name |
| **Network Load Balancer** | TCP and UDP (layer 4) | Very high performance, static IPs, non-HTTP protocols |
| **Gateway Load Balancer** | Network traffic to appliances | Third-party firewalls and inspection tools |

Auto Scaling and ELB work as a pair: the group adds and replaces instances, and the load balancer sends traffic only to the healthy ones.

### Simpler platform options

- **AWS Elastic Beanstalk**: you upload application code, and it provisions and manages the instances, load balancer and Auto Scaling for you. You can still see and change the underlying resources.
- **Amazon Lightsail**: simple virtual servers with a fixed monthly bundle, for small websites and simple apps.
- **AWS Batch**: runs batch computing jobs at any scale and manages the compute for you.

## How it works in practice

The architect writes the compute plan.

```text
Workload            Choice                                Why
Web front end       EC2 general purpose in an Auto        Lunchtime peak, must survive
                    Scaling group, min 2, max 10,          an instance or AZ failure
                    behind an Application Load Balancer
Video transcoding   EC2 compute optimized, started by     Two hours of heavy CPU a night
                    schedule, terminated after the job
Image resize        AWS Lambda triggered by S3 upload     Short, event driven, idle most of the day
```

### Building the web tier

1. Create a launch template with the web AMI, a general purpose instance type and the web security group.
2. Create an Auto Scaling group across two Availability Zones with minimum 2, desired 2 and maximum 10.
3. Add a target tracking policy: keep average CPU at 50 percent.
4. Create an Application Load Balancer in public subnets and attach the group's target group.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

At lunchtime the CPU rises, the policy adds instances, and the load balancer starts sending traffic to each new instance once it passes health checks. At night the group shrinks back to two. If an instance fails, the group replaces it and nobody is paged.

### The image function

The Lambda function is connected to the upload bucket with an S3 event notification. Each upload runs the function once. There is no server to patch, and the monthly cost is a few hundred short invocations.

## Common pitfalls

- **Running short, event-driven code on an always-on EC2 instance.** Lambda costs nothing when idle and needs no patching.
- **Putting a job longer than 15 minutes in one Lambda invocation.** Use EC2, Fargate, AWS Batch or split the work.
- **Confusing Auto Scaling with load balancing.** Auto Scaling changes the number of instances. ELB spreads traffic over them.
- **Thinking Fargate is a separate container orchestrator.** Fargate is the serverless compute engine for ECS and EKS.
- **Placing all instances in one Availability Zone.** Spread the Auto Scaling group across at least two AZs for high availability.

## Exam focus

- Match a workload to an EC2 instance family.
- Choose between EC2, containers on ECS or EKS, Fargate and Lambda for a described need.
- Explain how Auto Scaling groups give elasticity and replace failed instances.
- Describe what Elastic Load Balancing does and when to use an Application or Network Load Balancer.
- Recognize Elastic Beanstalk and Lightsail as simpler ways to run applications.

## Summary

- EC2 gives virtual servers grouped into families: general purpose, compute, memory, storage and accelerated.
- ECS and EKS run containers; Fargate runs them without servers to manage.
- Lambda runs event-driven code for up to 15 minutes per invocation, with no servers.
- Auto Scaling adjusts and heals instance counts; ELB spreads traffic over healthy targets.
- Elastic Beanstalk and Lightsail simplify running an app when you do not need full control.
