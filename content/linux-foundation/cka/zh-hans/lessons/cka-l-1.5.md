---
id: cka-l-1.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.5]
lang: zh-hans
title: "扩展接口: CNI、CSI 与 CRI"
summary: "理解 CNI 网络、CSI 存储和 CRI 容器运行时在集群架构中的职责。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 分诊工单: 新建集群同时出现三类平台故障
搭建完新实验集群后，三个团队同时报障。一个节点处于 `NotReady`，其上的 Pod 卡在 `ContainerCreating` 并报沙箱网络错误；一个数据库 StatefulSet 因 `PersistentVolumeClaim` 一直 `Pending` 而无法启动；第三台主机上的容器刚调度即失败，`kubectl` 显示运行时套接字错误。每个症状都指向不同的扩展接口: CNI、CSI 或 CRI。
:::

## Kubernetes 为何通过标准接口解耦

Kubernetes 没有把各厂商的网络、存储和容器引擎代码硬编码进核心二进制，而是定义了三个稳定的扩展契约: **容器网络接口(CNI)**、**容器存储接口(CSI)** 和 **容器运行时接口(CRI)**。

这种解耦使平台团队无需修改 `kube-apiserver` 或 `kubelet` 即可按需选型。裸金属集群可以组合 `containerd`(CRI)、Calico 或 Cilium(CNI)以及 Rook-Ceph(CSI)，云托管集群则使用厂商提供的 VPC CNI 和块存储 CSI 驱动。熟悉各接口职责后，可以在一分钟内将模糊的故障报告定位到具体组件。

| 接口 | 连接对象 | 常见实现 | 常见配置/检查路径 | 典型故障症状 |
|---|---|---|---|---|
| **CNI** | 容器运行时/kubelet 与 Pod 网络 | Calico、Cilium、Flannel | `/etc/cni/net.d/`、`kube-system` 的 CNI DaemonSet | 节点 `NotReady`(`NetworkReady=false`)，Pod 卡在 `ContainerCreating` |
| **CSI** | 存储控制器/kubelet 与存储后端 | AWS EBS CSI、Azure Disk CSI、Ceph CSI | `StorageClass.provisioner`、CSI 控制器与节点 Pod | PVC 停在 `Pending`，`FailedAttachVolume` 或 `FailedMount` 事件 |
| **CRI** | `kubelet` 与容器运行时引擎 | `containerd`、`CRI-O` | `/run/containerd/containerd.sock`、`crictl` | 节点 `NotReady`(运行时不可达)，Pod 报运行时错误失败 |

## CNI: Pod IP 分配与集群网络

**容器网络接口(CNI)** 规范了插件如何为新建 Pod 网络命名空间分配 IP 地址、配置路由或覆盖隧道，并在 Pod 终止时清理网络资源。

Kubernetes 要求扁平网络模型: 每个 Pod 获得唯一 IP，Pod 可在无 NAT 情况下与任意节点上的所有 Pod 通信，节点上的代理也可访问本机所有 Pod。在 CNI 插件安装并正常运行之前，kubelet 在 `/etc/cni/net.d/` 和 `/opt/cni/bin/` 下检测不到有效配置与插件二进制，因此节点会保持 `NotReady`。

CNI 故障通常表现为 Pod 卡在 `ContainerCreating`，事件提示 `FailedCreatePodSandBox` 或网络设置失败，CoreDNS Pod 也无法启动。重启应用 Deployment 无法解决该问题，因为故障发生在工作负载层之下。应检查 `kube-system` 中的 CNI DaemonSet Pod 与日志，并确认配置的 Pod CIDR 与集群 `--pod-network-cidr` 一致。

## CSI: 动态卷制备与节点挂载

**容器存储接口(CSI)** 标准化了 Kubernetes 在云块存储、SAN 与分布式文件系统上创建、删除、快照、挂载和卸载持久化存储的方式。

