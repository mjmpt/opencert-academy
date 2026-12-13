---
id: cka-l-1.5
exam: cka
lang: zh-hans
title: "扩展接口：CNI、CSI 和 CRI"
summary: "理解 CNI 网络、CSI 存储和 CRI 容器运行时在集群架构中的职责。"
---

## 场景

新集群安装顺利，但 Pod 之间无法通信，卷挂载失败，节点还报告没有容器运行时。这涉及三个不同的扩展接口，管理员按接口逐一诊断：先查网络，再查存储，最后查运行时。CKA 课程在这里考查架构理解，不要求开发插件，因此关键是掌握职责和故障表现。

## 需要了解的内容

### CNI 为 Pod 提供网络

Container Network Interface 定义 kubelet 创建 Pod 时如何分配 IP 地址并建立网络连接。Calico、Cilium、Flannel 或云服务提供商插件等 CNI 插件会配置节点网络，使 Pod 间流量能够跨集群传输。未安装 CNI 时，节点会保持 NotReady，Pod 网络也无法工作。CNI 配置位于每个节点的 /etc/cni/net.d，由插件安装流程管理。CNI 故障可能表现为 Pod 卡在 ContainerCreating，事件中出现网络配置错误。应安装或修复插件，不要去修改应用工作负载。

节点 NotReady，且 ContainerCreating 事件出现网络错误时，先查 CNI，再查工作负载。

### CSI 通过驱动挂载存储

Container Storage Interface 统一了存储驱动接口，使 Kubernetes 能以相同方式使用云块存储、SAN 和 NAS。CSI driver 会在每个节点运行 node plugin Pod，并运行管理卷的 controller plugin。StorageClass 的参数会引用 driver provisioner，动态配置则调用该 driver 创建卷。若没有 CSI，PVC 会保持 Pending，事件会指出缺少的 provisioner。可在 kube-system 中检查 driver Pod 是否 Ready。课程要求识别 CSI 的职责和故障表现，不要求编写驱动。

Pending PVC 伴随 provisioner 错误时，应检查 CSI 或 StorageClass 参数。

### CRI 是 kubelet 与运行时之间的契约

Container Runtime Interface 让 kubelet 能以统一方式与 containerd、CRI-O 或其他运行时通信。kubelet 配置会指定 CRI socket，常见路径为 /run/containerd/containerd.sock。运行时故障可能表现为 Pod 启动失败、仅特定节点出现镜像拉取失败，或 kubelet 日志报告 socket 问题。crictl 可检查运行时自身看到的镜像、容器和 Pod。架构题会检查你能否判断故障属于 CRI runtime、CNI 网络、CSI 存储还是 kubelet 编排。

kubelet 与 Pod 状态不一致时，用 crictl 查看运行时实际状态。

### 接口让 Kubernetes 与供应商实现解耦

标准接口允许集群替换 CNI、CSI 和 CRI 实现，而不必修改 Kubernetes 核心。云托管集群通常会默认集成供应商插件。考试场景可能描述故障现象，让你判断负责的接口或组件，或询问检查工具。场景中的管理员依次检查节点就绪状态以判断 CNI、PVC 事件以判断 CSI，并用 crictl 检查 CRI。理解接口职责可以把模糊的集群故障快速缩小到具体组件。

先按接口定位：网络、存储、运行时，然后才检查工作负载设计。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查三个接口故障后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把三个接口故障视为收敛问题，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

按接口诊断三个模拟的扩展组件故障。

1. 在 NotReady 节点检查 condition 和 Pod 事件，寻找 CNI 故障表现。
2. 检查 Pending PVC 事件中的 CSI provisioner 错误。
3. 在容器无法启动的节点上使用 crictl images 和 crictl pods。
4. 将每项故障现象映射到 CNI、CSI 或 CRI 职责。
5. 确认 kubelet 的 CRI socket 配置与已安装运行时匹配。

```bash
kubectl get nodes
kubectl describe node node2 | grep -i -A3 Conditions
kubectl get pods -A | grep -i containercreating
kubectl describe pvc data-release | grep -i -A5 Events
sudo crictl images | head
sudo crictl pods
```

节点 condition 可区分网络就绪问题和运行时就绪问题。PVC 事件会指出存储配置器路径。crictl 直接读取运行时状态，绕过 kubelet 的报告层。三项检查合起来，可将故障归因于相应接口，而不是无差别重启工作负载。

| 接口 | 职责 | 故障表现 |
|---|---|---|
| CNI | Pod 网络和 IP 地址 | 节点 NotReady、网络配置事件 |
| CSI | 卷配置和挂载 | PVC Pending、provisioner 错误 |
| CRI | 通过 kubelet 管理容器生命周期 | 容器启动失败、crictl 状态不一致 |

## 常见错误

- **平台故障时重启工作负载。** CNI 和 CSI 故障不会因重启 Pod 修复。应修复对应接口。
- **为 Pending PVC 修改工作负载。** Provisioner 错误通常来自 StorageClass 或 driver Pod。先检查事件。
- **只相信 kubectl 的运行时状态。** crictl 能显示运行时实际状态。对比两种视图。
- **把 CNI 故障归咎于 kubelet。** Kubelet 会正确报告 condition。读取 condition 原因。
- **忽视答案中的接口归属。** 考试要求按组件定位。明确指出接口。

## 考试重点

- 说明 CNI、CSI 和 CRI 各自的职责。
- 根据事件和 condition 识别接口故障表现。
- 使用 crictl 检查运行时状态。
- 先按接口定位故障，再触碰工作负载。

## 小结

- 处理三个接口故障时，先读取当前集群状态，再做变更。
- **CNI 为 Pod 提供网络：** Container Network Interface 定义 kubelet 创建 Pod 时如何分配 IP 并建立连接。
- **CSI 通过驱动挂载存储：** Container Storage Interface 统一存储驱动接口，使 Kubernetes 能以一致方式使用云块存储、SAN 和 NAS。
- **CRI 是 kubelet 与运行时之间的契约：** Container Runtime Interface 让 kubelet 能以统一方式与 containerd、CRI-O 或其他运行时通信。
- **接口让 Kubernetes 与供应商实现解耦：** 标准接口允许集群替换 CNI、CSI 和 CRI 实现，而不必修改 Kubernetes 核心。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
