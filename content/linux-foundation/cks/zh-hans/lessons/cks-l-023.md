---
id: cks-l-023
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.3
lang: zh-hans
title: 使用 Kubernetes NetworkPolicy 限制工作负载的出站流量
summary: 建立默认拒绝的出站边界，仅允许工作负载所需的 DNS 和服务目的地。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  checked: '2026-12-13'
  expect:
  - By default, a pod is non-isolated for egress
  - A default deny-all egress policy also blocks DNS traffic
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Kubernetes Security Checklist
  checked: '2026-12-13'
  expect:
  - Default network policies that block all egress and ingress
  - Access from the workloads to the cloud metadata API is filtered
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
某区域薪资服务运行在 Kubernetes 命名空间中，并调用内部账本 API。在一次事件复盘中，平台团队发现，遭到入侵的应用容器还可以连接任意互联网主机。团队必须限制出站路径，同时确保名称解析和账本工作流不中断。
:::


:::predict 某个选定的应用 Pod 可以通过 IP 访问内部数据库，但在应用默认拒绝出站流量的策略后，日志出现 DNS 超时；策略允许到数据库的 TCP 5432 流量，却没有 DNS 例外。下一步最合适的策略更改是什么？
保留默认拒绝规则，并仅添加到集群 DNS 解析器所需的 DNS 出站许可，同时继续将数据库流量限制为 TCP 5432。按实际解析器地址和端口验证规则，不要开放所有出站流量。
:::

## 需要了解的内容

### 在策略选中 Pod 之前，出站流量处于开放状态

Kubernetes NetworkPolicy 用于描述所选 Pod 的允许流量。Pod 通常默认不受出站流量隔离，因此没有匹配策略意味着 NetworkPolicy 不会限制出站流量。至少有一个策略为出站流量选中某个 Pod 后，允许流量集合就变为所有选中该 Pod 的策略中的出站规则的并集。策略采用累加方式。之后添加的狭窄策略无法撤销其他宽泛策略授予的权限。

空的 `podSelector` 会选中该策略命名空间中的所有 Pod。具有 `policyTypes: [Egress]` 且没有 `egress` 条目的策略会隔离这些 Pod，并且不允许建立任何新的出站连接。这样就为命名空间建立了默认拒绝基线。这不会改变入站隔离，入站是独立的方向。已允许连接的响应会被隐式允许，因此客户端可以接收响应，而无需创建宽泛的入站例外。

API 对象只是声明。集群网络插件必须实现 Kubernetes NetworkPolicy 强制执行。成功创建 YAML 并不能证明数据包已被过滤。请确认 CNI 的功能，并从有代表性的 Pod 测试允许和拒绝的目的地。如果组织需要具名外部目的地、感知身份的规则，或标准 API 之外的策略审计模式，请使用为此设计的 CNI 功能，并记录新增的依赖项。

### 围绕实际依赖项构建精简的允许列表

从已观察到并记录在案的应用依赖项着手。分别梳理 DNS、内部服务调用、遥测、软件包获取和可选集成。生产工作负载不应仅仅因为某个部署模板曾经需要互联网访问，就继承该权限。如果需要访问外部 API，请确定 CNI 是否支持稳定的 DNS 感知策略，或者通过受控的出站代理路由流量。标准 NetworkPolicy 规则主要匹配 Pod、命名空间、IP 块、端口和协议。它们不能表达通用的主机名允许列表。

DNS 需要特别关注。默认拒绝出站规则也会阻止 DNS。请允许访问集群实际使用的 DNS Pod 或服务端点的 UDP 和 TCP 53 端口。由于服务转换可能改变数据包路径，不同网络实现对 DNS 服务 ClusterIP 的处理并不完全相同。请查阅 CNI 文档，并从工作负载命名空间进行测试。仅为恢复 DNS 就允许访问宽泛的集群 CIDR，可能会重新开放通往无关服务的路径。

谨慎使用标签和命名空间选择器。匹配安全标签的命名空间选择器可能比不断变化的 Pod IP 地址列表更安全。标签本身必须受到管控，因为能够添加受信任标签的操作者可能扩大访问范围。只要有选择器可用，就避免依赖源 IP 来标识普通 Pod。对于外部地址范围，请记录其所有者以及维护变更的方式。云服务提供商的地址范围可能会变化，因此静态副本需要指定负责人和审核流程。

NetworkPolicy 并非完整的边界防火墙。它适用于涉及所选 Pod 的连接，而源自节点的流量有特殊处理方式。它不能替代节点防火墙规则、云安全控制，或对控制平面和元数据端点的限制。应使用多层控制覆盖不同的数据包来源和目的地。特别要验证工作负载无法访问云元数据服务，除非有记录在案的设计要求这样做。

### 分阶段推出策略，避免掩盖服务中断

