---
id: ica-l-018
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-5
lang: zh-hans
title: 通过服务条目和工作负载条目接入旧版工作负载
summary: 在网格中表示虚拟机端点，并选择何时通过网关路由出口流量。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/workload-entry/
  title: Workload Entry
  checked: '2026-12-13'
  expect:
  - address
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-gateway/
  title: Egress Gateways
  checked: '2026-12-13'
  expect:
  - edition.cnn.com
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
一家物流公司正将其调度 API 迁移到 Kubernetes，但仓库调度器还必须在两台受管虚拟机上运行一个季度。调度器需要使用与其他客户端相同的服务身份调用 API，并且审计要求网格发往税务服务提供商的出站调用经过一个已知的出口点。团队必须准确表示虚拟机端点，同时避免混淆服务发现与网关路径。
:::

## 需要了解的内容

### 为服务及其实例建模

Kubernetes 服务发现能够自然地描述集群中的 Pod 和服务。Kubernetes 外部的虚拟机不会自动出现在其中。Istio 的 `WorkloadEntry` 表示单个非 Kubernetes 工作负载。它可以包含地址、标签和工作负载属性。`ServiceEntry` 可以定义服务身份，并选择匹配的工作负载条目。两者结合后，网格配置便可以将非 Kubernetes 端点视为逻辑服务的实例。

这种关联很重要。工作负载条目提供的是端点数据，并非在所有用途中都能独立构成完整服务。服务条目定义客户端使用的主机和端口。其选择器用于确定哪些工作负载条目会提供端点。标签必须完全匹配，端点地址也必须能从数据平面访问。选择器中的拼写错误可能导致服务可见，却没有可用端点。虚拟机替换后，过时的 IP 可能造成间歇性或完全故障。

Istio 还支持通过其他集成机制自动注册工作负载。在静态学习示例中，端点生命周期由管理员负责，地址变更时需更新清单。在生产环境中，应明确由谁负责地址变更、运行状况、证书和标签。控制平面对象无法验证虚拟机是否正在监听，也无法确认路由是否存在。应使用工作负载和网络监控来检查这些事项。

### 外部流量与网关

出口网关是专用的 Envoy 代理，可作为离开网格流量的出口点。它可以为外部防火墙规则提供稳定的源地址，集中流量观测，并支持受控的出站路由。仅仅因为某个外部服务已注册，并不意味着系统会自动使用出口网关。路由配置必须将所需流量发送到网关，而且网关本身必须能够访问外部目标。

对于直接访问的外部工作负载服务，服务条目和工作负载条目会提供服务和端点数据。对于外部 SaaS 主机，服务条目可以使用 DNS 解析来表示该主机。无论哪种情况，网关都是额外的路径控制手段，不能替代服务身份。此类设计通常使用 `VirtualService` 让流量经过网关，再转发到外部主机。如果集中出口是安全要求的一部分，防火墙规则应允许网关出站，同时限制工作负载直接访问外部的路径。

TLS 处理需要特别谨慎。按主机名路由加密流量，并不意味着 Istio 会自动终止或发起 TLS。应用可以建立端到端 TLS，也可以由网关配置有意发起 TLS。应明确证书验证和信任责任。在更改生产路由前，请查阅文档确认所选模式，并检查实际目标协议。

### 对比

| 模式 | 端点信息 | 典型用途 | 主要验证项 |
|---|---|---|---|
| 使用 DNS 的服务条目 | 由代理解析的主机名 | 地址不断变化的公共 API | DNS，以及从代理路径访问外部服务的能力 |
| 服务条目加工作负载条目 | 显式的虚拟机或外部端点地址 | 旧版应用实例 | 选择器标签、端点地址和虚拟机运行状况 |
| 直接出口 | 工作负载代理连接到目标 | 无需集中出口的小型网格 | 工作负载网络策略和出站遥测 |
| 出口网关 | 选择专用代理作为出口 | 经过审计或集中控制的外部流量 | 路由匹配、网关日志和防火墙源路径 |

## 实际工作方式

假设两台调度器虚拟机提供服务身份 `dispatch.internal.example`。为每台虚拟机创建一个不同的工作负载条目，并为它们设置相同的服务标签。随后，服务条目的选择器会将它们归为服务端点。下面的清单展示了这种关联；请将文档示例地址替换为分配给实际虚拟机且可访问的地址：

```yaml
apiVersion: networking.istio.io/v1
kind: WorkloadEntry
metadata:
  name: dispatch-vm-a
  namespace: logistics
  labels:
    app: dispatch
spec:
  address: 192.0.2.41
  ports:
    http: 8080
---
apiVersion: networking.istio.io/v1
kind: WorkloadEntry
metadata:
  name: dispatch-vm-b
  namespace: logistics
  labels:
    app: dispatch
spec:
  address: 192.0.2.42
  ports:
    http: 8080
---
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: dispatch-legacy
  namespace: logistics
spec:
  hosts:
  - dispatch.internal.example
  location: MESH_INTERNAL
  ports:
  - number: 80
    name: http
    protocol: HTTP
  resolution: STATIC
  workloadSelector:
    labels:
      app: dispatch
```

示例中的端口映射允许服务端口映射到名为 `http` 的工作负载端口。部署前，请根据所选 Istio API 版本检查端口命名和映射。将资源应用到受控命名空间，并检查它们：

