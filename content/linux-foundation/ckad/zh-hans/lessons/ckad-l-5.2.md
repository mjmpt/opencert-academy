---
id: ckad-l-5.2
exam: ckad
lang: zh-hans
title: 通过 Service 暴露和排查应用
summary: 使用 Service 实现稳定发现，并追踪端点、选择器和端口故障。
---

## 场景

一个零售团队部署了包含三个副本的结账应用。滚动更新期间，Pod 会获得新的 IP 地址，但一个内部客户端仍指向配置文件中保存的旧 Pod 地址。值班管理员需要一个稳定的集群内端点，并且必须确定为什么当前 Service 没有可用后端。修复必须在替换 Pod 时保留应用的端口映射。

## 您需要了解的内容

### Service 为客户端提供稳定端点

Kubernetes Service 定义一组逻辑后端以及访问它们的方式。对于常见的基于选择器的 Service，Kubernetes 会持续评估匹配的 Pod，并在 EndpointSlice 中记录后端地址。客户端使用 Service 名称及其公开端口，而无需跟踪各个 Pod 地址。这样，客户端配置便与副本数量和 Pod 替换过程分离。

Service 对象不会让应用开始监听某个端口。容器进程必须绑定预期端口，并且 Service 的 target port 必须指向该监听端口。即使没有匹配的 Pod，Service 仍然可以有效存在，但其 EndpointSlice 中可能没有就绪的后端地址。应分别诊断选择、就绪状态和端口映射，不要把 Service 对象本身当作应用可访问的证明。

在同一命名空间内，客户端通常可以通过 Service 名称访问它。跨命名空间的客户端需要使用包含 Service 和命名空间的完整 DNS 名称。对于普通的 ClusterIP 类型，集群 DNS 会将该名称解析为 Service 虚拟 IP。DNS 名称解析成功和应用流量成功是两项独立检查：名称可以成功解析，但目标可能没有端点，或者应用可能拒绝请求。

### Service 类型描述暴露方式

`ClusterIP` 是默认类型，它会在集群内部暴露一个虚拟 IP，适用于 Pod 之间的应用流量。`NodePort` 会在每个节点上暴露一个端口，并且同样基于集群 Service 的行为。`LoadBalancer` 会通过环境中可用的实现请求外部负载均衡器。具体的外部行为取决于集群提供商或负载均衡器实现。`ExternalName` 通过 DNS 将 Service 名称映射到一个 DNS 名称，不会将流量代理到选定的 Pod。

根据需要连接的客户端选择类型。仅供应用 Pod 使用的数据库通常需要内部 ClusterIP。需要外部客户端访问的服务，在支持的环境中可以使用 LoadBalancer。NodePort 可用于特定环境，但暴露节点端口不能代替应用身份验证或网络控制。无头 Service 将 `clusterIP: None`，不使用虚拟 IP；DNS 会返回后端地址，通常用于对等节点发现。它的行为不同于常见的单一虚拟端点。

### 选择器和端口将抽象连接到 Pod

选择器用于匹配 Pod 标签。选择器不匹配是后端集合为空的最常见原因之一。请将 Service 选择器与实际标签进行比较，不要依赖 Deployment 名称，也不要依赖您从以前的清单中记住的标签。就绪状态同样重要：普通 Service 流量所用的端点与 Pod 就绪状态相关联。即使标签匹配，如果应用未就绪，也可能没有可用后端。

Service 的 `port` 是客户端访问 Service 时使用的端口。`targetPort` 是每个后端 Pod 上的目标端口；如果省略，它默认使用 Service 端口。`protocol` 默认是 TCP。可选的 `nodePort` 用于 NodePort 和 LoadBalancer 暴露，其分配或指定必须符合集群文档规定的约束。命名目标端口允许 Service 引用命名的容器端口，这有助于在不同部署间清晰表达端口映射。

例如，客户端可以连接 Service 的 80 端口，而 Web 进程监听容器的 8080 端口。Service 会将流量从 `port: 80` 转发到 `targetPort: 8080`。混淆这些字段会导致连接失败，即使端点存在也是如此。请同时检查进程监听端口、容器端口声明以及 Service YAML；声明 `containerPort` 只是记录端口信息，本身不会启动监听进程。

