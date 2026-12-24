---
id: cka-l-5.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: zh-hans
title: "排查 Service 和网络路径"
summary: "系统地依次排查 DNS、端点、选择器、端口和 kube-proxy 层面的 Service 故障。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["targetPort", "EndpointSlices"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["publishNotReadyAddresses", "serving"]
---

:::brief Service 名称可以解析但应用没有响应
reports API 能通过本地 readiness 探针。一次 Service 清单更新后，另一个命名空间的调用方遇到了连接失败。之前的发布还修改了容器的命名端口。需要确定故障发生在名称解析、后端选择、后端连通性还是 Service 转发层面。
:::

## 从受影响的客户端复现问题

记录客户端 Pod、命名空间、节点、Service 主机名、协议和目标端口。优先使用同一个调用方。管理员笔记本电脑的 DNS 配置可能不同，也可能没有通往集群地址的路由。即使另一个命名空间里有一个正常的诊断 Pod，它受到的 NetworkPolicy 处理也可能不同。请从身份和流量路径与故障场景匹配的获准客户端执行只读检查。获取 API 中的 Service 对象，确认对外公布的端口和地址。[Debug Services 排查流程](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/)也使用 `hostnames` Service 演示了相同的步骤。

```bash
kubectl -n reports get service reports-api -o yaml
kubectl -n clients exec report-client -- nslookup reports-api.reports.svc.cluster.local
```

该示例假设集群域名为 `cluster.local` 且客户端镜像已包含 `nslookup`。请从配置或客户端解析器设置中获取实际的集群 DNS 后缀。将返回地址与预期 Service 地址进行对比。普通 ClusterIP Service 的 DNS 响应只能证明名称可以解析，后端就绪状态和应用响应仍需分别确认。

如果短名称失败而完全限定域名成功，在修改 CoreDNS 之前先检查命名空间和搜索列表。示例中客户端位于 `clients`，Service 位于 `reports`。从两个命名空间测试非限定名称可能会选中不同的 Service 或得到不同结果。如果两者都失败，从同一客户端测试已知的内部 DNS 名称并排查 DNS 路径。

## 顺着选择器检查 EndpointSlices

Service 的选择器决定了 EndpointSlice 控制器为该 Service 纳入哪些 Pod。不要假定它与 Deployment 名称相同，应使用线上的实际选择器。请整体查看所有相关的 EndpointSlice。大型 Service、不同地址族或不同的解析后目标端口都可能导致存在多个 slice。[官方流程中的 slice 查询](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices)按 Service 名称标签过滤。下方示例仅将命名空间、Service 名称和工作负载标签替换为故障工单中的值。

```bash
kubectl -n reports get pods -l app=reports-api -o wide --show-labels
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
```

第一条查询假设线上 Service 选择 `app=reports-api`；如果不同，请使用记录到的实际选择器。某个 Pod 可能出现在 API 中并通过自身控制器的检查，但并不匹配该 Service。如果 slice 存在却没有可用后端，需对比匹配的 Pod、就绪状态和端口解析情况。[EndpointSlices 参考文档](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/#conditions)分别说明了 serving、terminating 和 ready 状态。不要把每个发布出来的地址都视为同等可用，应查看具体后端的条件。配置为发布未就绪地址的 Service 在端点就绪行为上有所不同。

当 `targetPort` 是字符串时，将其与选中 Pod 的容器端口名称及解析后的 slice 端口进行对比。在发布期间，同一个名称可能在不同 Pod 版本上解析出不同的端口号。确认应用实际监听的端口以及对应 slice 是否携带了这些端口。当 `targetPort` 是数字时，将其与监听套接字及协议进行对比。另一个端口上的就绪检查成功，并不代表业务流量端口配置正确。

:::predict Service 对外暴露端口 80，选中的后端报告端口 8080。直接测试 Pod IP 时应使用哪个端口？
直接使用 Pod IP 的 `8080` 端口，连接应用的监听器。`80` 是 Service 入口端口，Kubernetes 在这条路径上把请求转发到选中的后端。
:::

## 用同一请求对比后端路径与 Service 路径

官方示例分别探测 Service 的入口端口和单个后端的端口。下方展示了来自获准客户端的对比请求。请用作用域测试中返回的实际 Pod 和 Service 地址替换示例值。使用无害的应用健康检查路径以及包含 `curl` 的客户端镜像。

```bash
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://10.96.14.20:80/health
kubectl -n clients exec report-client -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

| 同一客户端的结果 | 下一步应收集的证据 |
|---|---|
| DNS 失败但 Service IP 成功 | 客户端解析器、DNS Service、DNS 可达性和命名空间搜索配置 |
| 合格后端在解析后的端口失败 | 应用监听地址、端口、协议以及获准的 Pod 网络路径 |
| 后端 IP 成功但 Service IP 失败 | Service 端口、slice、流量策略、客户端节点和实际的 Service 实现 |
| 内部路径成功但外部路径失败 | 外部监听器、健康检查以及通往集群入口的路径 |

直接请求 Pod 会改变目标地址，且在 Service 做了端口映射时也会改变端口。因此 NetworkPolicy 和实现相关的转换可能让结果不同。请使用相同的应用路径进行测试，并在选择协议时考虑 Service 特有的 TLS 或虚拟主机要求。不要根据单个 Pod 的结果就得出整个集群的结论。如果是间歇性故障，应对比失败的后端和预期健康的后端。

记录请求是超时、连接失败还是返回了带详情的应用状态码。有效的 HTTP 响应说明请求已到达 HTTP 监听器。404 可能指向错误的健康路径或虚拟主机，503 可能来自后端或代理。结合响应内容和服务端请求证据判断由哪个组件返回。curl 的 `-f` 参数会将 HTTP 错误视为失败，因此在需要区分时应单独记录实际状态码。如果获准的健康端点不做认证，它只能验证该健康路径，随后仍需使用预期账号和请求参数验证原始操作。

在滚动更新期间，注明副本切换前的采样是否对应与后续请求相同的 EndpointSlice 成员。单个后端成功并不能证明所有合格后端都在映射端口上监听。如果两个版本仍在提供服务，请分别测试。

## 限定转发层诊断范围并验证修复

只有在检查完 Service 和 slice 状态后，才应进一步排查其转发实现。官方指南也涵盖使用 kube-proxy 的集群。某些部署使用其他组件实现 Service 转发，因此应依据集群配置确认实际实现。如果只有单个节点出现失败，核实客户端所在位置，并在身份、DNS、策略和工作负载相近的另一节点上重复允许的检查。在将依赖位置的路由视为异常前，先查看本地流量策略。围绕缩小后的范围核查组件状态和日志。

如果发布引入了 Service 端口错误，请通过源清单修复预期配置。确认生效的 Service 和所有相关 EndpointSlice 都已与监听端口一致。然后从原始客户端用原始 Service 名称重发完全相同的失败请求。如果问题出现在流量分发过程中，应验证多个合格副本。仅靠名称解析成功或 Pod 就绪无法关闭一个失败的应用请求工单。

:::exam-lens 区分 Service 端口与后端端口
读取线上 Service 和 slice。从受影响的客户端分别测试后端和 Service，使观察到的失败准确指向路径中的正确环节。
:::
