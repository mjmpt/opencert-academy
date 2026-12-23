---
id: cka-l-3.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.6]
lang: zh-hans
title: "CoreDNS: 集群域名解析服务"
summary: "运维 CoreDNS、检查其配置并排查 Service DNS 解析故障。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 故障工单: 编辑 Corefile 后全集群 Service DNS 解析失败
在一次添加自定义内部转发域名的维护变更后，多个命名空间的应用 Pod 突然无法解析 `api.payments.svc.cluster.local` 等 Service 名称。监控显示 `kube-system` 中的 `coredns` Pod 不断重启并处于 `CrashLoopBackOff`。你需要从客户端查询一直排查到 `coredns` ConfigMap，修复 Corefile 中的语法错误，并验证集群内 Service 解析与外部域名转发均已恢复。
:::

## CoreDNS 如何提供集群服务发现

Kubernetes 在 `kube-system` 命名空间以 Deployment 形式运行 **CoreDNS**(通常至少 2 个副本保证冗余)，前置一个名为 `kube-dns` 的 ClusterIP Service。只要 Pod 未显式覆盖 `dnsPolicy`，各节点上的 `kubelet` 都会将该 ClusterIP、搜索域和选项注入每个 Pod 的 `/etc/resolv.conf`。

默认情况下，`payments` 命名空间中 Pod 的配置如下:

```text
nameserver 10.96.0.10
search payments.svc.cluster.local svc.cluster.local cluster.local
options ndots:5
```

由于默认设置了 `ndots:5`，任何点数少于 5 的查询域名在作为绝对外部域名查询前，都会先依次拼接搜索域。因此同一命名空间内可用短名 `api` 解析 `api.payments.svc.cluster.local`，跨命名空间可使用 `api.payments` 或完整 FQDN `api.payments.svc.cluster.local`。

CoreDNS 持续监听 Kubernetes API 服务器并实时生成 DNS 记录:

- **ClusterIP 与 NodePort Service**: `<service>.<namespace>.svc.cluster.local` 解析到 Service 的 ClusterIP(`A`/`AAAA` 记录)，命名端口生成 `SRV` 记录。
- **Headless Service**(`clusterIP: None`): `A`/`AAAA` 记录直接返回就绪后端 Pod 的 IP，并为 StatefulSet 提供单 Pod 记录(`<pod-name>.<service>.<namespace>.svc.cluster.local`)。
- **Pod**: 可选的 `A`/`AAAA` 记录，格式为 `<pod-ip-dashed>.<namespace>.pod.cluster.local`(例如 `10-244-1-15.payments.pod.cluster.local`)。

## 解读 coredns ConfigMap 中的 Corefile

CoreDNS 从 `kube-system` 的 `coredns` ConfigMap 下 `Corefile` 键读取配置。每个 server 块按管道顺序列出处理 DNS 请求的插件:

```text
.:53 {
    errors
    health {
       lameduck 5s
    }
    ready
    kubernetes cluster.local in-addr.arpa ip6.arpa {
       pods insecure
       fallthrough in-addr.arpa ip6.arpa
       ttl 30
    }
    prometheus :9153
    forward . /etc/resolv.conf {
       max_concurrent 1000
    }
    cache 30
    loop
    reload
    loadbalance
}
```

管理员需熟悉的核心插件包括:

- `kubernetes`: 基于 Kubernetes API 响应 `cluster.local` 区域查询。
- `forward`: 将非集群域名(公网域名或企业内网域)转发至 `/etc/resolv.conf` 或指定 IP 的上游解析器。
- `reload`: 检测 ConfigMap 变更后自动延迟重载 Corefile(排障时也可主动滚动重启 Deployment)。
- `loop`: 检测无限转发环路(如上游 DNS 又转发回 CoreDNS)，安全退出以防止拖垮集群。
- `health` 与 `ready`: 在 `8080` 与 `8181` 端口提供 HTTP 健康探针供 kubelet 检查。

:::warning 编辑前先备份可用的 Corefile
`coredns` ConfigMap 中少一个大括号或拼错一个插件指令，就可能让所有 CoreDNS 副本同时进入 CrashLoopBackOff，导致全集群服务发现中断。修改前务必本地备份(`kubectl -n kube-system get cm coredns -o yaml > coredns-backup.yaml`)。
:::

