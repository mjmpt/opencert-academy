---
id: cks-l-005
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.3
lang: zh-hans
title: 在 Ingress 处终止客户端 TLS
summary: 绑定主机名、TLS Secret 和 Ingress 规则，使控制器呈现预期的证书。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: TLS Secret requirements
  checked: '2026-12-13'
  expect:
  - The TLS secret must contain keys named tls.crt and tls.key
  - hosts in the tls section need to explicitly match the host in the rules section
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/ingress-v1/
  title: Ingress networking API reference
  checked: '2026-12-13'
  expect:
  - secretName is the name of the secret used to terminate TLS traffic on port 443
  - hosts is a list of hosts included in the TLS certificate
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
一家地区性信用合作社正将其会员门户迁移到 Kubernetes Ingress 后面。应用团队已经公开了一个 HTTP Service，但安全审查发现，当前公共主机名提供的是控制器生成的证书。你的更改必须使控制器呈现为门户主机名签发的证书，同时保留现有的 Service 路由。
:::

## 需要了解的内容

### Ingress 提供的边界

Ingress 是一种 API 对象，用于描述 HTTP 或 HTTPS 路由规则。控制器会监视这些对象，并通过负载均衡器或代理实现这些规则。仅创建 Ingress 对象并不会提供控制器。控制器的类别和配置决定对象是否会被处理，以及 TLS 行为如何实现。在应用其他方面有效的清单之前，请检查集群中已安装的控制器和类别。

在标准 Kubernetes Ingress TLS 模型中，控制器会在入口点的 443 端口终止客户端 TLS。从该点到后端 Service 和 Pod 的流量是明文，除非你另行配置该路径上的加密。这个边界很重要：边缘处的 HTTPS 保护浏览器到 Ingress 的连接，但本身不会加密集群内部的东西向流量。如果策略要求对工作负载的流量进行加密，请另行规划后端 TLS 或服务网格方案，并独立验证。

`spec.tls` 条目将一个或多个主机名关联到一个 Secret 名称。该 Secret 与 Ingress 位于同一命名空间。它必须在 `tls.crt` 中包含证书，并在 `tls.key` 中包含匹配的私钥，且其类型应为 `kubernetes.io/tls`。Kubernetes 会验证 TLS Secret 的键名和类型，但这并不能证明证书受客户端信任、对主机名有效、仍在有效期内，或与预期的签发证书链匹配。这些属性需要通过运维流程验证。

### 主机匹配和证书选择

TLS 证书会标识其可服务的名称。`spec.tls` 下的 `hosts` 应与对应 HTTP 规则中的主机匹配。例如，TLS 中的 `portal.example.net` 和规则中的 `portal.example.net` 会为控制器提供明确的主机名到证书及主机名到后端的映射。支持 SNI 的客户端还会在 TLS 协商期间通过服务器名称指示（SNI）使用该主机名。主机名不匹配可能导致连接到有效但错误的证书，或导致主机名验证失败。

不要假设默认证书涵盖应用主机。请求与 Ingress 主机不匹配时，控制器可能会使用配置的回退证书，但这属于兜底行为，不能替代特定应用的 TLS 条目。同样，没有指定主机的规则属于兜底路由规则，无法提供对所有可能名称都有效的证书。请为要公开的服务定义明确的 DNS 名称。

`secretName` 引用并不意味着 Kubernetes 会获取证书。它指向一个必须已经存在的 Secret，或由获准的证书管理控制器创建的 Secret。Secret 缺失、位于错误的命名空间，或密钥对不匹配，都可能导致控制器无法加载证书。请限制私钥的访问权限。避免将私钥材料放入可被广泛读取的源代码仓库，或在命令输出和工单中暴露私钥。

### 控制器行为也是设计的一部分

Ingress API 字段描述预期的路由和 TLS 关联，但具体实现可以添加控制器专属行为。例如，将 HTTP 客户端重定向到 HTTPS 可能取决于控制器及其配置。请验证已安装控制器的行为，不要假设每种实现都会自动重定向。HTTPS 测试成功也不能证明明文 HTTP 已重定向或被阻止。

边缘处的 TLS Secret 不会自动使后端使用 HTTPS。Ingress 中的后端 Service 端口是 Kubernetes Service 端口。根据实现和配置，控制器默认可能使用 HTTP 连接到该端口。应将客户端 TLS 和后端 TLS 视为两条独立链路，分别配置证书、信任和监控。区分这两者可以避免一种常见的审计错误：将外部 HTTPS URL 报告为集群内所有流量均已加密的证据。

| 配置项 | 用途 | 发布前检查 |
|---|---|---|
| `spec.rules[].host` | 选择 HTTP 虚拟主机和路由 | DNS 名称与预期的公共主机匹配 |
| `spec.tls[].hosts` | 将名称关联到 TLS 处理 | 名称与规则及证书名称一致 |
| `spec.tls[].secretName` | 引用证书 Secret | Secret 存在于 Ingress 命名空间中 |
| Secret `tls.crt` 和 `tls.key` | 证书链和私钥 | 密钥对匹配，证书链正确，证书仍在有效期内 |
| `spec.ingressClassName` | 选择控制器类别 | 类别与为该端点提供服务的控制器相对应 |

## 实际操作方式