多数现代 CSI 驱动由两部分组成: **controller plugin**(通常为 Deployment，监听 `PersistentVolumeClaim` 并通过存储 API 创建或挂载卷)和 **node plugin**(DaemonSet，在每个工作节点上通过 kubelet 注册套接字执行格式化和挂载)。`StorageClass` 通过 `provisioner:` 字段将用户请求关联到具体驱动。

当 PVC 长期停在 `Pending` 时，先执行 `kubectl describe pvc <name>`。提示找不到 provisioner 或等待创建卷的错误指向 CSI controller plugin 或 `StorageClass` 参数(注意 `WaitForFirstConsumer` 在 Pod 调度前会刻意保持 `Pending`)。绑定之后出现的 `FailedAttachVolume` 或 `FailedMount` 错误则指向 CSI node plugin、主机文件系统工具或云盘挂载上限。

## CRI: kubelet 与运行时之间的契约

**容器运行时接口(CRI)** 是 `kubelet` 指示容器运行时拉取镜像、创建 Pod 沙箱、启动容器、收集状态及执行探针的 gRPC 契约。

常见 CRI 运行时包括 `containerd`(典型套接字 `/run/containerd/containerd.sock`)和 `CRI-O`(典型套接字 `/var/run/crio/crio.sock`)。若运行时守护进程停止、磁盘耗尽、cgroup 驱动或套接字路径不匹配，`kubelet` 就无法在该节点创建或查询容器。

诊断节点本地容器问题时，使用兼容 CRI 的命令行工具 `crictl` 直接查看运行时真实状态:

```bash
sudo crictl info | head -25
sudo crictl pods
sudo crictl ps -a
sudo crictl images
```

`crictl` 直接与 `/etc/crictl.yaml`(或 `--runtime-endpoint`)配置的套接字通信。当 `kubectl` 显示陈旧的 Pod 状态或报错不够明确时，将 `crictl ps -a` 和 `crictl logs <container-id>` 与 `kubelet` 日志对比，即可看清运行时本身是否健康。

:::warning 不要混淆运行时故障与工作负载缺陷
当单个工作节点上的所有 Pod 都无法启动而相邻节点运行正常时，先检查该节点的 CRI 服务状态(`systemctl status containerd`)、磁盘压力和 CNI 代理，再考虑修改 Deployment 清单。
:::

## 将症状快速定位到对应接口

借助下面的决策树，在改动任何工作负载 YAML 之前，将工单中的三个症状准确分流到负责的扩展接口。

