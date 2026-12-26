---
id: kcn-l-deliv-1b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-deliv-1
lang: zh-hans
title: 选择并控制 Kubernetes 发布策略
summary: 比较滚动更新、Recreate、金丝雀和蓝绿发布，然后规划晋级与回滚。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments
  expect:
  - RollingUpdate
  - maxSurge
  - maxUnavailable
  - rollout undo
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Managing Kubernetes Objects
  expect:
  - declarative management
  - kubectl apply
  - configuration file
  checked: '2026-12-12'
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
一家媒体公司将在一场直播活动前发布字幕服务的新版本。上一版能够处理正常流量，但新构建版本更改了一个依赖项，团队希望限制缺陷造成的影响。发布经理需要选择一种发布方式，明确哪些证据会阻止晋级，并保留一条快速恢复到已知版本的路径。
:::

## 您需要了解的内容

### 滚动更新会随时间改变工作负载

Kubernetes Deployment 管理 ReplicaSet，并通过滚动更新从一个 Pod 模板迁移到另一个模板。模板发生变化时，例如镜像引用更新，会创建一个新修订版本。Deployment 控制器会协调期望的副本数和更新后的模板。这是一个受控的替换过程，但它本身不会判断应用对用户来说是否安全。

Deployment 的标准策略是 `RollingUpdate`。Kubernetes 会逐步扩展新 ReplicaSet，并缩减旧 ReplicaSet。`maxSurge` 限制更新期间超出期望副本数的额外 Pod 数量。`maxUnavailable` 限制更新期间不可用的副本数。这些设置需要在临时容量与更新速度和可用性之间权衡。容量限制严格的工作负载可能需要较低的 surge 值。必须保留正在处理请求的副本的服务，则需要适当的可用性预算和就绪检查。

Deployment 也可以使用 `Recreate` 策略。使用该策略时，会先终止现有 Pod，再创建新 Pod。它适用于无法同时运行两个版本的工作负载，但切换期间会造成停机。不要仅仅因为滚动更新遇到问题就选择它。应先判断多个版本能否同时运行，以及停机是否可以接受。

滚动更新成功，表示 Deployment 控制器根据滚动更新条件观察到更新已完成。这并不能证明用户请求正确、延迟可接受，或下游系统仍然健康。就绪探针会影响滚动更新期间 Pod 是否被视为可用，但就绪端点必须真实反映服务处理流量的能力。部署后的检查应包括适合该风险的应用信号。

### 回滚会恢复工作负载修订版本，不会恢复整个系统

只要 Deployment 修订版本仍然可用，它们就会保留先前的 Pod 模板。`kubectl rollout history` 可以显示修订版本，`kubectl rollout undo` 可以恢复先前的 Deployment 模板。如果当前模板引入了问题，而先前的模板仍然适用，这会很有用。回滚不会还原数据库更改、外部配置、已处理的消息，或其他控制器所做的更改。这些内容需要各自的恢复计划。

回滚也不能保证旧制品仍可从镜像仓库获取。保留策略和访问规则必须确保恢复所需的镜像仍然存在。记录镜像摘要和配置修订版本可以减少歧义。回退之前，应确定受影响的工作负载和修订版本，了解发生了哪些变化，并检查回退是否与当前数据和依赖项兼容。

不要把 `kubectl rollout undo` 当作发布记录的替代品。该命令会更改集群中的期望状态，但 GitOps 控制器可能会将集群重新协调到源代码仓库中声明的版本。在 GitOps 工作流中，回滚通常意味着通过相同的审核流程更新声明的版本，或使用已记录的控制器工作流。整个过程应使事实来源与集群状态保持一致。

### 金丝雀和蓝绿发布需要流量控制

