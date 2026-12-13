---
id: cka-l-3.2
exam: cka
lang: zh-hans
title: "NetworkPolicy：选择 Pod 并允许流量"
summary: "使用 Pod 和命名空间 selector、ingress 与 egress 规则及端口规范定义 NetworkPolicy。"
---

## 场景

当前每个 Pod 都能访问集群中的每个数据库，包括开发工具访问 production 数据。安全审查要求遵循最小连通原则：只有 API 命名空间能访问数据库端口，其他流量都不能访问。NetworkPolicy 用于声明该意图，管理员先设置默认拒绝，再明确允许需要的通信。定义 NetworkPolicy 是 CKA 的指定能力目标。

## 需要了解的内容

### Policy 选择命名空间中的 Pod

NetworkPolicy 根据 policy 所属命名空间中的 podSelector 选择目标 Pod。空 podSelector 表示选择该命名空间的所有 Pod。Policy 采用允许规则累加的方式：所有选中目标 Pod 的 policy 会共同生效，没有显式 deny 语法。实际执行依赖支持 NetworkPolicy 的 CNI 插件，例如 Calico、Cilium 或 kube-router。没有策略执行插件时，Policy 只是不会生效的 YAML。管理员先验证 CNI 会真正执行 NetworkPolicy，再编写规则，因为课程任务都假定集群会执行策略，未生效的规则会造成虚假的成功。

允许规则会累加。先确认 CNI 确实会执行策略。

### Ingress 和 egress 规则控制流量方向

Ingress 规则列出允许的来源，包括按标签选择的 Pod、按标签选择的命名空间、同时指定 Pod 和命名空间的组合选择器、IP block 和端口。Egress 则以相同方式控制出站流量。若 peer 同时指定 Pod 和 namespace selector，则必须同时匹配 Pod 和命名空间。端口还可限制协议和端口号。场景中，数据库只允许来自 production 命名空间 API Pod、TCP 5432 端口的 ingress。包含空规则列表的默认拒绝策略可设为基线，后续再逐项开放。

组合 peer 中的 selector 必须同时匹配，端口还会进一步限制流量。

### Namespace selector 面向整个团队

Namespace selector peer 会匹配所有位于标签满足条件命名空间中的 Pod。与 Pod selector 组合后，可以清楚表达跨命名空间应用流量。创建命名空间时就加标签，让策略引用稳定的分类，而非手工维护名称清单。管理员给 production 命名空间标记 app=production，数据库策略按该标签选择。上游标签保持一致，下游策略才能容易编写。考试会仔细检查 selector 组合，因为 peer 匹配语义容易混淆。

按用途为命名空间添加标签。Policy 应引用标签，而不是依赖临时名称。

### Default deny 是安全姿态，不是偶然结果

在没有 NetworkPolicy 的集群中，Pod 默认允许所有流量，场景中便继承了这种宽松基线。先部署默认拒绝，再逐步添加应用允许规则，安全姿态才会改变。部署顺序很重要：如果允许规则尚未应用，默认拒绝就会中断现有流量。管理员按命名空间分阶段部署策略，并在每一步后执行连通性测试。不同 CNI 的策略模拟工具各异，但从 Pod 内执行实际访问测试仍是通用验证方法。CKA 任务会要求定义并执行策略，既看 YAML 正确性，也看流量结果。

默认拒绝可能切断现有流量。逐个命名空间部署，并在每步测试连通性。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。限制数据库访问后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把开放的数据库访问收紧视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

仅允许 API 命名空间访问数据库端口。

1. 验证 CNI 支持并实际执行 NetworkPolicy。
2. 在数据库命名空间应用默认拒绝 ingress 和 egress 的策略。
3. 添加只允许 production 中 API Pod 访问 5432 端口的规则。
4. 分别从 API Pod 和 staging Pod 测试允许与拒绝的访问。
5. 在变更工单中记录 selector 和测试结果。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: db-allow-api, namespace: database}
spec:
  podSelector: {matchLabels: {app: postgres}}
  policyTypes: [Ingress]
  ingress:
  - from:
    - namespaceSelector: {matchLabels: {team: production}}
      podSelector: {matchLabels: {app: api}}
    ports: [{protocol: TCP, port: 5432}]
```

该策略选择 postgres Pod，只允许来自具有 production 标签命名空间中 API Pod 的 TCP 5432 ingress。两个 selector 必须同时匹配，才能准确表达应用通信。先应用的默认拒绝规则会封锁其他来源。从允许和禁止的 Pod 分别执行 curl，才能证明策略实际执行，而不只是 YAML 看起来正确。

| Peer 形式 | 匹配范围 | 易错点 |
|---|---|---|
| 仅 podSelector | 策略所属命名空间中的 Pod | 仅限同一命名空间 |
| 仅 namespaceSelector | 匹配命名空间中的全部 Pod | 范围可能比预期更广 |
| 两种 selector 都指定 | 两者匹配集合的交集 | 最容易被误读 |
| ipBlock | 外部 CIDR | 谨慎处理节点和 Pod 网段 |

## 常见错误

- **认为没有 CNI 支持也会执行策略。** YAML 不生效会造成虚假安全感。验证策略执行插件。
- **一次性部署所有默认拒绝规则。** Allow 规则尚未生效就可能造成连锁中断。分命名空间逐步实施。
- **误解组合 selector。** 两者都必须匹配。从每种 peer 分别测试。
- **忘记 egress 方向。** 返回流量和 DNS 查询也需要出站规则。规划两个方向。
- **命名空间没有标签。** Selector 策略会匹配不到对象。先建立标签分类。

## 考试重点

- 正确选择应用 NetworkPolicy 的 Pod。
- 编写包含 peer 和端口的 ingress、egress 规则。
- 准确组合命名空间和 Pod selector。
- 分阶段实施默认拒绝和显式允许规则。

## 小结

- 收紧数据库访问前，先读取当前集群状态，再做变更。
- **Policy 选择命名空间中的 Pod：** NetworkPolicy 根据其所属命名空间中的 podSelector 选择目标。
- **Ingress 和 egress 规则控制流量方向：** Ingress peer 可按 Pod 标签、命名空间标签、二者组合或 IP block 选择来源，并限制端口。
- **Namespace selector 面向整个团队：** 它会匹配标签符合条件命名空间中的 Pod。
- **Default deny 是安全姿态，不是偶然结果：** 没有策略的集群默认允许所有 Pod 流量。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