在强制执行之前盘点流量。应用日志、CNI 流量可见性、服务依赖记录和受控测试窗口可以揭示所需的目的地。日志是证据，但不是完整规范：在短暂观察期内未出现的定时任务，可能仍有依赖项。为每项依赖指定负责人和用途。然后在试点命名空间或经过仔细挑选的一组工作负载中分阶段启用默认拒绝规则。

强制执行后，测试应用行为、DNS 解析、运行状况检查、遥测和故障处理。如果团队没有将请求阻断与策略变更关联起来，被阻断的请求可能看起来像应用故障。保留回滚路径，以便负责人调查期间恢复服务，但不要把回滚变成未记录的永久全允许规则。记录临时例外及其到期时间。

## 实际操作方式

薪资团队首先确认其 CNI 会强制执行 NetworkPolicy。团队使用 `app: payroll` 为应用 Pod 添加标签，并确认账本 Pod 在命名空间 `finance` 中使用 `app: ledger`。团队还会根据集群实际部署确认 DNS Pod 标签，而不是假定使用某个特定发行版。以下示例允许 DNS 和 TCP 8443 端口上的账本服务。应用之前，请将 DNS 选择器替换为经过验证的集群标签。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: payroll-egress
  namespace: payroll
spec:
  podSelector:
    matchLabels:
      app: payroll
  policyTypes:
    - Egress
  egress:
    - to:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: kube-system
          podSelector:
            matchLabels:
              k8s-app: kube-dns
      ports:
        - protocol: UDP
          port: 53
        - protocol: TCP
          port: 53
    - to:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: finance
          podSelector:
            matchLabels:
              app: ledger
      ports:
        - protocol: TCP
          port: 8443
```

团队只有在检查命名空间和 Pod 标签后才应用此策略。团队会检查对象及其选中的端点，然后从薪资 Pod 运行测试。DNS 查询应能正常工作。对账本文档所述端口的请求应能成功。对无关公共测试端点的请求应失败。团队还会测试工作负载重启，因为新建 Pod 必须具有相同标签并受到相同策略处理。

如果账本使用 Service，请验证 CNI 如何对 Service 流量和后端 Pod 应用策略。Kubernetes 策略通常选中 Pod 并作用于数据包路径，而不是 DNS 服务名称。测试应使用应用实际使用的相同地址和端口。如果策略意外阻断流量，请先检查选择器、解析出的 DNS 地址、CNI 状态和流日志，再扩大规则范围。只有在确定被拒绝的依赖项后，才添加精确例外。

| 控制措施 | 选中或观察的对象 | 适用场景 | 重要限制 |
|---|---|---|---|
| 命名空间默认拒绝出站流量 | 一个命名空间中的 Pod | 启动允许列表的推出 | 不会定义所需例外 |
| Pod 和命名空间选择器 | 通过标签标识的 Kubernetes 身份 | 内部服务路径 | 标签治理会影响边界 |
| IP 块和端口规则 | 地址范围和传输端口 | 稳定的外部端点 | 地址变更需要维护 |
| CNI 流量可见性 | 观察到的数据包决策 | 故障排查和发现 | 单靠观察不会强制执行策略 |
| 节点或云防火墙 | 主机或网络边界 | 节点流量和更广泛的边界防护 | 不能替代工作负载身份策略 |

:::warning 常见陷阱
- **假设策略对象会自行强制执行。** 确认当前 CNI 支持强制执行，并测试数据包的实际结果。
- **应用拒绝出站流量策略时未添加 DNS 规则。** 通过所需的传输协议允许访问实际 DNS 端点。
- **为修复一次失败调用而添加宽泛允许规则。** 确定目的地和端口，然后添加狭窄的例外。
- **使用未选中任何 Pod 的选择器。** 推出前检查运行中 Pod 的标签和策略所属命名空间。
- **将第二个宽松策略视为覆盖规则。** 被选中策略中的规则会累加，因此应移除或收窄宽泛授权。
- **假设 Pod 策略覆盖节点和控制平面流量。** 为 Pod 策略边界之外的路径添加主机和云控制措施。
:::

:::exam-lens 考试重点
- 说明为什么没有出站策略的命名空间默认允许出站流量。
- 确定出站隔离策略如何改变允许的连接集合。
- 引入默认拒绝出站规则时，明确保留 DNS 通信。
- 阅读选择器和端口，判断涵盖哪些工作负载和目的地。
- 识别 CNI 强制执行这一前提，并验证实际流量行为。
- 区分 Pod 出站规则与节点级和云网络控制措施。
:::

## 总结

- 只有策略为 Pod 选中出站流量时，NetworkPolicy 才会隔离其出站流量。
- 适用策略会将各自允许的连接合并。
- 对选中的 Pod，使用 Egress 策略类型且出站列表为空时，会拒绝新的出站流量。
- 引入默认拒绝出站规则后，需要显式添加 DNS 规则。
- CNI 必须强制执行策略，测试应覆盖允许和阻断的路径。
- 节点、控制平面和元数据路径需要 Pod 策略之外的适当控制措施。
