---
id: cks-l-002
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.1
lang: zh-hans
title: 设计并验证最小权限流量
summary: 将应用依赖转换为明确的入站和出站规则，然后验证仍然可用的路径。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
  - 'There are two sorts of isolation for a pod: isolation for egress, and isolation for ingress'
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/network-policy-v1/
  title: NetworkPolicy API Reference (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicySpec provides the specification of a NetworkPolicy
  - NetworkPolicyIngressRule describes a particular set of traffic that is allowed to the pods matched by a NetworkPolicySpec's podSelector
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
一家零售公司将其结账服务、订单 API 和数据库拆分为 Kubernetes 工作负载。在一次安全审查中，数据库接受来自所有命名空间的连接，而结账服务依赖集群 DNS 服务和外部税务端点。管理员必须记录所需路径，应用有方向性的规则且不破坏名称解析，并测试从源到目标的完整请求流。
:::

## 需要了解的内容

### 从连接的两端建模

先列出依赖项，不要只根据应用程序图编写 YAML。对于每个流量路径，记录源工作负载、目标工作负载或地址、协议、目标端口以及原因。然后决定由哪一侧实施边界。数据库上的入站策略会限制哪些客户端可以连接。订单 API 上的出站策略会限制该服务可以向哪些位置发起连接。敏感服务通常需要这两种控制，但策略只覆盖其选定的方向。

Kubernetes 在 Pod 端点处评估 Pod 网络策略。要使 Pod 到 Pod 的连接成功，受出站隔离的源必须有适用的出站允许规则，受入站隔离的目标必须有适用的入站允许规则。允许连接的返回流量会被隐式允许。不要仅为了允许响应数据包而编写反向规则。反过来，如果目标入站流量受到限制，源端的出站许可也不会强制目标接受连接。

每个方向上，匹配策略中的规则是累加的。这不是按优先级排序的防火墙列表。较窄的规则不会取消其他位置的较宽权限。排查问题时，先确定选中的源 Pod 和目标 Pod，然后盘点适用于源出站流量和目标入站流量的所有策略。考虑测试时的标签；控制器可能会替换 Pod，如果模板已更改，新 Pod 的标签可能不同。

### 有意选择对端类型

规则对端可以标识 Pod、命名空间或 IP 块。对于仍在集群内的服务到服务路径，Pod 选择器很有用。如果标签受到治理，命名空间选择器则适用于稳定的命名空间信任边界。在单个对端条目中组合命名空间选择器和 Pod 选择器，会将匹配范围限制为：位于带有命名空间标签的命名空间中，且自身带有 Pod 标签的 Pod。若将它们列为单独的对端，则它们会成为可选条件，可能授予对所选命名空间中所有 Pod 以及本地命名空间中匹配 Pod 的访问权限。

IP 块适用于已知的外部地址范围或网络范围，但当地址会变化或被共享时，不能用它代替身份标识。Kubernetes NetworkPolicy 不提供域名规则。对于地址会变化的外部端点，需要采用托管方式来保持允许的地址范围为最新状态，或者单独记录出站网关或服务网格控制。不要通过查询主机名来臆造 IP 范围，并将其视为永久范围。

NetworkPolicy 规则中的端口是目标端口。如果已知依赖项，请明确写出协议和端口。没有端口的规则会允许所选对端的所有端口。将每个所需流量路径作为单独规则或经过仔细审查的列表列出，并通过注释或关联的变更记录在配置旁注明原因。这有助于下一位审查者区分必要的解析器路径和临时的宽泛例外。

| 要求 | 策略决策 | 验证问题 |
|---|---|---|
| 只有 API Pod 可以访问数据库 Pod | 按 Pod 身份和端口限制数据库入站流量 | 获准的 API Pod 能否连接，而测试 Pod 是否被拒绝？ |
| API Pod 可以调用外部服务 | 将 API 出站流量限制到受维护的网络范围和端口 | 目标范围是否为最新状态，且插件是否会强制执行该限制？ |
| 工作负载需要 DNS | 允许实际的解析器路径和所需的协议/端口 | 出站隔离后，名称查询是否正常？ |
| 另一个策略已经允许流量 | 审查所有匹配规则 | 哪个策略添加了意外权限？ |

### 保留运维依赖项

出站默认拒绝设计可能会中断的不只是应用请求。工作负载可能需要 DNS、指标、身份端点、软件包仓库或运行状况检查目标。Kubernetes 文档通过规则描述允许的流量，而实际解析器地址和实现取决于集群。请检查 Pod 的解析器配置和集群网络设置，不要假设所有集群都使用相同的 DNS 服务地址。如果解析器和工作负载需要，请同时纳入 UDP 和 TCP 行为，然后在应用最终策略后从 Pod 测试名称查询。

NetworkPolicy 的标准 API 不提供通用的集群范围默认策略。命名空间级别的空 Pod 选择器可以选择一个命名空间中的所有 Pod，但不会自动覆盖未来的命名空间。需要组织范围默认策略的团队必须使用受支持的平台功能、策略控制器或准入工作流，并记录这一单独控制。不要将 `default` 命名空间中的策略误认为集群范围的防护措施。

## 实际工作方式

零售团队决定分别隔离数据库入站流量和结账服务出站流量。策略推出之前，团队会在运行中的工作负载上验证标签：订单服务 Pod 上的 `app=orders-api`，以及数据库 Pod 上的 `app=orders-db`。以下数据库策略允许来自 `retail` 命名空间中 API Pod 的 TCP 5432 流量。命名空间选择器使用 Kubernetes 命名空间名称标签，Pod 选择器则将来源范围缩小到 API 层。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: orders-db-ingress
  namespace: retail
spec:
  podSelector:
    matchLabels:
      app: orders-db
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: retail
      podSelector:
        matchLabels:
          app: orders-api
    ports:
    - protocol: TCP
      port: 5432
```

API 团队会在应用出站策略之前单独记录出站需求。只有在检查集群的 DNS 配置以及插件对 IP 块的处理方式之后，才会纳入数据库路径、解析器路径和外部税务服务路径。对于获准访问数据库 Pod 的示意性出站规则，可以使用相同的命名空间和 Pod 选择器模式。基于 IP 的外部路径必须使用组织提供的当前税务服务网络范围，不能使用臆造的 CIDR。在获知权威范围之前，应保持示例不完整；发布猜测的地址会造成虚假的安全边界。

在受控环境中逐步推出。先捕获基线测试结果：API 到数据库的连接成功，无关测试 Pod 在限制前可以连接数据库，API 名称查询成功，税务服务调用成功。应用入站规则，然后重复数据库测试。预期结果是 API 连接仍然可用，而无关客户端被阻止。只有在添加经过审查的依赖项后，才应用出站隔离。从替换后的 API Pod 测试 DNS、数据库访问、税务服务访问以及无关的出站目标。从特权节点或 `hostNetwork` Pod 执行的测试可能无法代表普通 Pod 流量；请使用普通工作负载 Pod，并记录任何特殊情况。

使用 Kubernetes 检查命令验证对象意图，但不要将其作为强制执行效果的唯一证据。`kubectl get networkpolicy -n retail -o yaml` 显示已存储的规则。`kubectl get pods -n retail --show-labels` 和 `kubectl get namespaces --show-labels` 显示选择器输入。连通性测试可以确认插件实际观察到的行为。如果策略或 Pod 更改后测试结果立即不一致，请考虑插件传播情况，并在控制平面和数据平面收敛后再次测试。不能仅仅因为清单已被接受就关闭变更。

:::warning 常见问题
- **只检查目标规则。** 如果源或目标任一侧受到隔离，请验证源出站规则和目标入站规则。
- **无意间分别编写选择器。** 如果两个条件都必须匹配，请将命名空间和 Pod 选择器放在同一个对端条目中。
- **假设可以在 `ipBlock` 中放入主机名。** 请维护权威地址范围，或使用单独的受控出站机制。
- **在出站默认拒绝时忘记名称解析。** 检查 Pod 解析器配置，并在应用完整策略后测试 DNS。
- **期望后续策略撤销允许规则。** 由于规则是累加的，请删除或缩小贡献宽泛权限的策略。
- **将成功应用策略视为连通性测试。** 通过实际网络插件验证预期允许和拒绝的路径。
:::

:::exam-lens 考试重点
- 沿着源出站隔离和目标入站隔离追踪 Pod 到 Pod 的连接。
- 将组合的 Pod 和命名空间选择器理解为一个对端条件。
- 根据依赖项，在基于选择器的对端和受维护的 IP 范围之间进行选择。
- 识别出站限制可能破坏的依赖项，包括 DNS。
- 解释为什么必须分别验证 NetworkPolicy 对象和运行时强制执行效果。
:::

## 案例证据与处理

首次拒绝报告后，应用负责人提供了流量表：API Pod 接受来自 gateway 命名空间的 TCP 8443 流量，通过集群 DNS 解析服务名称，并向收集器发送审计事件。该表并不能证明这些命名空间中的每个 Pod 都应获得访问权限。将每项依赖转换为范围明确的对端和端口规则，并确认工作负载是发起连接还是接收连接。逐项测试必需流量，包括来自无关命名空间的负向测试。连接失败时，先比较源端出站隔离和目标端入站隔离，再编辑策略。还要确认 Service 选中的端点 Pod 带有策略预期的标签。每次只更改一条规则，并在变更记录中保留前后结果。这样可以区分缺少允许规则与选择器不匹配，避免用宽泛的命名空间例外解决单一故障。

:::predict 网关能通过 TCP 8443 访问 API，但启用出站隔离后 API 名称解析失败。在开放宽泛的出站流量前，应验证哪项依赖？
检查 API Pod 的出站策略是否允许访问集群 DNS Pod 以及所需的 DNS 传输，并确认本集群实际 DNS Pod 的标签和命名空间。从工作负载内部测试名称解析，然后只保留必需的 DNS 允许规则。
:::

```oca-lab
{
  "id": "cks-l-002-network-flow-branch",
  "type": "branch",
  "title": "排查最小权限网络流量故障",
  "prompt": "根据案例证据选择受控的管理响应。",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "网关无法通过 TCP 8443 访问 API Pod。目标 Pod 已隔离入站流量，且网关没有出站策略。",
      "choices": [
        {
          "label": "添加一条入站规则，允许所有命名空间访问 API 的所有端口。",
          "verdict": "avoid",
          "outcome": "无关客户端也会获得访问权限。",
          "explain": "工单仅涉及一个网关和 TCP 8443。全面放行会掩盖选择器或端口的错误。"
        },
        {
          "label": "将 API 入站对端选择器与网关的命名空间和标签进行比较，然后检查所有选择 API Pod 的策略。",
          "next": "verify",
          "verdict": "best",
          "outcome": "可定位目标端规则。",
          "explain": "此处网关没有出站限制。检查 API 入站规则是否允许该命名空间和 Pod 标签的组合。"
        }
      ]
    },
    "verify": {
      "prompt": "选择器匹配，但流量仍然失败。如何验证剩余原因？",
      "choices": [
        {
          "label": "分别执行允许和拒绝的连通性测试，并确认网络插件确实执行策略。",
          "verdict": "best",
          "outcome": "可验证预期流量边界。",
          "explain": "用网关和未获准的来源测试同一端口。若两者均成功，需检查策略执行情况。"
        },
        {
          "label": "将 kubectl apply 成功视为证明并关闭事件。",
          "verdict": "avoid",
          "outcome": "数据路径仍未经测试。",
          "explain": "对象通过 API 校验并不能说明网络插件已执行规则。"
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## 总结

- 定义入站和出站权限之前，先构建依赖矩阵。
- 两端都受到隔离时，连接可能需要两端都授予权限。
- 对端选择器、命名空间标签、IP 块、协议和端口共同定义边界。
- 标准 NetworkPolicy 规则会累加权限，因此必须从源头修正宽泛授权。
- 在受控测试中确认解析器需求、插件支持情况以及允许和拒绝的流量路径。
