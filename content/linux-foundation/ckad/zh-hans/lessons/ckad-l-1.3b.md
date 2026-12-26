---
id: ckad-l-1.3b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.3
lang: zh-hans
title: 使用 init 容器实现有序启动
summary: Init 容器用于建立前置条件。将这一模式应用于具体的 Kubernetes 工作负载，并验证其运行时行为。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Sidecar containers are the secondary containers
- url: https://kubernetes.io/docs/concepts/workloads/pods/init-containers/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Init containers can contain utilities or setup scripts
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
某旅行服务在一次发布期间启动多个 API 副本。每个副本都需要先生成路由文件，服务器进程才能读取该文件。目前的入口点会先运行一个 shell 循环，然后启动服务器，因此运维人员无法判断启动是在等待配置，还是应用本身不健康。团队将文件生成移入 init 容器，并通过 Pod 卷共享生成的文件。
:::

## 需要了解的内容

### Init 容器建立有序门控

Pod 在 `spec.initContainers` 中列出 init 容器，在 `spec.containers` 中列出常规应用容器。Kubernetes 按列表顺序运行 init 容器。每个 init 容器都必须成功完成，下一个才会开始；所有 init 容器都完成后，常规容器才会启动。这一顺序针对每个 Pod。拥有四个副本的 Deployment 会在四个 Pod 中分别运行初始化流程，而不是在整个发布过程中只运行一次。

因此，init 容器适合执行 Pod 本地的准备工作，例如渲染文件、检查前置条件，或下载属于该副本的数据。由所有副本共享的架构迁移通常需要单独的 Job 或发布步骤。如果每个 Pod 都在启动时尝试相同的迁移，并行副本可能会发生竞争，或重复执行集群范围的操作。选择机制之前，先确定工作属于每个 Pod 还是整个发布。

Init 容器最终必须成功退出。进程失败后，会根据 Pod 的重启行为和失败策略进行重试。在成功之前，应用容器不会启动。这很有用，因为服务器无法读取未完成的文件，但如果依赖项始终无法恢复，也可能导致 Pod 无限期等待。确保重试安全，提供有用且有界的诊断信息，并对初始化时间过长发出告警。

### 卷将准备好的数据传递给应用

每个容器都有自己的镜像文件系统。要将初始化期间生成的数据交给应用，需要定义一个 Pod 卷，并在两个容器中挂载该卷。新 Pod 的 `emptyDir` 初始为空，在该 Pod 内的容器重启期间会继续保留，并在 Pod 被移除时消失。Init 容器可以在其中写入文件，服务器则可以以只读方式挂载同一个卷。

写入路径和读取路径必须一致。根据应用镜像使用的 UID，检查目录所有权和文件模式。如果 init 镜像以一个 UID 运行，并写入了禁止应用 UID 读取的模式，初始化可能成功，但服务器仍无法读取结果。挂载卷不会自动解决权限问题。对于敏感输入，除非设计确有需要，否则不要将凭据复制到生成的文件中。Secret 卷、服务账号访问权限和网络权限都通过 Pod 规范授予，因此初始化代码也需要接受与其他工作负载代码相同的安全审查。

### 初始化不是健康探针或 sidecar

Init 容器回答的是：“这项前置任务是否已完成？”就绪探针用于判断运行中的应用此刻是否应该接收流量。存活探针用于检查是否应重启正在运行的进程。启动探针可以在存活检查开始前，为启动较慢的应用提供更多时间。这些控制描述的是不同阶段，不应相互替代。

持续运行的进程应放在应用容器或 sidecar 风格的容器中。传统 init 容器如果一直跟踪文件，就永远无法成功完成，因此应用会一直被阻塞。在实现此功能的 Kubernetes 版本中，Kubernetes 支持可重启的 sidecar 容器，它们位于 `initContainers` 下并设置 `restartPolicy: Always`。这是另一种对版本敏感的模式，不要将它误认为有限时长的 init 任务。对于常规的有序设置，应使用生成并验证输出后即可退出的进程。

### 确保任务可重复执行且便于诊断

