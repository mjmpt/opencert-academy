---
id: ica-l-004
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-2
lang: zh-hans
title: 安装 ambient 组件并为工作负载启用 ambient 模式
summary: 按顺序安装 ambient 控制平面和数据平面组件，验证其就绪状态，然后安全地为工作负载命名空间启用 ambient 模式。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ambient/install/helm/
  title: Install ambient mode with Helm
  checked: '2026-12-13'
  expect:
  - base chart
  - ztunnel chart
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - The ztunnel (Zero Trust tunnel) component is a purpose-built, per-node proxy
  - Waypoint proxies run outside of application pods
- url: https://istio.io/latest/docs/ambient/usage/add-workloads/
  title: Add workloads to the mesh
  checked: '2026-12-13'
  expect:
  - there is no need to restart applications
  - istio.io/dataplane-mode=ambient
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
一家软件公司准备在新建的暂存集群中启用 ambient 模式，为生产环境上线做准备。变更单要求明确安装顺序、显式的工作负载启用步骤，以及证明流量由预期数据平面处理的证据。由于暂存集群承载集成测试，运维人员还必须保留安全的移除路径。
:::

## 需要了解的内容

### 各组件承担不同职责

安装 ambient 模式并不是部署单个代理。基础 Helm chart 会安装 Istio 自定义资源定义和集群角色。Istiod 提供控制平面，用于配置代理。CNI 节点代理会检测 ambient 工作负载，并配置 Pod 与 ztunnel 节点代理之间的流量重定向。ztunnel chart 会部署 ambient 节点代理。Waypoint 是额外部署的 Envoy，在工作负载需要第 7 层功能时使用。

安装顺序取决于组件依赖关系。基础组件最先安装。在文档所述的 Helm 工作流中，控制平面和 CNI 节点代理要先于 ztunnel 安装。Waypoint 并非每个 ambient 工作负载的前置条件。仅当工作负载所需功能需要第 7 层处理时才安装。Ingress 网关是用于南北向流量的单独选择，与启用 ambient 模式不是一回事。

### Helm values 和配置档

Istio 的 ambient Helm 说明建议在生产环境中使用 Helm 安装 ambient 模式，因为各组件分别打包。这种拆分让运维人员能够控制控制平面和数据平面组件的升级步骤。`profile=ambient` value 用于为适用的 chart 配置 ambient 设置。Helm 配置档会设置一组 values；它们与用于分组安装或移除组件的 `istioctl` 配置档并不完全相同。将一种安装方式的标志复制到另一种方式之前，请先查阅 chart 文档。

可以通过单独的 `--set` 参数或 values 文件提供 Helm values。对于受控环境，文件更便于审核和复用；命令行设置则可能适用于小范围、明确的变更。记录所用的 chart 版本和 values，以便后续运维人员能够复现部署。应根据目标 Istio 版本验证 chart 配置，避免把最新文档示例与较旧的考试版本或集群版本混用。

大多数集群默认没有 Kubernetes Gateway API CRD。仅当部署使用该 API 时才需要这些 CRD。ambient 安装指南演示了如何检查 Gateway API CRD，并在缺失时安装所需版本。如果网格不使用相关 CRD，就不要为了“以防万一”而安装无关 CRD，以免扩大变更范围却毫无帮助。

### 启用工作负载是单独的操作

安装 ambient 组件后，集群具备了运行 ambient 模式的能力。但这不会自动将每个命名空间或 Pod 都纳入 ambient 数据平面。通过文档规定的命名空间或 Pod 标签启用工作负载。这样的边界有助于逐步推出，并限制初始测试范围。为现有工作负载启用 ambient 模式后，应按照推出流程确保 Pod 已配置为所选模式。

必须在多个层级检查就绪状态。Helm release 状态用于确认 release 是否已部署。Kubernetes Pod 状态用于确认节点代理、控制平面和 ztunnel Pod 是否就绪。应用探针和服务请求用于验证已启用 ambient 模式的工作负载能否通信。ztunnel Pod 正在运行是必要证据，但不能证明正确的命名空间已启用 ambient 模式，也不能证明应用策略已生效。

