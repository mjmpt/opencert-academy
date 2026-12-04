---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Containers on AWS: ECS, EKS, Fargate, ECR and moving applications into containers"
summary: "Decide when to use containers, orchestrate them with ECS or EKS and plan the migration of an existing application into containers."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon ECS?"
    checked: 2026-11-23
    expect: ["amazon ecs", "task"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-11-23
    expect: ["kubernetes"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-11-23
    expect: ["fargate"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon ECR?"
    checked: 2026-11-23
    expect: ["container image"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A bank runs a Java application on a pair of large EC2 instances. Releases take a weekend, the instances are idle 70 percent of the time and a dependency upgrade once broke production because test and production servers differed. The architecture team wants to package the application as containers, run several services side by side, scale each service separately and avoid managing a fleet of servers. Some developers already know Kubernetes.

## What you need to know

### Why containers

A container packages an application with its libraries and runs as an isolated process on a shared operating system kernel. Containers start in seconds, use less overhead than virtual machines, run the same everywhere and let you pack many services on one host. They are a natural fit for microservices: small, independently deployable services, each with its own scaling and release cycle. A container image is immutable. Deployment means replacing running containers with a new image, which supports **immutable infrastructure**.

### Amazon ECR

Amazon Elastic Container Registry stores, scans and manages container images. It supports private and public repositories, image scanning (with Inspector), lifecycle policies to expire old images, immutable tags and replication across Regions and accounts. ECS, EKS, Fargate and Lambda container images pull from it.

### Amazon ECS

Amazon Elastic Container Service is the AWS-native orchestrator. Concepts:

- **Task definition**: the blueprint (images, CPU, memory, ports, environment, IAM roles, logging).
- **Task**: a running instance of a task definition. A **service** keeps a desired number of tasks running, replaces failed ones and integrates with load balancers and Application Auto Scaling.
- **Cluster**: logical group of tasks and services.
- **Launch types and capacity**: **Fargate** (serverless, no instances to manage), **EC2** (you manage the container instances, which gives control over instance types, GPUs, Spot and Reserved pricing) and ECS Anywhere for on-premises servers.
- **Task role** gives containers AWS permissions. The **task execution role** lets ECS pull images and write logs.
- Networking mode `awsvpc` gives each task its own network interface and security group.

### Amazon EKS

Amazon Elastic Kubernetes Service runs a managed Kubernetes control plane. You run workloads as pods on managed node groups (EC2), on Fargate, or on EKS Auto Mode, which manages nodes for you. Choose EKS when you need Kubernetes APIs, existing manifests and Helm charts, portability with other clouds or on-premises clusters, or the Kubernetes ecosystem. EKS Distro and EKS Anywhere run the same distribution outside AWS. IAM roles for service accounts or EKS Pod Identity give pods individual AWS permissions.

### ECS versus EKS and Fargate versus EC2

| Question | Choose |
|---|---|
| Simplest path, AWS-only, small team | ECS |
| Kubernetes skills, multi-cloud or hybrid portability | EKS |
| No server management, variable load | Fargate (with ECS or EKS) |
| Steady high utilization, GPUs, Spot pricing, specific instance types | EC2 capacity |
| Short single container web app with minimal config | AWS App Runner |

### Migrating applications into containers

A practical migration path:

1. **Assess** the application. Is it stateless? Where does it store session data, files and configuration? Stateful parts must move out of the container: sessions to ElastiCache or DynamoDB, files to S3 or EFS, configuration to Parameter Store or Secrets Manager.
2. **Containerize**: write a Dockerfile, build the image, push to ECR. AWS App2Container can analyze Java and .NET applications on servers and generate container images and deployment artifacts.
3. **Deploy** on ECS or EKS behind an Application Load Balancer, using rolling or blue/green deployments (CodeDeploy supports blue/green on ECS).
4. **Scale** with service auto scaling on CPU, memory or request count per target.
5. **Observe** with CloudWatch Container Insights and X-Ray.

Stateful workloads are possible: EFS volumes attach to ECS and EKS (including Fargate) for shared files, and EBS volumes can attach to ECS tasks and EKS pods. Databases generally stay on managed services such as RDS.

### Microservice design principles

Each service owns its data and exposes an API or events. Services are **stateless** where possible so any copy can serve any request and replacements are cheap. They communicate through load balancers, queues or events (previous lessons). They are deployed and scaled independently. Use a service mesh or AWS Cloud Map for service discovery when needed, and ECS Service Connect for simple discovery inside ECS.

## How it works in practice

Containerize the bank's application:

1. Write a Dockerfile that builds the JAR into a slim runtime image. Build and push:

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. Register a task definition with 1 vCPU and 2 GB memory, a task role that allows reading one secret and a log driver for CloudWatch Logs.
3. Create an ECS service on Fargate, three tasks across private subnets in three AZs, behind an ALB target group with health checks.
4. Attach target tracking scaling on the ALB request count per target.
5. Move the session store to ElastiCache and the uploaded files to S3 so tasks stay stateless.
6. Use CodeDeploy blue/green so a bad release rolls back automatically.

The team that wants Kubernetes can follow the same steps on EKS with Fargate profiles, and the Deployment manifest replaces the task definition.

## Common pitfalls

- **Storing state inside the container.** It disappears when the task is replaced.
- **One huge container with many processes.** Split by responsibility so each part scales and fails alone.
- **Choosing EKS without Kubernetes skills.** ECS is simpler when portability is not required.
- **Forgetting the roles.** The task role is for the application. The execution role is for ECS itself.
- **Public subnets with public IPs for tasks.** Use private subnets and an ALB.
- **Running containers as root with a mutable `latest` tag.** Pin versions and use immutable tags.

## Exam focus

- Decide whether a workload should use containers, and ECS versus EKS.
- Choose Fargate for no server management and EC2 for control or cost on steady loads.
- Explain how to migrate an application: externalize state, build to ECR, deploy behind a load balancer.
- Apply task roles and private networking for security.
- Connect containers with queues, events and load balancers for loose coupling.

## Summary

- Containers package applications for consistent, fast, dense deployment and suit microservices.
- ECR stores images. ECS is the AWS-native orchestrator. EKS runs managed Kubernetes.
- Fargate removes node management. EC2 capacity gives control and cost options.
- Migration means externalizing state and configuration before containerizing.
- Task roles and private subnets secure containers.
- Immutable images support safe rollouts and rollbacks.
