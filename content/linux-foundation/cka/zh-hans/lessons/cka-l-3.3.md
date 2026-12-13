---
id: cka-l-3.3
exam: cka
lang: zh-hans
title: "Service：ClusterIP、NodePort 和 LoadBalancer"
summary: "使用 ClusterIP、NodePort 和 LoadBalancer 暴露工作负载，并理解各自可达范围。"
---

## 场景

内部客户端需要访问 API 的稳定地址，合作方迁移期间需要通过 node port 访问，公网流量则需要云负载均衡器。三种 Service 类型对应三种可达范围。类型选择不当可能导致服务不可见，或未经审查就暴露。Service 类型是 CKA 网络任务的核心内容，各类型具有可检查的字段差异。

## 需要了解的内容

### ClusterIP 是默认的内部地址

ClusterIP Service 会分配集群内可达的虚拟 IP，以及格式为 service.namespace.svc.cluster.local 的 DNS 名称。访问 ClusterIP 的流量会由 kube-proxy 规则转发到 endpoint Pod。短 DNS 名称可在同一命名空间中解析。场景将 API 暴露为 ClusterIP，因为只有集群内客户端会访问。未指定类型时默认使用 ClusterIP。Headless Service 不分配 ClusterIP，而是直接发现 endpoint，后续课程会讲到。内部范围是安全特性，不是功能缺陷。

ClusterIP 默认只在集群内部可达。集群中的生产流量可通过 DNS 名称访问。

### NodePort 会在每个节点上开放端口

NodePort 会为 Service 分配 30000 到 32767 范围内的端口，并在每个节点上开放该端口，再转发到 ClusterIP 路径。外部客户端可使用任一节点 IP 和 nodePort 访问。NodePort 适用于早期服务暴露、调试，以及没有负载均衡器的非云环境。场景中，团队暂时用它测试合作方迁移。NodePort 会绕过 Ingress 控制，因此 production 使用时必须审查防火墙。一个 Service 可以同时拥有 NodePort 和内部 ClusterIP。

NodePort 只提供网络入口，不含边缘控制功能。应像公网端口一样审计。

### LoadBalancer 会创建云平台集成

LoadBalancer Service 会请求云服务提供商为该 Service 配置负载均衡器，并暴露外部主机名或 IP。在云集群中，由 cloud controller manager 创建负载均衡器。在裸机集群中，MetalLB 等实现可以提供相同类型。LoadBalancer 通常也会在下层分配 NodePort。场景出于成本和攻击面考虑，不为内部 API 使用 LoadBalancer。集群刚启动时，等待云平台配置的 LoadBalancer 可能会显示 External IP Pending。

LoadBalancer 是云平台集成，不只是更大的 NodePort。

### Selector 和端口定义转发约定

Service selector 会匹配 Pod 标签并建立 endpoint。端口字段将 Service port 映射到 Pod targetPort，可指定 TCP 或 UDP，还可设置表达 HTTP 语义的 appProtocol。命名 targetPort 会按名称解析容器端口。Selector 不匹配时，Service 对象看起来健康，但 endpoint 为空，这是常见故障。考试可能要求创建各类 Service，再验证从集群内部使用 DNS、从外部使用 nodePort 或负载均衡器 IP 的访问路径。

Selector 不匹配就没有 endpoint。先检查 selector 故障。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查三种暴露范围后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把三种暴露范围部署视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

使用三种可达范围发布同一工作负载，并测试各访问路径。

1. 创建内部 ClusterIP Service，并解析其 DNS 名称。
2. 为合作方迁移测试添加 NodePort。
3. 创建 LoadBalancer Service，并检查配置状态。
4. 验证三种类型都按 selector 建立 endpoint。
5. 迁移测试结束后移除临时 NodePort 暴露。

```yaml
apiVersion: v1
kind: Service
metadata: {name: api, namespace: production}
spec:
  type: ClusterIP
  selector: {app: api}
  ports:
  - {name: http, port: 80, targetPort: 8080, protocol: TCP}
```

ClusterIP Service 将 api.production DNS 名称映射到虚拟端口 80，再转发到 selector 选中的 Pod 端口 8080。省略 type 时默认使用 ClusterIP，适合只供集群客户端访问。命名端口也便于上层 Ingress 使用 appProtocol 感知的路由。通过 endpoints controller 检查 endpoint 是否生成，可以独立验证 selector 是否正确，而不只是确认 Service 创建成功。

| 类型 | 可达范围 | 常见用途 |
|---|---|---|
| ClusterIP | 仅集群内部 | Service 之间通信 |
| NodePort | 从每个节点端口外部访问 | 迁移测试、裸机集群 |
| LoadBalancer | 分配外部地址 | 云环境公网入口 |
| ExternalName | DNS 别名指向外部名称 | 混合环境的内部引用 |

## 常见错误

- **内部 API 使用 LoadBalancer。** 会增加成本和暴露面。内部访问使用 ClusterIP 即可。
- **遗留 NodePort。** 临时入口可能长期无人审查。迁移结束后删除。
- **Selector 标签拼写错误。** Service 看似正常但 endpoint 为空。检查 endpoint 列表。
- **认为 nodePort 范围没有限制。** 可用范围固定。使用分配的 nodePort 值。
- **不验证 DNS。** Service 存在不代表名称解析正常。访问完整域名验证。

## 考试重点

- 创建 ClusterIP、NodePort 和 LoadBalancer Service。
- 说明各类型的可达范围。
- 正确映射 port 和 targetPort。
- 验证 selector 建立了 endpoint。

## 小结

- 设置三种暴露范围前，先读取当前集群状态，再做变更。
- **ClusterIP 是默认的内部地址：** ClusterIP 会分配仅在集群内可达的虚拟 IP 和 DNS 名称。
- **NodePort 会在每个节点上开放端口：** NodePort 会在每个节点开放 30000 到 32767 范围内的端口，再转发到 ClusterIP 路径。
- **LoadBalancer 会创建云平台集成：** LoadBalancer 会请求云服务提供商配置关联负载均衡器，提供外部主机名或 IP。
- **Selector 和端口定义转发约定：** Service selector 标签会匹配 Pod 标签并建立 endpoint。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
