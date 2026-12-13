---
id: cka-l-3.5
exam: cka
lang: zh-hans
title: "Ingress controller 和 Ingress 资源"
summary: "使用 Ingress 规则和 TLS 路由外部 HTTP 流量，理解 controller 行为并区分 Gateway API。"
---

## 场景

公网流量需要通过一个入口，按主机名访问三个 Web 应用并在入口终止 TLS。集群已运行 ingress controller，因此 Ingress 资源只需声明主机名和路径规则，并指向 Service。管理员也在评估哪些路由应逐步迁移到 Gateway API。虽然 Gateway API 是后续方向，Ingress 仍被广泛部署，也是考试内容。

## 需要了解的内容

### Ingress controller 执行 Ingress 资源

Ingress 资源声明 host、路径、backend Service 和引用 Secret 的 TLS 配置。只有 ingress-nginx、Traefik 或云 controller 等组件监视 Ingress 并配置代理后，Ingress 对象才会实际路由流量。Controller Pod 运行数据平面逻辑并负责重新加载配置。一个 controller 可以处理多个命名空间中的多个 Ingress 对象。场景中，管理员先确认 controller Pod Ready，再判断路由规则是否有问题。如果 controller 已停机却只修改 YAML，就是排障层次错误。

没有 controller 的 Ingress YAML 只是不会生效的配置文档。

### 规则将主机名和路径映射到 Service

Rule 的 host 会匹配请求 Host header。Exact、Prefix 和 ImplementationSpecific pathType 定义路径匹配方式，backend 则引用 Service 名称和端口。若配置 default backend，可处理未匹配 host 的请求。Path 语义容易造成意外：现代规范中的 Prefix 按路径段匹配，但过去不同实现之间曾有差异。管理员将 api.example.com 下的路径映射到 API Service 80 端口。Rewrite 和 rate limit 等 annotation 功能由 controller 决定，不属于可移植的 Ingress 标准。考试通常关注标准字段及 controller 识别。

可移植的 Ingress 字段主要是 host、path、backend 和 TLS。

### TLS 终止通过 Secret 名称绑定

Ingress 中的 TLS 配置会引用同一命名空间中的 kubernetes.io/tls Secret，并列出需要保护的 host。Controller 可在 Ingress 入口终止 TLS，再转发 HTTP，也可通过特定实现透传。许多集群用 cert-manager 自动创建证书 Secret。场景把 Secrets 课程创建的 web-tls Secret 绑定到 shop Ingress。若证书主机名与规则 host 不匹配，浏览器会发出警告，这是运维人员应立即识别的问题。

TLS Secret 必须与 Ingress 位于同一命名空间。Host 也必须与证书匹配。

### 新设计可考虑使用 Gateway API

Gateway API 为新的路由需求提供比 Ingress 更丰富的匹配、权重、委派和状态能力。已有 controller 和 annotation 行为的 Ingress 仍可继续使用。迁移时应逐应用评估路由功能，而不是一次性重写所有规则。课程同时考查 Ingress controller 与资源，以及 Gateway API 管理。架构题要能区分两种资源模型，不应把它们当作同义词。

Ingress 稳定且广泛部署。Gateway API 适合新的路由设计。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。设置三个主机名入口后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把三个主机名入口的部署视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

通过一个 ingress controller 和 TLS 发布三个主机名。

1. 验证 ingress controller Pod 运行正常，并确认 IngressClass 可用。
2. 创建带 host、path 和 backend 规则的 Ingress。
3. 为 shop 主机绑定 TLS Secret。
4. 从外部测试主机名路由和证书。
5. 标记两个适合迁移到 Gateway API 的路由。

```bash
kubectl get pods -n ingress-nginx
kubectl get ingress -A
kubectl describe ingress shop -n production
curl -skI https://shop.example.com/ | head
kubectl get secret web-tls -n production
```

先验证 controller Pod，再排查规则。Ingress 列表显示 host 规则和 controller 分配的地址。Describe 输出可显示规则转换和 TLS 绑定。外部 curl 可一起检查主机名路由和证书，验证从 DNS、controller 到 Service backend 的完整入口链路。

| 字段 | 含义 | 易错点 |
|---|---|---|
| host | 匹配虚拟主机 | 混淆 wildcard 和 default backend |
| pathType | Exact、Prefix 或 ImplementationSpecific | 路径段匹配行为可能不同 |
| backend | Service 名称和端口 | 端口名称与数字的区别 |
| tls.secretName | 同一命名空间中的 TLS Secret | 不允许跨命名空间引用 |

## 常见错误

- **Ingress controller 没有运行。** 规则不会生效。先验证 controller Pod。
- **误解路径前缀。** 匹配语义不等于任意字符串前缀。用真实路径测试。
- **TLS Secret 位于错误命名空间。** Ingress 引用仅限本命名空间。正确创建 Secret。
- **认为 annotation 可跨 controller 移植。** 规范以外的功能由 controller 实现决定。新的路由设计优先考虑 Gateway API。
- **忽视 default backend 暴露。** 未匹配 host 的请求也会被处理。慎重配置默认目标。

## 考试重点

- 管理 Ingress controller 和资源。
- 使用可移植字段设置 host、path 和 backend。
- 将 TLS Secret 正确绑定到 Ingress host。
- 区分 Ingress 和 Gateway API 资源模型。

## 小结

- 设置三个主机名入口前，先读取当前集群状态，再做变更。
- **Ingress controller 执行 Ingress 资源：** Ingress 声明 host、path、backend Service 和 TLS Secret 引用。
- **规则将主机名和路径映射到 Service：** Host 匹配请求 Host header，pathType 控制匹配方式，backend 指定 Service 名称和端口。
- **TLS 终止通过 Secret 名称绑定：** Ingress TLS 配置会引用 kubernetes.io/tls Secret 和受保护的 host。
- **新设计可考虑使用 Gateway API：** Gateway API 为新路由需求提供更丰富的匹配、权重、委派和状态能力。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
