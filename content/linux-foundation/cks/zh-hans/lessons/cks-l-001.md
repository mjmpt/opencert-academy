---
id: cks-l-001
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.1
lang: zh-hans
title: 建立工作负载网络边界
summary: 精确选择敏感 Pod，隔离所需的流量方向，并验证集群网络插件是否执行该策略。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Creating a NetworkPolicy resource without a controller that implements it will have no effect
  - Network policies do not conflict; they are additive
- url: https://kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
  title: Declare Network Policy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - network policy
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家地区性医疗服务提供商在不同的 Kubernetes 命名空间中运行计费 API 和报告任务。一次审计发现，集群中的任何 Pod 都可以向计费 Pod 发起连接，而运维团队不确定已安装的网络插件是否执行 Kubernetes NetworkPolicy。平台管理员必须先建立有效边界，并证明该边界涵盖哪些 Pod，然后再收紧各个应用流量。
:::

## 需要了解的内容

### NetworkPolicy 是一种 Pod 流量控制机制

Kubernetes NetworkPolicy 是一种 API 对象，用于描述涉及所选 Pod 的允许连接。它以应用为中心：策略适用于一端或两端包含所选 Pod 的流量。它不会充当集群中所有连接的通用防火墙。规则可以指定对等 Pod、命名空间或 IP 范围，并限制协议和端口。因此，策略有助于减少应用层级之间的横向移动，但不能替代节点防火墙、身份控制或应用授权。

API 对象本身不会执行数据包过滤。集群网络插件必须实现 NetworkPolicy。如果插件不支持该功能，API 服务器仍可能接受该对象，而流量保持不变。在事件响应期间，这一区别很重要。成功执行 `kubectl apply` 只能证明对象已存储，不能证明数据包已被丢弃。在推出强制执行策略之前，先确定网络插件及其文档中说明的支持情况，然后从有代表性的 Pod 运行受控连通性测试。

### 隔离具有方向性，且需显式启用

Pod 初始状态下，入站和出站流量均未隔离。在这种默认状态下，Kubernetes NetworkPolicy 不会限制相应方向的流量。当策略选中某个 Pod，并在 `policyTypes` 中包含某个方向时，该 Pod 才会在该方向上被隔离。例如，仅包含 ingress 的策略会使入站连接受其 ingress 允许列表限制，而出站行为仍由出站策略单独控制。egress 策略不会自动隔离 ingress。

Pod 被隔离后，在该方向上只能通过适用策略所允许的规则进行通信，但节点流量行为仍以文档说明为准。对已允许连接的响应会被隐式允许。这是连接过滤，无需为每个响应数据包编写反向规则。不过，对于 Pod 到 Pod 的流量，两端都很重要：如果源端 Pod 被 egress 隔离，源端的 egress 必须允许该连接；如果目标端 Pod 被 ingress 隔离，目标端的 ingress 必须允许该连接。

策略会累加权限。如果多个策略都选择同一个 Pod 以控制 ingress，则有效的 ingress 允许规则是这些策略规则的并集。第二个策略无法撤销已有权限。这使得将小型的增量规则委派给团队变得简单，但也意味着过于宽泛的策略会持续生效，直到将其移除或修正。调查意外允许的路径时，请检查所有选中该工作负载的策略。

### 选择器定义边界

顶层 `podSelector` 用于标识受策略保护的 Pod。空选择器会选择该策略所在命名空间中的所有 Pod。带有 `matchLabels` 的选择器会选择带有所有列出标签键值对的 Pod。因此，标签会成为安全边界的一部分。部署若遗漏必需标签，可能会被排除在策略之外；而多个无关工作负载共用的宽泛标签则可能使它们被纳入策略。

策略是命名空间级对象。对等规则中的 `podSelector` 指的是策略所在命名空间中的 Pod，除非它与 `namespaceSelector` 组合使用。`namespaceSelector` 根据标签标识对等命名空间。当这两个选择器出现在同一个对等项中时，它们表示选择符合 Pod 选择器的 Pod，且这些 Pod 所在的命名空间符合命名空间选择器。分开的对等项表示可选条件，因此将选择器放在不同的列表项中可能会意外扩大访问范围。应将缩进和列表结构视为访问逻辑，而非 YAML 的外观格式。

| 设计选择 | 效果 | 运维检查 |
|---|---|---|
| 顶层 `podSelector` 为空 | 选择该策略命名空间中的所有 Pod | 确认所有当前及未来的 Pod 都应处于同一边界内 |
| 范围狭窄的 `matchLabels` | 选择指定的工作负载类别 | 验证运行中的 Pod 和工作负载模板上的标签 |
| `namespaceSelector` 对等项 | 允许来自带标签命名空间的对等方 | 验证命名空间标签的来源及其变更权限 |
| 多个策略选择同一个 Pod | 累加允许的对等方和端口 | 在预期流量被拒绝之前，盘点所有匹配的策略 |

