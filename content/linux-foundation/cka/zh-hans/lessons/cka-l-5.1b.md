---
id: cka-l-5.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: zh-hans
title: "节点故障实战：资源压力、驱逐与恢复"
summary: "处理内存和磁盘压力导致的驱逐，恢复节点，并验证工作负载正确重新调度。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/
    title: "Node-pressure Eviction (Kubernetes)"
    checked: 2026-12-23
    expect: ["node-pressure eviction", "Pod Priority"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes)"
    checked: 2026-12-23
    expect: ["Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/
    title: "Safely Drain a Node (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--ignore-daemonsets", "kubectl uncordon"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/
    title: "Debugging Kubernetes nodes with crictl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["crictl ps -a"]
---

:::brief 工作节点的本地存储出现压力
导入作业高峰期间，`worker-east-2` 上的多个报表 Pod 消失，替代副本已在其他节点启动，但原节点仍报告 `DiskPressure`。另一项服务在别的节点上记录了 `OOMKilled`。分别确认两种故障涉及的资源、实际触发信号和恢复条件。
:::

## 识别触发驱逐的信号

kubelet 监控可用内存、文件系统空间、空闲 inode 和 PID 等信号。参阅[Kubernetes 节点压力驱逐](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/)了解达到阈值后的资源回收和 Pod 驱逐。磁盘可用字节不足或空闲 inode 不足都可能产生 `DiskPressure`。大量小文件可能在剩余容量耗尽前用完 inode。确认日志、容器运行时和本地卷使用的实际挂载点，再核对两个读数。

容器因内存上限被杀死时，其上一次终止原因可以是 `OOMKilled`，节点未必出现 `MemoryPressure`。核对终止状态、容器上限、节点条件和历史用量。节点压力导致 Pod 被 kubelet 驱逐时，查看该 Pod 的状态和事件。控制器创建的替代 Pod 拥有新的标识，替代副本的重启次数为零仍不能证明原来的节点压力已经消失。

kubelet 在能够释放空间时先尝试回收。镜像和应用日志可能位于不同的文件系统。参考[Kubernetes 日志轮转文档](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation)，同时查明应用是否把文件写入自己的卷。驱逐排序可能考虑用量相对于请求量的程度和 Pod Priority。inode 和 PID 没有 Pod 请求量，因此这些资源耗尽时按相对优先级判断。查阅事件来确认实际发生的情况，避免单凭 QoS 类别判断 Pod 一定不会被驱逐。

软阈值要求相关信号超出界限并持续达到配置的宽限期。硬阈值没有这段等待时间。核对节点实际配置，并记录超标的信号和相关文件系统。应根据实际增长来源、保留要求和容量数据选择处置措施。

## 对照 API 中保留的状态和主机证据

以下只读检查改编自[Kubernetes 集群排查指南](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/)。先记录可能被清理的 Pod 对象和事件。到获得授权的节点上，用实际路径检查空闲字节和 inode。运行 `crictl ps -a` 之前，按[官方 CRI 调试指南](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/)确认本地运行时端点。

```bash
kubectl describe node worker-east-2
kubectl -n reporting describe pod report-worker-7d9c
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

```bash
df -h /var/log /var/lib/kubelet
df -i /var/log /var/lib/kubelet
sudo crictl ps -a
```

对比两份 `df` 输出，查明日志和 kubelet 数据是否在同一挂载点。`crictl ps -a` 显示运行中或已退出的容器。存储用量仍需查阅相关文件系统。

## 选择下一项验证

```oca-lab
{
  "id": "cka-l-5-1b-pressure-evidence",
  "type": "branch",
  "title": "找出触发 DiskPressure 的资源",
  "prompt": "报表工作节点报告 DiskPressure。根据故障信号确认原因，并验证服务恢复。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start": "pressure",
  "nodes": {
    "pressure": {
      "prompt": "节点仍有可用字节，但报告 DiskPressure。接下来应该检查什么？",
      "choices": [
        {
          "label": "检查运行时和日志文件系统的空闲 inode",
          "next": "recovery",
          "verdict": "best",
          "outcome": "日志所在文件系统的 inode 不足。",
          "explain": "可用字节数和空闲 inode 都是磁盘压力的信号。查明受影响的挂载点和创建文件的工作负载或进程。"
        },
        {
          "label": "提高 Pod 的内存上限",
          "verdict": "avoid",
          "outcome": "节点仍然存在磁盘压力。",
          "explain": "调整内存上限无法恢复文件系统容量或增加空闲 inode。"
        }
      ]
    },
    "recovery": {
      "prompt": "负责人修复了该文件系统上的文件轮转。什么证据可以验证恢复？",
      "choices": [
        {
          "label": "复查 inode 压力、调度状态和替代 Pod 的就绪状态",
          "verdict": "best",
          "outcome": "资源压力已解除，服务可以正常访问。",
          "explain": "确认文件系统已有足够余量且压力条件消失，再验证 Service 后方的就绪副本能够处理请求。"
        },
        {
          "label": "清理命令结束后立刻关闭故障工单",
          "verdict": "avoid",
          "outcome": "节点和应用的恢复状态尚未确认。",
          "explain": "命令的完成状态无法反映节点条件或工作负载行为。"
        }
      ]
    }
  }
}
```

## 消除压力后恢复节点容量

需要主动迁移工作负载时，先阅读[安全排空节点的步骤](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/)，核对 PodDisruptionBudget、DaemonSet 和本地或临时卷的数据。PodDisruptionBudget 可以限制主动排空造成的中断，kubelet 因节点压力执行的驱逐独立于该预算。

修复文件轮转后，在有代表性的负载下复查空闲 inode、字节数和节点条件。获准解除 cordon 后，验证替代 Pod 能够调度并进入 Ready，再通过 Service 发出实际请求。改变日志轮转前确认转发和保留要求；删除作业产生的中间文件前确认路径、所有者和数据用途。对于另一项服务的内存重启，要单独验证相近负载下容器退出状态和配置上限，并确认修改后的请求量仍能满足节点的可分配容量。

:::exam-lens 区分节点压力和单个容器的上限
检查触发信号以及 Pod 或容器的实际终止证据。恢复资源后，分别验证节点条件、替代 Pod 的就绪状态和应用请求。
:::