| 组件或操作 | 目的 | 应收集的证据 |
| --- | --- | --- |
| `base` chart | 安装 Istio CRD 和集群角色 | Helm release 已部署；预期 CRD 已存在 |
| `istiod` chart | 提供网格控制平面 | 控制平面 Pod 已就绪 |
| `cni` chart | 检测 ambient Pod 并配置流量重定向 | 各节点上的 CNI Pod 已就绪；启用事件状态正常 |
| `ztunnel` chart | 提供每个节点上的 ambient 代理 | 工作负载所在节点上的 ztunnel Pod 已就绪 |
| 命名空间启用 | 选择纳入 ambient 数据平面的工作负载 | 目标 Pod 已重启或完成协调，并通过流量测试 |
| Waypoint，如有需要 | 提供指定的第 7 层功能 | 请求经过 waypoint，且预期的第 7 层策略生效 |

### 移除操作可能影响活动流量

移除 ambient 组件前，先按照文档中的清理流程，将已启用的工作负载移出 ambient 数据平面。Istio 的 Helm 指南提醒，卸载 CNI 或 ztunnel 不会移除已启用 Pod 中现有的流量重定向规则。过早移除这些组件可能会中断工作负载连接。操作顺序与安装顺序同样重要。

## 实际操作方式

暂存环境的运维人员会先检查集群访问权限、平台前置条件和 Helm 客户端，然后再更改集群。运维人员配置 Istio chart 仓库并更新索引：

```shell
helm repo add istio https://blob.istio.io/istio-release/charts
helm repo update
```

团队会在变更记录中固定版本，并在配置需要持久化时使用经过审核的 values 文件。以下命令展示了文档规定的组件安装顺序。这些命令仅用于说明；生产自动化应使用组织固定的 chart 版本和经过审核的 values。

```shell
helm install istio-base istio/base -n istio-system --create-namespace --wait
helm install istiod istio/istiod -n istio-system --set profile=ambient --wait
helm install istio-cni istio/cni -n istio-system --set profile=ambient --wait
helm install ztunnel istio/ztunnel -n istio-system --wait
```

如果团队使用 Kubernetes Gateway API，就会先检查所需 CRD 是否已安装，再应用 Gateway 资源。如果不使用该 API，就不会将这项集群级变更纳入变更单。团队还会单独决定是否需要安装 ingress 网关 chart。基于 Gateway API 的设计可能不需要单独管理 Istio ingress 网关 chart。

Helm 操作完成后，运维人员检查 release 状态和 Pod：

```shell
helm ls -n istio-system
kubectl get pods -n istio-system
```

运维人员确认基础组件、控制平面、CNI 和 ztunnel release 均已部署，且相关 Pod 已就绪。如果工作负载所在节点上的节点代理未就绪，团队会在启用 ambient 模式前停止操作。这样可以避免将组件健康问题演变成应用连接故障。

随后，变更只为测试命名空间启用 ambient 模式，并分别测试一个成功请求和一个被拒绝的请求。启用命令示例如下：

```shell
kubectl label namespace integration istio.io/dataplane-mode=ambient
kubectl get pods -n integration
```

启用 ambient 模式不要求重启应用 Pod。团队应遵循适用于其版本和工作负载控制器的当前启用与迁移指南。运维人员会记录哪个测试客户端调用了哪个服务、预期的授权结果是什么，以及实际观察到的应用响应。对于需要 HTTP 路由或第 7 层授权的服务，变更单会添加 waypoint，并单独测试该路由。

如果测试失败，团队会检查命名空间标签、工作负载 Pod 状态、相关节点上的 CNI 和 ztunnel 健康状况，以及策略或 waypoint 配置。团队不会为了排查问题而立即删除 ztunnel。首先应确定故障源于控制平面配置、节点流量重定向、工作负载就绪状态，还是应用行为。

清理时，运维人员按照文档流程移除命名空间或 Pod 的启用标签，验证应用连接，然后才考虑移除 ambient chart。平台团队会保留 CRD，除非变更明确包含移除 CRD，且已了解所有依赖资源。Chart 卸载本身按设计不会移除 CRD。区分这两种操作，可以避免清理任务意外删除其他团队使用的 API 定义。

