---
id: cka-l-5.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.3]
lang: zh-hans
title: "使用 metrics 与 top 监控资源用量"
summary: "通过 metrics server、kubectl top 和 describe 中的已分配资源信息监控节点及 Pod 用量。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
    title: "Resource metrics pipeline (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["working set", "average core usage"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/
    title: "kubectl top pod (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--containers", "--sort-by"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource Management for Pods and Containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["resource request", "kube-scheduler"]
---

:::brief 节点平均用量不高，报表队列仍在增长
月末结算期间，报表服务每分钟处理的请求减少，一个 Pod 发生重启。工单附带的是几个小时前的集群平均值。重新记录受影响 Pod 各容器的资源用量，核对实际请求量和上限，再确定下一步需要排查调度、容器限制、应用行为还是指标采集链路。
:::

## 解读 Metrics API 的读数

Metrics Server 从 kubelet 收集用量并通过 Metrics API 提供数据。`kubectl top` 读取该 API，配置为使用资源指标的 HorizontalPodAutoscaler 也依赖这条链路。Kubernetes API 可以正常返回 Pod 对象，而独立的指标链路仍可能不可用。[Kubernetes 资源指标链路](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/)说明了容器运行时、kubelet 与 Metrics Server 之间的数据路径。

CPU 的读数是测量窗口内的平均使用率。350m 表示平均使用 0.35 个 CPU 核，只有在对应请求量为一核时才等于其 35%。批处理 Pod 可能在短暂的处理高峰后迅速进入空闲。对照测量时间和窗口长度，选取实际发生积压时的样本。

内存读数是采集时的工作集估计值，其中可能包含部分缓存。应用堆内存与主机进程列表数值可以不同。重启后的采样无法还原上一个进程的内存用量，应查看容器上次退出的原因并检索历史监控。磁盘状态、请求延迟、吞吐量和 CPU 节流历史需要查看各自的指标。

## 核对运行中的报表 Pod 的请求量和上限

以下命令根据[官方 `kubectl top pod` 示例](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_top/kubectl_top_pod/#examples)替换了命名空间和 Pod 名。LimitRange 等准入配置可在创建 Pod 时改变资源字段，因此还要读取实际接纳的规格。

```bash
kubectl top node
kubectl -n reports top pod --sort-by=cpu
kubectl -n reports top pod report-worker-6f7d --containers
kubectl -n reports get pod report-worker-6f7d -o yaml
kubectl -n reports describe pod report-worker-6f7d
```

假设报表容器使用 600m CPU，CPU 请求量为 200m，则该样本是请求量的三倍。容器可能正在使用节点的空闲 CPU。如果上限为 800m，仅凭这个样本无法确定是否发生过节流。查找高负载时段的节流指标并对比处理速度。调度器根据请求量、可分配资源和其他约束进行放置，不能用某一时刻的空闲率代替这些条件。

若工作集为 450 MiB，内存上限为 512 MiB，读数显示当时余量有限。检查重新启动前的终止原因为何，是否为 `OOMKilled`，并与节点条件和容器限制交叉核对。应用退出或存活探针失败也会引发重启。只调整与已查明原因有关的设置。提高请求量后还需验证有节点满足新 Pod 的放置条件。

## 排查无法获取指标的情况

先判断获取失败是否影响全部节点和多个命名空间，还是仅发生在刚启动的 Pod。若多个运行已久的 Pod 都无数据，使用聚合 Metrics API 的集群应检查 `APIService` 注册及其条件。以集群实际清单为准，确认指标组件名称和命名空间。

```bash
kubectl get apiservice v1beta1.metrics.k8s.io
kubectl describe apiservice v1beta1.metrics.k8s.io
kubectl get --raw='/apis/metrics.k8s.io/v1beta1/namespaces/reports/pods'
```

缺少注册时，可能尚未安装 Metrics Server。已注册但不可用时，检查背后的 Service、Pod 是否就绪，以及网络与配置。若仅一个节点没有指标，查看组件为该节点记录的采集错误，比较正常节点的 kubelet 地址及所需凭据。原始响应内含时间戳和窗口，适合比较样本。区分没有返回某个 Pod 和该 Pod 使用量低。权限错误要检查发起查询的账号能否读取指标 API。

## 在实际负载下复核

在获准的预发布环境重现负载，或选取生产环境中有代表性的观测窗口。把处理量、延迟或排队时间与 CPU、内存、重启原因对应起来。修复后 CPU 用量升高也可能是处理了更多报表。比较相近负载下的多次样本，必要时记录边车容器的资源状态。修改请求量后验证替换 Pod 的调度结果，调整上限后验证重启模式和任务完成情况。结单记录应包含应用是否恢复及相应的资源证据。

:::exam-lens 对照用量、请求量和上限
按问题选择节点、Pod 或容器粒度。采样缺失时先验证指标链路，然后用 Pod 状态和实际负载的证据解释读数。
:::
