---
id: cka-l-3.1
exam: cka
lang: zh-hans
title: "Pod 之间的连接与集群网络模型"
summary: "说明扁平 Pod 网络、Pod IP、命名空间，以及 Service 如何将 Pod 暴露给直接寻址之外的客户端。"
---

## 场景

开发人员从另一节点通过 Pod IP 访问应用，Pod 重启并获得新 IP 后，流量便中断。团队开始理解集群网络模型：每个 Pod 都有可路由的 IP，IP 是临时身份，而 Service 提供稳定 endpoint。理解 Pod 连通性是后续 Service、Ingress 和网络策略内容的基础。

## 需要了解的内容

### 网络模型为每个 Pod 分配集群 IP

Kubernetes 网络要求每个 Pod 都拥有自己的 IP。同一 Pod 中的容器之间通信不经过 NAT，同一节点上的代理也可不经 NAT 与本机 Pod 通信。CNI 插件通过配置节点网络或覆盖网络实现这种扁平模型。跨节点的 Pod 可直接通过 IP 通信，无需端口映射代理。这种设计很简单：应用通过 DNS 和 Service 发现对端，而不是使用主机上的容器端口。Kubernetes 有意不采用 Docker 式的主机端口发布方式。

网络是扁平的，每个 Pod 都有 IP。容器端口不会被转换为主机端口。

### Pod IP 会变化，Service 保持稳定

Pod 每次重新创建时，IP 都可能改变。Service 会分配稳定的 ClusterIP 和 DNS 名称，并由 endpoint 跟踪 Ready Pod。集群内部直接访问 Pod IP 对诊断有帮助，可用于证明连通层正常，但 production 流量应使用 Service。场景中的管理员先用 curl 访问 Pod IP 证明 CNI 正常，再修复真正的故障：Service selector。考试会区分 Pod IP 可达性检查和 Service discovery 检查，因为两者定位不同层：CNI、endpoint 或 DNS。

Pod IP 用来证明网络路径。生产流量通过 Service 传输。

### Pod 网络命名空间是容器共享边界

每个 Pod 都有自己的 network namespace，拥有回环接口和网络接口，Pod 内的容器共享它们。一个 Pod 中的容器通过 localhost 通信。使用 host network 的 Pod 会有意绕过该模型，常见于节点代理或性能要求较高的场景。Network namespace 也意味着端口冲突发生在 Pod 内，而不是节点级别，因此不同 Pod 可以安全地监听相同端口。理解命名空间边界有助于排查 localhost 行为异常，以及 hostNetwork 例外带来的风险。

Localhost 通常指 Pod 自身，不是节点，除非配置了 hostNetwork。

### 连通性排错应逐层进行

Pod 到 Pod 的 IP 通信失败，应检查 CNI、路由或 NetworkPolicy。Service 名称访问失败，应检查 DNS、selector 或 endpoint。外部访问故障还涉及 Ingress 和 Gateway 层。管理员会按层级从 debug Pod 逐项测试，不要猜测整个技术栈的原因。可用 kubectl exec curl 或 wget 探测、用 nslookup 检查 DNS、用节点路由检查路由表。这种分层模型也是第五领域的故障排除方法，在此作为架构知识练习。

先检查 IP，再检查 endpoint，然后 DNS，最后再查边缘入口层。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。移除硬编码 Pod IP 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把硬编码 Pod IP 的问题视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

验证扁平 Pod 网络，并定位其上的 Service 层。

1. 检查不同节点上的 Pod IP，并直接从 Pod 访问另一 Pod。
2. 重启一个 Pod，观察其 IP 变化而 Service IP 保持不变。
3. 进入 Pod，验证容器之间通过 localhost 通信。
4. 解析 Service DNS 名称，并对照其 endpoint 和 Pod IP。
5. 将模拟故障映射到对应网络层。

```bash
kubectl get pods -o wide
kubectl exec deploy/client -- curl -s http://10.244.1.15:8080/health
kubectl get svc,endpoints
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
```

Pod 列表显示节点位置和 IP，可查看扁平网络中的分布。直接 curl Pod IP 可验证 CNI 路由，不经过 Service。Service 和 endpoint 列表展示位于临时 IP 之上的稳定抽象。最后从客户端 Pod 查询 DNS，完成分层连通性验证。

| 层 | 稳定身份 | 故障表现 |
|---|---|---|
| Pod IP | 无，属于临时地址 | Pod 重新创建后失效 |
| CNI 路由 | 节点网络配置 | 跨节点访问 IP 超时 |
| Service ClusterIP | 稳定虚拟 IP | Selector 或 endpoint 故障 |
| DNS 名称 | 稳定服务发现名称 | NXDOMAIN 或解析结果错误 |

## 常见错误

- **在客户端中硬编码 Pod IP。** 重启后引用会失效。使用 Service DNS 名称。
- **期待主机端口发布。** Pod 有自己的网络命名空间，节点不会替容器映射端口。使用 Service。
- **IP 通信失败却怪 DNS。** 故障层不同。先测试 Pod IP 可达性。
- **忽视 hostNetwork 例外。** 节点共享命名空间会造成端口冲突。谨慎使用。
- **不做分层测试。** 猜测整条网络路径会浪费排障时间。逐层检查。

## 考试重点

- 说明扁平 Pod 网络模型。
- 区分 Pod IP 和 Service 身份。
- 理解 Pod network namespace 和 localhost 的作用范围。
- 逐层排查连通性故障。

## 小结

- 移除硬编码 Pod IP 前，先读取当前集群状态，再做变更。
- **网络模型为每个 Pod 分配集群 IP：** Kubernetes 网络要求每个 Pod 有自己的 IP；同一 Pod 内容器和同一节点上的代理与 Pod 通信都不经过 NAT。
- **Pod IP 会变化，Service 保持稳定：** Pod 重新创建时 IP 会改变。
- **Pod 网络命名空间是容器共享边界：** 每个 Pod 有自己的回环和网络接口，Pod 内容器共享它们。
- **连通性排错应逐层进行：** Pod IP 失败检查 CNI、路由或 NetworkPolicy，Service 名称失败检查 DNS、selector 或 endpoint。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