## 准确解读 DNS 响应码

区分不同的 DNS 响应码可以立即缩小排查范围:

| DNS 症状 | 含义 | 最可能出问题的层级 |
|---|---|---|
| `NXDOMAIN`(域名不存在) | 解析器权威答复名称不存在 | Service 名或命名空间拼错，或 Service 已被删除 |
| 空/`NODATA` 响应 | 名称存在但无匹配记录类型 | 无就绪端点的 Headless Service，或端口/记录类型错误 |
| `SERVFAIL` | CoreDNS 或上游解析器发生内部或上游错误 | `forward` 上游不可达、环路检测或 Corefile 错误 |
| 超时/连接拒绝 | 客户端无法访问 UDP/TCP `53` 端口 | CoreDNS Pod 宕机、`kube-dns` EndpointSlice 缺失或 NetworkPolicy 阻断出口 53 |

## 从客户端 Pod 逐层排查到 Corefile

始终遵循自上而下的顺序: 在 Pod 内复现故障、核查 `kube-dns` Service 与 EndpointSlice、查看 CoreDNS Pod 状态与日志、检查 `Corefile` ConfigMap。

```oca-lab
{
  "id": "cka-l-3-6-coredns-debug",
  "type": "terminal",
  "title": "诊断 CrashLoopBackOff 的 CoreDNS 故障",
  "prompt": "查看 CoreDNS Pod 状态，读取日志定位 Corefile 解析错误，检查 coredns ConfigMap 并在修复后验证 Deployment 滚动发布。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes CoreDNS debugging lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "近期编辑 Corefile 后，全集群 Service 解析超时。请检查 kube-system 中的 CoreDNS 以定位故障并验证恢复。",
  "helpText": "请查看 Hint 获取此控制台支持的精确 kubectl 命令。",
  "commands": {
    "kubectl get pods -n kube-system -l k8s-app=kube-dns": "NAME                      READY   STATUS             RESTARTS      AGE\ncoredns-66bc5c9577-4b2xk  0/1     CrashLoopBackOff   5 (32s ago)   6m\ncoredns-66bc5c9577-9m7pq  0/1     CrashLoopBackOff   5 (28s ago)   6m",
    "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20": "plugin/forward: too many arguments for 'forward' or unknown directive\n.:53\nCorefile:14 - Error during parsing: Unknown directive 'forwrd'",
    "kubectl get configmap coredns -n kube-system -o yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: coredns\n  namespace: kube-system\ndata:\n  Corefile: |\n    .:53 {\n        errors\n        health\n        ready\n        kubernetes cluster.local in-addr.arpa ip6.arpa\n        forwrd . /etc/resolv.conf\n        cache 30\n        reload\n    }",
    "kubectl rollout status deployment/coredns -n kube-system": "deployment \"coredns\" successfully rolled out"
  },
  "tasks": [
    {
      "id": "pods",
      "prompt": "使用 k8s-app=kube-dns 标签选择器列出 kube-system 中的 CoreDNS Pod。",
      "hint": "kubectl get pods -n kube-system -l k8s-app=kube-dns",
      "accept": ["^kubectl get pods -n kube-system -l k8s-app=kube-dns$"],
      "success": "两个 CoreDNS 副本都处于 CrashLoopBackOff，这解释了全集群 DNS 超时。"
    },
    {
      "id": "logs",
      "prompt": "查看 kube-system 中 CoreDNS 日志的最后 20 行。",
      "hint": "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20",
      "accept": ["^kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20$"],
      "success": "日志定位到 Corefile 第 14 行解析错误: Unknown directive 'forwrd'。"
    },
    {
      "id": "configmap",
      "prompt": "查看 kube-system 中 coredns ConfigMap 的 YAML。",
      "hint": "kubectl get configmap coredns -n kube-system -o yaml",
      "accept": ["^kubectl get configmap coredns -n kube-system -o yaml$"],
      "success": "确认了 Corefile 中的拼写错误 'forwrd'。用 kubectl edit cm 将其改为 'forward'。"
    },
    {
      "id": "rollout",
      "prompt": "修复拼写后，检查 kube-system 中 deployment/coredns 的滚动发布状态。",
      "hint": "kubectl rollout status deployment/coredns -n kube-system",
      "accept": ["^kubectl rollout status deployment/coredns -n kube-system$"],
      "success": "验证完成。CoreDNS 已成功滚动发布。请在应用 Pod 中再次执行 nslookup 确认解析。"
    }
  ]
}
```

