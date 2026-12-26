---
id: ckad-l-1.1b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.1
lang: zh-hans
title: 在测试与生产环境之间安全地推广镜像
summary: 跨环境保持制品身份。将此模式应用于具体的 Kubernetes 工作负载，并验证其运行时行为。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A container image represents binary data
- url: https://kubernetes.io/docs/concepts/workloads/pods/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - a group of one or more containers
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
一个薪资 SaaS 团队已在预发布环境通过测试，现在需要在短暂的变更窗口内将同一构建推广到生产环境。此前的一次发布为每个环境分别重建了源代码，产生了不同的依赖层。新的运行手册必须保持制品身份一致，同时让注册表访问问题和 Pod 拉取失败易于诊断。
:::

## 需要了解的内容

### 推广意味着选择现有制品

生产环境的决策应明确将运行哪个已测试的制品。构建流水线将源代码与构建输入结合起来，生成镜像。只有当发布流程能够将经过测试的摘要与生产 Pod 模板关联起来时，预发布测试结果才能作为该镜像的证据。在第二个环境中重建分支会生成新的制品，即使源代码提交未变也是如此。依赖解析、基础镜像更新、时间戳或构建工具都可能改变输出。

推广可以是授予生产环境对同一注册表对象的访问权限，也可以是将它复制到生产注册表。无论哪种情况，都要在操作前后记录摘要。复制到另一个注册表时，应根据所用传输方式检查内容是否一致。内容保持相同的同时，仓库路径可能发生变化。标签字符串相同只是较弱的证据，因为不同注册表可以将该标签分配给不同的镜像清单。

摘要可用于在清单中固定所需镜像。它不能证明镜像由谁构建、测试是否通过，或制品是否可信。这些主张需要单独的证据，例如构建记录、访问控制、签名或策略检查。对于 CKAD 考试目标，应重点关注 Pod 的镜像字段选择了什么，以及节点需要具备哪些条件才能获取该镜像。

### 环境配置不等于镜像身份

预发布和生产环境通常使用不同的服务端点、功能设置或凭据。Kubernetes 可以通过 ConfigMap、Secret 和其他工作负载设置提供合适的运行时值。在可行的情况下，应将这些值与可执行文件分开。这样，运维人员就能分别回答两个问题：运行的是不是同一个镜像，以及镜像是否收到了预期的环境配置？

Secret 值需要谨慎处理。注册表拉取 Secret 允许运行时向私有注册表进行身份验证。应用程序 Secret 则向运行中的工作负载提供数据。两者用途不同，尽管它们都使用 Kubernetes Secret 对象。拉取 Secret 通过 Pod 规范或其 ServiceAccount 引用，并且必须位于工作负载所在的命名空间中。应用程序凭据应仅挂载或提供给需要它们的容器。

不要仅仅因为同一条流水线负责推广镜像，就把生产凭据传入构建。根据所用工具的不同，构建输入可能会保留在层元数据或日志中。经过测试的镜像不应包含特定环境的凭据。推广改变的是已构建制品的运行位置，而运行时配置提供特定环境所需的值。

### 拉取失败分多个阶段

节点运行时代表 Pod 获取镜像。如果注册表是私有的，节点需要有效的身份验证凭据，以及通往注册表的网络路由。管理员笔记本电脑上的 `kubectl` 命令可能因为客户端缓存了凭据而成功。这并不能证明节点能够拉取镜像。请检查命名空间、Secret 名称、Secret 类型及其引用、注册表主机、仓库授权和集群网络路径。

Pod 事件能提供第一个有用线索。清单缺失与仓库访问被拒不同，两者又都不同于请求超时。`ImagePullBackOff` 表示先前的拉取尝试失败后，系统正在重试。它并未指出哪个输入有误。在修改探针、命令或 Deployment 策略等无关字段之前，先检查事件详情和镜像字符串。

运行时获取镜像后，应单独调查容器启动问题。进程可能因命令错误、缺少必要配置或应用程序缺陷而退出。读取该进程的日志并检查其状态。就绪探针失败意味着容器已存在，但系统不认为它已就绪。将这些阶段分开检查，可以形成有用的事件时间线，而不是一串猜测。

### 发布与回滚证据

