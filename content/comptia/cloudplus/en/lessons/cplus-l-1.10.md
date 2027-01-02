---
id: cplus-l-1.10
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.10]
lang: en
title: "Right compute, storage and network choices for a workload"
summary: "Turns a performance requirement into a resource choice across virtual machines, containers and functions, then shows how scaling bounds, workflow steps, storage operations and network distance each set a different limit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/performance-efficiency-pillar/welcome.html
    title: "Performance efficiency pillar (AWS Well-Architected)"
    checked: 2027-01-02
    expect:
      - "meet your latency and throughput requirements"
      - "select, configure, and scale the compute options"
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling (AWS)"
    checked: 2027-01-02
    expect:
      - "auto scaling groups use launch templates"
      - "never goes above this size"
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda (AWS)"
    checked: 2027-01-02
    expect:
      - "up to 30 minutes per invocation"
      - "you write a handler function"
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
    title: "Understanding the Lambda execution environment lifecycle (AWS)"
    checked: 2027-01-02
    expect:
      - "Lambda can reuse the environment"
      - "You should not assume that the execution environment will persist indefinitely"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Saltmarsh Surveying render backlog

Saltmarsh Surveying turns drone flights into elevation models. A single job runs a photogrammetry pipeline for 40 minutes on a 16-vCPU virtual machine, and the team keeps eight machines warm all night in case a client sends a flight before morning. The monthly bill is dominated by idle compute, while the afternoon queue still misses its deadline when three jobs arrive together. The lead engineer wants the pipeline to finish faster and cost less without a rewrite of the processing code.

:::

## Start from the requirement, not from the instance type

AWS's performance efficiency guidance starts by validating requirements and setting the performance indicators that reflect business needs, along with the tolerances and alerts that signal a drop. Only then does it select compute, data stores, and networking. That order matters. "Faster" is not a requirement; "40 minute jobs finish in 25 minutes and a queue of three clears within an hour" is.

The pillar groups the work into capabilities: performance requirements, resource selection and configuration for compute and hardware, data management, networking and content delivery, and monitoring and testing. Each capability has its own trade-offs, and a change in one usually moves another. A bigger instance fixes a CPU bound job and raises the bill; a cache removes a database round trip and adds a consistency question.

## VM, container and serverless as three trade-off points

The three compute shapes differ in who owns the operating system and in what the unit of scaling is. A virtual machine gives you a full guest operating system, so you can install anything and you also patch everything. A container shares the host kernel, starts in about a second, and packages the application with its dependencies, so the unit is small and the host still needs maintenance. A serverless function has no server to patch at all: you write a handler, connect a trigger, and the platform runs it.

Lambda's documentation describes event functions, web functions, and microVMs as different compute primitives. Event functions run code in response to events or API calls. Their execution environments may be reused, but the function must not depend on local state surviving between invocations. Web functions run an HTTP server and serve concurrent requests per execution environment. MicroVMs provide an isolated environment per user or job. AWS documents a 30-minute maximum for event-function invocations and up to 8 hours for microVMs. Those limits decide placement: a 40 minute photogrammetry run does not fit an event-function invocation, so it belongs on a virtual machine or a container, while job submission and notification can fit a function.

| Shape | Start time | State between runs | Scaling unit | Patching |
|---|---|---|---|---|
| Virtual machine | Minutes | Disk persists | One machine | You patch the guest |
| Container | About a second | Writable layer is lost | One container | Host and base image |
| Serverless function | Milliseconds to seconds | None by default | One invocation | Provider |

## Auto scaling groups and the numbers that bound them

An auto scaling group keeps a group of instances at a size between a minimum and a maximum. You set the minimum, the desired capacity and the maximum, and scaling policies adjust the count inside those bounds. Groups use launch templates as the definition of each instance, which is what makes a replacement identical to the original.

Health checking is the other half. The group watches instance health, replaces impaired instances to hold the desired count, and can use custom health checks that test the application rather than the hypervisor. It can spread instances across several availability zones, mix instance types and purchase options in one group, and register and deregister instances with a load balancer as they come and go. The same page adds that a group can combine on-demand capacity with reserved instances and savings plans, so a commitment can still cover the steady part of an elastic fleet.

```text
group: min 4, desired 6, max 12
policy: when average CPU over 5 minutes is above 70 percent, add 2 instances
  at 6 instances: 6 x 16 vCPU = 96 vCPU in the group
  scale out to 8: 8 x 16 = 128 vCPU
  if demand keeps rising: 10 -> 12 (the maximum stops the policy)
```

Two design notes. A group that scales on CPU will not help a job that is waiting on a database, because the bottleneck is not in the group. And a group that scales in aggressively will interrupt long jobs unless you use scale-in protection or a termination policy that keeps the machines with work.

## Workflow orchestration keeps steps in order

A pipeline is rarely one call. A survey job submits a file, converts it, runs the model, checks the result, notifies the client, and archives the input. Workflow orchestration expresses that sequence as a state machine: each step has an input, an output, a retry rule, and a recorded result. When a step fails, the run resumes at that step rather than at the beginning.

The compute decision and the workflow decision are separate. A workflow can call a function for the submit step, a container for the conversion, and a virtual machine for the model. Serverless platforms now stretch workflow duration as well: Lambda's durable functions let an event-driven workflow span as much as a year. Long waits, such as a client approval that takes two days, are therefore not a reason to keep a virtual machine running.

## Storage: IOPS and throughput are different budgets

IOPS counts operations per second. Throughput counts bytes per second. A workload that reads 4 KiB records randomly can be limited by IOPS; a workload that streams 4 MiB frames can be limited by throughput. The same device can perform well for one and poorly for the other, because each operation carries fixed overhead that a large transfer amortizes.

```text
random 4 KiB reads at 3,000 IOPS
  = 3,000 x 4 KiB per second
  = 12,000 KiB per second
  = about 11.7 MiB per second

sequential 1 MiB reads at 3,000 IOPS would be 3,000 MiB per second,
which most single volumes cannot deliver, so the limit moves to throughput.
```

The practical rule is to measure the request size first. A database with 8 KB pages and a high commit rate needs IOPS. A video pipeline with large sequential reads needs throughput. Provisioning one does not automatically give you the other, and on some services the two are bought separately.

## Network latency and throughput decide placement

The pillar asks you to choose network features, protocol options, load balancing, connectivity and workload location against explicit latency and throughput targets. Latency is the round trip time for a message. Throughput is how many bytes per second the path carries. They are related by the bandwidth-delay product: the amount of data that must be in flight to fill the path.

```text
path: 200 Mbit/s, round trip 50 ms
bytes in flight = 200,000,000 bit/s x 0.05 s / 8
                = 1,250,000 bytes
                = 1.25 MB
```

A single stream that keeps 1.25 MB in flight fills that path. A request-response protocol with a small window will not, however fast the link is, which is why latency hurts small requests more than large transfers. The levers are placement (move the workload closer to the users or the data), connection reuse, caching at the edge, and load balancing across paths.

:::exam-lens Choosing the unit before the product

Objective 1.10 covers optimizing a workload with the right resource. Use one rule: name the bottleneck and its unit before choosing a service. CPU bound and long running points to a virtual machine or container; short, event driven, and bursty points to a function; random small reads point to IOPS; large sequential reads point to throughput; many small requests across distance point to latency and placement. The common wrong turn is scaling the compute tier when the queue is waiting on a database, or buying IOPS for a streaming job that needs bandwidth. Another wrong turn is ignoring the invocation time limit of a serverless platform when placing a long job.

:::
