---
id: ckad-l-1.2b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.2
lang: zh-hans
title: 选择批处理执行方式和节点放置
summary: 有限任务与节点代理属于不同的工作类型。将此模式应用于具体的 Kubernetes 工作负载，并验证其运行时行为。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A Deployment manages a set of Pods
- url: https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - A DaemonSet ensures that all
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
一家在线零售商每晚进行库存核对，并运行节点级安全传感器。第一个任务应当完成并报告结果；第二个任务必须跟随新加入且符合条件的节点。此前的设计对两者都使用 Deployment，导致报告 Pod 持续运行，并且有污点的基础设施节点上缺少传感器。
:::

## 需要了解的内容

### 有限任务有完成条件

Job 会创建一个或多个 Pod 来执行应当完成的工作。其状态会记录目标完成数的进度，重试设置则决定 Pod 失败时如何处理。Job 不是服务控制器。任务完成后，它不会让成功的 Pod 继续运行以接收请求。这种生命周期适用于核对任务：读取范围明确的输入、写入结果，然后退出。

CronJob 是一种调度控制器，其 Job 模板负责创建 Job。每个创建的 Job 都有自己的标识和状态。编辑 CronJob 模板会影响未来创建的 Job；已有 Job 会继续使用它创建时收到的规范。事件响应期间，这种分离很有用。如果错误命令已经启动，修正父级对象可以避免未来再次错误运行，但不会追溯修改正在运行的子级对象。

CronJob 并发策略用于处理该 CronJob 创建的 Job 之间的重叠。`Allow` 允许并发运行，`Forbid` 会在上一次运行仍处于活动状态时跳过新的运行，`Replace` 则用较新的定时运行替换活动 Job。这些选择无法实现应用层面的恰好一次语义。手动创建的 Job、外部重试和部分写入仍可能造成重复影响。核对任务应使用稳定的记录键、事务或检查点，确保重复运行是安全的。

Job 的重试策略必须与操作相匹配。重试暂时性的网络故障可能有用。如果命令会提交部分更改，却没有安全的恢复点，重试可能会使问题恶化。增加重试次数前，先检查 Pod 退出原因和应用程序输出。Job 的成功条件表示 Kubernetes 观察到已配置的完成标准，并不表示下游记录已经经过独立审计。

### 节点代理跟随符合条件的节点

DaemonSet 会在符合其调度规则的每个节点上维护一个 Pod。它适用于零售商的安全传感器，因为节点本地观测必须跟随新加入且符合条件的节点。其目标数量会随所选节点集合变化，不像 Deployment 那样使用固定副本数。

节点是否符合条件取决于标签、亲和性、污点、容忍度和资源是否满足要求。节点选择器可以表达传感器支持某类工作节点。容忍度允许 Pod 在存在匹配污点时仍可调度，但它本身不会让 Pod 优先调度到该节点。存在污点且没有匹配容忍度的节点可以有意排除。应记录排除原因，避免未来的运维人员仅为匹配数量而扩大放置范围。

DaemonSet Pod 也有常规的容器健康和资源需求。如果节点容量不足，期望创建的 Pod 可能一直处于 Pending 状态。正在运行的容器也可能无法通过就绪检查。因此，应比较期望数、当前数和就绪数，然后检查 Pod 和事件。集群节点总数不能替代符合条件的节点数。

### 变更范围与验证

CronJob 的变更会影响未来的定时任务。DaemonSet 模板的变更可能影响许多节点，因此在更改镜像、配置、权限或资源请求前，应评估其发布范围。对于传感器，应确认哪些节点带有目标标签，以及该标签代表什么运维角色。通过自动扩缩容或置备添加节点时，应一致地管理标签。

零售商的报告任务和传感器应具有各自独立的标识、服务账户、权限和资源声明，并与各自的工作相匹配。批处理进程可能需要对库存记录进行读写。节点传感器可能需要访问主机以收集数据。两种工作负载共用一个权限宽泛的身份，会增加审计难度，并在任一镜像遭到破坏时扩大影响范围。

应监控业务真正关心的结果。对于核对任务，应比较输入和输出数量，或检查完成标记。对于传感器，应确认每个符合条件的节点都在向目标位置发送近期事件。对象健康状态是必要条件，但不能证明数据质量。日志应能区分成功的无操作与碰巧以零退出码结束的失败。

