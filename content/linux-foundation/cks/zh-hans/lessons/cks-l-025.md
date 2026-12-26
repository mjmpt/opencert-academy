---
id: cks-l-025
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.4
lang: zh-hans
title: 使用 seccomp 限制工作负载
summary: 使用 RuntimeDefault 配置文件或经过审核的节点本地配置文件，为 Kubernetes 工作负载选择并验证系统调用筛选器。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tutorials/security/seccomp/
  title: Restrict a Container's Syscalls with seccomp (Kubernetes)
  checked: '2026-12-13'
  expect:
  - seccompProfile
  - RuntimeDefault
- url: https://kubernetes.io/docs/reference/node/seccomp/
  title: Seccomp and Kubernetes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Localhost
  - localhostProfile
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家医疗服务公司正在两个 Kubernetes 节点池中统一部署一个小型图像处理 API。安全审查发现，容器可以调用应用实际上并不需要的系统调用。平台团队必须应用系统调用筛选器，且不能破坏图像解码，然后确保该设置在调度和发布过程中始终应用于工作负载。
:::


:::predict 启用经过审查的 Localhost seccomp 配置文件后，某个 Pod 开始失败；事件报告应用启动时使用的系统调用被拒绝，而同一镜像使用 RuntimeDefault 可以启动。管理员接下来应怎么做？
根据拒绝记录确认应用确实需要的系统调用，审查并调整 Localhost 配置文件，然后在非生产环境验证。继续保留 seccomp 限制，不要因单项拒绝而关闭整项防护或改用不受限配置文件。
:::

## 需要了解的内容

### seccomp 的控制内容

Seccomp 是 secure computing mode（安全计算模式）的简称，用于筛选进程发出的系统调用。容器仍与主机共享内核，因此限制其进程可用的调用，可以缩小面向内核的接口范围。seccomp 配置文件可根据规则允许、拒绝或以其他方式处理调用。它不能取代 Linux capabilities、文件系统权限、Pod Security Standards 或网络策略。每种控制针对的边界都不同。

Kubernetes 在 Pod 安全上下文中提供 seccomp 配置文件选择项。配置文件可应用于整个 Pod，也可应用于单个容器。容器级设置可以在同一 Pod 中的容器有不同需求时，提供精确的例外或策略。如果 Pod 和容器级都设置了值，应检查该容器更具体的容器级设置。应检查渲染后的 Pod，而不要假定 Deployment 模板或 Helm 值生成了预期对象。

`RuntimeDefault` 配置文件会要求容器运行时应用其默认 seccomp 策略。具体规则取决于运行时。这是一个实用的基线，但不要假定所有运行时实现的规则都相同。应在集群支持的运行时和版本上测试应用。如果某个调用被阻止，应检查运行时事件和应用日志，确认该调用确实必需，然后审慎修订，而不要为了快速修复就切换到不受限制的工作负载。

### 选择配置文件来源

Kubernetes 支持 `RuntimeDefault`、`Localhost` 和 `Unconfined` 配置文件类型。`Localhost` 指安装在节点上的配置文件。其路径相对于 kubelet 配置的 seccomp 配置文件目录。该配置文件必须存在于每个符合条件的节点上，并且内容和权限一致。指定了缺失的节点本地配置文件的 Pod 无法在该节点上成功启动。节点标签、污点和调度约束有助于确保 Pod 仅调度到已安装该配置文件的节点上。

`Unconfined` 会使进程不受此设置提供的 seccomp 筛选器约束。作为长期生产选择，这种做法很少合适。如果应用在某个配置文件下运行失败，应采用受控的诊断流程，并保留调查记录。不要为了让一次发布顺利完成，就悄悄放宽整个命名空间或集群的控制。

自定义配置文件可能比运行时默认配置更严格，但也会增加维护成本。镜像更新、库变更或功能标志变更后，应用的行为可能会改变。应将配置文件纳入变更控制，使用确切的镜像摘要进行测试，并制定回滚计划。应与应用负责人共同审查配置文件，因为仅凭系统调用名称可能无法判断需要这些调用的业务操作。

### 工作负载和节点的职责

API 服务器会在 Pod 规范中存储配置文件选择项，而所选节点上的 kubelet 和容器运行时负责执行该配置。诊断问题时，这种职责划分很重要。有效的 YAML 对象只能证明 API 接受了该字段，不能证明配置文件存在，也不能证明运行时应用了预期策略。应通过受支持的运维途径检查节点配置和运行时行为。

对于节点本地配置文件，应将配置文件分发视为节点预配的一部分。在某些架构中，可以使用 DaemonSet 分发文件，但必须避免其与依赖这些文件的工作负载发生竞态。更安全的模式是将配置文件打包进节点镜像，或者让节点就绪状态取决于配置文件是否已成功安装并验证。具体机制取决于平台。应在发布记录中保留校验和或版本标识，以便运维人员比较各节点。