```sh
kubectl apply -f dispatch-endpoints.yaml
kubectl -n logistics get serviceentry,workloadentry
istioctl proxy-config endpoints deploy/scheduler.logistics
```

检查客户端代理是否收到预期的端点地址，然后从网格内的调度器发起健康检查请求。如果缺少端点，请对照服务选择器和工作负载标签，并确认可见性和命名空间范围。如果端点已显示但请求失败，请检查路由、主机防火墙、进程监听器和协议。Kubernetes API 成功接受应用请求，只能确认对象已被接受，不能证明服务运行正常。

对于税务服务提供商，首先将其 DNS 主机名注册为单独的外部服务。如果审计策略要求集中出口，请为指定主机和端口配置网关路由。从获准的客户端测试正向场景，并从不应绕过网关的工作负载测试负向场景。如果要求中包含阻止直连路径，请确认网络控制措施确实能够阻止直连。网关日志应显示目标地址，同时还需通过应用层检查确认 TLS 和 HTTP 行为正常。

迁移期间，应明确划分责任边界。平台团队可以负责服务条目和路由，虚拟机团队则负责端点变更和服务运行状况。虚拟机地址变更时，应先更新工作负载条目，再切换流量。如果 API 完全迁移到 Kubernetes，只有在客户端已解析到预期服务且测试确认新端点正常后，才能移除外部端点记录。这种分阶段的方法可以避免过时的虚拟机与健康的 Pod 争用流量，也能避免依赖客户端仍在使用时就删除端点数据。

:::warning 常见问题
- **假设 Kubernetes 能发现虚拟机端点。** 请显式注册端点，或使用负责发现端点的文档化集成方式。
- **编写的选择器与任何工作负载标签都不匹配。** 逐字比较标签，并在应用配置后检查代理端点。
- **把已接受的清单当作在线服务。** 从实际的网格客户端测试虚拟机监听器和网络路径。
- **认为系统会自动选择出口网关。** 为所需主机添加路由配置并验证其生效。
- **策略要求集中出口时仍允许直接出站。** 将路由配置与网络控制结合起来，确保无法绕过网关。
:::

```oca-lab
{
  "id": "istio-ica-018-vm-visibility",
  "type": "branch",
  "title": "追踪 VM 端点可见性",
  "prompt": "一台旧版 VM 对一个网格命名空间可用，对另一个不可用。根据证据找出范围边界。",
  "start": "caller",
  "nodes": {
    "caller": {
      "prompt": "只有一个命名空间无法访问虚拟机，另一个仍收到 HTTP 200。比较什么能找出差异？",
      "choices": [
        {
          "label": "重启 VM，因为任何网格连接故障都表示进程已停止。",
          "verdict": "avoid",
          "outcome": "重启期间原本正常的调用方也会中断。",
          "explain": "这台 VM 已经能为另一个命名空间提供服务。重启可能中断正常服务，却无法修正故障调用方的可见范围。"
        },
        {
          "label": "比较生效的 ServiceEntry 可见性和故障代理的端点列表。",
          "verdict": "best",
          "outcome": "可确认调用方能否发现虚拟机。",
          "explain": "按命名空间区分的成功情况指向范围或选择问题。将故障代理的端点列表与 ServiceEntry 的导出和可见性设置进行比较。",
          "next": "scope"
        }
      ]
    },
    "scope": {
      "prompt": "出错的代理看不到虚拟机。ServiceEntry 仅向正常的命名空间导出。两个调用方都已获准访问。应修改什么？",
      "choices": [
        {
          "label": "谨慎调整导出或注册范围，然后验证故障代理的端点列表。",
          "verdict": "best",
          "outcome": "第二个调用方可以发现获准使用的服务。",
          "explain": "端点缺失和命名空间限制表明问题在可见性。只授予所需范围，并确认端点发现结果。"
        },
        {
          "label": "替换 VM 地址，并向所有命名空间导出所有服务。",
          "verdict": "avoid",
          "outcome": "整个网格都能发现无关的服务。",
          "explain": "现有证据不支持更改地址，而导出所有服务的范围过宽。保留已知端点。"
        }
      ]
    }
  }
}
```

:::predict VM 服务出现在端点清单中，但一个命名空间的调用失败，另一个命名空间的调用成功。VM 健康检查为绿色。首次修正应依据哪些证据？
比较 ServiceEntry 和 WorkloadEntry 的可见性、命名空间导出设置、选择器，以及故障调用方生效的路由和端点列表。VM 健康检查为绿色，不支持进程整体故障的判断；另一个命名空间调用成功，则提示范围或选择可能不同。确认故障代理具有预期端点且能够访问它之前，不要更改 VM 地址。
:::

:::exam-lens 考试重点
- 使用 `WorkloadEntry` 表示具体的虚拟机或其他非 Kubernetes 端点。
- 将工作负载端点数据与客户端访问的服务身份结合起来。
- 区分外部主机注册与通过出口网关路由。
- 分别验证端点选择、可达性和网关路径。
:::

## 总结

- `WorkloadEntry` 描述单个外部工作负载及其地址。
- 服务条目可以选择匹配的工作负载条目，以构成逻辑服务。
- 选择器、标签、端口、地址和网络可达性必须相互匹配。
- 出口网关是专用的出口代理，需要显式配置路由。
- 服务发现、路径控制和端点运行状况是彼此独立的运维事项。
