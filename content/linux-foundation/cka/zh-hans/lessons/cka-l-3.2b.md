---
id: cka-l-3.2b
exam: cka
lang: zh-hans
title: "在实际流量中执行并排查 NetworkPolicy"
summary: "通过实际探测验证策略执行，排查被阻止的流量，并理解策略间的交互。"
---

## 场景

NetworkPolicy 已成功应用，但 API 无法访问数据库，且同一变更窗口内 DNS 解析也中断。管理员从允许和禁止的 Pod 发起 curl，验证策略执行后发现 default deny egress 同时阻止了 DNS 流量，于是添加允许 CoreDNS 的规则。验证策略执行是 NetworkPolicy 能力目标的另一部分。

## 需要了解的内容

### 实际探测才能证明策略执行

只有流量测试才能证明 CNI 的执行结果符合策略意图。允许的来源应成功连接，被禁止的来源则会超时或被拒绝，具体表现取决于插件。应在相关命名空间和标签集合中使用 debug Pod 执行测试。管理员建立探测矩阵，例如 API 到数据库成功、staging 到数据库失败、API 到 Internet 按 egress 设计成功或失败。考试场景也可能采用类似矩阵。Apply 没有报错不能说明策略有效，除非有插件读取并执行对象。

探测矩阵才能证明策略生效。Apply 成功信息不能证明流量控制。

### DNS egress 是默认拒绝最常见的连带故障

Default deny egress 会阻止 Pod 访问 CoreDNS，导致所有 DNS 查询失败，即使应用端口规则正确也无法使用名称访问服务。策略必须允许到 kube-system DNS 的 UDP 和 TCP 53 端口。场景中的故障表现为应用不可达，而直接通过 Pod IP 连接仍然工作，这是 DNS egress 被拒绝的典型信号。可根据 CNI 设计使用指向集群 DNS CIDR 的 IPBlock peer，或使用 kube-system 命名空间 selector。每次部署 default deny egress 时，都应一开始就包含 DNS 允许规则。

默认拒绝 egress 时未允许 DNS，会导致集群范围的名称解析故障。

### 多个策略按累加规则交互

选择同一 Pod 的多个 policy 会合并允许规则。没有显式 deny，因此权限冲突时会变得更宽松，这可能出乎期待覆盖行为的管理员意料。到 Pod 的 egress 和从 Pod 发出的 ingress 是分别控制的两部分，源和目标两侧的策略都必须允许。只有源 egress 和目标 ingress 同时允许，流量才能成功。管理员在编辑策略前会分别追踪数据库流量的两端。理解交互规则可避免事故期间反复试错。

一条流量需要 egress 和 ingress 两侧都允许。规则累加只会扩大可访问范围。

### 按连接层级排查

策略看起来正确但仍超时，应检查更低层的 IP 可达性，包括 CNI、路由和主机防火墙。立即拒绝通常涉及未监听的端口或显式 reject。Pod IP 可访问而 Service 名称失败，可能是 DNS egress 或 endpoint 问题。管理员会按层级重新安排测试，而不是盲目修改 policy。某些 CNI 提供专属策略状态工具，例如 Calico policy tier，但实际流量探测更通用。这种排查方法将网络问题纳入第五领域的故障处理，连接起策略编写和流量验证。

超时和立即拒绝指向不同层。根据症状安排检查顺序。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。修复策略后的 DNS 故障后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把策略部署后的 DNS 故障视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

排查 default deny 部署后的数据库通信故障。

1. 分别按 Service 名称和 Pod IP 测试 API 到数据库的连接。
2. 在受影响的 Pod 中用 nslookup 测试 DNS 解析。
3. 检查命名空间策略中是否允许访问 CoreDNS 的 egress。
4. 添加 DNS egress allow，并重新测试名称解析。
5. 确认修复后 staging 到数据库的禁止流量仍然失败。

```bash
kubectl exec deploy/api -n production -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
kubectl exec deploy/api -n production -- nslookup postgres.database.svc.cluster.local
kubectl get networkpolicy -n production
kubectl exec deploy/debug -n staging -- curl -sv --max-time 5 http://postgres.database.svc.cluster.local:5432
```

按名称访问失败、按 IP 访问成功，且 nslookup 失败，可以定位为 DNS egress 问题。查看 policy 列表可确认 default deny egress 没有 DNS 规则。允许访问 kube-system 的 53 端口即可恢复解析。Staging 探测仍失败，则证明针对禁止来源的默认拒绝仍然生效。

| 症状 | 可能故障层 | 首要检查 |
|---|---|---|
| 名称访问失败，IP 正常 | DNS egress 被拒绝 | nslookup 和 egress policy |
| 两种方式都超时 | Ingress 被拒或 CNI 故障 | 探测矩阵和 Pod IP 测试 |
| 立即拒绝 | 无监听端口或显式拒绝 | 端口和 endpoint |
| 允许的 Pod 也失败 | 缺少 egress 允许规则 | 检查策略两个方向 |

## 常见错误

- **不做探测就修改策略。** 盲目变更会破坏其他流量。每次修改后都执行矩阵测试。
- **Default deny 时忘记允许 DNS egress。** 集群范围的名称解析都会中断。先允许 CoreDNS。
- **期待 deny 规则覆盖 allow。** Policy 只会累加允许项。需要撤销权限时应移除允许来源。
- **只检查一个方向。** 流量需要两端规则都放行。追踪 egress 和 ingress。
- **CNI 故障时怪策略配置。** 低层超时与策略阻断不同。尽早测试 Pod IP。

## 考试重点

- 从不同 peer 发起实际探测，验证策略执行。
- 在 default deny 设计中允许 DNS egress。
- 分析策略的累加交互。
- 根据症状逐层排查流量。

## 小结

- 修复策略后的 DNS 故障前，先读取当前集群状态，再做变更。
- **实际探测才能证明策略执行：** 只有流量测试能证明 CNI 执行结果符合策略意图。
- **DNS egress 是默认拒绝最常见的连带故障：** Default deny egress 会阻止到 CoreDNS 的解析流量，即使应用端口规则看起来正确也会影响名称查询。
- **多个策略按累加规则交互：** 选择同一 Pod 的多个策略会合并允许规则。
- **按连接层级排查：** 策略正确但超时时，应检查 CNI、路由或主机防火墙等更低层 IP 可达性。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
