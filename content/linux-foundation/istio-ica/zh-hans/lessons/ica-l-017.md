---
id: ica-l-017
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-5
lang: zh-hans
title: 将 SaaS 端点建模为 Istio 服务
summary: 使用 ServiceEntry 注册外部 API，然后路由并验证网格内调用。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/egress/egress-control/
  title: Accessing External Services
  checked: '2026-12-13'
  expect:
  - ServiceEntry
  - external services
- url: https://istio.io/latest/docs/reference/config/networking/service-entry/
  title: Service Entry
  checked: '2026-12-13'
  expect:
  - ServiceEntry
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
某区域性保险公司的理赔平台会调用供应商托管的欺诈评分 API，地址为 `risk.example.net`。从开发人员笔记本发起调用时可以正常工作，但网格策略变更后，从已接入网格的生产命名空间发起调用会超时。平台团队需要一个稳定的服务名称，以便网格路由和遥测能够识别，同时让供应商端点继续位于 Kubernetes 之外。
:::

## 需要了解的内容

### 注册表边界

Istio 维护一个服务注册表，其中汇集了 Kubernetes 服务和已配置的服务条目。`ServiceEntry` 会添加一个网格无法通过其他方式发现的服务。它不会安装外部应用、创建 Kubernetes Pod，也不会让原本不可达的网络路径变得可达。DNS 解析、防火墙规则、代理环境和远程服务健康状况仍是独立的问题。应将它视为服务身份和流量配置，而不是隧道。

在 Sidecar 模式下，出站行为取决于网格的出站流量策略。在默认的 `ALLOW_ANY` 行为下，Envoy 可以将发往未知目标的请求直接转发出去。显式服务条目仍然很有用，因为它为 Istio 提供了一个已知主机和端口，供路由和策略关联。在 `REGISTRY_ONLY` 下，未知目标会被阻止，因此调用方使用外部服务之前，必须先注册该服务。不要根据笔记本测试成功就推断网格模式。请检查已安装的网格配置和工作负载的代理配置。

服务条目的 `hosts` 字段用于标识目标名称。客户端必须使用与配置的主机匹配的名称，通常是 URL 中的 DNS 名称或有意配置的别名。其 `ports` 用于描述服务端口和协议。`resolution` 决定 Istio 如何获取目标地址。`DNS` 允许代理解析主机名。`STATIC` 使用条目中提供的地址或关联的工作负载条目中的地址。对于地址可能变化的公共 SaaS 主机名，DNS 解析通常比固定一个临时地址更合适。

### 外部服务与外部工作负载

具有稳定 DNS 名称的远程 API 可以通过服务条目表示，无需添加 Kubernetes 端点。在虚拟机或旧版主机上运行的服务可能需要显式配置工作负载端点。`WorkloadEntry` 用于描述单个工作负载实例，包括其地址和标签。服务条目可以选择这些工作负载条目，让网格流量策略将 Kubernetes 实例和非 Kubernetes 实例作为同一逻辑服务的端点处理。应根据实际存在的资源选择配置：不要仅仅因为 SaaS API 位于集群外，就为它创建工作负载记录。

`location` 字段用于区分网格内部服务语义和外部服务语义。当客户端目标地址应予保留，而不是由代理解析时，服务条目也可以使用 `resolution: NONE`。这种配置适用于特定场景，不应作为 DNS 故障的通用变通方案。首先要确定由哪个组件解析主机名，以及代理收到的是什么地址。

### 路由和出站控制

Istio 识别该主机后，可以使用 `VirtualService` 匹配请求并应用路由行为，也可以使用 `DestinationRule` 为目标定义策略。单独使用 `ServiceEntry` 并不会将流量导向专用出站网关。网关设计会增加一条受控路径，通常还会将网关选择与路由规则结合起来。网络防火墙控制仍决定哪些节点或网关 Pod 可以访问互联网。

流量路径取决于所选的数据平面模式。Sidecar 模式会在工作负载代理处拦截出站流量。Ambient 模式使用自身的流量捕获和 waypoint 功能，并非所有 Sidecar 假设都适用。依赖特定代理行为前，请先确认部署模式。对于目标级任务，应区分外部服务注册与特定出站路径的强制执行。

### 对比