该信用合作社使用命名空间 `member`、监听 8080 端口的 Service `portal-web`，以及 DNS 名称 `portal.example.net`。获准的证书流程已生成 `portal.crt` 和 `portal.key`。请在与 Ingress 相同的命名空间中创建 Secret。从受保护的管理工作站运行命令，并避免启用 shell 跟踪或在记录文本中记录密钥。

```sh
kubectl create secret tls portal-edge-tls \
  --cert=portal.crt \
  --key=portal.key \
  --namespace=member
```

TLS Secret 是一种 API 对象，因此适用 Kubernetes 常规授权控制。请限制有权读取它的用户。确认类型和元数据，但不要打印其中的数据：

```sh
kubectl get secret portal-edge-tls -n member \
  -o custom-columns=NAME:.metadata.name,TYPE:.type
```

Ingress 清单会指定为集群安装的类别。必须从集群确认确切的类别，不能盲目照抄示例。以下路径会将对 `/` 的请求路由到现有 Service 和端口。

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: member-portal
  namespace: member
spec:
  ingressClassName: edge-public
  tls:
    - hosts:
        - portal.example.net
      secretName: portal-edge-tls
  rules:
    - host: portal.example.net
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: portal-web
                port:
                  number: 8080
```

先针对 API 服务器的架构验证更改，但不要持久化。然后通过获准的变更流程应用更改。检查生成的对象和事件，并确认预期的控制器已观察到该对象。Ingress 控制器日志可能会显示证书导入错误，而其状态和服务端点有助于判断问题是对象未被观察到，还是外部 DNS 或负载均衡器出现了问题。

```sh
kubectl apply --dry-run=server -f member-portal.yaml
kubectl apply -f member-portal.yaml
kubectl describe ingress member-portal -n member
kubectl get ingressclass
kubectl get events -n member --sort-by=.lastTimestamp
```

使用预期的主机名测试公共端点。如果 DNS 尚未传播，`curl --resolve` 可以将测试主机名指向已知的 Ingress 地址，同时保留 Host 标头和 TLS SNI。使用环境中的实际负载均衡器地址，并按照组织的 TLS 检查流程单独验证呈现的证书。通用的 HTTP 成功响应不能证明已发送预期证书。

```sh
curl --resolve portal.example.net:443:203.0.113.40 \
  https://portal.example.net/ -I
```

在变更记录中记下证书签发者、主题备用名称、有效期和续期负责人。不要将私钥复制到记录中。检查预期主机名以及一个有意设置为无关的主机名，以确认控制器不会意外将门户证书作为通用回退证书公开。此负向检查应使用非生产名称和获准的测试端点。

:::warning 常见问题
- **将 Secret 放在其他命名空间。** Secret 引用受命名空间限制。请通过获准的机制将 Secret 创建或同步到 Ingress 命名空间。
- **使用适用于其他 DNS 名称的证书。** 发布前，请将证书的主题备用名称与 TLS 主机和规则主机进行比较。
- **假设 Secret 引用会签发证书。** 除非配置了单独的证书控制器，否则该引用只标识一个现有对象。
- **将边缘处的 HTTPS 视为后端加密。** 请确认控制器到 Service 所使用的协议，并在需要时单独配置该链路。
- **忘记控制器类别。** 在预期 Ingress 生效之前，请检查已安装的 IngressClass 和控制器服务。
- **只测试页面正文。** 请检查证书身份，并与 HTTPS 响应分开测试重定向或 HTTP 策略。
:::

:::exam-lens 考试重点
- 识别 TLS Secret 的作用，以及预期的 `tls.crt` 和 `tls.key` 条目。
- 确保 TLS 主机名与路由规则中的主机名匹配。
- 理解 Ingress TLS 通常在入口点终止，并不意味着后端流量已加密。
- 区分 Kubernetes Ingress API 配置与控制器专属行为。
:::

## 案例证据与处理

证书故障排查应从客户端实际发出的请求开始。记录 URL 主机名、DNS 结果、Ingress class、选中的控制器、规则主机、后端 Service 和 Secret 引用。证书即使有效，也可能不适用于请求的主机。反过来，即使 Secret 正确，如果 Ingress 分配给了另一个控制器，或主机与规则不匹配，它也可能不会被使用。检查证书主题备用名称和到期时间，不要将私钥材料复制到工单。确认 Secret 包含必需的键名，且控制器已接受该资源。通过与用户相同的 DNS 和网络路径测试，再比较返回的证书链和主机名。此流程分别验证路由和 TLS。若控制器只是因主机不匹配而提供默认证书，不要先改 DNS。

:::predict TLS Secret 存在且包含 tls.crt 和 tls.key，但客户端收到默认证书。哪些检查可以区分主机不匹配与控制器不匹配？
将请求的主机名与 Ingress TLS 主机和规则主机分别比较，然后确认 Ingress class 和控制器事件表明预期控制器负责该资源。检查针对该准确主机名实际提供的证书。
:::

## 总结

- Ingress 控制器负责实现 Ingress 资源描述的路由和 TLS 行为。
- `spec.tls` 将明确的 DNS 名称关联到同一命名空间中的 Secret。
- 验证证书名称、密钥对、证书链、命名空间和控制器类别。
- 客户端到 Ingress 的 TLS 与 Ingress 到后端的加密是两项独立的设计决策。
- 测试公共端点实际呈现的证书，并确保密钥的机密性。
