---
id: cka-l-5.5
exam: cka
lang: zh-hans
title: "排查 Service 与网络路径"
summary: "按步骤从 DNS、endpoints、selector、端口和 kube-proxy 层排查 Service 故障。"
---

## 场景

客户端连接看似健康的 API Service 时却失败。Pod 为 Ready，DNS 也能解析，但流量无法到达。管理员按层排查：DNS 响应、EndpointSlice、selector 标签、端口映射，最后检查节点上的 kube-proxy 状态。Service 排查方法是综合网络能力的关键，能串联此前各课内容。

## 需要了解的内容

### 按照流量经过的层级确定排查顺序

先测试 DNS 解析，再检查 EndpointSlice，然后测试 Pod IP 直连、客户端 Pod 访问 Service IP，最后检查外部路径。每个通过的层级都能排除部分疑点。场景中 DNS 能解析，endpoints 也存在，Pod IP 可访问，但 ClusterIP 失败，因此问题定位到 kube-proxy 规则配置或 Service 端口映射。分层下探可将 Service 故障逐步缩小为二选一判断。考试模拟会在每个层级设置故障，考查是否按顺序排除。

依次检查 DNS、endpoints、Pod IP、ClusterIP 和边缘路径。逐层排除。

### Selector 和 Slice 引发大多数隐性故障

Service selector 与 Pod template 标签不匹配时，即使 Deployment 正常运行，也会产生空的 EndpointSlice。Readiness 失败也会暂时清空 slice，表现相同。Port name 不匹配也会导致 targetPort 无法解析。管理员应先比对 selector 标签、Pod 标签和 slice 内容，再检查网络插件。对于对象看似健康却无法工作的隐性故障，除非证据另有所指，否则首先检查 selector。这是训练场景中最常见的 Service 中断模式。

Pod 已就绪但 slice 为空，通常是 selector 或端口名称不匹配。

### Kube-proxy 配置转发状态

kube-proxy 会监视 Service 和 slice，并根据集群配置使用 iptables、IPVS 或 nftables 模式设置节点网络规则。若某节点上的代理状态过期，ClusterIP 路径就可能只在该节点失效，而其他节点正常。Service 故障限定在单个节点时，应检查该节点的代理或 CNI。修正 API 状态后，重启 kube-proxy Pod 可清除过期配置。场景中的故障仅限于一个节点，通过将客户端 Pod 部署到不同节点进行测试后得到确认。

只在节点本地发生的 ClusterIP 故障，通常指向该节点的 kube-proxy 状态。

### 外部路径还会增加 NodePort 和负载均衡层

NodePort 故障还需检查节点防火墙和端口范围。LoadBalancer 故障还需检查云端配置状态，例如外部 IP 一直处于 Pending。Ingress 故障则会增加控制器和 TLS 层，这些内容在边缘网络课程中介绍。管理员应先确认哪种可达范围出问题，再逐层下探。若内部 ClusterIP 正常而外部访问失败，就能清楚定位到边缘层。事件开始时，Service 类型决定了需要检查哪些诊断层。

先确定范围：内部、NodePort 还是负载均衡器。路径不同，探测方法也不同。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于健康但不转发流量的 Service，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把健康但不转发流量的 Service 当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会成为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

按顺序测试各层，定位仅在某个节点发生的 Service 故障。

1. 从客户端 Pod 解析 Service FQDN。
2. 列出 EndpointSlice，确认地址和端口已就绪。
3. 直接访问 Pod IP，证明后端健康。
4. 从不同节点上的 Pod 访问 ClusterIP，缩小故障范围。
5. 重启受影响节点上的 kube-proxy，再次测试 ClusterIP。

```bash
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
kubectl get endpointslices -l kubernetes.io/service-name=api -n production
kubectl exec deploy/client -- curl -s http://10.244.2.11:8080/health
kubectl exec deploy/client -- curl -s http://10.96.0.20/health
kubectl get pods -n kube-system -l k8s-app=kube-proxy -o wide
```

DNS 查询可排除命名层问题。EndpointSlice 列表可验证转发目标和端口。直接访问 Pod IP 可在不经过 Service 机制的情况下证明后端健康。从不同节点上的客户端访问 ClusterIP，可将故障范围缩小到特定节点。最后根据 kube-proxy Pod 的分布，针对性地验证重启效果。

| 层级测试 | 通过后可排除 | 失败时应检查 |
|---|---|---|
| DNS nslookup | 命名和 CoreDNS | DNS 或对象名称 |
| EndpointSlice | Selector 和 readiness | 标签或探针 |
| Pod IP curl | CNI 和应用 | 后端或网络路径 |
| ClusterIP curl | kube-proxy 规则配置 | 节点代理状态 |

## 常见错误

- **随意重启 Service。** 按层定位故障。依次下探。
- **忽略空 slice。** Pod 已就绪也可能没有 endpoints。尽早检查 slice。
- **只根据一个客户端 Pod 得出结论。** 节点本地故障可能被隐藏。从多个节点测试。
- **排查内部故障却测试外部范围。** 范围决定检查哪些层。先从内部开始。
- **忽略端口名称不匹配。** 命名端口必须可解析。对比 targetPort 引用。

## 考试重点

- 按层排查 Service 故障。
- 依次验证 DNS、slice、Pod IP 和 ClusterIP。
- 将节点范围故障定位到 kube-proxy 状态。
- 区分内部故障层与外部边缘故障层。

## 小结

- 优先处理健康但不转发流量的 Service：变更前读取当前集群状态。
- **按照流量经过的层级确定排查顺序：** 先测 DNS 解析，再查 EndpointSlice、Pod IP 直连、客户端 Pod 访问 Service IP，最后检查外部路径。
- **Selector 和 Slice 引发大多数隐性故障：** Service selector 与 Pod template 标签不匹配时，即使 Deployment 正常运行，也会产生空的 EndpointSlice。
- **Kube-proxy 配置转发状态：** kube-proxy 会监视 Service 和 slice，并根据集群配置使用 iptables、IPVS 或 nftables 设置节点网络规则。
- **外部路径还会增加 NodePort 和负载均衡层：** NodePort 故障还需检查节点防火墙和端口范围。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
