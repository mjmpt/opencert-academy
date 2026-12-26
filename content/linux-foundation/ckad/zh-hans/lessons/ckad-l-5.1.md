---
id: ckad-l-5.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-5.1
lang: zh-hans
title: 使用 NetworkPolicy 控制 Pod 流量
summary: 选择 Pod，隔离入口或出口流量，并分析可叠加的 NetworkPolicy 规则。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-12'
  expect:
  - NetworkPolicies allow you to specify rules for traffic flow
- url: https://kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
  title: Declare Network Policies (Kubernetes)
  checked: '2026-12-12'
  expect:
  - declare network policies that govern how pods communicate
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
一家小型支付公司在同一个 Kubernetes 集群中运行公共 Web 层和内部 API。一次安全审查发现，目前任何 Pod 都可以连接到 API 端口。平台团队必须将 API 的入口流量限制为仅允许来自 Web 层，同时保留 DNS 和必要的监控流量。他们需要一个能选中预期 Pod 的策略，并且能够在不假设所有集群网络都会强制执行策略的前提下验证它。
:::

## 需要了解的内容

### NetworkPolicy 是命名空间范围的 API 规则

NetworkPolicy 描述了选定 Pod 可以接受哪些连接。它的 `podSelector` 为入口规则选择目标 Pod，为出口规则选择源 Pod。策略本身位于一个命名空间中，其 Pod 选择器只能选择该命名空间中的 Pod。空选择器 `{}` 会选择该命名空间中的所有 Pod。策略不会迁移 Pod，也不会分配地址。它表达的是一种意图，网络插件可以负责强制执行这种意图。

在事件响应期间，区分策略对象与策略执行情况很重要。即使集群网络实现不强制执行 NetworkPolicy，Kubernetes 也会接受有效的策略对象。`kubectl apply` 成功只能证明 API 接受了该对象，不能证明数据包已被过滤。在承诺隔离之前，应确认已安装的网络插件，并确认它支持 NetworkPolicy。在实验环境中，只有当网络实现支持此资源时，连接被阻止才有意义。

策略会选择 Pod，然后定义入口、出口或两个方向的规则。策略为某个 Pod 选择入口隔离后，该 Pod 就会变为入口隔离状态。策略为它选择出口隔离后，该 Pod 就会变为出口隔离状态。如果被隔离的 Pod 没有允许某个方向流量的规则，那么该方向的流量会被拒绝，前提是网络插件确实执行该策略。对于某个方向，未被任何策略选中的 Pod 在该方向仍处于非隔离状态。

### 隔离与允许的流量

第一个为某个方向选择 Pod 的策略，会将该方向的默认行为从不受限制改为拒绝，然后由规则描述允许的流量。在变更审查中，可以采用这样的思路：先列出选中的 Pod，再列出每个获准的对端和端口，最后考虑必要的依赖项。带有 `policyTypes: [Ingress]` 的策略针对入站连接。`Egress` 针对由选中 Pod 发起的连接。如果省略 `policyTypes`，Kubernetes 会根据是否存在出口规则推断策略类型，同时包含入口类型；显式指定类型更便于审查意图。

所有选中某个 Pod 的策略所允许的流量会累加。第二个策略不会覆盖或撤销第一个策略允许的流量。对于入口流量，连接必须符合至少一个选择目标 Pod 的策略中的规则。对于两个被隔离 Pod 之间的连接，目标 Pod 的入口规则和源 Pod 的出口规则都必须允许该连接。这也解释了为什么即使 API 的入口规则看起来正确，前端到 API 的流量仍可能失败：前端也可能处于出口隔离状态。

规则由对端和端口组合而成。在同一条规则中，对端列表和端口列表描述获准的组合。对端可以通过 Pod 选择器、命名空间选择器或 IP 区块标识。空对端项 `{}` 表示该规则允许所有来源。命名空间选择器通过标签标识命名空间，它不是命名空间名称字段。要选择某个带标签命名空间中的 Pod，应将 `namespaceSelector` 和 `podSelector` 放在同一个对端项中。单独的对端项表示可选项，因此将选择器分开放置可能会意外扩大访问范围。

### 选择器定义信任边界

标签才是策略实际采用的边界。如果预期的 Web Pod 带有 `app: web` 标签，就选择该标签，并确认正在运行的 Pod 确实带有它。标签拼写错误或标签已过期，可能导致没有 Pod 被选中，使应用仍然暴露，因为策略实际上没有隔离任何对象。反过来，`{}` 可以隔离命名空间中的所有 Pod，这种范围较广的变更可能会干扰无关工作负载。

放在同一个对端中的命名空间选择器和 Pod 选择器，会匹配标签符合 Pod 标签条件、且其命名空间符合命名空间标签条件的 Pod。例如，选择来自带有 `team: storefront` 标签的命名空间中的 `app: web` Pod。只包含命名空间选择器的对端会允许匹配命名空间中的所有 Pod。应使用与实际架构相符的最窄选择器，并在应用策略前检查命名空间标签和 Pod 标签。

`ipBlock` 适用于外部 CIDR 范围。如果流量来自集群内的 Pod，不应使用它来替代 Pod 身份，因为 Pod 地址和网络行为可能会改变。`except` 会通过排除其中的 CIDR 来缩小 IP 区块范围。集群特定的路由和地址转换可能会影响插件检查的地址，因此应在实际网络实现中测试外部范围。

