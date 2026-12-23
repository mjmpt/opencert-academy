---
id: cka-l-3.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: zh-hans
title: "NetworkPolicy：选择 Pod 并允许流量"
summary: "使用 Pod 和命名空间选择器、ingress 与 egress 规则以及端口规范来定义 NetworkPolicy。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Network policies do not conflict", "Targeting a Namespace by its name", "implicitly allowed"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["access-nginx", "Define access label and test again"]
---

:::brief 允许账单 API 访问数据库
账单数据库运行在 `billing-data`。其负责人希望 TCP 5432 仅对 `billing-api` 命名空间中的账单 API Pod 可达。API 命名空间中的维护 Pod 以及 `development` 命名空间中具有相同标签的 Pod 必须仍被排除在允许源之外。请设计该策略并验证生效规则与这些对端要求一致。
:::

## 确定被选中的 Pod 和隔离方向

NetworkPolicy 只选择其所在命名空间内的 Pod。顶层的 `spec.podSelector` 指定受该策略控制流量的目标 Pod；没有标签条件的选择器会选中该命名空间中的全部 Pod。如果要控制进入账单数据库的 ingress 流量，就在数据库命名空间创建策略并选中数据库 Pod，把源命名空间选择器写在 ingress 规则的对端定义内。

ingress 和 egress 隔离相互独立。只要有任何适用 NetworkPolicy 声明了某个方向，Pod 就在该方向上被隔离。不包含任何 ingress 规则的 ingress 策略不会添加任何允许项，但另一条适用策略仍可能允许该流量。生效的允许集合是该方向上所有适用策略规则的并集。后创建的策略不会覆盖已有允许项。在用新策略定义排他客户端集合之前，务必先检查现有策略。

对于新连接，需要分别评估源端的 egress 和目标端的 ingress。未被隔离的方向不受 NetworkPolicy 限制；在被隔离的方向上，至少要有一条适用规则允许该连接。已允许连接的回复数据包可以直接返回，无需专门再写允许规则。而由数据库主动发起的另一条连接属于相反方向的新判定。

这种防护依赖强制执行 Kubernetes NetworkPolicy 的网络插件。对象被 API 接纳与规则实际下发发生在不同的时间点。策略控制的是网络层对端与传输层端口，流量到达后的数据库用户权限仍由应用认证来强制。[Network Policies 参考](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/)说明了两个方向的隔离、强制前提以及 Kubernetes 定义的传输行为。

## 同时要求命名空间标签和 Pod 标签匹配

官方的 [NetworkPolicy 对端示例](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors)在同一个对端列表项内同时放置命名空间选择器和 Pod 选择器。下方示例沿用该结构以及文档化的命名空间名称标签。将两个选择器放在同一对端条目下，并确认源 Deployment 的 Pod 模板标签与打算使用的线上标签一致。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-billing-api-to-db
  namespace: billing-data
spec:
  podSelector:
    matchLabels:
      app: billing-db
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: billing-api
          podSelector:
            matchLabels:
              app: billing-api
      ports:
        - protocol: TCP
          port: 5432
```

Kubernetes 会自动为每个 Namespace 设置不可变的 `kubernetes.io/metadata.name` 标签，可用于按名称选择命名空间。同一对端内的两个条件必须同时满足。只含 Pod 选择器的对端会选中策略所在命名空间内的匹配 Pod；只含命名空间选择器的对端会包含匹配命名空间中的所有 Pod。如果把两个选择器拆成独立的列表项，它们就会变成备选关系，从而扩大预期允许范围。

本例中的单条 ingress 规则同时限定了源端与端口：连接必须来自所选对端并访问目标数据库 Pod 的 TCP 5432 端口。这里的端口指目标监听端口，而不是客户端的临时源端口。本例假设获准的数据库路径在 5432 端口到达 Pod，且网络实现按预期处理其 Service 路径上的策略。测试线上 Service 路径时请保留数据库正常的 TLS 和认证要求。

| 隔离实验中的源端 | 目标 | 该规则增加的效果 |
|---|---|---|
| `billing-api` 中带 `app=billing-api` 标签的 Pod | 目标 DB Pod 的 TCP 5432 | 增加 ingress 允许 |
| `development` 中带相同标签的 Pod | 目标 DB Pod 的 TCP 5432 | 不增加允许 |
| `billing-api` 中带其他标签的维护 Pod | 目标 DB Pod 的 TCP 5432 | 不增加允许 |
| 正确的 API Pod 使用其他 TCP 端口 | 目标 DB Pod 的其他端口 | 不增加允许 |

上表仅反映示例规则本身的贡献；另一条 ingress 策略仍可能在没有本规则的情况下放行其中某一行。此外，在官方 ingress 模型下，选中的数据库 Pod 也可以接收来自其所在节点的流量。因此请从普通工作负载 Pod 发起应用对比检查，避免误用节点本地流量作对照。

在引入第一条隔离目标的策略前，记录还有哪些其他应用依赖该目标。如果既有客户端此前依赖无限制的 ingress，即使狭窄的允许规则也会影响可用性。在预发设计中盘点定时备份任务、其他 Pod 的健康探针以及获准维护客户端。如果还需要其他客户端，把它们的准确源标签和目标端口纳入约定策略集。每新增一条规则都会扩大所选服务器的允许集合。一条不写对端也不写端口的 ingress 规则会在该方向放行所有对端和端口；而选中服务器却不写任何 ingress 规则的策略不增加任何允许项。这两种清单形态的效果截然不同。

## 检查生效策略与相关对端

在启用强制执行的预发集群中使用代表各源端的测试对象。保存清单前先核对预期的源和目标标签。官方 [Declare Network Policy 任务](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#define-access-label-and-test-again)分别从无标签客户端和有标签客户端进行测试。对比时保持获准端口和步骤完全一致。以下命令以只读方式查看标签和当前相关策略。

```bash
kubectl get namespaces billing-api billing-data development --show-labels
kubectl -n billing-data get pods -l app=billing-db --show-labels
kubectl -n billing-api get pods -l app=billing-api --show-labels
kubectl -n development get pods -l app=billing-api --show-labels
kubectl -n billing-data get networkpolicies -o yaml
kubectl -n billing-api get networkpolicies -o yaml
```

经评审应用到预发环境后，读取已保存的策略，并从获准客户端测试预期数据库操作。对于应拒绝的场景，使用新连接进行测试。变更对变更前已建立连接的影响取决于具体实现，旧会话可能会掩盖强制效果。同时记录一次预期成功的请求和一次预期失败的传输测试，再通过数据库自身指标和应用行为确认其健康。如果获准客户端无法访问数据库，核查其命名空间是否已隔离 egress 以及是否有策略放行该目标。在保留 API 工作负载的 DNS 及其他既有要求前提下，仅修改证据支持的约束范围。

下一次发布后，对比数据库 Pod 模板与已生效标签。如果服务器的顶层选择器不再匹配替代 Pod，该策略就会停止作用于它们。在常规变更验证中复查两个预期被拒绝的用例。留存的证据应表明获准调用方持续正常，且约定源集之外的对端无法建立被测连接。

:::exam-lens 从被选中的 Pod 向外阅读策略
先看对象的命名空间、顶层选择器和方向。ingress 对端可以在同一列表项内同时组合命名空间选择器和 Pod 选择器。评估连通性时检查两侧规则的生效并集。
:::
