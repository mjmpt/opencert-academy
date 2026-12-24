---
id: cka-l-3.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: zh-hans
title: "Service：ClusterIP、NodePort 和 LoadBalancer"
summary: "使用 ClusterIP、NodePort 和 LoadBalancer Service 暴露工作负载，并理解各自的可达范围。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/
    title: "Use a Service to Access an Application in a Cluster (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubectl expose deployment hello-world", "NodePort"]
---

:::brief 临时集成伙伴需要访问某项服务
receipts 团队在 Kubernetes 上运行了一个 API，其他应用已在集群内部访问它。迁移团队申请从受控网络进行短期测试访问，平台负责人同时询问如果将来需要负载均衡器会有什么变化。在选择暴露方式之前，先厘清应用端口、Service 端口和外部入口。
:::

## 先确定谁需要访问应用

Pod IP 地址在发布和恢复过程中可能变化。Service 为调用方提供生命周期不依赖某个具体 Pod 的地址和端口。对于带选择器的 Service，Kubernetes 通过 EndpointSlices 将同一命名空间内的匹配 Pod 与之关联。发布期间即使后端替换，Service 名称仍保持不变。Service 读取标签查找候选对象，并通过端点发现地址。看起来正确的选择器仍可能选中未就绪的 Pod 或未在预期端口监听的容器。

当常规集群内访问即可满足需求时，使用 `ClusterIP`。它提供虚拟 ClusterIP，也是默认的 `type`。NodePort Service 同样拥有 ClusterIP，并在符合条件的节点地址上通过指定端口暴露同一 Service。控制平面可在配置范围内分配空闲端口；上游默认范围为 30000 到 32767，但集群运维人员可自行指定其他范围。可达性仍取决于网络路径、防火墙规则以及集群用于 NodePort 的地址。

`LoadBalancer` 会请求底层实现为 Service 置备负载均衡并发布状态，通常涉及云厂商或已安装的控制器。在合适配置下，LoadBalancer Service 也可能获得私有地址；在将其描述为公网暴露前请先核实提供商和配置。部分实现会在负载均衡器后方使用已分配的节点端口，支持直连 Pod 的兼容实现也可禁用该分配。如果集群没有正常工作的实现，仅靠 Service 对象本身无法置备外部地址。

| 类型 | 典型客户端入口 | 需要记录的证据 |
|---|---|---|
| `ClusterIP` | 集群内的 Service DNS 名称与 Service 端口 | ClusterIP、选择器、EndpointSlices 以及来自获准客户端 Pod 的请求 |
| `NodePort` | 允许的节点地址与已分配的节点端口 | `spec.ports[*].nodePort`、节点地址、允许的网络路径以及一次代表性请求 |
| `LoadBalancer` | 提供商分配的地址或主机名与暴露端口 | `status.loadBalancer.ingress`、控制器或提供商证据以及适用的下游目标健康状态 |

:::predict Service 监听端口 80，应用容器监听端口 8080，分配的节点端口为 30007。集群内调用方使用哪个端口？获准的外部 NodePort 调用方使用哪个端口？
集群内调用方访问 Service 名称或 ClusterIP 的 `80` 端口。获准的外部调用方访问可达节点地址的 `30007` 端口。Kubernetes 将请求转发到应用容器的 `8080` 端口，这是后端端口。
:::

## 在官方 NodePort 示例中对应三个端口

下方示例改写自 [Kubernetes Service 参考中的 NodePort 清单](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/#type-nodeport)，沿用上游示例节点端口，将名称与 Service 端口改为工单值，并使用命名应用端口。`receipts` 命名空间中的工作负载必须给 Pod 打上 `app.kubernetes.io/name: receipts-api` 标签，声明对应 TCP 8080 的 `http` 容器端口，并运行监听该端口的进程。请在你自己管理的练习集群中使用此示例，并确保静态节点端口在集群配置范围内可用。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: receipts
  namespace: receipts
spec:
  type: NodePort
  selector:
    app.kubernetes.io/name: receipts-api
  ports:
    - name: web
      port: 80
      targetPort: http
      nodePort: 30007
```

内部应用访问 80 端口上的 Service 端点；获准的节点地址通过 30007 端口走 NodePort 路径。端点端口会解析为每个匹配 Pod 上 `http` 对应的端口号。如果 Service 省略 `targetPort`，Kubernetes 会使用 `port` 的值。当工作负载在不同修订版间保留端口名称但改变监听端口号时，命名 `targetPort` 非常有用。声明或命名容器端口本身并不会让应用自动监听该端口；若端点存在但连接被拒，应检查进程或成功请求。

对于新的仅内部部署，使用 `type: ClusterIP` 并省略 `nodePort`。迁移测试应走该临时访问获准的网络路径。对于 LoadBalancer，选择受支持的提供商配置，同时核查报告的地址和提供商状态。实验中的 [Service 访问任务](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/)也演示了用 `kubectl expose` 暴露现有 Deployment。对新 Service 使用该命令前，先确认希望它使用的标签和端口。上方清单让这些映射保持清晰可读。

## 分别验证后端路径和客户端网络路径

在已配置的 `kubectl` context 下运行以下只读诊断命令，名称和选择器与示例一致。集群内客户端探测应访问 80 端口的 Service 名称。集群域名可能因环境而异；短 Service 名称在客户端 Pod 所在命名空间内解析，带命名空间限定的 `receipts.receipts` 则可在常规解析器配置下从其他命名空间访问。

```bash
kubectl -n receipts describe service receipts
kubectl -n receipts get pods -l app.kubernetes.io/name=receipts-api -o wide
kubectl -n receipts get endpointslice -l kubernetes.io/service-name=receipts -o yaml
kubectl -n receipts get service receipts -o jsonpath='{.spec.ports[0].nodePort}{"\n"}'
```

首先确认 Service 类型、选择器和端口映射。Pod 选择器查询为空通常说明存在标签或命名空间问题。Pod 匹配但 EndpointSlice 中没有可用目标，则需检查就绪状态、终止状态和命名 `targetPort`。目标看似健康但获准节点网络请求失败时，将其与集群内请求对比。内部成功而外部失败时，先检查防火墙规则、符合条件的节点地址和上游路由，再考虑修改标签或容器镜像。

记录具体是哪条连接失败。集群内客户端的 DNS 失败可能发生在请求到达 Service 之前。解析名称后超时则可能有其他原因，如路由或包过滤。收到另一应用的响应可能说明标签过于宽泛，尽管 Service 在网络层工作正常。将每个端点地址与目标 Pod 标签和应用响应进行对比。对于本工单，receipt API 应在 Service 端口返回自身的健康或测试响应，从而把连通性与预期后端关联起来。

[官方示例](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/#creating-a-service)从客户端使用节点地址测试所选 NodePort。请在获准的练习节点上重复此检查，并与实际迁移客户端能到达的地址对比。如果 externalTrafficPolicy 为 Local，没有本地端点的节点可能不会处理流量。记录实际使用的节点与端口，不要假定某一次响应代表所有节点。如果集成只需一条私有路径，记录应接受的路由并从预期客户端网络验证范围。

:::exam-lens 区分暴露方式、选择器和端口
根据客户端入口选择 Service 类型。确认哪些 Pod 匹配选择器以及哪个端点端口可用。将集群保存的状态与来自相应内部和外部网络的请求进行对比。
:::