如果团队必须在下一次定时运行前验证已修正的 CronJob，手动运行会很有用。只有在确认自动运行是否正在进行，以及该操作是否可以安全重复后，才从 CronJob 创建一个名称单独指定的 Job。CronJob 的并发策略可能不会串行化独立创建的 Job。可能需要数据库锁或幂等操作。

## 实际运行方式

假设已批准的工作节点带有标签 `sensor=enabled`，而一些基础设施节点带有安全团队尚未批准该代理使用的污点。以下片段展示了放置意图。它有意省略容忍度，因此除非变更负责人添加了经过批准的特定容忍度，否则传感器不会放置到有污点的节点上。

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: host-sensor
  namespace: security
spec:
  selector:
    matchLabels:
      app: host-sensor
  template:
    metadata:
      labels:
        app: host-sensor
    spec:
      nodeSelector:
        sensor: enabled
      containers:
        - name: sensor
          image: registry.example.invalid/security/host-sensor:1.8
          resources:
            requests:
              cpu: 100m
              memory: 96Mi
```

此处的镜像仓库主机名仅作示例，必须替换为经过批准的镜像位置。通过置备工作流应用标签，确保自动扩缩容添加的节点也能一致地获得标签。检查所选节点和最终的放置情况：

```bash
kubectl get nodes -l sensor=enabled
kubectl apply -f host-sensor.yaml
kubectl rollout status daemonset/host-sensor -n security
kubectl get daemonset host-sensor -n security
kubectl get pods -l app=host-sensor -n security -o wide
kubectl get events -n security --sort-by=.lastTimestamp
```

对于定时核对任务，应创建一个 CronJob，并设置范围明确的命令和适合数据操作的并发策略。此示例使用占位镜像和命令，因此使用前应替换为维护中的镜像及真实应用参数。

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: inventory-reconcile
  namespace: batch
spec:
  schedule: "15 2 * * *"
  concurrencyPolicy: Forbid
  successfulJobsHistoryLimit: 3
  failedJobsHistoryLimit: 2
  jobTemplate:
    spec:
      backoffLimit: 2
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: reconcile
              image: registry.example.invalid/retail/reconcile:3.1
              command: ["/app/reconcile", "--mode", "nightly"]
```

Cron 表达式由集群的 CronJob 控制器根据其配置的时区行为进行解释。应结合 Kubernetes 版本和集群配置，验证它是否符合预期的本地时间要求。`Forbid` 可以避免此 CronJob 创建的 Job 相互重叠，但应用仍应安全处理重试。历史记录限制会保留数量有限的已完成子对象，便于诊断。

应用后，应分别检查父级和子级对象：

```bash
kubectl get cronjob inventory-reconcile -n batch
kubectl get jobs -n batch --sort-by=.metadata.creationTimestamp
kubectl describe job -n batch
kubectl logs job/inventory-reconcile-<suffix> -n batch
```

使用列表中返回的实际 Job 名称。确认其完成条件，检查日志，并在应用数据中验证核对结果。如果下一次运行时 Job 仍处于活动状态，应先判断运行时长是否符合预期，再更改并发策略。如果传感器缺失，应通过节点标签和 Pod 事件查明调度原因，而不是更改工作负载类型。

| 工作模式 | 适用对象 | 关键运维检查 |
|---|---|---|
| 现在执行一次范围明确的任务 | Job | 完成条件、重试、结果验证 |
| 重复执行范围明确的任务 | CronJob | 调度、重叠策略、子 Job 历史记录 |
| 按指定数量运行的持久服务 | Deployment | 就绪副本、发布、Service 端点 |
| 节点本地代理覆盖 | DaemonSet | 符合条件的节点集合、就绪数、放置事件 |

Deployment 不是批处理调度器。如果其命令退出，控制器通常会尝试恢复期望的 Pod 数量，这可能导致任务不按计划重复执行。DaemonSet 也不是批处理运行器：它会在每个符合条件的节点上放置一个副本，因此报告任务可能执行多次。必须使用正确的父级资源来表达期望行为。

