---
id: kcn-l-orch-3
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-3
lang: zh-hans
title: 诊断 Kubernetes 工作负载故障
summary: 使用 Pod 状态、事件、探针和容器日志，在更改集群之前隔离工作负载故障。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Debugging Applications
  expect:
  - kubectl describe
  - kubectl logs
  - events
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/
  title: Debug Pods
  expect:
  - CrashLoopBackOff
  - exponential backoff delay
  - container in the Pod fails to start properly
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-init-containers/
  title: Debug Init Containers
  expect:
  - CrashLoopBackOff
  - Init:CrashLoopBackOff
  - initContainerStatuses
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
一家物流公司在计划发布期间部署了新的库存 API。Deployment 报告的可用副本数低于目标，其中一个 Pod 反复重启，另一个 Pod 则一直处于 Pending 状态。值班运维人员需要根据 API 中的证据，区分调度、启动、健康检查和应用故障，然后再决定是否更改资源限制或重启整个命名空间。
:::

## 需要了解的内容

### 从对象及其当前状态开始

故障排查应先缩小问题范围。确定命名空间、所属工作负载、受影响的 Pod 和时间范围。告警中的名称可能指向一个已被替换的短暂 Pod。先进行只读盘点，并在采取行动前记录确切的对象名称。`kubectl get` 显示 API 当前状态。它是一个快照，不是事件历史记录，因此应使用它来找出候选对象，而不是据此推断全部原因。

Deployment 管理 ReplicaSet，ReplicaSet 管理 Pod。在调度或就绪状态尚未完成时，Deployment 的期望副本数可能与可用副本数不同。检查控制器链。rollout status 可以显示发布是否完成，而对 Deployment 或 ReplicaSet 运行 `kubectl describe` 可以查看状态条件和近期事件。然后检查受影响的 Pod。这样可以让调查始终关联到负责重新创建该 Pod 的控制器。

在命令中明确指定命名空间。当前上下文可能指向与运维人员预期不同的集群或命名空间。`kubectl config current-context` 和 `kubectl get pods -n inventory` 可以让这一假设清晰可见。除非已确认目标，否则事件期间不要更改上下文。只读检查通常影响较小，但如果命令意外作用于生产环境并更改状态，仍可能造成危害。

### 分别查看 Pod phase、条件和容器状态

Pod phase 是对生命周期阶段的概括。`Pending` 表示 Pod 尚未完成调度或设置，`Running` 表示至少有一个容器正在运行或启动中，`Succeeded` 或 `Failed` 表示终止结果。`Running` phase 并不能证明应用已准备好接收流量。就绪状态由单独的条件和容器就绪状态表示。这一区别解释了为什么 Pod 看起来处于 Running 状态，但 Service 没有可用后端。

容器状态能提供更具体的线索。`Waiting` 会包含原因，例如镜像拉取失败，或等待一段退避时间后再次启动。`Running` 会包含启动时间。`Terminated` 会包含退出码、原因和时间戳。重启次数有助于了解情况，但不能指出进程退出的原因。`CrashLoopBackOff` 显示的是多次启动之间的等待状态。它提示您应检查终止详情和先前日志，而不是去修复某种特殊资源。

期望状态和观测状态可能因多个彼此独立的原因而不同。调度器可能因资源请求、节点选择器、污点或亲和性而无法放置 Pod。调度完成后，kubelet 可能无法拉取镜像或挂载卷。进程可能启动后退出。即使进程仍然存活，就绪探针也可能失败。应区分这些阶段，因为每种情况的处理方式都不同。

### 将事件用作时间线，而不是单独作为诊断结论

事件是与 API 对象关联的短期报告。它们通常会揭示调度失败、镜像拉取错误、挂载失败、探针失败和控制器操作。`kubectl describe pod` 会在输出靠近底部的位置显示相关事件，适合进行初步检查。需要反复调查时，可按时间戳排序事件，并筛选命名空间和对象。事件可能会过期，多个无关对象也可能发出类似消息，因此要记录涉及的对象名称和时间。

警告事件是在某个时间点出现症状的证据，但未必能解释根本原因。例如，镜像拉取错误可能由错误的镜像引用、不可用的镜像仓库、缺少凭据或 Pod 之外的网络策略导致。将事件文本与 Pod 规格和近期部署变更进行比较。如果事件表明容器未通过就绪探针，请检查探测路径、端口、时序和应用监听器，而不是简单地移除探针。

事件不是持久的审计记录。集群可能会聚合或清理事件，事件消息也可能受到速率限制。生产事件处理流程应在相关事件输出仍可用时将其捕获，并使用组织的集中式日志和监控系统保留更长时间的历史记录。不要把没有事件当作操作成功的证明。

### 区分启动、存活和就绪行为

启动探针会给启动较慢的容器留出初始化时间，然后才由存活和就绪检查接管。存活探针用于判断是否应该重启容器。就绪探针用于判断容器是否应该接收 Service 流量。它们解决的是不同问题。就绪探针失败通常会将 Pod 从就绪端点中移除，但不会自行重启容器。存活探针失败可能导致重启。启动探针失败则可能在应用完成启动之前触发重启。

