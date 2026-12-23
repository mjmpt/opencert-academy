---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Containers on AWS: ECS, EKS, Fargate, ECR and moving applications into containers"
summary: "Choose an AWS container platform and diagnose how a release places, starts and verifies new service tasks."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A payments release must replace nodes safely
A bank runs a Java payments service on two EC2 instances. Test and production use different library versions after manual patching. The next release packages the dependencies in a container image. Operators need to explain why an old version is still taking traffic even though the new image exists in Amazon ECR.
:::

## Choose who owns scheduling and compute

A container image packages the application and its runtime dependencies. The container runs on a compatible kernel and CPU architecture. Publish a new image from a repeatable build. Use a digest or an immutable release tag so a rollout and rollback can refer to an identifiable artifact. A task may still depend on external configuration, access permissions and reachable data services. Include those dependencies in the release record because two tasks running the same image can behave differently when those inputs differ.

Amazon ECS uses a task definition to describe the containers, resources, network, permissions and logging. A task is the running unit created from the definition. An ECS service manages the desired number of tasks and their replacement. ECS services can register tasks with a load balancer target group so the application can remain reachable across replacements. An ECS cluster groups tasks and services along with their compute configuration.

Amazon EKS provides a managed Kubernetes control plane. Select it when existing workloads rely on Kubernetes APIs, manifests and tooling or when the team already operates Kubernetes. Compute can include EKS managed node groups, EKS Auto Mode or eligible workloads on Fargate. A pod on EKS Fargate must match a Fargate profile. If the application requires DaemonSets, privileged containers or EBS-backed pods, choose a supported compute option other than EKS Fargate.

| Workshop requirement | Choice | What the team still owns |
|---|---|---|
| Run an AWS-integrated service without managing hosts | ECS on Fargate | Task definition, resources, network paths and service behavior |
| Use existing Kubernetes manifests with node-level workloads | EKS with compatible node compute | Kubernetes workload manifests and service configuration |
| Control EC2 instance selection in an ECS fleet | ECS on EC2 capacity | The EC2 capacity and its lifecycle, in addition to the task definitions |
| Store and distribute a versioned container image | Amazon ECR | Image build, repository behavior and release references |

## Plan access for the pull and for the application

Amazon ECR stores images. The ECS task execution role lets the agent perform required operations such as pulling from a private ECR repository or writing container logs. The task role grants permissions to the application running inside the container. For example, a payment task can have the execution role needed to pull the release image and the separate task role needed to read the application's configuration. Check which identity performs a failing operation before modifying a policy.

Fargate tasks use task-level networking with an elastic network interface. A task in a private subnet needs a path to the services it calls. A combination of suitable VPC endpoints or NAT egress can support the image pull, logs and other dependencies. If the image pull fails, check whether the task can resolve and reach the registry and its required layer storage endpoints. Then check the execution role for the pull permissions. If the task starts but cannot read a DynamoDB item, investigate the task role and the network path used by the running application.

Externalize state before replacing the first production task. For the bank, one task can start a payment and a different task can handle the next HTTP request. The transaction ID and its current status belong in a durable service. Store user sessions centrally if continuity requires it, and put uploaded files in a suitable shared storage service. Migrating to containers can leave the Java application as a single service initially. Split it when release ownership, scaling and data boundaries justify the change.

## Inspect the ECS service before replacing anything

The [AWS CLI ECS guide](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) shows `describe-services` for one service. This read-only adaptation selects a named training cluster and a payment service. Substitute existing sandbox names. The query projects the active task definition, deployments and most recent service event.

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

In this simulation the old revision still runs two tasks. The new primary deployment has not started running its target tasks. The new revision appearing in the response proves that ECS accepted the update. It does not show that the new containers can serve payments.

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

The example omits an event to emphasize that the projected state itself does not identify a cause. Check the service events, then the stopped task's reason and the application's logs. An image that cannot be pulled needs a different correction from a container that starts and then fails the target group health check. An inability to place additional tasks could instead indicate insufficient usable addresses or compute capacity for the deployment. Compare the target group's results for the new tasks with the container log lines from the same interval. Keep the revision and the task ID in the incident record.

Extend the exercise with two disposable task definitions. In one, point the image reference at a release tag that the team has intentionally omitted from the training repository. In the other, provide a correctly published image that listens on a different port from the configured health check. Compare the observed failure stages. The first example cannot start the expected application container. The second can start a container whose target never becomes healthy. Revert to the working task definition and check that the application reaches its intended healthy task count. This rehearsal helps the operator recognize whether the next failure is in the image delivery path or the request path.

## Verify the rollout from a payment client

For an ECS rolling update, a deployment circuit breaker can detect a deployment that cannot stabilize. If automatic rollback is enabled and there is a previous completed deployment to roll back to, ECS can restore that deployment. The team still needs to check the client-facing result. A new task may pass a lightweight health check but use an incompatible database schema. Run a synthetic payment against the training environment before allowing the change to proceed. Preserve its transaction ID and verify that the application can read the stored transaction after requests switch to the new revision. Repeat against the rollback version.

Suppose two tasks run the previous image and the group can support one extra task during the update. A third task can receive requests once its relevant checks pass. The service can then remove one old task while keeping the planned capacity. If the new revision fails its health check, confirm the healthy previous targets remain available and use the service event to identify the failing stage. Make sure a scaling policy measures demand on the service, such as a meaningful request metric, and leaves capacity for both the rollout and rollback.

Record the image digest and task definition revision together. Check the registered target version after rolling back so that the test verifies the artifact clients actually reached.

:::exam-lens Distinguish the registry, orchestrator and capacity
ECR keeps the image, ECS or EKS schedules the workload, and Fargate or node capacity runs it. Choose the combination that supports the application's interfaces and operational needs. Diagnose a release by the observed boundary: pull, placement, container start, load balancer health or a failed business request.
:::
