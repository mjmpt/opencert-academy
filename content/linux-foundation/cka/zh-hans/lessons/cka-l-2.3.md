---
id: cka-l-2.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.3]
lang: zh-hans
title: "使用 HorizontalPodAutoscaler 实现工作负载自动扩缩容"
summary: "为 Deployment 配置 HorizontalPodAutoscaler 目标、指标与扩缩容行为。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/
    title: "Horizontal Pod Autoscaling (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["missing metrics", "stabilizationWindowSeconds"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/
    title: "HorizontalPodAutoscaler walkthrough (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["php-apache", "metrics-server"]
---

:::brief 性能工单：在报表流量突增期间扩展 Web 工作进程
一个内部报表站点以 Deployment 形式运行在 `stage`。团队希望基于 CPU 利用率将副本数控制在 2 到 6 个之间。新建的自动扩缩器显示 CPU 目标为 unknown。运维人员需要判定究竟是指标流水线故障还是工作负载缺少必要 request，并验证负载上升和下降时的表现。变更工单要求记录目标值、实际副本数以及任何 Pending Pod 的原因。
:::

## 从指标到副本数跟踪控制器流程

HorizontalPodAutoscaler (HPA) 通过 scale 接口更新工作负载的期望副本数。Deployment 仍然拥有 ReplicaSet，调度器仍然负责放置 Pod。HPA 不会给现有 Pod 增加 CPU 或内存。如果自动扩缩器请求更多副本而集群没有可用容量，即使 HPA 工作正常，新 Pod 也可能停留在 Pending 状态。

对于 CPU 利用率，控制器将 CPU 用量与容器的 CPU request 进行比较。请求 `400m` 且实际使用 `200m` 的 Pod 利用率为 50%。这里作为分母的是 request，limit 控制的是另一维度。如果相关容器缺少 CPU request，该 Pod 的利用率就无定义。请检查计入 Pod CPU 指标的所有容器，包括 sidecar。资源利用率示例还需要正常运行的 Metrics API；自定义指标和外部指标则需要其他 API 与适配器。

| 症状 | 首先查看 | 可区分的问题 |
|---|---|---|
| 当前 CPU 指标为 unknown | `kubectl describe hpa` 和 `kubectl top pods` | 指标采集故障还是资源 request 不完整 |
| 期望副本数高于就绪副本数 | Deployment 和 Pod 事件 | 扩容建议成功还是调度或启动失败 |
| 副本数停留在上限 | HPA 条件和实际负载 | 达到副本上限还是指标不可用 |
| 负载下降后没有立刻缩容 | HPA behavior 和近期建议 | 处于稳定窗口还是缩容操作失败 |

## 使用不同的扩缩范围改写上游 HPA 清单