金丝雀发布会先向一小部分流量或一组有限用户开放新版本，然后再扩大范围。这样可以观察接近生产环境的实际行为，同时限制影响。单靠 Kubernetes Deployment 无法完整控制流量百分比。团队可以运行独立的稳定版和候选版工作负载，并使用网关、服务网格、Ingress 控制器或应用路由层来分配经过测量的一部分请求。路由机制必须实际支持所需策略。

蓝绿发布会并行运行稳定环境和候选环境。验证完成后，将流量从稳定版本切换到候选版本。切换可以很快完成，但过渡期间两个环境可能都需要容量。如果旧环境仍然健康，且数据更改兼容，切回可以很快完成。运行两套副本会增加资源使用量，而流量切换不会撤销不可逆的副作用。

这两种方式都依赖有意义的成功标准。如果金丝雀收到的代表性流量太少，可能会漏掉缺陷。只检查进程是否运行的健康端点，可能无法发现错误增加。应在发布前定义阈值，例如错误率、延迟、资源饱和度或业务结果。具体阈值取决于服务及其基线。如果超过阈值，应暂停或撤销晋级，并保留相关证据。

### 区分部署健康状态与发布信心

就绪状态和可用性条件帮助 Kubernetes 判断 Pod 是否可以提供服务。应用指标和日志帮助团队了解应用行为。合成请求用于测试已知的用户路径。这些信号回答的问题各不相同，不应合并成一个绿色指示灯。对于有状态或依赖项较多的服务，应纳入其数据路径和集成所引入的风险。

新 Pod 无法变为 Ready、无法拉取镜像或无法调度时，滚动更新可能会停滞。这些情况需要不同的处理方法。检查 Deployment 条件、ReplicaSet、Pod 和事件。不要在不了解 Pod 持续不可用原因时反复重启。如果新版本不健康，应停止进一步晋级，同时判断是向前修复还是恢复先前的修订版本。

晋级应有明确流程。多环境流水线可以先部署到测试环境，运行检查，申请审批，然后更新生产环境。GitOps 控制器可以持续协调已声明的环境配置。无论采用哪种模式，都需要明确审批、配置和紧急操作的责任归属。在已声明流程之外进行手动修改可能造成配置漂移，使下一次滚动更新更难预测。

### 比较发布方式

| 策略 | 切换行为 | 适用条件 | 需要规划的主要风险 |
|---|---|---|---|
| RollingUpdate | 在一个 Deployment 中逐步替换 Pod | 不同版本可以共存，且可以接受逐步替换 | 不同版本会同时运行；surge 和可用性设置很重要 |
| Recreate | 创建新 Pod 之前先移除旧 Pod | 两个版本不能安全地同时运行 | 替换期间服务中断 |
| Canary | 将有限比例的流量或用户群路由到候选版本 | 代表性观察有助于降低发布风险 | 路由和晋级标准需要配套控制机制 |
| Blue-green | 保留稳定环境和候选环境，然后切换流量 | 快速切回流量很有价值，且有额外容量可用 | 需要规划数据兼容性和重复容量 |

这些名称描述的是发布模式，不代表每个 Kubernetes 对象都内置了相应保障。团队可以借助额外的流量管理工具实现 canary 或 blue-green。考试要求您识别其行为和权衡，而不是假定每个集群都安装了特定控制器。

## 实际操作方式

字幕服务有四个副本。团队已确认不同版本可以共存，因此使用滚动更新 Deployment。两个副本不可用会超出该服务在活动期间的容忍范围。清单会限制不可用副本数，并允许临时增加一个 Pod。应在实际工作负载中配置就绪检查，使其反映服务接受请求的能力。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: caption-api
  namespace: media
spec:
  replicas: 4
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
  selector:
    matchLabels:
      app: caption-api
  template:
    metadata:
      labels:
        app: caption-api
    spec:
      containers:
      - name: api
        image: registry.example.net/media/caption@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
        ports:
        - name: http
          containerPort: 8080
