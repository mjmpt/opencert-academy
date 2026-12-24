---
id: cka-l-5.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.4]
lang: zh-hans
title: "容器输出流：日志与事件实战"
summary: "读取当前和先前容器日志、跟踪输出流，并检查多容器及重启前后的输出。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
    title: "kubectl logs (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--since-time", "--previous"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/
    title: "kubectl events (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--for pod/web-pod-13je7", "--types"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["latest log file", "Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
    title: "Debug Running Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["previous container's crash log", "Examining pod logs"]
---

:::brief 重启后的 worker 日志中找不到上次退出的错误
`reports` 命名空间中的队列消费者在发布期间重启了两次。当前日志显示它正在等待任务，边车的状态也正常。根据工单中的重启时间，找到对应的容器日志，并与终止状态和 Pod 事件核对。
:::

## 选中容器和运行实例

Pod 可能同时运行应用和边车。通过 Pod 规格或 `describe` 输出确定容器名称、当前状态和上次终止状态。`kubectl logs -c` 选中容器，`--previous` 查找同一 Pod 内该容器上一个已终止实例的日志。Deployment 创建了另一 Pod 时，这个选项无法读取原 Pod 的日志。

先看上次终止理由与退出码。启动配置错误可能出现在前一个容器的标准错误流，而新实例只输出当前运行情况。镜像拉取失败发生在应用启动前，可以通过事件定位。容器入口程序成功退出后，也可能按重启策略再次启动。定位故障时检查事件和日志是否对应同一容器和时间。

:::predict Pod 中有 worker 和 proxy，只有 worker 重启了。怎样选择 worker 上一个实例的日志？
运行 `kubectl -n reports logs report-worker-6f7d -c worker --previous`。`-c worker` 选择 worker 容器，`--previous` 显示它上一次实例仍保留的日志。
:::

## 采集与重启有关的时间范围

命令改编自[Kubernetes logs 官方参考](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/#examples)、[查看之前实例的日志示例](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#examining-pod-logs)和[按对象筛选事件](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/#examples)。在同一 context 和命名空间读取各项证据。

```bash
kubectl -n reports describe pod report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80
kubectl -n reports events --for pod/report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --since=15m --timestamps
```

要复现固定时间范围，可选择 `--since` 或使用接受 RFC3339 时间戳的 `--since-time`。把应用消息中的时间和命令添加的时间戳分开记录。启动失败时如果出现大量重试，`--tail` 所保留的最后若干行可能没有最早的错误。排查较长时间窗口或已替换的 Pod 时，查询已配置的集中日志系统。

使用 `-f` 追踪选定容器的日志，从另一个终端发出获准的测试请求后结束观察。若观察期间日志流结束，复查 Pod 的运行状态和重启次数，确保后续读取的还是所需实例。

```bash
kubectl -n reports logs -f report-worker-6f7d -c worker --tail=20 --timestamps
```

发布包含多个副本时，先用应用的请求或任务标识查出处理请求的 Pod。读取多个来源的日志可用 `--prefix` 标明 Pod 和容器。旧 ReplicaSet 和新 ReplicaSet 可以共用标签，判断事件属于哪次发布时要检查 Pod 所有者和创建时间。若应用错误和事件出现时间不同，保留两个时间点，并关注重复故障是否呈现相同顺序。

## 在模拟发布中检查前一个实例

```oca-lab
{
  "id": "cka-l-5-4-previous-logs",
  "type": "terminal",
  "title": "查找 worker 上一个实例的错误",
  "prompt": "执行只读 kubectl 命令，查找与此次重启对应的 worker 实例。",
  "promptText": "stage-admin$",
  "hostTitle": "Kubernetes 日志和事件练习",
  "envBadge": "模拟环境",
  "welcome": "这是只读模拟。report-worker-6f7d 中有 worker 和 proxy 两个容器，worker 已重启。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "tasks": [
    {
      "id": "previous",
      "prompt": "读取 worker 上一个实例的最后 80 行输出并显示时间戳。",
      "hint": "运行 kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80。",
      "accept": [
        "^kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80$"
      ]
    },
    {
      "id": "events",
      "prompt": "显示 reports 命名空间中与这个 Pod 对应的事件。",
      "hint": "运行 kubectl -n reports events --for pod/report-worker-6f7d。",
      "accept": [
        "^kubectl -n reports events --for pod/report-worker-6f7d$"
      ]
    }
  ],
  "commands": {
    "kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80": "2026-12-23T09:18:04Z ERROR worker startup: report template path /app/templates/receipts.yaml does not exist",
    "kubectl -n reports logs report-worker-6f7d -c worker": "worker ready; waiting for new reports",
    "kubectl -n reports events --for pod/report-worker-6f7d": "LAST SEEN   TYPE      REASON    OBJECT                   MESSAGE\n3m          Warning   BackOff   pod/report-worker-6f7d   Back-off restarting failed container worker"
  }
}
```

前一个实例提示找不到模板路径。`BackOff` 说明 kubelet 正在对失败容器的重启进行退避。核对哪个卷应挂载模板、应用使用的路径以及准入后的 Pod 规格。修复后检查实际文件、Pod 就绪状态和重启次数，再通过一笔已知请求验证报表任务能否完成。

## 确认可用日志的保留范围

[Kubernetes 日志架构](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation)说明容器运行时如何保存标准输出和标准错误，以及 kubelet 如何轮转日志。`kubectl logs` 读取最新的日志文件。需要更早的轮转记录或已删除 Pod 的日志时，若集群已配置集中采集，按命名空间、Pod 或容器标识和时间窗口查询。应用仅写入自定义文件时，需要单独配置该路径的采集。工单记录 Pod 名称、必要时的 UID、容器名称、退出原因和事件时间，附上排查所必需的日志片段。

:::exam-lens 将日志与实际故障实例对应
显式指定命名空间、Pod 和容器。同一 Pod 最近一次重启用 `--previous` 查证，启动前的问题查看 Pod 事件。
:::