Kubernetes [HPA 演练文档](https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/#autoscaling-on-multiple-metrics-and-custom-metrics)包含一个针对 `php-apache` 的 `autoscaling/v2` 示例。下方改写示例针对名为 `report-web` 的沙盒 Deployment，设置 60% 目标以及 2 到 6 个副本。请先在 `stage` 创建同名 Deployment，在其 Pod 模板配置 CPU request，并确认 Resource Metrics API 正常工作。该清单仅创建 HPA，不创建目标 Deployment。

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: report-web
  namespace: stage
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: report-web
  minReplicas: 2
  maxReplicas: 6
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 180
```

工单显式指定了稳定窗口。缩容期间，控制器会参考近期建议值，而不是立即采纳最新的较低建议，从而在再次出现流量突增时避免不必要地替换 Pod。副本范围与稳定窗口解决不同风险：范围限制上下界，窗口降低短暂指标回落的影响。

基础估算公式是将当前副本数乘以当前指标与目标指标的比值后向上取整。如果 3 个就绪副本平均利用率为 90% 且目标为 60%，理想建议值为 `ceil(3 × 90 / 60)` 即 5 个（假设所有 Pod 都有有效指标且无其他约束）。真实控制器还会结合容差、Pod 就绪状态、缺失指标、副本边界和扩缩策略进行调整。面对多个指标时，它会分别计算并通常取最大值；若某个指标失败且其余可用指标仅建议缩容，Kubernetes 可能跳过该次缩容。

## 修改自动扩缩器之前先选择证据

```oca-lab
{
  "id": "cka-l-2-3-hpa-evidence",
  "type": "branch",
  "title": "诊断 unknown 的 CPU 利用率目标",
  "prompt": "报表站点的 HPA 显示 CPU 利用率为 unknown。选择下一步检查并跟踪结果。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "HPA 无法计算当前 CPU 利用率。哪项证据能区分数据采集故障与工作负载配置错误？",
      "choices": [
        {"label": "检查 Pod 指标并 describe 该 HPA", "next": "request", "verdict": "best", "outcome": "已获取到 Pod CPU 测量值", "explain": "HPA 事件报告代理 sidecar 缺少 CPU request。"},
        {"label": "提高最大副本数上限", "verdict": "avoid", "outcome": "CPU 利用率仍为 unknown", "explain": "调整上限无法补齐缺失的 CPU request 或指标。"}
      ]
    },
    "request": {
      "prompt": "工单中展示的生效 Pod 里，sidecar 没有设置 CPU request。团队应验证哪项变更？",
      "choices": [
        {"label": "在模板中设置经测量的 CPU request 并检查新 Pod", "verdict": "best", "outcome": "自动扩缩器现在可以评估 CPU 利用率", "explain": "等待替代 Pod 就绪且指标到达后，核实 HPA 测量百分比和期望副本数。"},
        {"label": "保留原模板并只观察 Deployment 可用性", "verdict": "avoid", "outcome": "就绪 Pod 并不能解决分母缺失", "explain": "仅凭可用性无法证明目标利用率指标已定义。"}
      ]
    }
  }
}
```

## 验证扩缩决策并确认容量

在沙盒中将清单保存为 `report-hpa.yaml`。应用后检查 HPA 的扩缩目标，并使用 Deployment 的选择器检查 Pod。`kubectl top` 依赖 metrics API；能看到测量值有助于证明 API 可提供 Pod CPU 数据，但不代表 HPA 已能基于 Pod request 计算出利用率目标。

```bash
kubectl apply -f report-hpa.yaml
kubectl -n stage get hpa report-web
kubectl -n stage describe hpa report-web
kubectl -n stage top pods
kubectl -n stage get deployment report-web
```

如果 Deployment 当前副本数增加但预期 Pod 始终无法就绪，查看其 ReplicaSet 和 Pod 条件。CPU 与内存 request、污点和放置要求都可能影响调度。修改自动扩缩阈值之前先查看调度事件。负载下降时要计入稳定窗口。单次快照可能只反映变化中途的状态，应留存负载、利用率、期望副本数和就绪副本数的时间线。

如果由发布工具管理 Deployment 清单，需协调 `replicas` 字段的变更。重新应用固定的 `replicas` 值会与自动扩缩冲突。Kubernetes 演练文档说明了与 HPA 配合时应移除该字段。请评估发布工具的应用方式并检查最终容量。切勿为了腾出更多副本空间而直接删除资源 request，它同时服务于调度放置和利用率计算。

## 在两个观测窗口中追踪 HPA 事件

压测前记录起始副本数、实际 Pod 上的资源 request 和 HPA 目标。仅在获准沙盒中运行受控负载测试，期间记录流量速率和 HPA 实测利用率。用文档公式估算扩缩建议并与控制器期望副本数对比；若数量受限，检查是哪条条件或 behavior 规则产生了约束。原始估算是有用参考，但不能替代实际控制器决策。

负载回落后继续观察第二个窗口。例如高峰后的短暂回落可能使新建议降至 2 个副本，但在 3 分钟缩容稳定窗口内，较早的较高建议仍会影响决策，直到过期为止。应在窗口结束后再次核查；若期间负载回升，则可能不会出现缩容，这种机制可以防止下次流量突增前频繁抖动。

将扩缩目标上报的副本数与实际能响应请求的 Pod 数分开记录。如果当前数量从 3 升至 5 但只有 3 个 Pod 可用，就从另外 2 个缺失或未就绪 Pod 的事件推导下一步检查。配额不足会阻止创建，调度失败会让已接纳 Pod 停留在 Pending，启动缓慢则会让已调度 Pod 处于 unready。它们属于不同层面，单改 HPA 目标无法同时解决三者。

缺少 CPU 数据时不要凭猜测添加内存指标。先核实目标服务指标、确保所选信号的指标可用并确认作为分母的 request。修改指标后应重复同一计划观测，而不是与不同负载模式进行对比。

:::exam-lens 区分扩缩决策与实际服务容量
检查 `scaleTargetRef`、指标类型、目标、上限和事件。先确认期望副本数按预期变化，再确认 Pod 就绪且服务能正常处理测试流量。
:::
