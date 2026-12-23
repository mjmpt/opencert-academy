---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hans
title: "AWS 上的容器: ECS、EKS、Fargate、ECR 与应用容器化迁移"
summary: "选择合适的 AWS 容器平台，并诊断发布过程如何放置、启动和验证新的服务任务。"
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

:::brief 支付发布必须安全替换节点
一家银行在两台 EC2 实例上运行 Java 支付服务。由于手动打补丁，测试环境与生产环境使用了不同的库版本。下次发布将依赖项打包进容器镜像。运维人员需要解释为何尽管 Amazon ECR 中已存在新镜像，旧版本仍在承接流量。
:::

## 选择由谁负责调度与算力

容器镜像封装了应用及其运行时依赖。容器运行在兼容的内核和 CPU 架构上。通过可重复构建发布新镜像，并使用摘要（digest）或不可变发布标签，以便发布与回滚引用可识别的构件。任务仍可能依赖外部配置、访问权限和可达的数据服务。请将这些依赖写入发布记录，因为运行相同镜像的两个任务在这些输入不同时可能表现各异。

Amazon ECS 使用任务定义描述容器、资源、网络、权限和日志记录。任务是根据定义创建的运行单元。ECS 服务管理期望任务数及其替换。ECS 服务可将任务注册到负载均衡器目标组，使应用在替换期间保持可达。ECS 集群将任务和服务与其算力配置分组管理。

Amazon EKS 提供托管 Kubernetes 控制平面。当现有工作负载依赖 Kubernetes API、清单与工具，或团队已在运维 Kubernetes 时选择它。算力可包括 EKS 托管节点组、EKS Auto Mode 或 Fargate 上符合条件的工作负载。EKS Fargate 上的 Pod 必须匹配 Fargate 配置文件。如果应用需要 DaemonSets、特权容器或 EBS 支持的 Pod，请选择除 EKS Fargate 之外的兼容算力选项。

| 需求 | 选择 | 团队仍需负责的内容 |
|---|---|---|
| 运行与 AWS 集成的服务且不管理主机 | Fargate 上的 ECS | 任务定义、资源、网络路径与服务行为 |
| 将现有 Kubernetes 清单用于节点级工作负载 | 搭配兼容节点算力的 EKS | Kubernetes 工作负载清单与服务配置 |
| 控制 ECS 集群中的 EC2 实例选择 | EC2 容量上的 ECS | 除任务定义外的 EC2 容量及其生命周期 |
| 存储并分发带版本的容器镜像 | Amazon ECR | 镜像构建、仓库行为与发布引用 |

## 为拉取镜像和应用本身规划访问权限

Amazon ECR 存储镜像。ECS 任务执行角色允许代理执行必需操作，例如从私有 ECR 仓库拉取镜像或写入容器日志。任务角色向容器内运行的应用授予权限。例如，支付任务可以拥有用于拉取发布镜像的执行角色，以及用于读取应用配置的独立任务角色。修改策略前先检查是哪个身份发起了失败操作。

Fargate 任务使用带有弹性网络接口的任务级网络。位于私有子网的任务需要通往其调用服务的路径。合适的 VPC 终端节点或 NAT 出站组合可支持镜像拉取、日志和其他依赖。如果镜像拉取失败，先检查任务能否解析并到达仓库及所需层存储终端节点，再检查执行角色的拉取权限。如果任务已启动但无法读取 DynamoDB 项目，请检查任务角色和运行中应用使用的网络路径。

替换首个生产任务前先将状态外部化。对于该银行，一个任务可能发起支付，另一个任务处理下一个 HTTP 请求。事务 ID 及其当前状态属于持久服务。如果连续性需要，请集中存储用户会话，并将上传文件放入合适的共享存储服务。迁移到容器初期可将 Java 应用保留为单个服务；待发布归属、扩缩容和数据边界成熟后再拆分。

## 替换前先检查 ECS 服务

[AWS CLI ECS 指南](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) 展示了针对单个服务的 `describe-services`。此只读调整版本选择一个具名培训集群和支付服务。请替换为沙盒中的真实名称。该查询投影活动任务定义、部署以及最新服务事件。

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

在此模拟中，旧修订版仍在运行两个任务，新的主部署尚未启动目标任务。响应中出现新修订版只证明 ECS 接受了更新，并不能说明新容器已能处理支付。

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

该示例省略了事件字段，以强调仅靠投影状态无法定位原因。请检查服务事件、停止任务的原因以及应用日志。镜像无法拉取所需的修复方式不同于容器启动后未通过目标组健康检查。无法放置额外任务则可能表示可用地址或算力容量不足。对比同一时间段新任务的目标组结果和容器日志，并在事件记录中保留修订版与任务 ID。

用两个一次性任务定义扩展练习。一个将镜像引用指向培训仓库中刻意省略的发布标签；另一个提供正确发布的镜像，但监听端口与配置的健康检查不同。对比观察到的失败阶段。前者无法启动预期应用容器；后者能启动容器但目标永远无法变为健康。回滚到正常任务定义并核实应用恢复到预期健康任务数。该演练有助于识别下次故障位于镜像交付路径还是请求路径。

## 从支付客户端验证发布

对于 ECS 滚动更新，部署断路器（deployment circuit breaker）可检测无法稳定的部署。若启用了自动回滚且存在此前已完成的部署，ECS 可将其恢复。团队仍需验证客户端可见结果。新任务可能通过轻量健康检查却使用不兼容的数据库架构。允许变更继续前请在培训环境中执行一笔合成支付，保留其事务 ID 并确认请求切到新修订版后仍能读取已存储事务。在回滚版本上重复该验证。

假设两个任务正在运行旧镜像，且目标组在更新期间可额外容纳一个任务。第三个任务通过相关检查后即可接收请求，随后服务可移除一个旧任务并保持计划容量。如果新修订版未通过健康检查，确认健康的旧目标仍可用，并使用服务事件确定失败阶段。确保扩缩容策略衡量有意义的需求指标，并为发布和回滚都留出容量。

同时记录镜像摘要与任务定义修订版。回滚后检查已注册目标版本，以验证客户端实际到达的构件。

:::exam-lens 区分仓库、编排器与算力容量
ECR 保存镜像，ECS 或 EKS 调度工作负载，Fargate 或节点容量负责运行。请选择支持应用接口与运维需求的组合。按观察到的边界诊断发布：拉取、放置、容器启动、负载均衡健康状态或失败的业务请求。
:::