```oca-lab
{
  "id": "cka-l-1-5-interface-triage",
  "type": "branch",
  "title": "将集群症状定位到 CNI、CSI 或 CRI",
  "prompt": "选择能够隔离故障扩展接口的诊断操作。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "symptom1",
  "nodes": {
    "symptom1": {
      "prompt": "新加入节点保持 NotReady，其上的 Pod 卡在 ContainerCreating，事件出现 FailedCreatePodSandBox 并提示 network plugin not ready。哪个接口负责该故障？",
      "choices": [
        {
          "label": "CNI: 检查 /etc/cni/net.d/ 与 kube-system 中的 CNI DaemonSet",
          "next": "symptom2",
          "verdict": "best",
          "outcome": "已准确隔离到 CNI",
          "explain": "Pod IP 分配与沙箱网络由 CNI 插件负责，而非工作负载或存储。"
        },
        {
          "label": "CSI: 检查 StorageClass 参数与 CSI node plugin 日志",
          "verdict": "avoid",
          "outcome": "接口层不匹配",
          "explain": "CSI 负责 PersistentVolume 与挂载，不负责 Pod 沙箱网络或 NetworkReady 状态。"
        }
      ]
    },
    "symptom2": {
      "prompt": "某 StatefulSet Pod 处于 Pending，其 PersistentVolumeClaim 提示 no persistent volumes available 且 provisioner csi.example.org not found。应检查哪个组件？",
      "choices": [
        {
          "label": "CSI: 核对 StorageClass 的 provisioner 名称与 CSI controller Pod",
          "next": "symptom3",
          "verdict": "best",
          "outcome": "已准确隔离到 CSI",
          "explain": "提示找不到 provisioner 的动态制备错误指向 CSI 驱动或 StorageClass。"
        },
        {
          "label": "CRI: 重启 containerd 并在工作节点查看 crictl images",
          "verdict": "avoid",
          "outcome": "接口层不匹配",
          "explain": "该 Pod 尚未完成存储绑定，甚至还未进入工作节点容器创建阶段。"
        }
      ]
    },
    "symptom3": {
      "prompt": "仅 worker-2 的 kubelet 日志出现连接 /run/containerd/containerd.sock 的 RPC 错误。最快的直接诊断步骤是什么？",
      "choices": [
        {
          "label": "CRI: 检查 containerd 服务状态并用 crictl 测试套接字",
          "verdict": "best",
          "outcome": "已准确隔离到 CRI",
          "explain": "kubelet 通过 CRI gRPC 套接字与 containerd 通信，核查守护进程与 crictl 能立即判断运行时健康状态。"
        },
        {
          "label": "CNI: 删除并重新应用 Calico DaemonSet 清单",
          "verdict": "avoid",
          "outcome": "对网络造成不必要干扰",
          "explain": "containerd 套接字无响应是该主机的 CRI 运行时故障，并非 CNI 故障。"
        }
      ]
    }
  }
}
```

:::predict 你在工作节点运行 `sudo crictl ps`，报错无法连接运行时端点；但因心跳暂时未过期，`kubectl get nodes` 仍显示 `Ready`。下一步应检查什么？
检查活跃的运行时守护进程(例如 `systemctl status containerd`)，核对 `kubelet` 使用的套接字路径，并查看 `/etc/crictl.yaml` 确保 `crictl` 指向同一个 CRI 套接字路径。
:::

## 三个接口在 Pod 启动过程中的协作顺序

跟踪一个有状态 Pod 从创建到 `Running` 的全过程，可以直观理解三者的衔接。首先，`kube-scheduler` 将 Pod 调度到工作节点；其次，`kubelet` 协调 **CSI** 完成卷挂载和主机目录准备；第三，`kubelet` 调用 **CRI** 运行时(`containerd` 或 `CRI-O`)创建 Pod 沙箱；第四，运行时调用 `/etc/cni/net.d/` 中配置的 **CNI** 插件分配 Pod IP 并连接虚拟网卡；最后，`kubelet` 通过 CRI 运行时拉取镜像、启动容器并执行探针。

理解这一顺序后，事件时间线一目了然:

- 伴随卷事件停在 `Pending` 的 Pod 尚未通过 **CSI** 阶段。
- 伴随 `FailedCreatePodSandBox` 网络报错停在 `ContainerCreating` 的 Pod 卡在 **CNI** 阶段。
- 因守护进程 RPC 错误、镜像拉取失败或创建容器报错而处于 `ContainerCreating`/`CrashLoopBackOff` 的 Pod 卡在 **CRI** 或镜像仓库阶段。

先用 `kubectl describe pod` 确定停滞阶段，再切换到对应工具(`kubectl logs` 查看 CNI DaemonSet、`kubectl describe pvc` 与 CSI 日志，或 `crictl` 与 `systemctl status containerd`)，即可在不影响健康工作负载的前提下定位根因。

:::exam-lens 记住接口名称及对应的排查工具
CKA 考试不要求编写 CNI、CSI 或 CRI 插件代码，而是要求能根据症状准确判断所属接口: 网络查 CNI DaemonSet 与 `/etc/cni/net.d/`，存储查 `StorageClass` 与 PVC 事件，运行时查 `crictl` 与运行时服务日志。
:::
