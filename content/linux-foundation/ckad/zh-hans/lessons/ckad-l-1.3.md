---
id: ckad-l-1.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.3
lang: zh-hans
title: 将应用容器与日志边车容器组合
summary: Pod 中的容器共享同一个生命周期边界。将此模式应用于具体的 Kubernetes 工作负载，并验证其运行时行为。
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
一个理赔平台仍将审计事件写入 `/var/log/claims/events.log`。节点日志代理会收集容器标准输出，但在当前发布窗口内无法更改供应商镜像。平台团队添加了一个小型辅助容器来读取该文件，并将每条记录写入其自身的标准输出流。
:::

## 您需要了解的内容

### Pod 是调度和本地协调的单位

Pod 可以包含多个需要共享生命周期或本地通信路径的容器。Kubernetes 将 Pod 作为一个单位进行调度。Pod 中的容器共享 Pod 网络命名空间，因此使用同一个 Pod IP，并可通过 `localhost` 相互访问。它们不会获得各自独立的 Pod IP 地址。一个容器中的监听器必须绑定到另一个容器能够访问的地址和端口，而且两个进程不能分别绑定相同的端口和协议组合。

文件系统则不同。除非 Pod 规范将卷挂载到容器中，否则容器只能看到各自镜像中的文件系统。共享的 `emptyDir` 会为 Pod 创建，并且可以在不同容器中挂载到不同路径。只要 Pod 仍分配给其节点，该卷就会在容器重启期间保留。Pod 被移除时，该卷会被删除。因此，`emptyDir` 适合传递临时文件，不适合作为必须在重新调度后仍然保留的审计记录的唯一副本。

### 边车容器跟随一个应用实例运行

边车容器是为应用容器执行辅助工作的次要容器。日志读取器、本地代理或协议适配器可能适用，前提是它为一个应用 Pod 提供服务，并且需要访问本地数据。辅助容器包含在 Pod 模板中，因此每个副本都会获得自己的辅助容器。Deployment 扩缩时，两个容器会一起扩缩。边车容器不是集群级服务，也无法独立控制副本数。

这种组合会带来运维成本。每个副本都要为两个容器消耗资源，而且任一镜像更新都会更改 Pod 模板，并可能替换 Pod。如果辅助容器需要独立扩缩、为多个工作负载提供服务，或采用不同的可用性策略，单独使用 Deployment 和 Service 可能更易于运维。如果要求是在每个符合条件的节点上运行一个代理，DaemonSet 更能体现这一调度规则。请根据所有权和生命周期进行选择，而不要只看将 YAML 放在一起是否方便。

### 文件共享与传递保证是不同的问题

应用将内容写入共享卷。边车容器读取同一个文件，并将内容写入自己的标准输出，供节点日志系统收集。只读挂载可以减少读取器意外修改文件的风险。应用仍需要拥有创建文件和追加内容的权限。数字用户和组设置、目录所有权以及安全策略必须相互匹配；仅有挂载并不会授予写入权限。

日志跟踪进程的行为无法由 Pod API 定义。它可能会检测到文件重命名、重新打开新文件、在收集器中断后重试、缓冲记录或丢弃记录。请针对应用的日志轮换方式测试所选镜像和命令。`emptyDir` 中的缓冲区可能不断增长，直到存储压力成为问题。请确定记录最多可以等待多久，以及转发失败时要如何处理。对于受监管的保留要求，请将记录发送到经批准的持久化目标，并独立监控传递情况。

### 健康状态和资源核算涵盖每个容器

即使边车容器不断重启，Pod 也可能处于 Running 状态。请分别检查每个容器的状态。应用上的就绪探针无法证明日志辅助容器正在转发记录。反过来，如果日志目标短暂不可用就将 Pod 标记为未就绪，可能会导致健康的应用副本从 Service 端点中移除。请根据服务约定定义就绪状态，而不要将其当作通用警报。

请求和限制按容器设置。调度器会核算 Pod 中的容器，并对 init 容器采用特殊核算规则。即使辅助容器的平均 CPU 使用量很低，在节点资源紧张时仍需要足够的资源请求才能被调度。忙碌的解析器可能会受到限制，内存限制设置得过紧还可能导致容器被终止。请将副本数纳入估算：单个辅助容器的资源需求看似不高，但在许多应用 Pod 中重复运行后，可能会占用大量集群资源。

边车容器还会共享 Pod 的网络身份。它可以与 Pod 有权访问的端点通信，也可以读取挂载到它的所有卷。请只向它提供日志卷挂载和所需的网络访问权限。对于普通的文件转发任务，不要挂载容器运行时套接字或宽泛的主机目录。只有确实需要 API 访问时，才使用经过审核的镜像和权限范围严格的服务帐户。

## 实际运行方式