```oca-lab
{
  "id": "ckad-1-2b-retail-reconcile-branch",
  "type": "branch",
  "title": "排查夜间库存运行任务",
  "prompt": "根据控制器状态和节点证据，选择安全的下一步诊断操作。",
  "start": "job-review",
  "nodes": {
    "job-review": {
      "prompt": "`inventory-reconcile` CronJob 在 02:15 创建了一个 Job。其 Pod 被调度到带有标签 `batch=enabled` 和污点 `maintenance=reserved:NoSchedule` 的节点上，且没有配置 toleration。运维人员在编辑工作负载前应检查什么？",
      "choices": [
        {
          "label": "为每个 `NoSchedule` 污点添加 toleration，让 Job 可以在任何可用节点上运行。",
          "verdict": "avoid",
          "outcome": "未经批准就扩大了调度范围",
          "explain": "宽泛的 toleration 可能会让批处理任务运行在明确预留给维护或其他工作负载类别的节点上。Pending 状态是需要调查的证据，并不代表可以扩大 Job 的节点访问范围。"
        },
        {
          "label": "查看 Pod 调度事件，并在修改任何内容前，将节点标签和污点与 Job 获准的放置要求进行比较。",
          "next": "job-result",
          "verdict": "best",
          "outcome": "将调度约束与预期节点策略关联起来",
          "explain": "事件指出当前无法调度的直接原因，标签和污点则显示已配置的边界。确认预期的目标节点范围，有助于区分真正的配置缺陷和有意排除的维护节点。"
        }
      ]
    },
    "job-result": {
      "prompt": "平台负责人确认应由另一台符合条件的批处理节点运行该 Job。现在 Job 已完成，但库存数量没有变化。关闭工单前应做什么？",
      "choices": [
        {
          "label": "确认 Job 条件和日志，然后使用运行标识符在库存系统中验证对账结果。",
          "verdict": "best",
          "outcome": "分别检查控制器是否完成以及业务效果是否达成",
          "explain": "Complete Job 条件证明容器按照 Kubernetes 的判定成功退出，但不能证明预期记录已更改。应将本次运行与应用输出和库存数据关联起来。"
        },
        {
          "label": "因为状态为 Complete 就删除已完成的 Job，并报告库存已完成对账。",
          "verdict": "avoid",
          "outcome": "应用结果仍未验证，而且有用证据被丢弃",
          "explain": "任务完成不等于预期业务结果已经实现。清理前应保留子 Job，以便检查日志并确认库存状态。"
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict 已按计划创建的 `inventory-reconcile` Job 处于 Pending；Pod 事件显示没有匹配节点，因为唯一带有 `batch=enabled` 标签的节点有 `maintenance=reserved:NoSchedule` 污点，而 Job 没有容忍度。更改容忍度之前，应先确认什么？
根据 Pod 事件、节点标签和维护策略，向平台负责人确认该保留节点是否是此批处理工作负载获准使用的目标。如果该节点有意排除，应保留此边界并寻找预期的可用容量。如果负责人批准在该节点上调度，则只添加所需的精确容忍度，并验证调度结果。仅凭 Pending 状态就添加宽泛容忍度，可能会让 Job 被放到未获准的节点上。
:::

:::warning 常见问题
- **将有限任务继续放在 Deployment 下。** 命令退出后，Deployment 会尝试恢复副本数。应将范围明确的任务迁移到 Job 或 CronJob。
- **认为 `Forbid` 能保证恰好执行一次。** 它只影响该 CronJob 创建且彼此重叠的 Job。应确保写入操作具有幂等性，并考虑手动运行的情况。
- **更改 CronJob 后，认为活动 Job 也会随之更改。** 已有子级对象会保留各自的规范。应检查子级对象，或通过明确的运维决策停止它。
- **将集群中的所有节点都视为 DaemonSet 目标。** 选择器和污点决定符合条件的放置范围。应根据该节点集合比较数量。
- **未经审查就添加容忍度以清除 Pending 状态。** 容忍度可能扩大安全传感器的覆盖范围。应确认该节点类别已获批准。
- **只检查对象状态，不检查业务输出。** 已完成的 Job 仍可能产生不完整的核对结果。应独立验证输出。
:::

:::exam-lens 考试重点
- 根据任务是一次性执行还是定期执行，选择 Job 或 CronJob。
- 正确理解并发策略，不要假定它提供应用层面的恰好一次语义。
- 当每个符合条件的节点都应运行一个 Pod 时，选择 DaemonSet。
- 通过标签、污点、容忍度、容量和事件诊断缺失的 DaemonSet Pod。
- 区分对未来 CronJob 模板的变更与已创建的 Job。
:::

## 总结

- Job 执行有限任务，并通过 Job 状态报告完成情况。
- CronJob 按照计划和模板创建 Job。
- 并发策略控制定时创建的子 Job 之间的重叠，不会消除所有可能的重复。
- DaemonSet 跟随符合条件的节点，而不是固定的副本目标。
- 验证调度和控制器状态，然后核实工作负载的实际结果。