| 需求 | Istio 资源或设置 | 提供的功能 | 不提供的功能 |
|---|---|---|---|
| 为 DNS 托管的外部 API 命名 | 使用 DNS 解析的 `ServiceEntry` | 注册表身份，以及供网格配置使用的已知主机 | 远程可达性或应用健康状况 |
| 表示虚拟机实例 | `WorkloadEntry`，通常由服务条目选择 | 非 Kubernetes 端点的地址和标签 | 虚拟机预配或代理安装 |
| 将已知主机路由到网关 | `VirtualService` 和网关配置 | 已选定的网格路由 | 云防火墙授权 |
| 允许访问未知出站主机 | 出站策略 `ALLOW_ANY` | 在适用模式下，将目标注册表中不存在的目标直接转发出去 | 细粒度服务身份或审计控制 |

## 实际工作方式

理赔团队负责 TCP 端口 443 上名为 `risk.example.net` 的 API。首先确认从节点或网关路径可以进行 DNS 解析并使用网络出站。然后注册外部主机。以下示例声明了一个外部 DNS 服务，并将端口 443 提供给 Istio：

```yaml
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: fraud-api
  namespace: claims
spec:
  hosts:
  - risk.example.net
  location: MESH_EXTERNAL
  ports:
  - number: 443
    name: tls
    protocol: TLS
  resolution: DNS
```

通过团队的常规变更流程应用清单。确认资源已被接受，然后检查该服务和调用方代理配置。命令中应使用实际的工作负载命名空间和 Pod 标签：

```sh
kubectl apply -f fraud-api.yaml
kubectl -n claims get serviceentry fraud-api
istioctl proxy-config clusters deploy/claims-api.claims
```

集群名称或显示的服务可能会因已安装的版本和代理配置而异。关键是确认代理中存在与所配置主机和端口对应的目标。然后从已接入网格的调用方发起受控请求，检查应用日志，并与代理访问日志或遥测进行比对。如果服务缺失，请检查命名空间可见性、主机名拼写、端口，以及正确的控制平面是否已观察到该对象。如果服务存在但调用失败，请分别测试 DNS 和网络可达性。

如果供应商发布的 DNS 端点可能变化，团队应避免使用原始 IP 地址。如果外部工作负载使用固定地址，则应有意建模该端点，并确认地址生命周期的责任方。过时的静态地址可能导致配置语法仍然有效，却把流量发送到已失效的主机。依赖标签选择工作负载时，应保持标签一致，并将端点更新与服务所有权记录在同一份运维变更记录中。

如果需要更严格的出站控制，安全团队可能会要求所有供应商流量都经过专用出站网关。这属于单独的设计：安装或选择网关、定义到该网关的路由，并确认网关的出站网络路径。服务条目用于命名外部目标，网关路由用于选择路径。通过测试请求和网关遥测证据验证两者。不要声称服务条目本身会创建出站允许列表。

:::warning 常见陷阱
- **将服务条目当作防火墙规则。** 它注册服务身份。请分别检查 Kubernetes 网络策略、云防火墙和外部路由。
- **假设未知主机总是被阻止。** 检查网格出站流量策略和数据平面模式。
- **使用供应商主机名背后可能变化的 IP。** 对动态公共端点优先使用 DNS 解析，并验证代理解析行为。
- **为 SaaS 服务创建工作负载条目。** 对虚拟机等实际外部实例使用显式工作负载端点，而不要把它当作外部服务的通用要求。
- **只在网格外测试。** 从受影响的工作负载运行受控测试，因为流量捕获和代理配置会改变路径。
:::

:::predict 已注册的 SaaS 主机名可在工作站解析，但网格内工作负载的请求失败，代理遥测也没有显示上游连接尝试。是否可以断定供应商端点不可用？
不可以。首先验证 ServiceEntry 主机名、解析模式、端口、导出范围，以及调用工作负载的 sidecar 可见性。工作站 DNS 解析成功，并不能证明网格中存在注册表条目，也不能证明代理能够解析并路由到目标。如果注册表和出站策略均正确，再通过受控请求比较代理 DNS 与连接证据，然后判断是否应归因于 SaaS 供应商。
:::

:::exam-lens 考试重点
- 判断外部主机何时需要 `ServiceEntry` 才能成为已知的网格服务。
- 区分由 DNS 支持的外部服务与特定的非 Kubernetes 工作负载端点。
- 将注册表配置与 DNS、网络可达性和防火墙控制区分开来。
- 认识到需要集中式出站控制时，还要额外配置网关路由。
:::

## 总结

- `ServiceEntry` 将无法通过 Kubernetes 发现的主机添加到 Istio 注册表中。
- 对地址可能变化的外部服务，DNS 解析更合适。
- `WorkloadEntry` 用于描述具体的外部工作负载端点，例如虚拟机。
- 已知服务可以进行路由和观测，但仅注册服务并不能确保其可达。
- 集中式出站控制除了服务注册之外，还需要网关和路由设计。