探针配置必须符合应用的实际行为。HTTP 探针会检查 Pod 上的一个端点。TCP 探针会检查能否建立连接。exec 探针会在容器内运行命令。传输层检查成功并不能证明所有业务操作都正常，而简单的端点可能在依赖项不可用时仍报告健康。健康端点应明确表达预期状态，同时避免瞬时的下游故障引发重启风暴。

时序字段控制检查频率、等待时长以及可容忍的失败次数。对于已知的启动特征，增加阈值可能是合适的，但也会延迟故障检测。移除失败的探针可能会将流量导向已损坏的进程，或掩盖死锁。应将配置的阈值与实测启动时长和应用日志进行比较，然后在受控发布中只更改一个相关字段。

### 使用日志了解进程行为

容器日志记录进程写入标准输出和标准错误的内容。`kubectl logs` 会获取当前容器的输出。容器重启后，`kubectl logs --previous` 会请求先前实例的输出，前提是该输出仍然可用。对于包含多个容器的 Pod，请使用 `-c` 指定容器；否则命令可能会选择默认容器，也可能存在歧义。日志通常是最快的线索，可用于将终止事件与应用异常、配置错误或依赖项调用失败联系起来。

日志也有局限。kubelet 管理容器日志文件，本地保留时间有限。Pod 被替换后可能不再可用，先前容器的输出也可能在再次重启或节点清理后消失。配置了集群日志系统时，它们会单独收集并保留日志。应用应写入结构化且有用的记录，不包含凭据或敏感载荷。如果一小段经过删减的摘录和时间戳就足够，运维人员应避免将整份日志粘贴到不受限制的工单中。

将日志时间戳与 Pod 事件和发布历史关联起来。终止前立即出现的启动异常，与进程健康但就绪探针失败，代表不同的排查路径。如果进程没有输出有用日志，请检查其命令、参数、环境变量引用、挂载的配置和退出状态。没有输出本身也只是有限的证据：应用可能将日志写到别处，可能在日志记录器初始化前就失败，也可能在刷新输出前已被终止。

### 只有在证据指向配置或资源时才进行检查

Pod 可能因配置与应用不匹配而失败。检查对 ConfigMap 和 Secret 的引用、挂载文件路径、环境变量名称和命令参数。对象清单会显示引用，但未必显示 Secret 值，故障排查输出不得暴露凭据。被引用的对象不存在可能导致容器无法启动。值不正确可能让应用成功启动，但随后失败。将当前 Pod 模板与已知正常的版本及变更记录进行比较。

资源请求会影响调度。如果某项请求无法被符合条件的节点容纳，Pod 可能会一直处于 Pending 状态。限制决定容器可使用的 CPU 或内存上限。CPU 节流会降低响应速度。进程超出可用内存时，内存限制可能导致容器终止，通常会反映为 `OOMKilled` 之类的终止原因。未测量实际使用量就提高限制，可能只是让故障转移，或给其他工作负载带来压力。应先检查实际状态、事件和节点条件。

有条理的排查顺序可以避免随机更改。记录观测到的症状，收集控制器和 Pod 状态，检查事件，查看当前和先前日志，比较 Pod 模板，然后验证一个假设。更改时应明确说明预期出现什么观测结果，以便确认假设。如果证据指向代码缺陷，应将相关时间线交给应用负责人，而不是修改集群范围的策略。

## 实际操作方式

库存 API 的发布由 `inventory` 命名空间中名为 `inventory-api` 的 Deployment 管理。运维人员先验证上下文并收集控制器状态，然后检查一个 Pending Pod 和一个正在重启的 Pod。这些命令不会更改集群资源。

```sh
kubectl config current-context
kubectl get deployment,replicaset,pods -n inventory -o wide
kubectl rollout status deployment/inventory-api -n inventory
kubectl describe pod inventory-api-7c9f8d6b7f-k2m4p -n inventory
kubectl get events -n inventory --sort-by=.metadata.creationTimestamp
```

Pending Pod 的事件报告称，其 CPU 请求无法被符合条件的节点容纳。正在重启的 Pod 显示先前容器已终止，并且探针检查失败。运维人员获取先前的输出和确切的容器状态：

```sh
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory \
  -o jsonpath='{range .status.containerStatuses[*]}{.name}{" restarts="}{.restartCount}{" last="}{.lastState.terminated.reason}{" exit="}{.lastState.terminated.exitCode}{"\n"}{end}'
kubectl logs inventory-api-7c9f8d6b7f-r8v2q -n inventory -c api --previous
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory -o yaml
```

假设先前的日志记录了一条配置解析错误，而探针事件稍后才开始，因为进程从未打开监听器。合适的假设是配置引用或配置值有误。运维人员比较模板和 ConfigMap 版本，不打印 Secret 值，并请服务负责人更正发生变化的键。另外，将 Pending Pod 的请求与节点容量和调度约束进行比较。这是两个彼此独立的故障，因此修改一项资源限制无法同时解决两者。