### EndpointSlice 是有用的证据

EndpointSlice 表示与 Service 关联的网络端点。对于较大的端点集合，它比单个旧版 Endpoints 对象更具扩展性。排查流量时请检查 EndpointSlice。如果没有切片或没有地址，请检查 Service 选择器和命名空间。如果出现地址，但就绪条件表明它们尚未就绪，请检查 Pod 就绪状态和应用健康状况。如果存在就绪地址，请接着排查目标端口、监听进程、网络策略、DNS 和客户端协议。

在适当的设计中，不带选择器的 Service 可以与手动管理的 EndpointSlice 配合使用，包括后端位于集群外部的情况。这种方案要求运维人员维护端点数据。它不同于由选择器驱动的 Service，后者由 Kubernetes 根据匹配的 Pod 推导端点。不要期待无选择器的 Service 自动发现 Pod 端点。

## 实际工作方式

结账 Pod 带有 `app: checkout` 标签，并通过 TCP 8080 端口监听。创建一个端口为 80 的内部 Service，并将其指向目标端口 8080。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: retail
spec:
  type: ClusterIP
  selector:
    app: checkout
  ports:
    - name: http
      protocol: TCP
      port: 80
      targetPort: 8080
```

检查对象、选择器当前匹配的对象以及 EndpointSlice。然后使用客户端 Pod 镜像中可用的工具，测试名称解析和应用响应。

```bash
kubectl get service checkout -n retail -o yaml
kubectl get pods -n retail -l app=checkout --show-labels
kubectl get endpointslices -n retail -l kubernetes.io/service-name=checkout
kubectl describe service checkout -n retail
```

如果选择器没有返回 Pod，请在确认目标工作负载后修复标签或选择器。如果 Pod 匹配但尚未就绪，请检查就绪条件和探针配置。如果存在就绪端点，请确认进程正在监听 8080，并且 Service 将流量发送到该端口。如果路由看起来正确，请检查适用的 NetworkPolicy 以及客户端的命名空间和名称。按此顺序排查可以缩小故障范围，无需猜测并更改暴露类型。

| Service 形式 | 客户端路径 | 典型用途 |
|---|---|---|
| ClusterIP | 内部虚拟 IP 和 DNS 名称 | 仅限集群内部的应用通信 |
| NodePort | 节点地址和分配的节点端口 | 需要在节点级别暴露的环境 |
| LoadBalancer | 提供商或实现所提供的地址 | 在支持的环境中提供外部访问 |
| ExternalName | 指向另一个主机名的 DNS 别名 | 通过 DNS 间接指向目标，不代理 Pod 流量 |
| 无头 ClusterIP | 后端地址的 DNS 记录 | 需要单独端点的对等节点发现 |

## 常见问题

- **将 Pod IP 用作持久配置。** Pod 地址可能变化。请使用 Service 名称进行稳定发现。
- **混淆 `port` 和 `targetPort`。** 客户端使用 Service 端口；后端在目标端口接收流量。
- **认为选择器会按工作负载名称匹配。** Service 选择器使用标签。请检查 Pod 的实际标签。
- **认为 Service 会创建监听进程。** 请确认应用进程绑定了目标端口。
- **将 DNS 解析视为后端健康的证明。** 请检查 EndpointSlice 并测试应用响应。
- **通过选择外部暴露方式来修复内部路由问题。** 请先修复选择、就绪状态和端口映射。

## 考试重点

- 根据客户端位于集群内部还是外部，选择 Service 类型。
- 从客户端到 Pod 监听端口，追踪 `port` 和 `targetPort`。
- 通过选择器、就绪状态和 EndpointSlice 诊断空端点或不可用端点。
- 区分无头 Service 和虚拟 IP Service。
- 使用 Service DNS 名称进行应用发现，而不是使用不稳定的 Pod 地址。

## 总结

- Service 为客户端提供稳定抽象，以访问不断变化的后端 Pod。
- 选择器和就绪状态决定哪些 Pod 会成为可用端点。
- `port` 是面向客户端的 Service 端口；`targetPort` 是后端端口。
- Service 类型控制暴露路径，具体实现细节可能因集群而异。
- EndpointSlice 有助于区分选择器问题、就绪状态问题和应用端口问题。
