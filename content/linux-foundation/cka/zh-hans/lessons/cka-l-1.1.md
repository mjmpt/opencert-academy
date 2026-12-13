---
id: cka-l-1.1
exam: cka
lang: zh-hans
title: "RBAC：角色、绑定与最小权限"
summary: "使用 Role、ClusterRole、RoleBinding 和 ClusterRoleBinding 管理基于角色的访问控制。"
---

## 场景

平台团队为了让开发人员尽快开展工作，把 cluster-admin 权限授予了所有人。一个月后，CI service account 删除了生产 命名空间。由于每个人拥有近乎相同的权限，团队无法还原是谁执行了操作。管理员决定重新设计访问权限：在 命名空间 内使用范围有限的 Role，在确有集群级需求时使用 ClusterRole，并通过明确的绑定指定主体。RBAC 是后续内容的基础，因为每个集群组件都依赖清晰设计的身份，而不是不断累积的权限。

## 需要了解的内容

### Role 在特定范围内授予资源操作权限

Role 是一组规则，可授予对资源执行 get、list、watch、create、update、delete 等操作的权限。资源可以是 pod、deployment 或 configmap。Role 属于一个 命名空间，只在该 命名空间 内生效。ClusterRole 是集群范围的对应对象，可以跨 命名空间 管理 命名空间d 资源，也可以管理 node 和 persistent volume 等集群范围资源。规则还可以使用 resourceNames 限定对象，使用 apiGroups 指定 API 组，并通过 nonResourceURLs 控制路径。权限以 verb 表示。list 和 watch 同样可能泄露数据，不能因为它们是读取操作就忽略其风险。

按 命名空间 的实际需要限定每条规则。使用 ClusterRole 应当是经过考虑的权限提升，而不是默认的图省事做法。

### Binding 将主体连接到角色

RoleBinding 可以在一个 命名空间 内把 Role 或 ClusterRole 授予 用户、组 或 service account。ClusterRoleBinding 则在整个集群范围内授予 ClusterRole。主体可以是个人用户、身份提供程序维护的组，或工作负载使用的 service account。审查 binding 就能回答谁可以做什么，而不必根据结果猜测。场景中的 CI 事故源于一个 binding 将强大的 ClusterRole 授予了多人共用的主体。修复时应移除该 binding，为流水线建立 命名空间 级 Role。使用 kubectl auth can-i 检查指定主体的有效权限。

对每项授权都以目标主体运行 kubectl auth can-i。YAML 中写下的意图不一定等于有效权限。

### Service account 是工作负载身份

Pod 默认使用其 命名空间 中名为 default 的 service account。将 service account 绑定到角色后，工作负载便可获得控制器所需的 API 权限。权限过大的工作负载身份容易被忽略，但被攻陷的 Pod 也会继承这些权限。应为每个 deployment 创建专用 service account，并为其绑定范围有限的 Role。默认 service account 除平台明确授予的只读基础权限外，不应拥有其他 binding。考试任务可能要求判断指定 service account 的 can-i 结果，因此主体是否准确比 YAML 数量更重要。

按工作负载分别、谨慎地绑定 service account。默认账户应有意保持接近空白。

### 聚合规则和默认角色需要审计

cluster-admin、admin、edit 和 view 等 ClusterRole 是内置角色，各自有已定义的范围。view 仅授予只读权限，但广泛读取仍会暴露集群拓扑等信息。聚合 ClusterRole 会根据标签从其他角色收集规则，平台运维人员应谨慎使用。审计时要列出 bindings，检查规则中的通配符，例如 verbs * 或 resources *，并要求说明每个通配符的理由。场景中的权限重建应以 binding 清单结束，并为每项授权记录业务原因。

没有理由的通配符应当视为审计发现。清点 binding，并记录授权理由。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。重建共享 cluster-admin 权限时，先用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把权限重建视为收敛问题，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成各自的协调过程，期望状态才会变成可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

使用最小权限 Role 和 binding 重建开发人员与 CI 的访问权限。

1. 列出已有 binding，找出授予共享主体的通配符权限或 cluster-admin 权限。
2. 为交付团队创建只包含 pod 和 deployment 所需操作的 命名空间 Role。
3. 将 Role 明确绑定到开发人员组和专用 CI service account。
4. 删除范围过大的 ClusterRoleBinding，并逐个主体确认 can-i 结果。
5. 确认 can-i 拒绝不应允许的 delete，同时允许正常交付操作。

```bash
kubectl get rolebindings,clusterrolebindings -A | head -30
kubectl auth can-i delete pods --as=developer-alice -n team-a
kubectl auth can-i delete namespace --as=developer-alice
cat role-team.yaml
kubectl apply -f role-team.yaml
kubectl get role,rolebinding -n team-a
```

先用 can-i 检查有效权限，而不是仅查看 YAML，因为聚合和继承可能带来意外授权。替代 Role 的范围限于 命名空间，只包含交付操作，并绑定到明确主体，包括 CI service account。最后同时验证允许的操作和被拒绝的越权操作。

| 对象 | 范围 | 常见用途 |
|---|---|---|
| Role | 一个 命名空间 | 团队交付操作 |
| ClusterRole | 集群范围的规则 | 平台人员管理 Node 和 PV |
| RoleBinding | 一个 命名空间 | 在 命名空间 内授予 Role 或 ClusterRole |
| ClusterRoleBinding | 整个集群 | 仅授予确实需要集群范围的权限，并接受审计 |

## 常见错误

- **给所有人 cluster-admin。** 今天省事，明天发生事故却无法还原。按 命名空间 的需要设置角色范围。
- **把强权限绑定给 default service account。** 每个 Pod 都会继承该权限。改用专用账户并缩小授权范围。
- **不加说明地使用通配符 verb。** * 还会覆盖将来新增的资源。逐项列出所需 verb。
- **相信 YAML，而不检查有效权限。** 聚合和继承可能产生意外。对每个主体运行 auth can-i。
- **忽视读取权限的敏感性。** 对 Secret 执行 get 或 list 也会泄露数据。最小权限同样适用于读取操作。

## 考试重点

- 创建操作范围和资源范围明确的 Role 与 ClusterRole。
- 将角色绑定给明确主体，包括 service account，并保留可追责性。
- 使用 kubectl auth can-i 验证有效权限。
- 审计通配符授权和内置角色的实际范围。

## 小结

- 重建共享 cluster-admin 权限时，先读取集群当前状态，再做变更。
- **Role 在特定范围内授予资源操作权限：** Role 通过规则授予对 pod、deployment、configmap 等资源执行 get、list、watch、create、update、delete 等操作的权限。
- **Binding 将主体连接到角色：** RoleBinding 在一个 命名空间 内将 Role 或 ClusterRole 授予 用户、组 或 service account。
- **Service account 是工作负载身份：** Pod 默认使用其 命名空间 中名为 default 的 service account。
- **聚合规则和默认角色需要审计：** cluster-admin、admin、edit 和 view 等 ClusterRole 是内置角色，各自有已定义的权限范围。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
