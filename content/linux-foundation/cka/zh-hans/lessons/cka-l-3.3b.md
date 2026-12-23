---
id: cka-l-3.3b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: zh-hans
title: "端点、headless Service 与 Service DNS 发现"
summary: "结合 EndpointSlices、就绪条件以及常规或 headless Service 的 DNS 记录诊断 Service 发现问题。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubernetes.io/service-name", "publishNotReadyAddresses"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/dns-pod-service/
    title: "DNS for Services and Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Headless Services", "SRV Records"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/
    title: "StatefulSets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["responsible for the network identity of the Pods", "serviceName"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default"]
---

:::brief 客户端可以解析 Service 但迁移仍然失败
ledger 团队需要两种访问服务器的方式：读取方使用稳定的 Service 名称，感知对端的维护任务需要发现各个 StatefulSet Pod。一次发布后，读取方仍能解析常用名称但遇到间歇性错误，而维护任务本期待看到一个仍在启动的对端节点。需要将 DNS 答案与后端就绪状态及应用状态分开排查。
:::

## 修改 DNS 之前先读 EndpointSlices

带选择器的 Service 由 Kubernetes 维护 EndpointSlices。每个 slice 描述后端地址及它们共享的端口信息。即使某个后端不应再接收新流量，它仍可能出现在对象中。请读取其条件并将地址与选中 Pod 核对。双栈 Service 可能同时包含 IPv4 和 IPv6 的 slice。命名 `targetPort` 在不同工作负载修订版上可能解析为不同端口号，因此即使在单地址族集群中也可能存在多个 slice。

| 端点字段 | 描述内容 | 下一步检查 |
|---|---|---|
| `addresses` | 后端地址 | Pod 身份、命名空间和预期地址族 |
| `ports` | slice 内条目共享的端口名称、编号和协议 | 容器进程与 Service 的 `targetPort` |
| `conditions.serving` | 当前提供服务的能力 | Pod 就绪状态及失败的具体检查 |
| `conditions.terminating` | 端点正在被移除 | Pod 删除与连接排空状态 |
| `conditions.ready` | 通常表示同时满足 serving 且未在 terminating | 是否存在修改就绪发布行为的 Service 设置 |

对于由 Pod 支撑的端点，`serving` 反映 Pod 的 Ready 条件，`terminating` 表示 Pod 带有删除时间戳。代理通常会避开 terminating 端点，但如果所有可用端点都在 terminating，仍可能使用同时满足 serving 和 terminating 的端点。`ready` 条件通常综合了 serving 和 terminating。设置了 `publishNotReadyAddresses: true` 的 Service 是重要例外，在 Pod 就绪前就可能显示 `ready: true`，这在一组 Pod 需要在就绪前互相发现对端时很有用。请结合应用的发现协议评估该设置，不要仅仅为了满足维护任务就修改常规读取方 Service。

可达的 ClusterIP 或成功的 DNS 响应都不能证明 Service 拥有就绪后端。相反，当 ledger 进程自己选举主节点时，Kubernetes 报告 Ready 也无法指明哪个 Pod 是主节点。成员关系或主节点状态应向应用查询。修改 Service 选择器必须基于工作负载标签和预期职责，而不能靠猜测哪个名称指向主节点。

## 对比虚拟 IP 与 headless 对端发现