Init 进程失败后可能会再次运行。安全的生成器应以确定性方式替换输出，而不是每次尝试都追加一份副本。先写入临时文件，验证后再重命名到目标位置。如果缺少必需输入或输入格式错误，应返回非零退出状态。避免在标准输出或错误消息中放置机密值，因为日志可能被广泛访问。

如果 init 步骤需要等待外部服务，尽可能使用有意义的条件和有界的重试策略。仅建立 TCP 连接，并不能证明依赖项能够处理所需请求。还要考虑依赖关系图：如果前置任务等待应用 Service 就绪，而该 Service 又依赖此 Pod 完成初始化，那么双方都无法继续推进。使用就绪检查监控持续运行时的健康状况，并仅将必须在进程启动前满足的条件作为启动门控。

## 实际运行方式

此 Pod 将一个小型路由文件写入 `emptyDir`。Init 进程会检查源输入，创建临时输出，然后重命名该文件。应用容器读取生成的文件并打印其内容。此示例使用固定的本地值来展示执行顺序；生产环境中的任务应从获准的来源获取或渲染数据，并在发布内容前验证数据。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: travel-api
  labels:
    app: travel-api
spec:
  initContainers:
    - name: prepare-routes
      image: busybox:1.36
      command: ["sh", "-c"]
      args:
        - test -n "$ROUTE_VERSION" && printf 'route-version=%s\n' "$ROUTE_VERSION" > /work/routes.tmp && mv /work/routes.tmp /work/routes.conf
      env:
        - name: ROUTE_VERSION
          value: "2026-12"
      volumeMounts:
        - name: generated
          mountPath: /work
  containers:
    - name: api
      image: busybox:1.36
      command: ["sh", "-c"]
      args: ["cat /etc/travel/routes.conf; exec sleep 3600"]
      volumeMounts:
        - name: generated
          mountPath: /etc/travel
          readOnly: true
  volumes:
    - name: generated
      emptyDir: {}
