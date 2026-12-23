---
id: cka-l-2.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: zh-hans
title: "准入与调度限制：requests、limits 与配额"
summary: "设置资源 requests 和 limits，应用 LimitRange 与 ResourceQuota，并理解准入阶段的影响。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource management for Pods and containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["cpu throttling", "requests and limits"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/
    title: "Limit Ranges (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Default", "403 Forbidden"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/
    title: "Resource Quotas (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["aggregate resource consumption per namespace", "403 FORBIDDEN"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/pod-qos/
    title: "Pod Quality of Service Classes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["BestEffort", "Burstable", "Guaranteed"]
---

:::brief 容量工单：新的 ReplicaSet 无法创建全部 Pod
团队在 `stage` 应用了一个镜像处理工作负载的 Deployment。Deployment 已存在，但 ReplicaSet 无法创建第四个 Pod。该服务此前的一次故障中，Pod 成功创建却一直处于 Pending。运维人员必须区分开配额拒绝、调度受限以及运行中容器超出资源上限。
:::

## 在工作负载生命周期中定位资源决策

API server 在持久化 Pod 之前执行准入控制。LimitRange 可以为缺失的 requests 和 limits 填充默认值，并拒绝超出约束的值。ResourceQuota 可以在超过命名空间预算时拒绝操作。准入通过后，scheduler 根据 Pod 的 requests 及其他约束寻找合格节点。容器运行起来后，kubelet 和运行时负责执行 limits。这三个阶段会留下不同的证据。

| 阶段 | 控制示例 | 失败证据 |
|---|---|---|
| 准入（Admission） | `LimitRange` 最小/最大值、`ResourceQuota` 硬上限 | API 拒绝或 ReplicaSet 的 `FailedCreate` 事件 |
| 调度（Scheduling） | Pod requests 对比节点可分配容量及已分配 requests | 已接纳的 Pod 停留 Pending 并附带调度事件 |
| 运行时（Runtime） | CPU 和内存 limits | CPU 节流或容器因 `OOMKilled` 终止 |

request 估算容器所需容量并供 scheduler 计算放置。CPU 和内存 request 使用独立的资源单位：`250m` CPU 表示四分之一个 CPU，`256Mi` 是二进制内存量。尝试超过 CPU limit 的容器即使在节点有空闲 CPU 时也可能被节流；使用过多内存的进程则可能被杀死。内存 limit 不是预留容量。即使命名空间还有剩余配额，只要没有节点能容纳该 request，依然属于调度问题。

## 在发布期间同时为新旧 Pod 做好预算

上游 [ResourceQuota 文档](https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/#requests-vs-limits)区分了 request 总量与 limit 总量。[LimitRange 指南](https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/)解释了默认值填充和校验。下方示例设置了命名空间级 request 预算以及默认容器 requests 和 limits，使用沙盒命名空间 `stage`。在真实共享命名空间中，先检查现有配额并与负责人沟通后再应用新策略。

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: worker-defaults
  namespace: stage
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: "250m"
        memory: "256Mi"
      default:
        cpu: "500m"
        memory: "512Mi"
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: worker-budget
  namespace: stage
spec:
  hard:
    requests.cpu: "1"
    requests.memory: "1Gi"
    pods: "4"
```

如果没有其他工作负载占用该配额，四个带默认 request 的单容器 Pod 会用尽预算（总计 1 CPU 和 1,024 MiB）。第五个此类 Pod 会同时超出 request 预算与对象数量上限。在实际命名空间中，计算前需核查已有用量和 sidecar 的 request。`requests.cpu` 预算与 `limits.cpu` 预算相互独立；本清单虽然通过 LimitRange 提供了单容器默认上限，但未声明命名空间级的 limits 总量。

滚动更新期间，新旧 ReplicaSet 的 Pod 可能短暂并存。在空命名空间示例中，三个旧 Pod 之外还能容纳一个新 Pod；但如果四个旧 Pod 已占满配额，控制器又试图在不降低可用性的前提下新增激增 Pod，就可能被拒绝。同时检查发布设置和配额使用情况，不要认为设置 `maxSurge: 1` 能绕过准入或凭空增加节点容量。应选择既能保障可用性又获批准的配额变更或发布策略。

## 将生效 Pod 与模板进行对比

很多人只看 Deployment 的 Pod 模板就假定它与生效 Pod 完全一致，但准入阶段可能注入了提交模板中原本缺失的默认值。排查时务必读取实际 Pod 的 requests 和 limits。调整默认值后，在获准命名空间创建新 Pod 进行测试；现有容器不会追溯应用修改后的 LimitRange。对于会影响调度计算的 init 容器和 sidecar，也要一并对比。

```bash
kubectl -n stage describe resourcequota worker-budget
kubectl -n stage describe limitrange worker-defaults
kubectl -n stage get replicasets
kubectl -n stage get pods -o wide
kubectl -n stage get events --sort-by=.metadata.creationTimestamp
```

如果 ReplicaSet 不断出现 `FailedCreate`，查看其事件中真实的准入响应。配额错误通常会指明受限资源和本次请求值，此时增加节点容量无法满足该 API 策略。如果 Pod 已存在并报告 `FailedScheduling`，检查节点可分配资源和已调度 requests；当阻碍放置的是 request 时，调小 limit 往往毫无效果。如果容器运行后因 `OOMKilled` 终止，检查 limit、实测内存以及工作负载是否变化，这类证据属于运行时阶段。

## 用 QoS 类别回答对应的问题

在常见的容器级模型中，每个容器都设置了相等的 CPU 和内存 requests 与 limits 时为 Guaranteed；都没有设置时为 BestEffort；其他组合通常为 Burstable。可通过 `status.qosClass` 查看实际类别。QoS 影响资源压力期间 Kubernetes 的处理优先级，但不会给无法调度的节点增加资源，也不能覆盖命名空间配额。如果观察到的类别与团队预期不同，请审查生效的资源配置。

:::predict ReplicaSet 报告创建激增 Pod 会超出 `requests.cpu`，但集群还有空闲节点。增加节点能否修复此次发布？
空闲节点不会改变命名空间配额。调整集群容量之前，先检查配额、所有并存 Pod 的 requests 以及允许的发布策略。
:::

## 让容量变更与服务需求保持一致

提高配额是对与命名空间负责人约定上限的变更。先同时计算稳态预算以及所选发布策略产生的最大临时数量。例如三个 `250m` CPU 副本稳态使用 `750m`，第四个同尺寸副本就会触及示例的 CPU request 配额，新增 sidecar 或已有工作负载也会消耗该预算。如果明明有空闲节点却被拒绝，在变更申请中附上命名空间总 CPU request 以及准入事件中的值。

如果配额充裕而 Pod 处于 Pending，将每个生效 Pod 的 request 与单个合格节点的资源对比。向其他节点池添加未用容量无法帮助固定到专用池的 Pod，应结合事件中的放置原因、Pod 选择器和节点污点一起排查。如果运行中容器表现为节流，在负载下测量吞吐进展并单独检查其 CPU limit。同样是吞吐下降，不同原因对应截然不同的修复与验证证据。

变更应用后，持续跟踪 ReplicaSet 直到所需数量的 Pod 都完成准入、调度并进入 Ready。将命名空间预算与实际运行 request 值一并记录，便于下次发布预留同样余量。

:::exam-lens 验证任务所指的具体层面
分别读取命名空间预算与单容器配置。用实际 Pod 和控制器事件区分准入拒绝、Pending 放置问题和运行时强制限制。
:::