Deployment 更新会更改 Pod 模板并生成新的 ReplicaSet。控制器会根据 Deployment 中的策略替换 Pod。在发布期间，旧 Pod 可能会在新 Pod 启动时继续提供服务。检查发布状态、条件、ReplicaSet、标签和就绪 Pod，以确定实际运行的内容。清晰的清单差异无法说明协调过程是否已完成。

变更前，确认生产集群能够获取预期摘要，并且之前的制品仍可用于回滚。注册表保留策略可能会删除工作负载重启时仍需使用的镜像。只有在注册表仍提供该摘要且集群有权访问时，回滚到该摘要才有用。在变更记录中保留旧引用。

发布后，将 Pod 模板中的镜像与预期引用进行比较，并在运行时提供容器镜像身份信息时检查该信息。记录清单修订版本、发布摘要、发布结果和相关事件。如果新修订版本失败，应在回滚前保留证据。这样可以区分制品有问题、访问问题和环境配置错误。

考试题目可能给出有效的镜像引用，但 Pod 无法获取它。请沿着获取路径逐项检查：确认注册表和仓库，确保节点可以进行身份验证，并检查事件。如果镜像已经在运行但状态不健康，则转而检查进程状态和探针。策略字段不能授权访问，拉取 Secret 也无法修正拼写错误的仓库名称。

## 实际操作方式

假设预发布流水线已经测试了一个特定的薪资镜像，并记录了它的摘要。将下面的示例仓库和摘要替换为经过验证的生产引用。重复的 `b` 值符合摘要语法，但仅用于示例。它无法标识真实制品。生产变更必须使用注册表记录中的确切摘要。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payroll-api
  namespace: payroll
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payroll-api
  template:
    metadata:
      labels:
        app: payroll-api
    spec:
      imagePullSecrets:
        - name: payroll-registry
      containers:
        - name: api
          image: registry.example.org/payroll/api@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
          imagePullPolicy: IfNotPresent
          env:
            - name: PAYROLL_ENV
              value: production
          ports:
            - name: http
              containerPort: 8080