```

应用 Pod 后，先检查记录的 init 状态，再查看应用症状。只有 `prepare-routes` 以退出代码零退出后，应用才能启动。最后一条命令会验证应用是否能够读取准备好的文件。

```bash
kubectl apply -f travel-api.yaml
kubectl get pod travel-api
kubectl describe pod travel-api
kubectl logs travel-api -c prepare-routes
kubectl get pod travel-api -o jsonpath='{.status.initContainerStatuses[0].state.terminated.exitCode}'
kubectl logs travel-api -c api
```

如果 Pod 显示 `Init:Error` 或 init 容器反复重启，请读取对应 init 容器的日志和事件。检查镜像拉取状态、命令、环境变量、挂载名称和权限。如果 init 已完成，但应用尚未就绪，请继续检查应用容器状态和探针事件。这个界限可以避免运维人员去排查一个 Kubernetes 尚未启动的进程。

| 要求 | Kubernetes 机制 | 完成或生命周期行为 |
|---|---|---|
| 启动前准备一个 Pod 的文件 | 普通 init 容器 | 必须成功退出后，应用容器才会启动 |
| 让辅助进程与 Pod 一起持续运行 | Sidecar 或常规容器 | 在应用运行期间持续运行 |
| 为一次发布运行一个迁移 | Job 或发布编排 | 拥有独立的完成状态和重试策略 |
| 控制运行中进程的流量接入 | 就绪探针 | 在容器启动后控制其就绪状态 |

```oca-lab
{
  "id": "ckad-1-3b-travel-route-init-branch",
  "type": "branch",
  "title": "诊断 travel API 启动门控",
  "prompt": "根据 init 状态和卷证据，找出阻塞启动的阶段。",
  "start": "init-state",
  "nodes": {
    "init-state": {
      "prompt": "`travel-api` Pod 显示 `Init:CrashLoopBackOff`；`prepare-routes` 日志显示 `/work/routes.tmp: Permission denied`，且 API 容器尚未启动。接下来应检查什么？",
      "choices": [
        {
          "label": "在更改应用探针前，检查 init 容器的运行身份、`/work` 卷挂载，以及该卷是否具有可写权限。",
          "next": "app-check",
          "verdict": "best",
          "outcome": "在写入边界排查失败的前置步骤",
          "explain": "Init 容器尚未完成，因此 API 进程及其探针还不是当前阻塞的原因。错误指出了写入路径。核实设置进程使用的身份和共享卷。"
        },
        {
          "label": "延长 API liveness probe 的延迟，让 Kubernetes 给服务器更多启动时间。",
          "verdict": "avoid",
          "outcome": "在服务器尚未存在时更改运行时健康设置",
          "explain": "常规容器要等 init 成功完成后才会启动。API 尚未启动，记录的故障是 init 容器中的权限错误。调整探针时间无法修复此前置条件。"
        }
      ]
    },
    "app-check": {
      "prompt": "权限已修正；init 容器以退出代码零结束，但 API 日志报告找不到 `/etc/travel/routes.conf`。应比较哪些证据？",
      "choices": [
        {
          "label": "比较 init 容器和 API 容器的卷名称与挂载路径，然后检查共享卷内容及 init 退出状态。",
          "verdict": "best",
          "outcome": "沿着 Pod 卷追踪已成功准备的数据，直到应用路径",
          "explain": "退出代码零表示 init 进程已完成，但应用读取的是另一个容器路径。核对共享卷引用和路径，可以区分挂载配置问题与生成器失败。"
        },
        {
          "label": "删除 Pod，并在未检查挂载的情况下声称生成文件在调度期间丢失。",
          "verdict": "avoid",
          "outcome": "尚未定位不匹配之处就丢弃了现有证据",
          "explain": "Pod 状态和文件错误已提供直接的检查方向。重启可能重复相同的清单配置问题，还会丢失有用日志。重新创建资源前先比较卷挂载。"
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict `travel-api` Pod 的 init 容器已重启四次；最新 init 日志显示 `test: ROUTE_VERSION: unexpected operator`，`generated` 卷挂载在 `/work`，且常规容器尚未启动。下一步应检查 API readiness probe，还是 init 命令和环境？
先检查 init 命令、shell 引号，以及解析后的 `ROUTE_VERSION` 环境值。Pod 仍被阻挡在应用启动之前，错误来自 init 进程对前置条件的判断。即使卷挂载正确，缺失或格式错误的环境值也可能导致测试失败。对照清单、容器日志和事件，修正输入或命令，并确认 init 成功退出后，再调查 API 探针。
:::

:::warning 常见问题
- 在普通 init 容器中放入无限运行的监视程序。它永远无法完成，因此应用容器不会启动。
- 在每个副本中都运行一次发布范围的迁移。如果需要一次协调执行，应使用 Job 或发布步骤。
- 将初始化成功视为依赖项持续健康的证明。依赖项可能在启动后发生故障，因此应用仍需具备运行时韧性。
- 验证前就直接将输出写入最终路径。重试可能留下看似完整的部分文件；应使用临时路径，并仅发布已验证的输出。
- 忘记每个 Deployment 副本都会运行自己的 init 流程。确保工作可安全重复执行，并且并发执行可以接受。
- 未检查 init 状态就开始排查应用。如果常规容器尚未启动，应先检查 init 容器日志和事件。
:::

:::exam-lens 考试重点
- 阅读 Pod 规范，确定确切的 init 顺序，并找出哪些容器需要等待 init 成功完成。
- 为每个 Pod 的有限时长准备工作选择 init 容器，为持续运行的工作选择 sidecar，为独立且有限时长的发布工作选择 Job。
- 通过共享卷追踪设置步骤的输出，同时检查两个挂载路径和权限。
- 使用 Pod 状态、事件和对应 init 容器的日志定位启动故障。
:::

## 总结

- Kubernetes 按顺序完成 init 容器后，才会启动常规应用容器。
- Init 工作会按 Pod 重复执行，因此应确保其在重试和多个副本下都能安全运行。
- 声明的共享卷可将设置阶段生成的文件传递给应用；`emptyDir` 会随 Pod 一起结束。
- 就绪探针和存活探针用于报告运行时健康状况，不能替代初始化顺序。
- 如果应用进程尚未启动，应先检查 init 状态和日志。