```oca-lab
{
  "id": "ica-l-004-ambient-enrollment-branch",
  "type": "branch",
  "title": "验证 ambient 安装和工作负载加入",
  "prompt": "根据记录的 release、命名空间和就绪状态证据，选择下一步受控管理操作。",
  "start": "ready",
  "nodes": {
    "ready": {
      "prompt": "Helm 报告 ambient 组件 release 均已部署，但承载试点工作负载的一个节点上，ztunnel DaemonSet 有一个不可用 pod。运维人员是否应将生产命名空间加入 ambient？",
      "choices": [
        {
          "label": "将生产环境加入 ambient，并依赖其余 ztunnel pod 覆盖该节点。",
          "verdict": "avoid",
          "outcome": "节点覆盖尚未健康，工作负载加入范围却将扩大",
          "explain": "必须检查与工作负载相关节点上的 ambient 就绪情况。扩大变更前，先解决不可用 pod，并检查其事件。"
        },
        {
          "label": "暂缓加入，检查受影响的 pod 和节点事件，并验证所有试点节点上的 ztunnel 就绪情况。",
          "verdict": "best",
          "outcome": "工作负载加入前先检查数据平面",
          "explain": "Release 级别的已部署状态可能与节点级问题同时存在。先确认 ztunnel 覆盖健康，再加入工作负载。",
          "next": "enroll"
        }
      ]
    },
    "enroll": {
      "prompt": "试点节点状态健康。某命名空间没有 `istio.io/dataplane-mode=ambient` 标签，其应用只需要 Layer 4 连通性。下一步安全操作是什么？",
      "choices": [
        {
          "label": "为试点命名空间添加文档规定的 ambient 加入标签，并验证一个代表性工作负载的流量路径。",
          "verdict": "best",
          "outcome": "明确启用加入，并在工作负载层面验证",
          "explain": "该标签会将命名空间加入 ambient 模式。加入后验证实际工作负载行为；节点代理就绪本身不能证明命名空间已加入。"
        },
        {
          "label": "先安装 waypoint，因为每个 ambient 工作负载都需要它才能进行基本连通。",
          "verdict": "avoid",
          "outcome": "把可选的 Layer 7 组件误当成必需组件",
          "explain": "Ambient 工作负载无需 waypoint 也可使用 Layer 4 安全覆盖。只有工作负载需要 Layer 7 功能时才添加 waypoint。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- 以任意顺序安装 chart。应先安装基础组件，并遵循文档规定的依赖顺序。
- 认为安装会自动启用所有应用。支持 ambient 模式与为工作负载启用 ambient 模式是两个不同的操作。
- 仅凭 Helm 状态就判定成功。应检查 Pod、节点覆盖范围、工作负载就绪状态和实际服务流量。
- 为每个工作负载都安装 waypoint。仅在第 7 层需求需要时添加；ztunnel 可提供基础第 4 层覆盖网络。
- 在工作负载仍处于启用状态时移除 CNI 或 ztunnel。应先取消工作负载的启用状态，并验证其流量路径。
- 在常规 chart 移除过程中删除 Istio CRD。Helm chart 删除不会自动移除 CRD，移除 CRD 还可能影响自定义资源。
:::

:::exam-lens 考试重点
- 了解 base、istiod、CNI、ztunnel 和可选 waypoint 组件的职责。
- 识别文档规定的 ambient Helm 安装顺序，并牢记基础组件最先安装。
- 区分集群能力组件的安装与命名空间或 Pod 的启用操作。
- 在扩大推出范围前，验证控制平面、节点数据平面和工作负载流量。
- 安全安排清理顺序，避免在已启用工作负载仍依赖流量重定向时移除相关组件。
:::

:::predict 安装 ambient 后，ztunnel DaemonSet 在每个节点都已就绪，但测试命名空间没有 ambient 启用标签，其流量也未出现在网格观测中。这能证明 ztunnel 安装失败吗？
不能。DaemonSet 就绪证明节点代理已运行，而命名空间缺少启用配置说明工作负载尚未加入 ambient 模式。检查命名空间和 Pod 状态，为目标命名空间应用文档规定的 ambient 启用标签，并验证有代表性的工作负载流量和代理路径。仅当工作负载需要 Layer 7 功能时才添加 waypoint。
:::

## 总结

- Ambient 模式需要不同的控制平面和数据平面组件。
- Base、istiod、CNI 和 ztunnel 职责不同，且有特定安装顺序。
- 启用操作是显式的，并可限定到某个命名空间或工作负载组。
- Waypoint 是可选组件，为需要第 7 层功能的工作负载提供支持。
- 移除 ambient 组件前，应先取消工作负载的启用状态并验证其运行情况。
