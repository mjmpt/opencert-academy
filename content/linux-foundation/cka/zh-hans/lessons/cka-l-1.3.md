---
id: cka-l-1.3
exam: cka
lang: zh-hans
title: "集群生命周期与高可用控制平面"
summary: "管理集群生命周期和版本升级，并实现高可用控制平面拓扑。"
---

## 场景

集群不断增长，单个控制平面已成为风险：一个 API server 主机故障就会中断所有工作负载的控制决策。平台团队迁移到由三个控制平面节点组成的 stacked 高可用拓扑，按顺序逐个次版本升级，并演练节点升级流程。高可用拓扑选择和升级顺序是 CKA 课程明确要求掌握的内容。

## 需要了解的内容

### Stacked HA 使用三个控制平面节点

在 stacked 拓扑中，每个控制平面节点都运行自己的 etcd 成员，同时运行 API server、scheduler 和 controller manager。三个节点可以容忍一个节点故障，同时维持 quorum。客户端通过负载均衡 endpoint 访问 API server，也可以在 kubeconfig 中列出多个 endpoint。初始化并加入其他控制平面节点时，需要在节点间共享证书和密钥。此拓扑以硬件成本换取故障容忍能力。考试要点包括拓扑名称、quorum 计算，以及为什么两个控制平面节点比一个更脆弱：两个节点中失去一个就会失去 quorum。

奇数个节点能容忍向下取整后的故障数。双节点控制平面无法容忍任意一个节点故障。

### 每次只升级一个次版本

Kubernetes 支持每一步升级一个次版本。kubeadm upgrade plan 会显示从当前版本可用的升级路径。先用 kubeadm upgrade apply 升级控制平面，然后在所有节点升级 kubelet 和 kubectl。工作节点还要运行 kubeadm upgrade node，应用 kubelet 配置变更。版本偏差策略限制 kubelet 落后 API server 的版本范围。CNI 和 CSI 组件也各自有升级兼容性要求。场景中的团队把 1.31 升至 1.32，先演练这一个步骤，而不是跨版本跳跃。跳过中间次版本的路径不受支持，可能导致版本间 API 不兼容。

每次升一个次版本，先控制平面，后工作节点。跨版本跳跃是不受支持的路径，不是捷径。

### 生命周期还包括附加组件和组件维护

集群生命周期不只有 Kubernetes 版本，还包括 CNI 升级、CSI driver 更新、kube-proxy 变更，以及长期运行集群的证书轮换。工作节点升级期间，kubeadm upgrade node 会刷新 kubelet 配置。现代集群会通过 kubectl 查询和 etcd 健康 endpoint 等方式监视组件状态。课程近期加入了明确的生命周期管理要求，说明考试会检查升级顺序和 HA 拓扑选择，而不仅是安装。因此，平台运行手册应为整个软件栈制定版本方案，不能只管理 kubeadm 二进制文件。

生命周期包括版本、附加组件和证书。运行手册需要管理整个软件栈。

### 故障域决定 HA 的实际价值

三个控制平面节点即使满足 quorum，如果都在同一个机架，也可能同时受一次基础设施故障影响。真正的 HA 会把节点分布到不同故障域，避免单一基础设施故障摧毁 quorum。负载均衡器的健康检查必须针对 API server readiness，否则客户端会不断访问已失效的 endpoint。一般的 etcd 运维会考虑备份，但 CKA 课程已不再把 etcd 备份流程列为考试目标。考生应遵循当前课程要求，而不是反复练习已移除的内容。设计拓扑时，应先明确故障域，再计算节点数量。

没有故障域分散的 quorum 只是纸面计算。应把节点分布到不同故障域。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。扩展单控制平面时，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把控制平面扩展视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

把单控制平面迁移到 stacked HA，并安全升级一个次版本。

1. 规划三个跨故障域的控制平面节点，并放在负载均衡 endpoint 后。
2. 使用证书密钥加入控制平面节点，并验证 etcd 成员健康状态。
3. 运行 kubeadm upgrade plan，按一个次版本升级控制平面。
4. 升级工作节点上的 kubelet 和 kubectl，并确认版本偏差符合要求。
5. 断开一个控制平面节点的连接，再通过另一个 endpoint 查询，以证明 API 可用。

```bash
kubectl get nodes -o wide
kubeadm upgrade plan
sudo kubeadm upgrade apply v1.32.0
kubectl get nodes
kubeadm upgrade node
kubectl version
curl -sk https://lb.example.com:6443/healthz
```

先决定拓扑，再执行升级：三个 stacked 节点跨故障域部署，并放在健康的负载均衡器后。升级计划会先显示受支持路径。控制平面先升级，并遵守版本偏差规则；随后升级工作节点，使用 kubeadm upgrade node 刷新 kubelet 配置。经负载均衡器执行 healthz 探测能证明客户端访问路径正常，而不只是节点列表存在。

| 拓扑 | 故障容忍度 | 成本特点 |
|---|---|---|
| 单控制平面 | 无法容忍 API 故障 | 成本最低，较脆弱 |
| 三节点 stacked HA | 可容忍一个控制平面节点故障 | 三台主机和负载均衡器 |
| 外部 etcd HA | 通过独立 etcd 集群容忍节点故障 | 组件更多，管理更复杂 |

## 常见错误

- **跨次版本跳跃。** 不受支持的升级路径可能导致 API 问题。每次升一个次版本。
- **部署双节点控制平面。** 任一节点故障都会使 quorum 丢失。使用奇数节点，或不做 HA。
- **先升级工作节点。** 版本偏差可能造成不兼容。先升级控制平面。
- **把 HA 节点放在同一机架。** 共享故障会抵消 quorum 的作用。分散到不同故障域。
- **负载均衡器没有健康检查。** 客户端会访问失效 API server。正确探测 readiness。

## 考试重点

- 根据 quorum 和故障域选择 HA 拓扑。
- 按正确顺序逐个次版本升级集群。
- 随版本一起管理附加组件和证书生命周期。
- 通过负载均衡 endpoint 验证 API 可用性。

## 小结

- 扩展单控制平面之前，先读取当前集群状态，再做变更。
- **Stacked HA 使用三个控制平面节点：** 每个节点都运行自己的 etcd 成员，以及 API server、scheduler 和 controller manager。
- **每次只升级一个次版本：** Kubernetes 支持逐步升级，每一步跨一个次版本。
- **生命周期还包括附加组件和组件维护：** 除版本外，还要管理 CNI、CSI driver、kube-proxy 和证书轮换。
- **故障域决定 HA 的实际价值：** 三个节点若都在同一机架，仍会受到共同故障影响。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