下方 headless Service 改写自 [Kubernetes StatefulSet 示例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/#components)中的 Service，名称与标签对应本工单。前提是同一命名空间内已存在名为 `ledger` 的 StatefulSet，其 `spec.serviceName` 为 `ledger-peers`，Pod 模板标签匹配，且容器在 8080 端口上监听名为 `peer` 的端口。headless Service 不分配虚拟 ClusterIP，因此客户端可以直接发现其端点。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: ledger-peers
  namespace: finance
spec:
  clusterIP: None
  selector:
    app.kubernetes.io/name: ledger
  ports:
    - name: peer
      port: 8080
      targetPort: peer
```

在常见的 `cluster.local` 集群域名下，普通 Service `ledger-read` 的完全限定名 `ledger-read.finance.svc.cluster.local` 解析为其 Service IP 地址。而 headless 名称 `ledger-peers.finance.svc.cluster.local` 则解析为合格端点的 IP 地址。示例 StatefulSet 管理的 Pod 可拥有诸如 `ledger-0.ledger-peers.finance.svc.cluster.local` 的独立 DNS 名称。Pod 替换时 StatefulSet 会保留序号和网络身份，但更新后的 DNS 答案可能指向新 IP。Pod DNS 发布依赖 Service 和端点条件，解析器也可能短暂缓存成功答案或失败查询。

如果维护任务需要同时获取目标名称和端口，可使用命名 SRV 记录，格式为 `_port-name._protocol.service.namespace.svc.cluster-domain`。此处 `_peer._tcp.ledger-peers.finance.svc.cluster.local` 可返回对端端点记录。对于常规 Service，SRV 响应标识的是 Service 名称及其命名端口。选择连接哪个对端、是否重试以及如何识别主节点仍由应用决定。

## 判断发现流程的哪个环节出了问题

```oca-lab
{
  "id": "cka-l-3-3b-peer-discovery",
  "type": "branch",
  "title": "诊断缺失的 ledger 对端",
  "prompt": "常规 ledger Service 可以解析，但发现结果中缺少某个特定对端。请在每一层选择检查步骤。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "常规读取方 Service 解析为 ClusterIP。要排查为何缺少对端地址，应检查什么？",
      "choices": [
        {"label":"查询 headless 名称并检查其 EndpointSlices","next":"ready","verdict":"best","outcome":"slice 列出了该对端，但其 ready 为 false","explain":"读取方的 DNS 答案是另一个 Service 的地址，无法反映此 Pod 的就绪状态或对端地址发布情况。"},
        {"label":"因为缺少一个对端就重启 CoreDNS","verdict":"avoid","outcome":"根本原因仍不明确","explain":"单个对端缺失可能源于工作负载就绪状态。修改 DNS 基础设施前先检查所选端点。"}
      ]
    },
    "ready": {
      "prompt":"目标端点已存在但 Pod 尚未 Ready。管理员首先应该做什么？",
      "choices": [
        {"label":"查看 Pod 就绪条件及应用的就绪事件","verdict":"best","outcome":"可以区分启动缓慢与就绪检查失败","explain":"在改变发布行为之前，先确认对端协议是否明确需要发布未就绪的对端地址。"},
        {"label":"把常规读取方流量导向尚未就绪的对端","verdict":"avoid","outcome":"客户端可能收到错误","explain":"发布地址并不会让服务器自动具备处理读取请求的能力。"}
      ]
    }
  }
}
```

## 在与客户端相同的解析上下文中进行探测

[Kubernetes DNS 排障任务](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/)使用运行 `nslookup` 的 `dnsutils` Pod。以下只读命令假设 `finance` 命名空间内已有包含该工具的探测 Pod。请将集群域名替换为探测 Pod `/etc/resolv.conf` 中的实际后缀。

```bash
kubectl -n finance get endpointslices -l kubernetes.io/service-name=ledger-peers -o yaml
kubectl -n finance exec dnsutils -- nslookup kubernetes.default
kubectl -n finance exec dnsutils -- nslookup ledger-peers.finance.svc.cluster.local
kubectl -n finance exec dnsutils -- nslookup -type=SRV _peer._tcp.ledger-peers.finance.svc.cluster.local
```

用基线查询检查该 Pod 的解析器。如果基线成功而对端查询失败，核查确切的命名空间、Service 名称、集群域名和发布条件。如果答案包含目标 Pod 但任务无法连接，检查所选端点端口、应用健康状态以及针对该客户端的网络策略。在同一客户端上下文中做应用级检查以确认连通性，并在工单中保留查询名称、DNS 答案、匹配端点地址和本地应用结果。在集群外工作站看到的不同结果可能只是使用了不同解析器，未必是集群故障。

发布期间，在新 Pod 就绪前后分别采样。记录 Pod 名称、IP 和就绪原因，并与同一探测 Pod 的 headless 查询结果对比。新就绪的 Pod 可能先出现在 EndpointSlices 中，而解析器或客户端尚未刷新缓存答案。可以让客户端重试，或使用相同解析配置的新探测 Pod 重复查询。从不同命名空间反复查询短名称会因搜索后缀不同而混淆时序，对比两个客户端报告时应使用完全限定名称。

如果 Service 有多个 EndpointSlice，不要只看第一个。若发布期间新旧端点混杂导致读取方出错，请跨所有 slice 对比生效端口和就绪条件。只要各 Pod 的应用正确使用了命名容器端口，使用命名 `targetPort` 的 Service 在发布期间完全可以合法地指向不同端口号。但如果某个修订版只保留了正确端口名却让进程监听了其他端口，客户端就会看到间歇性错误。先核实请求时刻端点是否可用，再在获准客户端上单独验证响应。由于 DNS 记录和就绪条件仅描述网络目标与可用性而非协议状态，对端主节点身份仍需单独通过应用检查确认。

:::exam-lens 核对每个名称及其解析目标
常规 Service 通常解析为 ClusterIP，headless Service 暴露端点记录。将这些记录与选择器、EndpointSlice 条件和观察到的客户端流量进行对比。
:::
