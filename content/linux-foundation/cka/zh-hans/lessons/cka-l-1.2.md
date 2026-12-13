---
id: cka-l-1.2
exam: cka
lang: zh-hans
title: "安装 kubeadm 集群：先建立控制平面"
summary: "准备节点，并使用 kubeadm 创建 Kubernetes 集群，包括容器运行时和 kubelet 前置条件。"
---

## 场景

小型平台团队需要从新的 Ubuntu 实验节点搭建集群。管理员检查 Kubernetes 软件包仓库和 runtime 前置条件，为 kubelet 关闭 swap 并加载内核模块，然后运行 kubeadm init 启动 control plane。初次启动失败通常是因为跳过了前置条件，例如 swap 仍启用、runtime socket 错误，或防火墙规则与所选 CNI 冲突。

## 需要了解的内容

### kubeadm init 之前先准备节点

每个节点都需要 kubelet 能识别的 container runtime，以及兼容版本的 kubeadm 和 kubelet 软件包。标准 kubeadm 设置中 kubelet 默认拒绝 swap，因此应关闭 swap；若确实要使用 swap，则显式配置 kubelet 容忍 swap。还要准备 CNI 所需的网络内核模块和 sysctl 转发设置。主机名必须唯一且可解析。时间同步也很重要，因为证书有有效时间范围。这些前置条件不是形式工作。kubeadm preflight 会在执行时准确报告故障。应先修复检查发现的问题，再运行 init，不要强行跳过，否则集群稍后可能出现难以解释的故障。

如实处理 preflight 结果。不要强行越过 swap 或运行时错误，把问题留给以后。

### kubeadm init 引导控制平面

kubeadm init 会拉取控制平面镜像、生成证书、写入集群管理用 kubeconfig，并为 API server、scheduler、controller manager 和 etcd 安装 static pod 清单。命令输出会提供 kubeadm join 命令，其中含有 token 和节点发现信息。~/.kube/config 中的管理员 kubeconfig 拥有集群管理权限，因此必须妥善保护。之后要安装 Calico、Cilium 或 Flannel 等 CNI。在 Pod 网络就绪前，节点保持 NotReady 是正常现象。安装 CNI 后运行 kubectl get nodes，看到控制平面进入 Ready 才是第一项真正的成功信号。

未安装 CNI 时 NotReady 是预期状态。CNI 安装后节点 Ready，说明引导链条已生效。

### 使用 token 和 join 命令安全地加入工作节点

init 输出的 token 默认会在一段时间后过期。需要稍后加入节点时，应使用 kubeadm token create 创建新 token。join 命令包含 API server endpoint、token 和用于固定集群身份的 CA 证书哈希。工作节点以 sudo 运行 join 命令，并安装相同的软件包版本。加入成功后，节点会出现，但在 CNI 就绪前可能仍处于等待状态。若 join 输入错误，可运行 kubeadm reset 清理本地状态。考试集群通常已经安装完成，但仍要理解命令形式和 token 处理方式，包括工作节点使用 join，而不是 init。

Token 按设计会过期。需要加入节点时创建新的 join 命令，不要长期保留旧 token。

### 配置文件以声明方式描述集群意图

kubeadm 配置文件便于团队对集群形态进行版本控制，例如 API server endpoint、Pod 和 Service CIDR、feature gate 和镜像仓库。使用 kubeadm init --config 可以按配置重复部署，比依赖临时默认值更适合可重复构建。在初始化时选择的网络 CIDR 会限制后续扩展，因此应提前规划 Pod 和 Service 地址范围。场景中的团队把配置文件纳入 Git，以便重建集群。声明式配置也有助于排错，因为可以把运行配置与创建集群时使用的文件进行比较。

将配置文件纳入版本控制。可重复的初始化优于凭记忆执行命令。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。引导三节点裸机集群后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把裸机三节点引导视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会变成可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

端到端使用 kubeadm 引导单控制平面集群。

1. 准备所有节点：运行时、软件包、关闭 swap、内核设置和主机名解析。
2. 在控制平面节点上运行 kubeadm init，并指定 Pod CIDR。
3. 安装管理员 kubeconfig，并限制文件权限。
4. 部署 CNI 插件，等待控制平面节点显示 Ready。
5. 创建新的 join token 并加入工作节点，确认节点状态为 Ready。

```bash
# Use a fresh lab node with the reviewed calico.yaml manifest and a matching POD_CIDR.
sudo swapoff -a
sudoedit /etc/fstab  # remove or comment only the active swap entry
sudo apt-get update
sudo apt-get install -y kubelet kubeadm kubectl  # after configuring the versioned Kubernetes repository
POD_CIDR="${POD_CIDR:?Set POD_CIDR from selected CNI documentation}"
sudo kubeadm init --pod-network-cidr="$POD_CIDR"
mkdir -p ~/.kube && sudo cp /etc/kubernetes/admin.conf ~/.kube/config && sudo chown $(id -u):$(id -g) ~/.kube/config
kubectl apply -f calico.yaml
kubectl get nodes
```

先完成准备工作，排除 kubelet 常见阻碍，再运行 init。初始化时就指定 Pod 网络范围，因为之后改动会很麻烦。要立即保护 admin.conf，因为文件本身就包含集群管理权限。安装 CNI 后，节点会从预期的 NotReady 转为 Ready，这证明从软件包到网络的引导流程已完成。

| 步骤 | 命令形式 | 验证依据 |
|---|---|---|
| 准备节点 | swapoff、模块、sysctl、软件包 | kubeadm preflight 无错误 |
| 初始化控制平面 | kubeadm init --pod-network-cidr | 已写入 admin.conf，并输出 join 命令 |
| 安装 CNI | kubectl apply -f cni.yaml | Node 显示 Ready |
| 加入工作节点 | sudo kubeadm join ... | get nodes 中工作节点显示 Ready |

## 常见错误

- **忽略 swap 的默认行为。** kubelet 默认拒绝启用 swap。此实验应关闭 swap，或显式配置 swap 容忍。
- **丢失 join token。** token 过期后无法加入节点。使用 kubeadm token create 创建新 token。
- **暴露 admin.conf。** 该文件相当于集群 root 凭证。立即限制文件权限。
- **期待 CNI 安装前节点就 Ready。** 没有 Pod 网络时节点会保持 NotReady。接下来安装 CNI。
- **随意处理版本偏差。** 保持 kubeadm、kubelet 和 kubectl 版本匹配，避免隐蔽故障。

## 考试重点

- 使用运行时、swap 和内核前置条件准备 kubeadm 节点。
- 初始化控制平面并保护管理员 kubeconfig。
- 安装 CNI 网络，使节点达到 Ready 状态。
- 使用新 token 和证书固定信息加入工作节点。

## 小结

- 准备裸机三节点集群时，先读取当前状态，再做变更。
- **kubeadm init 之前先准备节点：** 每个节点需要 kubelet 可识别的容器运行时、版本匹配的 kubeadm、kubelet 和 kubectl、已关闭的 swap，以及 CNI 所需的网络模块和 sysctl 转发设置。
- **kubeadm init 引导控制平面：** 它会拉取控制平面镜像、生成证书、写入集群管理 kubeconfig，并安装 API server、scheduler、controller manager 和 etcd 的 static pod 清单。
- **使用 token 和 join 命令安全地加入工作节点：** init 输出的 token 默认会过期，之后加入节点时应使用 kubeadm token create 重新生成。
- **配置文件以声明方式描述集群意图：** kubeadm 配置文件可版本控制 API server endpoint、Pod 和 Service CIDR、feature gate 及镜像仓库。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