```

应用前，确认 `payroll-registry` 存在于 `payroll` 命名空间中，并允许读取此仓库。将清单摘要与预发布测试记录进行比较。然后应用经过审核的变更并观察协调过程：

```bash
kubectl get secret payroll-registry -n payroll
kubectl apply -f payroll-api.yaml
kubectl rollout status deployment/payroll-api -n payroll
kubectl get rs,pods -n payroll -l app=payroll-api
kubectl describe pods -n payroll -l app=payroll-api
```

如果新 Pod 在容器创建前一直处于待处理状态，请检查其事件。拒绝拉取通常表示凭据或仓库授权有问题。未找到事件指向注册表路径或摘要。超时则需要检查网络连接。容器运行后，检查其就绪状态和日志。在新 Pod 就绪且 Deployment 报告完成之前，不要声称推广成功。

回滚时，通过相同的部署流程恢复之前记录的摘要，然后观察控制器完成操作。避免使用可能已在上次发布后发生变化的标签。如果镜像在不同注册表之间复制过，应保留两个引用和验证记录，以便运维人员追踪传输过程。

| 发布选择 | 运维影响 | 检查的证据 |
|---|---|---|
| 从源代码重建 | 生成需要单独测试的新制品 | 构建输入和新的摘要 |
| 推广同一注册表对象 | 生产环境拉取之前经过测试的内容 | 预发布记录和所选摘要 |
| 复制到另一个注册表 | 更改位置，并且可能更改仓库名称 | 传输结果和目标摘要 |
| 更改运行时配置 | 更改 Pod 设置，但不重建镜像 | Deployment 差异及引用的 ConfigMap 或 Secret |
| 回滚到之前的摘要 | 选择之前记录的镜像版本 | 注册表保留情况、访问权限和发布状态 |

```oca-lab
{
  "id": "ckad-1-1b-payroll-promotion-branch",
  "type": "branch",
  "title": "排查工资系统镜像晋级问题",
  "prompt": "根据发布记录和 Pod 事件，选择安全的下一步操作。",
  "start": "pull-review",
  "nodes": {
    "pull-review": {
      "prompt": "工资系统 staging 已通过测试，使用摘要 `sha256:bbbb...`。Production 引用了该摘要，但 Pod 事件显示 `unauthorized`；另一个命名空间可以拉取它。运维人员应先核实什么？",
      "choices": [
        {
          "label": "检查 `payroll` 命名空间是否包含预期的 registry secret，以及 Pod 或 service account 是否引用了它。",
          "next": "rollout-check",
          "verdict": "best",
          "outcome": "在 registry 授权边界排查故障",
          "explain": "事件报告访问被拒绝，而其他位置成功拉取表明该对象可用。Registry 凭据和引用按命名空间隔离，因此在更改已测试的摘要之前，先检查 production Pod 的访问路径。"
        },
        {
          "label": "从相同源代码重新构建镜像，并立即替换记录的摘要。",
          "verdict": "avoid",
          "outcome": "引入了未经测试的新制品，且没有处理已观察到的拒绝访问",
          "explain": "当前事件说明授权失败，并未说明镜像内容缺失或有问题。重新构建会生成不同的制品，也不会赋予 production 工作负载访问 registry 的权限。"
        }
      ]
    },
    "rollout-check": {
      "prompt": "命名空间中的 secret 已修正，新 Pod 也已启动。哪些证据可以完成晋级检查？",
      "choices": [
        {
          "label": "确认 Pod 使用记录的摘要且已达到 Ready，并确认 Deployment rollout 完成；保留事件和发布记录。",
          "verdict": "avoid",
          "outcome": "虽然确认了制品，但仍未验证面向用户的服务",
          "explain": "容器正在运行并不能证明它已就绪或 rollout 已完成。检查控制器和就绪副本，然后确认发布记录仍指向已测试的摘要。"
        },
        {
          "label": "检查 Pod 镜像引用和 Ready 条件，然后确认 `kubectl rollout status` 显示 Deployment 已完成。",
          "verdict": "best",
          "outcome": "已同时确认制品身份和控制器收敛状态",
          "explain": "Pod 引用将 production 与已测试的制品关联起来，而就绪状态和 rollout status 表明 Deployment 已收敛。保留先前的摘要，以便受控回滚。"
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict payroll 滚动更新停滞，新 Pod 处于 `ImagePullBackOff`；事件报告 `unauthorized`，Deployment 仍选择在 staging 测试过的摘要，而另一个命名空间成功拉取了它。生产侧检查什么最能区分访问范围问题和错误的制品引用？
检查 `payroll` 命名空间中的预期注册表 Secret，并确认 `imagePullSecrets` 或所引用的 ServiceAccount 将其提供给 Pod。同一摘要在其他位置成功拉取，说明制品缺失的可能性较低；事件则指出当前故障是授权问题。也要检查完整仓库路径，但在解决命名空间凭据问题前，不要重新构建或切换到可变标签。修复访问后，观察新的拉取，并验证就绪副本和滚动更新是否完成。
:::

:::warning 常见问题
- 预发布测试后重新构建，并假定源代码相同就能保证制品相同。应推广经过测试的摘要，或对新构建重新执行完整测试流程。
- 比较不同注册表中的标签。应比较经过验证的摘要，并在复制时记录两个仓库位置。
- 依赖工作站的注册表登录。确保 Pod 所在命名空间和 ServiceAccount 提供的凭据可供节点运行时使用。
- 将 `ImagePullBackOff` 当作根本原因。读取导致重试状态的 Pod 事件，并修正具体的路径、权限或网络连接问题。
- 认为应用 Deployment 后，新镜像就已经开始提供服务。检查发布状态，并检查就绪 Pod 和 ReplicaSet。
- 切换后删除之前的发布记录。保留其摘要，并确保注册表保留策略覆盖回滚窗口。
:::

:::exam-lens 考试重点
- 解释为什么推广时应保留通过预发布测试的镜像摘要。
- 区分镜像身份和特定环境的运行时配置。
- 确定私有注册表凭据必须在哪里可用，Pod 才能拉取镜像。
- 使用 Pod 事件区分制品缺失、访问被拒和网络故障。
- 确认 Deployment 发布是否完成，以及哪个修订版本已就绪。
- 解释为什么摘要身份本身不能证明来源或安全审批。
:::

## 总结

- 从源代码重建会生成需要单独测试证据的新镜像。
- 摘要标识所选内容，而标签是可能发生变化的注册表标签。
- 生产配置和注册表身份验证用途不同。
- 节点拉取访问取决于命名空间范围内的引用和注册表网络可达性。
- 事件可用于诊断镜像获取问题；进程启动后，日志和探针可用于排查问题。
- 只有在 Deployment 发布和运行中的 Pod 均经过验证后，推广才算完成。