经过批准执行范围明确的修复后，观察新的 ReplicaSet 和 Pod 条件。确认应用已就绪，并验证 Service 是否有就绪端点。保留之前的证据，并记录部署版本和时间。如果修正后的进程变为 Ready，但请求仍然失败，应继续排查 Service 和网络，而不是假定工作负载调查已经证明端到端连接正常。

## 对比

| 证据 | 可以确定什么 | 单独无法确定什么 |
|---|---|---|
| Pod phase | 大致的生命周期阶段 | 应用健康状况或流量就绪状态 |
| 容器状态和退出详情 | 当前或最后一次进程的结果 | 进程为何以该结果结束 |
| 事件 | API 和节点近期报告的症状 | 持久历史记录或完整根本原因 |
| 当前或先前日志 | 仍可用的容器实例的进程输出 | 已轮转的输出或从未生成的输出 |
| 就绪条件 | Kubernetes 当前是否认为 Pod 已就绪 | 每个用户请求是否都成功 |
| 重启次数 | 容器曾多次启动 | 是探针、应用退出还是节点事件导致的重启 |

:::warning 常见问题
- 将 `Running` 当作 Pod 能处理请求的证明。应分别检查就绪状态和 Service 后端状态。
- 遇到 `CrashLoopBackOff` 就删除 Pod，导致尚未收集先前日志和终止详情。
- 未检查请求、使用量、退出原因或节点容量就提高内存或 CPU 限制。
- 移除失败的健康探针，让发布看起来正常。应先确定探针测试什么，以及它为何失败。
- 假定事件会无限期保留。应在事件期间捕获相关输出，并使用集中式历史记录实现更长时间的保留。
- 将 Secret 值或完整的敏感日志复制到聊天和工单中。应删去凭据，只保留必要证据。
:::

:::exam-lens 考试重点
- 区分 Pod phase、容器状态和就绪状态。
- 按有条理的顺序使用控制器状态、Pod 详情、事件以及当前或先前日志。
- 说明启动、存活和就绪探针如何影响工作负载。
- 识别调度、镜像、挂载、配置和进程故障属于不同阶段。
- 根据证据选择范围明确的纠正措施，而不是进行大范围集群更改。
:::

:::predict 新版本 Pod 一直处于 `Init:CrashLoopBackOff`。事件显示应用容器尚未启动，初始化容器以状态码 1 退出，日志提示缺少必需的配置文件。旧 ReplicaSet 还有一次就绪探针失败记录。应根据哪些证据开始排查本次发布？
检查当前 Pod 的初始化命令、挂载的配置来源和初始化容器日志。当前状态显示问题出在初始化阶段。旧 ReplicaSet 的探针事件属于另一版本，修改应用就绪探针无法补齐缺失的文件。
:::

```oca-lab
{
  "id": "kcna-orch-3-init-config-triage",
  "type": "branch",
  "title": "追踪初始化容器故障",
  "start": "stage",
  "nodes": {
    "stage": {
      "prompt": "新 Pod 显示 `Init:CrashLoopBackOff`。初始化容器以状态码 1 退出，日志提示缺少 `/etc/task/input.yaml`。应用容器尚未启动。先检查什么？",
      "choices": [
        {
          "label": "将初始化容器预期的路径与声明的卷挂载和配置来源进行比较",
          "verdict": "best",
          "next": "source",
          "outcome": "可以查明文件来源缺失还是挂载位置不同。",
          "explain": "初始化容器日志和 Pod 状态将故障定位在应用启动之前。"
        },
        {
          "label": "延长应用容器就绪探针的初始延迟",
          "verdict": "avoid",
          "outcome": "应用启动前初始化容器仍会退出。",
          "explain": "就绪探针无法修复缺失的初始化输入，应用容器甚至还没开始运行。"
        }
      ]
    },
    "source": {
      "prompt": "清单将 ConfigMap `task-settings` 挂载到 `/etc/task/config`，初始化命令却需要 `/etc/task/input.yaml`。ConfigMap 的键是 `settings.yaml`。根据现有证据，最小的修正是什么？",
      "choices": [
        {
          "label": "反复删除 Pod，直到它使用现有配置启动",
          "verdict": "avoid",
          "outcome": "替代 Pod 仍会收到相同的错误配置并再次失败。",
          "explain": "重试不会改变声明的键或预期路径。"
        },
        {
          "label": "使命令或文件映射路径与现有键和挂载位置一致，再观察新 Pod 的事件",
          "verdict": "best",
          "outcome": "配置来源与初始化进程一致，可以评估下一启动阶段。",
          "explain": "清单和 ConfigMap 的内容直接证明了文件路径不匹配。"
        }
      ]
    }
  }
}
```

## 总结

- Pod phase 只是摘要；应检查条件和容器状态以了解详情。
- 事件提供近期线索，日志则在仍被保留时显示进程输出。
- 就绪状态控制能否接收流量，存活探针则可能导致重启。
- 在重启或发布替换受影响容器之前保留证据。
- 验证一个基于证据的假设，并检查随后 Pod 和控制器的状态。
