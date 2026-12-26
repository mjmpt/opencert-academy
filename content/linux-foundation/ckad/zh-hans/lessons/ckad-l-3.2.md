---
id: ckad-l-3.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.2
lang: zh-hans
title: 延迟启动的库存 API 探针设计
summary: 为延迟启动的库存 API 设计探针，涵盖运维决策、命令使用、验证和常见故障模式。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - define probes to continuously monitor the health
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - configure liveness, readiness and startup probes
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
一家区域性药房连锁部署了一个库存 API。节点重启后，该 API 需要约 70 秒加载本地索引。目前的 Deployment 使用针对根路径的短时存活检查。在一次常规滚动更新期间，Kubernetes 在每个新容器完成初始化之前将其终止，导致旧副本过载。事故工单要求配置健康检查行为，以区分初始化、流量接收资格，以及进程停止取得进展的情况。
:::

## 您需要了解的内容

### 三个问题，三种探针
探针是 kubelet 对容器执行的重复测试。启动探针用于判断初始启动是否已完成。就绪探针用于判断容器现在是否应接收新的 Service 流量。存活探针用于判断重启容器是否是合适的恢复操作。这些判断彼此相关，但不能互换。进程可以仍在运行，但尚未准备好处理请求。进程也可以已准备好接收流量，即使一个可选的后台任务不健康。

首先要决定测试能检测到哪种故障，以及 Kubernetes 检测到故障后应采取什么操作。就绪探针失败后，Pod 会从匹配的 Service 端点中移除，但容器会继续运行。后续就绪检查通过后，Pod 可以恢复接收流量。存活探针失败最终会导致 kubelet 重启受影响的容器。启动探针失败时，其他探针会暂停，直到启动探针成功；随后由常规存活和就绪检查接管。这样，启动探针可以用于缓慢但有明确时限的初始化，而不必让每个容器的存活检查都无限期延迟。

使用能够测试与目标相关的应用行为的探针。HTTP 探针检查一个端点，并接受文档规定成功范围内的 HTTP 状态码。TCP socket 探针检查能否建立连接。exec 探针在容器内运行命令，并使用其退出状态。应用实现了 gRPC 健康检查服务且集群版本支持该探针时，可以使用 gRPC 探针。若处理程序已死锁，仅检查端口是否正在监听就不够可靠。相反，依赖下游系统的 HTTP 路径可能会因为数据库暂时不可用而重启健康的应用。请选择契约明确且范围精简的健康检查端点。

### 时间字段和失败阈值
`initialDelaySeconds` 延迟首次检查。`periodSeconds` 设置检查间隔。`timeoutSeconds` 限制单次检查的时长。`failureThreshold` 表示触发探针失败操作所需的连续失败次数。`successThreshold` 控制探针恢复成功状态所需的连续成功次数；就绪探针可以使用此项来避免状态反复变化，而存活和启动探针要求采用通常的单次成功行为。这些字段分别回答不同的时间问题。超时不表示“按此次数重试”，周期也不会延长单次检查的超时时间。

开始检查后，粗略的存活预算与 `failureThreshold` 乘以 `periodSeconds` 有关，同时每次检查也受其超时时间限制。可以使用启动探针的周期和失败阈值来规划启动时间。例如，周期为 10 秒、失败阈值为 12 的启动探针，允许大约两分钟完成启动。不要自动照搬较大的阈值。请根据实际启动流程的观测结果设置数值，并为正常波动留出适度余量。失败阈值较小的就绪探针可以快速撤下副本，而存活探针应能容忍短暂的调度延迟和暂停。

## 实际工作方式