这个 Pod 为应用提供共享日志目录，并为读取器提供只读挂载。应用每五秒写入一行示例记录。辅助容器跟踪文件并将记录写入自己的标准输出。在生产环境中，请将演示循环替换为应用镜像和经过测试、适用于实际日志轮换方式的读取命令。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: claims-audit
  labels:
    app: claims-audit
spec:
  containers:
    - name: app
      image: busybox:1.36
      command: ["sh", "-c"]
      args:
        - mkdir -p /audit && while true; do date -u +%FT%TZ >> /audit/events.log; sleep 5; done
      resources:
        requests:
          cpu: 20m
          memory: 16Mi
      volumeMounts:
        - name: audit
          mountPath: /audit
    - name: log-reader
      image: busybox:1.36
      command: ["sh", "-c"]
      args: ["touch /audit/events.log; exec tail -F /audit/events.log"]
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
      volumeMounts:
        - name: audit
          mountPath: /audit
          readOnly: true
  volumes:
    - name: audit
      emptyDir: {}
```

应用清单并验证这两个独立的输出流。命令会显式指定容器名称，因此不会将输出与另一个进程混淆。生产工作负载通常应由 Deployment 管理，而不是作为独立 Pod 运行，但 Pod 模板的结构相同。

```bash
kubectl apply -f claims-audit.yaml
kubectl get pod claims-audit -o wide
kubectl describe pod claims-audit
kubectl logs claims-audit -c app --tail=5
kubectl logs claims-audit -c log-reader --tail=5
```

检查 `log-reader` 的输出是否包含也由 `app` 写入的时间戳。如果只看到应用流，请检查共享卷挂载、文件权限、命令参数以及边车容器的重启次数。如果 Pod 未能调度，请将合计资源请求与节点可分配容量和命名空间配额进行比较。如果读取器能看到记录，但中心系统中没有记录，问题出在此 Pod 之后，应沿节点日志管道继续排查。

| 模式 | 运行位置 | 适用需求 |
|---|---|---|
| 边车容器 | 每个应用 Pod 中 | 读取本地文件或支持一个副本 |
| DaemonSet 代理 | 每个符合条件的节点上运行一个 Pod | 提供节点级收集或监控 |
| 独立 Deployment | 由 Service 提供服务的独立 Pod | 独立于单个应用进行扩缩或提供服务 |
| Init 容器 | 应用容器启动之前 | 执行必须先完成的一次性初始化 |

:::predict `claims-audit` Pod 处于 Running 且 Ready，app 容器日志显示有新记录，但 `log-reader` 的输出流为空；两个容器都挂载了 `audit`，而 `kubectl describe` 显示 reader 的挂载为只读。应先检查哪些可能原因？
先确认应用是否将内容写入共享 `audit` 卷上的文件路径，以及 reader 是否监视同一路径。只读挂载会阻止 reader 修改文件，但不会阻止读取。Pod 已 Ready 且 app 已产生记录，因此调度和应用启动问题的可能性较低。如果路径一致，再比较文件权限和 reader 参数，然后检查共享文件内容和 sidecar 日志，最后再调查下游收集器。
:::

:::warning 常见问题
- 误以为共享网络命名空间也意味着共享文件。请声明一个卷，并将其挂载到两个容器中。
- 将 `emptyDir` 当作持久审计存储。如果删除 Pod 时不能丢失记录，请将记录导出到持久化系统。
- 默认以读写方式挂载读取器使用的卷。如果辅助容器只读取记录，请使用只读挂载。
- 误以为 YAML 顺序会控制普通容器的启动顺序。它们可能同时启动；如果需要控制启动顺序，请使用明确的协调机制。
- 忘记每个副本都会增加一个辅助容器及其资源请求。扩缩应用时，请重新计算容量需求。
- 使用通用就绪探针报告收集器健康状态。请让应用流量健康状态与日志传递监控分别对应各自的服务目标。
:::

:::exam-lens 考试重点
- 如果辅助容器应与一个应用 Pod 一起运行，并使用该 Pod 的本地数据或网络命名空间，请选择边车模式。
- 区分共享 Pod 网络与文件系统共享。文件系统共享需要显式声明卷挂载。
- 根据生命周期和调度位置，比较每 Pod 一个辅助容器的模式、DaemonSet 和可独立扩缩的 Deployment。
- Pod 行为异常时，请检查各容器的状态、日志、挂载和资源声明。
:::

## 总结

- 边车容器与包含它的应用 Pod 一起调度和扩缩。
- 容器共享网络；共享文件则需要声明卷并进行挂载。
- `emptyDir` 是 Pod 的临时存储，Pod 移除后无法保留审计记录。
- 辅助容器和应用容器都需要考虑资源请求、访问权限和故障行为。
- 诊断时请使用容器名称，并验证记录是否到达预期的收集路径。