```

流水线会应用经过审核的清单，并监视控制器的进度。运维人员可以检查修订版本和当前滚动更新状态，而不更改工作负载：

```sh
kubectl rollout status deployment/caption-api -n media
kubectl rollout history deployment/caption-api -n media
kubectl get replicasets -n media -l app=caption-api
kubectl get pods -n media -l app=caption-api -o wide
```

滚动更新完成后，发布检查清单会根据团队预先声明的基线检查请求错误和延迟。如果新修订版本造成错误持续增加，发布负责人会暂停晋级。在直接管理 Deployment 的工作流中，经过审核的回滚可以恢复先前的模板：

```sh
kubectl rollout undo deployment/caption-api -n media
kubectl rollout status deployment/caption-api -n media
```

在由 GitOps 管理的环境中，运维人员会通过仓库的恢复流程更新声明的镜像修订版本。否则，控制器可能会重新应用候选版本。团队会确认旧镜像仍可用，并在回滚前检查任何架构或外部更改是否兼容。

对于未来风险更高的更改，公司可以运行独立的候选 Deployment，并将一小组有代表性的用户流量路由到其中。团队会比较候选版和稳定版的服务指标，然后按计划分阶段增加流量。如果 Ingress 或服务网格无法按百分比分配流量，团队必须采用受支持的替代方案，不能仅仅因为运行了两个 Deployment 就称其为金丝雀发布。

:::warning 常见误区
- 认为滚动更新会评估业务正确性。它检查的是控制器进度；应另外验证面向用户的信号。
- 设置 `maxUnavailable` 时没有考虑副本数和服务容量。发布前应计算可容忍的容量下降。
- 为避免版本混跑而选择 `Recreate`，却没有考虑停机。应确认版本能否安全共存，并规划服务中断。
- 将两个 Deployment 称为金丝雀发布，却没有拆分流量。应配置路由机制并定义有代表性的用户群。
- 回滚 Deployment 时忽略数据更改或 GitOps 事实来源。应检查兼容性，并一并恢复声明的配置。
- 过早删除先前的镜像或修订版本。应根据保留策略保留恢复所需的制品和配置。
:::

:::predict 活动字幕服务有两个运行 2.4 版的副本。其中一个仅在真实流量下错误率升高，另一个保持健康。部署历史显示最近进行过滚动更新，而 Service 仍同时选择这两个 Pod。哪些证据应阻止发布继续推进？采取行动前，团队应核实哪个回滚目标？
应先暂停晋级，并检查异常 Pod 的请求错误率、就绪状态、事件和日志，同时确认 Service 是否确实向两个 Pod 发送流量。单个副本在真实流量下出现错误，已经足以要求调查，不能因为另一个副本健康就忽略。核实 Deployment 的历史修订版本及其模板，确认回滚目标是已知稳定的版本，并检查数据和配置兼容性。回滚会恢复工作负载修订版本，不会自动撤销数据库变更或其他系统变化。
:::

:::exam-lens 考试重点
- 根据可用性和版本兼容性比较 `RollingUpdate` 与 `Recreate`。
- 说明 Deployment 更新期间 `maxSurge` 和 `maxUnavailable` 的控制内容。
- 区分工作负载滚动更新完成与应用层面成功。
- 识别 canary 和 blue-green 模式所需的额外流量管理。
- 选择与命令式部署或 GitOps 协调方式相匹配的回滚方法。
:::

## 总结

- Kubernetes Deployment 根据声明的策略和可用性设置替换 Pod。
- 滚动更新允许新旧 Pod 共存；Recreate 会在不同版本之间造成中断。
- 金丝雀和蓝绿模式需要 Deployment 对象之外的流量与容量决策。
- 回滚会恢复工作负载模板，但不会撤销数据更改或外部副作用。
- GitOps 恢复必须更新声明的事实来源，以免协调过程撤销回滚。
- 应结合控制器状态、应用指标和检查结果，决定是否晋级或撤销发布。