### Deployment 片段示例
以下片段为库存进程构建索引留出时间。端点 `/health/startup` 仅在初始化完成后返回成功。就绪端点检查此实例能否处理库存读取请求。存活端点检查进程是否取得进展，但不依赖外部数据库。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-api
  template:
    metadata:
      labels:
        app: inventory-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/inventory-api:2.4.1
        ports:
        - name: http
          containerPort: 8080
        startupProbe:
          httpGet:
            path: /health/startup
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 12
        readinessProbe:
          httpGet:
            path: /health/ready
            port: http
          periodSeconds: 5
          timeoutSeconds: 2
          failureThreshold: 2
          successThreshold: 2
        livenessProbe:
          httpGet:
            path: /health/live
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 3
```

此 YAML 是模板示例。在考试任务中，请使用题目提供的镜像、标签、命名空间和必需路径，不要自行编造值。应用清单后，检查生成的 Pod 状态和事件。`kubectl describe pod` 会显示探针失败和重启次数。`kubectl get pods` 可快速查看就绪状态。应用成功只说明 API 服务器接受了该对象，并不能证明健康检查行为有效。

### 选择探针，避免导致服务中断
就绪端点应反映实例处理路由到该实例的流量的能力。如果服务必须依靠本地缓存才能正确响应，就绪状态可以取决于缓存是否已填充。如果第三方分析端点不可用，但核心请求仍能安全处理，就绪检查不应仅因分析服务不可用而失败。就绪检查失败会减少可用端点。如果每个副本都检查同一个共享依赖，而该依赖发生故障，所有副本可能会同时从 Service 路由中消失。

对于进程无法自行恢复的故障，存活检查应能识别出来。数据库暂时超时通常并不意味着重启每个 API 进程会有帮助。重启循环会消耗资源，也可能掩盖原始症状。始终返回成功的存活端点同样没有帮助，因为它无法检测卡住的进程。请设计本地进度信号，或使用检查明确且有时限的命令。

当启动时间会随数据量或节点状况变化时，启动探针尤其有用。配置启动探针后，Kubernetes 在启动探针成功前不会运行存活或就绪探针。这样可以避免本来用于稳定进程的存活检查终止仍在执行正常初始化的进程。启动成功后，存活和就绪检查会按各自的设置运行。启动探针不能永久替代这两种检查。

### HTTP 细节和命令检查
HTTP 探针默认访问 Pod IP，并且可以指定路径、端口、协议、标头和主机行为。端点应避免使用重定向或身份验证流程，以免健康检查结果含糊不清。使用容器端口的名称，可以在数字端口发生变化时让清单更易于维护。探针不会通过 ClusterIP 发送普通 Service 流量，而是直接检查容器端点。

对于 exec 探针，命令会在容器内运行。命令应保持简短，并确认镜像中确实包含所需工具。检查进程名称的探针可能不可靠，因为不同镜像中的进程名称可能不同。如果 Shell 管道让 Shell 返回最后一个成功命令的状态，管道可能会掩盖失败。请优先使用退出行为明确的直接可执行文件。应用没有 HTTP 端点时，TCP 检查很有用，但它只能证明可以建立连接，不能证明请求能够正确完成。

### 对比表
| 问题 | 探针 | 失败效果 | 典型用途 |
|---|---|---|---|
| 初始化是否已完成？ | 启动探针 | 启动仍未完成；其他探针等待 | 构建索引、迁移、预热 |
| Service 是否应向此处发送流量？ | 就绪探针 | Pod 在端点选择中变为未就绪 | 依赖项初始化或排空状态 |
| 重启是否是有用的恢复手段？ | 存活探针 | 达到阈值后重启容器 | 死锁或无法恢复的本地停滞 |

### 实际验证滚动更新
更改探针后，应检查滚动更新情况，而不是仅依据清单差异判断。`kubectl rollout status deployment/inventory-api -n pharmacy` 会等待滚动更新状态。在另一条命令中，`kubectl get pods -n pharmacy -l app=inventory-api` 可显示新副本是否变为 Ready。如果没有变为 Ready，`kubectl describe pod` 会显示最新事件，日志则能显示应用是否输出了自己的初始化消息。探针路径拼写错误、端口错误或端点返回了意外状态码，都可能看起来像是启动缓慢，直到您检查具体事件详情。

滚动更新期间，就绪状态决定新副本何时具备接收 Service 流量的资格。这是一项关键的安全属性：容器可以正在运行，但仍在预热缓存。就绪响应成功应表示该实例已准备好处理其 Service 将发送的请求。不要用它替代 Deployment 滚动更新限制或副本容量。一个三副本工作负载如果只有一个可用副本，就几乎没有余量应对进一步故障，即使剩余 Pod 处于 Ready 状态也是如此。

在命令式任务要求探针命令时，请检查已安装的 kubectl 版本支持的准确语法，并在应用前检查生成的对象。对于多个探针，声明式 YAML 通常更便于审核，因为每项操作及其时间字段都一目了然。处理健康检查时，避免同时更改无关的镜像、标签和资源配置。范围明确的补丁更容易验证，也更不容易引入其他故障。

运维上的权衡在于检测速度和误报之间的取舍。周期很短且阈值很低，可以快速检测卡住的进程，但也可能把 CPU 资源不足或节点压力误判为应用故障。阈值很长则会延迟对真实死锁的恢复。就绪探针通常可以更快响应，因为后续检查成功后即可恢复接收流量的资格，无需重启。存活探针应能容忍预期的暂停，同时仍对无法恢复的停滞设定时限。请根据事故期间测得的延迟和启动时间分布选择数值，然后在有代表性的负载下观察结果。

:::predict 库存 API 的启动探针成功，就绪检查持续成功，而存活检查仅在共享数据库不可用时开始失败。如果重启 API 无法恢复数据库，存活检查是否应依赖该数据库？
不应依赖。证据表明存活检查失败关联到容器无法修复的共享依赖项。让存活检查专注于本地进程是否取得进展，并根据停机期间此实例能否安全处理库存请求来定义就绪状态。这样可避免数据库故障演变为 API 同步重启。
:::

:::warning 常见陷阱
- 对三种检查重复使用同一路径，却不考虑它们触发的操作各不相同。
- 让存活检查依赖数据库、DNS 服务或远程 API。共享服务中断可能导致每个副本都被重启。
- 将 `initialDelaySeconds` 设为随意选择的大值，而不是为可变的初始化过程使用启动探针。
- 把一次检查失败视为立即重启。失败阈值和时间字段决定操作何时发生。
- 把 TCP 端口正在监听当作应用能够提供正确响应的证明。
- 应用 Deployment 后就停止检查。滚动更新后还应检查 Pod 就绪状态、事件和重启次数。
:::

:::exam-lens 考试重点
根据症状，先确定题目要求的操作。实例应暂时停止接收流量时使用就绪探针。仅当重启能恢复不健康的进程时才使用存活探针。使用启动探针保护缓慢的初始化过程，并延后其他探针。然后选择能够测试所需行为的探针机制，并配置切合实际的时间参数。在命令任务中，应用更改后应验证实际运行结果，不要因为 YAML 有效就假定滚动更新健康。
:::

## 总结

启动探针保护正常初始化，就绪探针控制端点接收流量的资格，存活探针则在持续失败后触发重启。它们的时间字段决定检测延迟和容错能力。检查应保持本地、有限时长，并与故障后的操作相符。工作负载更改后，请检查状态和事件。

- 启动探针会推迟存活和就绪检查，直到初始化成功。
- 就绪探针控制 Service 端点接收流量的资格，存活探针会重启持续不健康的容器。
- HTTP、TCP、exec 和 gRPC 探针检查不同信号，也各有局限。
- 根据应用的实际行为设置周期、超时、阈值和启动时间预算。
- 更改探针后，请验证 Pod 状态、事件和滚动更新状态。