## 实际工作方式

医疗服务提供商首先检查所选插件是否执行该标准。集群管理员确认插件配置，并使用带有临时 Pod 的测试命名空间。下面的基线策略会将 ingress 隔离到标记为 `app: billing-api` 的 Pod。其唯一的 ingress 规则允许来自带有 `purpose: billing-client` 的命名空间中 Pod 的 TCP 8443 端口流量。此示例未将 egress 纳入策略范围，因此如果需要限制 API 的出站流量，就必须另外设计 egress 策略。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: billing-ingress
  namespace: billing
spec:
  podSelector:
    matchLabels:
      app: billing-api
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          purpose: billing-client
    ports:
    - protocol: TCP
      port: 8443
```

此操作顺序经过有意安排。首先，使用 `kubectl get pods -n billing --show-labels` 检查目标标签。然后，使用 `kubectl get namespaces --show-labels` 检查命名空间标签。确认只有获准的客户端命名空间带有所选值。将清单存储在受控配置仓库中，并将选择器、命名空间、方向、协议和端口作为一条完整的访问规则进行审查。在测试命名空间中应用该清单，或在计划好的变更窗口内应用，然后使用 `kubectl describe networkpolicy billing-ingress -n billing` 检查已存储的资源。

测试一条允许的路径和一条拒绝的路径。运行带有获准命名空间标签的临时客户端 Pod，并确认它可以连接到 8443 端口上的计费端点。然后从不带该标签的命名空间重复测试。还要测试另一个端口，因为如果意外遗漏 `ports` 部分，匹配对等方的所有端口都会被允许。确认测试连接到的是预期 Pod，而不是受不同策略行为影响的代理或备用端点。在变更记录中记下源 Pod 标签、目标 Pod 标签、测试结果和插件版本。

如果测试意外成功，请列出所有选择目标 Pod 的策略，并检查是否有其他策略允许该来源或端口。还要验证网络插件、实际标签，以及流量属于 Pod 流量还是节点流量。如果测试意外失败，请验证两端的策略都允许该连接，并确认插件已处理新对象。如果工作负载没有为其 DNS 解析器设置规则，那么在启用 egress 隔离后，DNS 查询可能会失败；请将名称解析问题与应用端口问题分开排查。

:::warning 常见陷阱
- **假设 API 服务器会执行策略。** 确认当前网络插件支持 NetworkPolicy，并测试实际数据包行为。
- **将策略视为拒绝列表。** 策略会为选定方向启用隔离，然后指定允许的连接。从预期选择器和明确的方向开始。
- **假设策略会彼此覆盖。** 适用规则会累加。断定某条路径被拒绝之前，先找出所有匹配该 Pod 的策略。
- **使用团队可以随意更改的标签。** 根据环境需求，通过部署审查和准入控制保护与安全相关的标签。
- **混淆命名空间选择器和 Pod 选择器。** 检查 YAML 列表结构。同一对等项中的组合选择器与两个可选对等项含义不同。
:::

:::exam-lens 考试重点
- 检查插件支持情况，判断集群中的 NetworkPolicy 对象是否有效。
- 确定顶层选择器隔离哪些 Pod，以及隔离哪个方向的流量。
- 评估策略的累加效果，以及源端 egress 和目标端 ingress 都必须允许连接这一要求。
- 区分 API 对象被接受与网络行为被强制执行。
:::

## 案例证据与处理

有效的事件记录应将观察到的症状与推测原因分开。提供商工单中的失败测试来自 analytics 命名空间的 reporting Pod，而 billing Pod 的第二次测试成功。修改插件前，应先检查命名空间选择器和 Pod 标签。记录源 Pod 名称、命名空间、标签、目标 Pod IP、端口、时间和准确结果。随后检查策略选择了哪些 Pod 以及策略类型。如果预期的 billing Pod 未被选中，该规则就无法保护它们。如果选择器正确，则应从条件相当的测试 Pod 比较允许和拒绝的流量。最后，按照网络团队记录的插件流程确认策略确实生效。API 对象和 apply 成功只能证明配置已提交，不能证明数据包路径上的策略已执行。

:::predict 策略已应用于 billing Pod，但 reporting Pod 仍能连接到端口 8443。插件团队确认支持该策略。首先应比较哪些证据？
比较 reporting Pod 的命名空间和标签与策略对端选择器，然后检查所有选择 billing Pod 的策略，因为允许规则会累加。通过受控测试验证具体的源、目标、端口和方向。不要仅凭 apply 结果推断策略已执行。
:::

## 总结

- NetworkPolicy 控制涉及所选 Pod 的连接，而非集群中的所有连接。
- ingress 和 egress 隔离相互独立，并通过匹配的策略启用。
- 执行 API 对象需要受支持的网络插件。
- 多个适用策略会累加其允许的流量，因此必须直接移除宽泛授权。
- 推出策略时，验证选择器、两个流量方向以及实际连通性。