### 方向、协议和端口

端口条目可以指定协议以及数字端口或命名端口。省略协议时，默认协议为 TCP。命名端口会根据所选 Pod 的容器端口声明进行解析。端口范围使用 `endPort`，其中起始端口和结束端口都必须是数字；在检查相关文档前，不要假设每个插件都支持所有较新的功能。没有 `ports` 列表的规则会允许其匹配对端的所有端口。入口规则没有 `from` 列表，或出口规则没有 `to` 列表时，该规则会应用于该方向的所有对端，这可能会造成远超预期的放行范围。

入口控制进入所选 Pod 的连接，出口控制离开所选 Pod 的连接。根据网络策略模型，获准连接的响应通常视为该连接的一部分。这不表示反向方向上任意新连接也会获准。实际审查时应区分响应数据包和单独发起的连接。

## 实际操作

API Pod 使用 `app: payments-api`。Web Pod 使用 `app: web`。允许同一命名空间中的 Web Pod 访问 API TCP 端口 8080，同时只将 API Pod 选为入口隔离对象。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: payments-api-ingress
  namespace: payments
spec:
  podSelector:
    matchLabels:
      app: payments-api
  policyTypes:
    - Ingress
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: web
      ports:
        - protocol: TCP
          port: 8080
```

先检查命名空间和 Pod 标签。然后应用策略，并验证策略保存后的结构。使用集群支持的诊断工具，分别从获准的 Web Pod 和无关 Pod 发起测试。记录负责执行策略的网络插件。

```bash
kubectl get namespace payments --show-labels
kubectl get pods -n payments --show-labels
kubectl apply -f payments-api-ingress.yaml
kubectl describe networkpolicy payments-api-ingress -n payments
kubectl get networkpolicy -n payments -o yaml
```

这些命令可以确认对象状态和选择器输入，但本身无法证明数据包的实际行为。真实验证应测试获准和被拒绝的路径，并检查插件支持情况。如果添加出口隔离后 DNS 解析停止，应有意添加必要的 DNS 放行规则，不要为了快速修复而扩大所有出口流量。不同集群中的 DNS 端点标签和服务路由细节可能不同，因此应先检查实际的 DNS Pod 和命名空间标签。

| 需求 | 选择器或规则选项 | 运行效果 |
|---|---|---|
| 仅隔离 API Pod | `podSelector` 匹配 `app: payments-api` | 命名空间中的其他 Pod 不会被选中 |
| 允许 Web 层 | 入口对端带有 `app: web` | 匹配的 Web Pod 可以发起获准的流量 |
| 限制服务端口 | TCP 端口 8080 | 此规则不包含其他端口 |
| 隔离命名空间中的所有 Pod | `podSelector: {}` | 所选方向应用范围较广的默认拒绝 |
| 允许带标签的命名空间 | `namespaceSelector` | 除非进一步缩小范围，否则每个匹配的 Pod 都可以作为对端 |

:::warning 常见问题
- **把 apply 成功当作策略已执行。** 检查网络插件并测试数据包路径。仅将对象保存到 API 中不会过滤流量。
- **选择了错误的标签。** 在依赖隔离效果前，将策略选择器与正在运行的 Pod 标签进行比较。
- **将选择器放在不同的对端项中。** 不同项表示可选条件，可能会授予更广泛的访问权限。当命名空间和 Pod 选择器都必须匹配时，应将它们放在同一项中。
- **以为第二个策略会拒绝第一个策略允许的流量。** 允许规则会累加。应检查所有选中这些 Pod 的策略。
- **忘记检查另一个方向。** 当源 Pod 的出口流量和目标 Pod 的入口流量都处于隔离状态时，两者都必须允许 Pod 到 Pod 的流量。
- **意外留下空的对端或端口限制。** 缺少对端或端口约束时，该规则可能会允许所有对端或所有端口。
:::

:::exam-lens 考试重点
- 识别策略选中的 Pod，并确定哪个方向会变为隔离状态。
- 推导多个策略的合并效果，记住允许的流量会累加。
- 正确解读对端选择器，包括放在同一个对端中的命名空间和 Pod 选择器。
- 判断某个连接是否需要同时获得源端出口许可和目标端入口许可。
- 认识到策略是否执行取决于网络插件是否支持。
:::

## 总结

- NetworkPolicy 作用于命名空间范围，并根据标签选择 Pod。
- 某个方向被选中后会变为隔离状态，匹配规则所允许的流量除外。
- 多个策略会累加允许的流量，一个策略不会取消另一个策略的许可。
- 当源端出口流量和目标端入口流量都处于隔离状态时，双方的策略都很重要。
- 应在集群中验证选择器、插件支持情况和实际流量。

:::predict NetworkPolicy 选择了 `api` Pod，并允许来自 `web` Pod、目标端口为 TCP 8080 的入口流量。策略已被接受，标签也匹配，但来自另一个无关命名空间的 API 调用仍然成功。在修改 selector 前，必须先排除哪种其他解释？

确认集群网络插件是否执行 NetworkPolicy。API 接受对象和标签匹配都不能证明数据包过滤已经生效。确认已安装的实现及其策略执行支持，然后从受控源 Pod 测试，同时检查策略选择情况和插件行为。
:::