:::predict `payments` 命名空间中的 Pod 无法解析 `api.payments.svc.cluster.local` 并报超时。你检查 `kubectl get pods -n kube-system -l k8s-app=kube-dns` 发现两个 CoreDNS Pod 都是 `1/1 Running` 且零重启。在编辑 Corefile 前应先检查什么？
检查 `payments` 中是否存在 `NetworkPolicy` 限制了访问 `kube-system` 的 UDP/TCP `53` 端口出口流量，并核对 `kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns` 是否包含健康的 CoreDNS Pod IP。
:::

## 从真实 Pod 验证恢复

不要仅凭 Pod 状态就关闭 CoreDNS 工单。修正 Corefile 并确认 `kubectl rollout status deployment/coredns -n kube-system` 成功后，启动临时诊断 Pod(或进入受影响应用 Pod)验证内部 Service 与外部转发解析均已恢复:

```bash
kubectl run dns-check --rm -it --restart=Never --image=busybox:1.36 -- \
  nslookup kubernetes.default.svc.cluster.local
kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns
```

记录解析出的 ClusterIP(默认 kubeadm 集群为 `10.96.0.1`)，确认 EndpointSlice 包含全部健康 CoreDNS Pod IP；若仅某个命名空间仍失败，检查 `ndots` 与 NetworkPolicy。

## 自定义 DNS 策略与扩展 CoreDNS

并非所有 Pod 都使用默认的 `ClusterFirst`。Kubernetes 支持四种 `spec.dnsPolicy`:

- `ClusterFirst`: 普通 Pod 默认值，集群域名发往 CoreDNS，外部域名转发上游。
- `ClusterFirstWithHostNet`: 使用 `hostNetwork: true` 且仍需通过 CoreDNS 解析集群 Service 的 Pod 必须显式指定。
- `Default`: 绕过 CoreDNS，直接继承宿主机 Linux 节点的 `/etc/resolv.conf`。
- `None`: 允许通过 `spec.dnsConfig` 自定义 `nameservers`、`searches` 与 `options`。

若大规模集群因短域名查询出现高 DNS 延迟，可检查 CoreDNS CPU 节流情况，确保至少 2 个副本通过反亲和分散在不同节点上，并评估为外部 FQDN 加上末尾点号(如 `api.vendor.example.`)以跳过不必要的 `ndots:5` 搜索域展开。

排查跨命名空间慢查询或间歇性失败时，同时测试短名与完整 FQDN，再直接向单个 CoreDNS Pod IP 发起查询，以区分问题位于 CoreDNS 本身、`kube-proxy` 的 `kube-dns` 转发还是上游延迟。同时确认 `kubectl get svc kube-dns -n kube-system` 的 IP 与受影响节点 kubelet 中的 `clusterDNS` 配置一致。

对于需要绕过公网解析的自定义内网域名，建议在 `Corefile` 中新增独立 server 块(如将 `corp.internal:53` 转发至私有企业 DNS IP)，而不是修改默认的 `.:53` 块，这样既隔离了 `cluster.local` 解析也便于变更评审。滚动发布后请在至少两个不同命名空间中同时测试 `cluster.local` Service 与自定义域名解析成功后再清理旧备份。

:::exam-lens 熟悉 DNS 命名、Corefile 编辑与 NetworkPolicy 陷阱
CKA 常考 Service 与 Pod FQDN 格式(`<svc>.<ns>.svc.cluster.local` 和 `<pod-ip-dashed>.<ns>.pod.cluster.local`)、编辑 `kube-system` 下的 `coredns` ConfigMap 修复语法或转发规则、检查 `kube-dns` EndpointSlice，以及在启用严格 NetworkPolicy 时记得放行 UDP/TCP `53` 端口出口流量。
:::