| 配置文件类型 | 规则来源 | 运维决策 |
|---|---|---|
| `RuntimeDefault` | 容器运行时默认配置 | 从此基线开始，并验证应用行为 |
| `Localhost` | 安装在节点上的配置文件 | 仅在节点预配能保证文件和版本的情况下使用 |
| `Unconfined` | 此配置文件设置不提供筛选器 | 留作有记录的例外或严格受控的诊断用途 |

## 实际工作方式

团队先使用测试命名空间，并将工作负载固定到与生产环境相同的节点池。团队在容器级设置配置文件，并验证准入后的 Pod。此示例选择运行时基线，避免假定存在自定义文件路径。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: image-api
  namespace: image-test
spec:
  replicas: 2
  selector:
    matchLabels:
      app: image-api
  template:
    metadata:
      labels:
        app: image-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/image-api:2026.12.1
        securityContext:
          seccompProfile:
            type: RuntimeDefault
```

此示例是模板，不应直接应用于未知集群。必须将镜像仓库和发布标签替换为已批准的制品。团队首先检查集群版本和运行时是否支持该字段，然后在测试环境中提交对象。团队会检查生成的 Pod，而不只是 Deployment，因为准入策略或模板化可能会更改最终规范。

```sh
kubectl apply -f image-api.yaml
kubectl -n image-test get pods -l app=image-api -o yaml
kubectl -n image-test rollout status deployment/image-api
kubectl -n image-test logs deployment/image-api
```

发布状态可确认控制器的推进情况，但不能证明系统调用策略正确。应用负责人会运行有代表性的上传、解码、健康检查和关闭流程。平台团队会使用集群配置的日志和监控，关注容器启动失败和运行时拒绝调用的情况。如果行为发生变化，应在隔离测试环境中，使用相同镜像和输入，在之前批准的配置文件下进行对比。考虑更改配置文件之前，应记录系统调用证据以及调用的必要原因。

如果需要经过审核的本地配置文件，应设置 `type: Localhost`，并使用相对于 kubelet 配置文件目录的路径来指定配置文件。例如，配置文件路径值可以是 `profiles/image-api.json`。该字符串不是绝对文件系统路径。每个符合条件的节点上都必须在对应位置安装该文件。团队会在允许调度之前验证池中每个节点上的文件，并测试节点替换，因为自动扩缩容可能会创建新节点。只在一台现有节点上手动安装配置文件，并不是可靠的部署设计。

发布流程应分阶段进行。首先部署到一个副本或金丝雀工作负载。然后测试使用原生库、图像编解码器、指标和正常终止流程的应用路径。接下来逐步扩大部署，同时监控错误和就绪状态。如果配置文件阻止了必需行为，应回滚配置文件变更，同时保留先前版本和证据。不要通过在整个集群中禁用 seccomp 来应对。成功后，应将节点镜像、工作负载清单和运维手册作为一个经过审核的变更一起更新。

### 解读故障

请求的节点本地配置文件缺失或不可读时，Pod 可能保持待处理状态，或者容器创建失败。运行中的进程在尝试的系统调用被拒绝时，也可能报告错误。这些症状对应不同的调查步骤。调度和容器状态可以定位放置或启动问题。应用日志描述用户可见的故障。在启用且可用的情况下，运行时审计数据有助于识别被拒绝的调用。不要仅凭错误消息猜测，应使用已批准的镜像和输入进行复现。

seccomp 配置文件不能用于检查数据包流量，也不能控制进程可读取哪些文件。应结合最小权限 capabilities、兼容时采用的只读根文件系统、资源限制和网络控制。只有明确各安全层的职责并确保其故障可观测时，分层安全控制才能发挥最佳作用。

:::warning 常见陷阱
- **假定 `RuntimeDefault` 在所有环境中都表示相同规则。** 应在每个受支持的运行时上进行测试，并在发布证据中记录运行时版本。
- **使用 `Localhost` 却不分发配置文件。** 将配置文件安装和验证纳入节点预配和节点替换流程。
- **只在 Pod 级设置字段，而容器级设置覆盖了它。** 检查最终 Pod 规范中的每个容器。
- **将应用调用被阻止视为该控制无法使用的证据。** 确认具体调用，复现相应业务流程，并进行范围最小且经过审核的调整。
- **混淆 seccomp 与文件系统或网络策略。** 根据每种控制所保护的边界组合使用。
:::

:::exam-lens 考试重点
- 区分运行时默认、节点本地和不受限制的配置文件选择。
- 根据给定工作负载判断配置文件应设置在 Pod 级还是容器级。
- 识别使用本地配置文件所需的节点准备工作。
- 沿着 Pod 规范、节点配置文件可用性、运行时和应用证据追踪故障。
:::

## 总结

- Seccomp 在进程边界筛选系统调用。
- Kubernetes 允许工作负载选择运行时默认配置文件或节点本地配置文件。
- 每个符合条件的节点上都必须存在一致的本地配置文件。
- 在大范围发布之前，应在确切的运行时和镜像下验证应用行为。
- 应将 seccomp 与 capabilities、文件系统和网络控制区分开来。
