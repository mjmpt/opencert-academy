---
id: cka-l-3.3b
exam: cka
lang: zh-hans
title: "Endpoints、Headless Service 与 Service DNS 发现"
summary: "理解 endpoints 对象、headless Service 发现、EndpointSlice 和 Service DNS 命名。"
---

## 场景

StatefulSet 客户端无法发现现有 Pod 来连接 leader；另一个被 Service 暴露的 deployment 尽管列表中 Pod 显示 Ready，连接却被拒绝。Endpoint 机制可解释这两类问题：Headless Service 会为每个 Pod 发布 DNS 记录，EndpointSlice 则为每个 Service 跟踪就绪地址。深入理解 Service discovery 能减少猜测并指导诊断。

## 需要了解的内容

### Endpoints 跟踪就绪 Pod 地址

Endpoints controller 会把匹配 Service selector 且已就绪的 Pod IP 和端口写入 Endpoints，在现代集群中通常写入 EndpointSlice，并依据 readiness 控制成员。kube-proxy 根据这些 slice 配置转发。无论 Service YAML 内容如何，endpoint 为空就意味着没有流量路径。Readiness、正在终止的状态和端口名称都会影响 slice 内容。场景中的连接拒绝源于 readiness probe 失败导致 endpoint 清空，而不是 selector 错误。Service 事件中应先检查 DNS 解析，然后列出 endpoint。

Endpoint 为空，就没有流量路径。Readiness 会影响 endpoint，不是 Deployment 本身。

### Headless Service 为每个 Pod 发布 DNS

将 clusterIP 设为 None 的 Service 称为 Headless Service：没有虚拟 IP，DNS 会解析出所有 endpoint 的 A 记录。StatefulSet 常与 Headless Service 配合，为 Pod 提供稳定主机名，例如 podname.service.namespace.svc.cluster.local，用于对等发现。客户端查询 DNS 后会获得所有 Pod 地址，由客户端自行选择。场景中的数据库节点通过 headless DNS 记录发现 leader，再由应用执行选举逻辑。Headless discovery 适用于有状态协调和由客户端自行负责负载均衡的情况。

Headless Service 的 DNS 会直接返回 Pod 列表。有状态节点依赖此行为。

### Service DNS 名称是一项接口约定

完整名称为 service.namespace.svc.cluster.local。同一命名空间中的客户端可以使用搜索域和短名称。SRV 记录可公开命名端口。Endpoint 变化时，DNS TTL 和客户端缓存可能短暂返回旧地址，通常只持续数秒。CoreDNS 通过集群状态 watcher 提供这些记录。短名称中的命名空间错误时，可能解析失败，而 FQDN 正常，这是常见诊断区别。事件处理中管理员先测试 FQDN，排除搜索域造成的猜测。

先测试完整域名。这样可以避免搜索域带来的意外。

### EndpointSlice 为大型工作负载扩展发现能力

EndpointSlice 会把一个 Service 的 endpoint 地址分片到多个对象中，避免大型集群的单个 Endpoints 对象过大并给 etcd 造成压力。Slice 中的拓扑信息可提供面向拓扑的路由提示。kube-proxy 会直接消费 EndpointSlice。考试要求知道它是 endpoints 的实现方式之一，并会用 kubectl get endpointslices 查看对象。场景中，节点排空期间管理员检查 slice，确认分布在不同可用区的就绪地址。集群规模增长后，需要检查这些发现机制内部对象。

大型集群使用 Slice 替代单一大型 Endpoints 对象。排障时也应检查它们。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查无法发现数据库对等节点的问题后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把无法发现数据库对等节点的问题视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

排查 Headless 有状态服务和故障 ClusterIP Service 的发现问题。

1. 列出 API Service 的 EndpointSlice，并与就绪 Pod 对照。
2. 使 readiness 失败，观察 slice 是否被清空。
3. 为数据库对等节点创建 Headless Service 并查询 DNS。
4. 解析 StatefulSet 成员的 Pod 主机名。
5. 恢复 readiness，确认 slice 重新填入地址。

```bash
kubectl get endpointslices -n production
kubectl get endpoints api -n production
kubectl exec deploy/api -n production -- nslookup db-headless.database.svc.cluster.local
kubectl exec deploy/api -n production -- nslookup db-0.db-headless.database.svc.cluster.local
```

Slice 列表显示 Service 后面的就绪地址，这些数据由 kube-proxy 用于配置转发。Headless DNS 返回所有 Pod IP，而非虚拟 IP。查询逐个 Pod 的主机名，可验证 StatefulSet 稳定命名。对比故障和修复状态，可以理解真正承载转发信息的是发现对象，而不只是 Service 对象。

| 对象 | 数据来源 | 诊断用途 |
|---|---|---|
| Service | 声明的端口和 selector | 预期配置 |
| EndpointSlice | 就绪 Pod 地址 | 实际流量目标 |
| Headless DNS | 每个 Pod 的 A 记录 | Stateful 对等发现 |
| Pod readiness | Probe 结果 | Slice 变化原因 |

## 常见错误

- **将 Service YAML 当作实际路由状态。** Slice 才会配置目标。列出 EndpointSlice。
- **猜测短名称 DNS 结果。** 命名空间会影响搜索结果。测试 FQDN。
- **客户端意外收到 Headless DNS 多个 IP。** DNS 会返回地址列表。由客户端选择目标。
- **Endpoint 为空却责怪 DNS。** Readiness 可能先清空了 slice。检查 probe。
- **忽视正在终止的 endpoint。** Drain 时 Pod 可能短暂保留。预期会有过渡状态。

## 考试重点

- 检查 Service 背后的 EndpointSlice。
- 使用 Headless Service 进行逐 Pod DNS 发现。
- 正确使用 Service DNS 命名规则。
- 沿 readiness 到 slice 的路径排查发现故障。

## 小结

- 修复无法发现数据库对等节点的问题前，先读取当前集群状态，再做变更。
- **Endpoints 跟踪就绪 Pod 地址：** Endpoints controller 会将匹配 Service selector 并通过 readiness 检查的 Pod IP 和端口写入 Endpoints 或 EndpointSlice。
- **Headless Service 为每个 Pod 发布 DNS：** 将 clusterIP 设为 None 后，Service 不再提供虚拟 IP，DNS 会解析为 endpoint A 记录。
- **Service DNS 名称是一项接口约定：** 完整名称遵循 service.namespace.svc.cluster.local 格式。
- **EndpointSlice 为大型工作负载扩展发现能力：** 它将一个 Service 的 endpoint 地址分布到多个对象中，避免单对象过大。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
