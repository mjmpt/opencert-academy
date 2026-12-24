---
id: cka-l-3.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.1]
lang: zh-hans
title: "Pod 间连通性与集群网络模型"
summary: "跟踪容器、Pod 与 Service 的流量路径，并验证客户端可以依赖的地址。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/
    title: "Services, Load Balancing, and Networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["without the use of proxies or address translation"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods, networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["share an IP address and port space"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["ephemeral resources", "logical set of endpoints"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service work by IP?", "Are the Pods working?"]
---

:::brief 工作节点仍在连接已退役的 Pod 地址
一次发布期间，reporting API 被迁移到了另一节点。一个工作进程仍在尝试连接昨天记录的旧 Pod 地址。API 的新 sidecar 可以通过回环地址访问应用。需要在相关网络路径上定位客户端与监听器，对比直连后端请求与 Service 请求，并在副本变化后验证恢复。
:::

## 区分 Pod 网络命名空间与 Kubernetes 命名空间

容器加入其所属 Pod 的网络命名空间，同一 Pod 内的其他容器也共享该网络命名空间，包括 Pod 地址、网络接口和端口空间。当 sidecar 与应用运行在同一个 Pod 中时，sidecar 可以向 `127.0.0.1` 上的应用监听器发请求。如果同一 Pod 中的两个容器都尝试绑定相同的地址、协议和端口，进程通常会争用同一套接字。而两个独立的普通 Pod 则可以各自绑定自己的 8080 端口。

Kubernetes 命名空间用于组织 API 对象并限定 Service 选择器等操作的作用域，并不会为其中的所有 Pod 创建公共回环接口。如果团队把 sidecar 拆分到另一个独立部署的 Pod 中，即使仍保留在同一 Kubernetes 命名空间，工作进程与 sidecar 也无法再通过回环互访容器。它们需要可达的网络地址以及绑定到该地址的监听器。

在解读迁移问题前，先检查进程实际绑定的地址。仅配置为监听 Pod 本地回环的应用，在客户端位于其他 Pod 时可能需要显式配置监听器与获准的网络路径。

把回环当成证据前，先查看已生效的 Pod。它可能单独有一个仅绑定回环的监听器。请单独测试发往 Pod IP 的流量。设置了 `hostNetwork: true` 的 Pod 会使用节点网络命名空间，并可能与节点上的其他进程共享端口，仅在组件确实需要且环境允许时才使用该模式。[Pod 网络参考](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/#pod-networking)说明了普通 Pod 内的通信方式。

## 区分后端地址与稳定的 Service 路径

根据 [Kubernetes 网络模型](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/#the-kubernetes-network-model)，普通 Pod 在每个受支持的地址族中拥有地址，Pod 网络可以在不同节点的 Pod 之间路由，而无需将每个容器都映射到节点端口。连通性由网络实现提供，它可以在节点之间使用路由链路或隧道，同时保留 Pod 的网络身份。NetworkPolicy 和基础设施控制可以限制特定客户端的通信，且该 IP 不必在集群外部可达。

替代 Pod 可能会被分配到新的地址，而现有 Pod 内单个容器的重启可以在不更换 Pod 的情况下发生。请将 Pod UID、节点位置、当前 Pod IP 和容器重启次数作为独立证据对待。即使两次看到相同的 Pod 名称，也应先检查 UID 再假定它是同一个 Pod，因为部分控制器在替换后会复用可预测的名称。

普通 ClusterIP Service 在其选中后端变化时提供稳定的集群内地址和 DNS 名称。`targetPort` 映射到后端监听器，而 Service 端口供调用方使用。Service 的选择器匹配其所在命名空间的 Pod 标签。如果网络允许，其他命名空间的工作进程仍可通过完全限定名称访问该 Service。更换响应请求的 Pod 通常只会改变相关 EndpointSlices，而不会改变工作进程配置的名称。

| 工单中的连接 | 目标地址 | 提供的证据 |
|---|---|---|
| 同一 Pod 内 sidecar 到应用 | 应用监听端口的回环地址 | 应用在共享网络命名空间内有响应 |
| 工作进程到当前后端 | Pod IP 及解析后的后端端口 | 特定远端进程与被测 Pod 路径有响应 |
| 工作进程到 ClusterIP Service | Service IP 或 Service DNS 名称与 Service 端口 | 该客户端路径的发现与转发正常 |
| 集群外部客户端 | 部署授权的入口 | 集群边缘与暴露路由能够处理该请求 |

:::predict 两个报表 Pod 都使用 8080 端口。为什么它们可以同时在同一个节点上健康运行，而同一个 Pod 内的两个容器却可能在该端口冲突？
不同 Pod 拥有各自的网络命名空间和 Pod IP，因此两者都可以绑定 `8080`。同一个 Pod 内的容器共享 IP 地址和端口空间。如果第二个容器尝试绑定同一地址和端口，它可能无法启动监听。
:::

## 改写官方 hostnames 连通性检查

[Debug Services 排查流程](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#are-the-pods-working)会在把故障归因于 Service 转发前先直接测试单个后端。本工单同样从镜像包含 `curl` 的获准工作进程执行相同对比。示例中的 Pod 和地址仅作演示，请先获取实际的 Pod 与 Service 地址，并从 API 读取 Service 端口及对应的 slice 端口。

```bash
kubectl -n reports get pods -l app=reports-api -o wide
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

该示例直连地址使用 IPv4，并假设集群 DNS 域名为 `cluster.local`。URL 中的 IPv6 字面量需要用方括号括起。工单中 Service 自身端口为 80，选中 Pod 的监听端口为 8080。同时改变目标与请求路径会增加定位意外结果的难度。请在两次测试中使用相同的健康检查路径与协议，并确认端点允许该客户端身份以及任何 Service 级别的 HTTP 主机配置。

如果后端路径有响应而 Service 流量失败，检查 slice 选择、Service 端口和 Service 转发路径。如果 Service IP 可用而完全限定名称失败，检查该工作进程的名称解析。如果直连 Pod IP 失败，可能的原因仍在监听器、网络策略和 Pod 路由。单个后端成功无法验证全部 CNI 路径或该 Service 的其他后端。若故障看似与节点相关，从受影响节点和可比节点上的客户端收集同样证据，并记录其标签和地址。

## 通过常规发布验证稳定发现

将工作进程配置更新为目标 Service 名称和端口。确认修正后的工作进程发出已知请求，并将响应和应用记录与之前的失败示例对比。在下一次获准的测试发布期间，观察新旧 Pod 名称、UID 和端点变化，而 Service 地址保持稳定，并在端点成员变更后再次验证。旧地址可能被重新分配给其他 Pod，因此把已验证的后端 IP 作为永久配置可能会在日后连到无关监听器。诊断记录中应将当前后端地址与时间戳及对象身份一并保存。

如果客户端需要各个副本的身份而不是单个 Service 地址，可结合应用设计考虑文档中的 headless Service 行为。那是另一种发现契约，可以返回后端地址。对于本工单，由于每个就绪的 reporting API 副本都能处理相同请求，普通 ClusterIP Service 最为合适。

:::exam-lens 选择与被测路径匹配的目标
回环地址用于验证 Pod 内连接，当前 Pod 地址用于检查单个后端，Service 名称和端口才是该应用面向客户端的稳定目标。
:::
