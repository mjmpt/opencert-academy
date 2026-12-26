---
id: ica-l-002
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-1
lang: zh-hans
title: 按依赖顺序使用 Helm 安装 Istio 组件
summary: 添加 Istio chart 仓库，在 istiod 之前安装基础 CRD，并验证 Helm release 和 Kubernetes 资源。
origin: ai-draft
sources:
- url: https://istio.io/v1.26/docs/setup/install/helm/
  title: Install with Helm
  checked: '2026-12-13'
  expect:
  - helm install
  - istio-base
- url: https://istio.io/v1.26/docs/setup/install/istioctl/
  title: Install with Istioctl
  checked: '2026-12-13'
  expect:
  - default profile
  - manifest generate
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
一家物流公司通过 Helm release 标准化 Kubernetes 附加组件，并由其 GitOps 团队记录这些 release。网格变更交由一名操作员负责，他必须在新集群中安装 Istio，同时明确各组件的归属。部署工单要求先安装自定义资源定义，再安装控制平面，并在每个阶段之后执行可审计的状态检查。
:::

## 需要了解的内容

### Helm 将每次 chart 安装表示为一个 release

Helm 将 Kubernetes 资源打包为 chart，并将一次安装作为具有名称和命名空间的 release 进行跟踪。Istio 的 Helm 安装流程将安装拆分为多个组件。base chart 提供 Istio 自定义资源定义及相关共享资源。这些定义必须先于依赖它们的控制平面和网格配置资源存在。discovery chart 会安装 `istiod`，即分发配置和工作负载证书的控制平面服务。

安装顺序很重要，因为在自定义资源定义注册之前，Kubernetes 无法创建自定义资源。先应用控制平面可能会导致故障，看起来像是 Istio 配置无效，实际问题却是缺少 API 类型。稳妥的流程是安装 base，检查 release 已部署，再安装 `istiod`，并检查 release 和部署状态是否正常。

Istio 官方 Helm 指南还介绍了 gateway chart 和 CNI 插件等可选 chart。它们是独立组件，各自需要决定部署位置和配置。仅仅因为控制平面存在，并不意味着一定需要 gateway。CNI 插件有安装顺序要求：如果设计中使用它，应在继续安装控制平面之前，按照文档规定的节点安装。具体 release 和 chart 值请遵循对应版本的指南。

### 仓库与版本保持一致

安装前，请按照官方版本说明添加或检查 Istio chart 仓库。查看 Helm 将解析出的 chart 版本。团队可以固定 chart 版本以确保可重复性，并应避免在不同组件间无意混用版本。本课示例使用 Istio v1.26。chart 仓库可能会随时间变化，实际执行变更时应查阅当前文档。

Helm values 用于自定义 chart。`helm show values` 可以显示 chart 支持的 values，但某个组件的设置可能不适用于另一个 chart。请确保 values 文件的适用范围明确并经过审查。不要认为 `istiod` 使用的某个 value 也会配置 gateway。与带有许多覆盖项的冗长命令行相比，小而明确的 values 文件更容易理解。

### 当 release 跟踪符合运维需求时选择 Helm

如果团队需要标准的 chart 生命周期命令和各组件的 release 记录，Helm 会很有用。`istioctl` 提供 Istio 专用安装流程，使用配置档案和配置 API。这些工具都可以安装 Istio，但它们的归属和配置模型不同。除非遵循有文档记录的迁移流程，否则不要使用这两种工具分别管理同一批资源。多个管理器可能会对字段归属、资源清理以及预期的真实数据源产生分歧。

Helm release 处于已部署状态是重要的检查点，但这并不能证明控制平面 Pod 已就绪，也不能证明数据平面已配置。请检查 release、Kubernetes 部署、Pod、服务以及相关事件。如果 chart 安装超时，应先检查原因再重试。超时后资源可能仍然存在，再次尝试可能会增加故障诊断的复杂性。

| 组件或方法 | 用途 | 运维顺序 |
|---|---|---|
| `istio/base` chart | 安装包括 CRD 在内的共享资源 | 在使用 Istio API 的组件之前安装 |
| `istio/istiod` chart | 安装控制平面 | 在 base 部署后安装 |
| `istio/gateway` chart | 安装 gateway 部署 | 仅在入口或出口设计需要时添加 |
| `istioctl install` | 带配置档案的 Istio 专用安装程序 | 使用其自身的配置和生命周期流程 |

## 实际操作方式

工程师有一个新集群，并已为正确的上下文配置 Helm。首先，验证上下文和 release 计划。使用所选版本对应的文档化仓库 URL 添加官方 Istio chart 仓库，然后刷新仓库元数据。以下命令展示了官方安装指南中的 Helm 组件安装顺序。在运维操作手册中，应使用与所选 Istio 版本对应的 chart 版本。

安装 base chart，并在需要时创建其命名空间：

```sh
helm install istio-base istio/base \
  --namespace istio-system \
  --create-namespace
```

检查 release：

```sh
helm list --namespace istio-system
helm status istio-base --namespace istio-system
```

确认 base release 已部署后再继续。如果目标安装使用 revision，请遵循对应版本的指南，并为 base chart 包含所需的 revision 设置。由于工单描述的是默认安装，简单示例省略了 revision 专用值。

只有在 base 步骤成功后，才安装控制平面：

```sh
helm install istiod istio/istiod \
  --namespace istio-system \
  --wait
```

`--wait` 要求 Helm 在其配置的超时时间内等待资源就绪，但不能代替独立验证。请同时检查 Helm 和 Kubernetes：

```sh
helm status istiod --namespace istio-system
kubectl get deployments,pods,services --namespace istio-system
kubectl get events --namespace istio-system --sort-by=.lastTimestamp
```

将已部署的 release 和工作负载状态与工单进行比较。如果部署尚未就绪，请检查 Pod 事件、镜像可用性、资源请求以及集群准入错误。在控制平面正常之前，不要继续执行工作负载接入，也不要安装可选 gateway。

如果需要 ingress，请创建专用命名空间，并使用经过批准的 values 将 gateway chart 作为单独的 release 安装。按照对应版本的指南检查命名空间标签和 gateway 配置。这种分阶段顺序有助于操作员判断问题属于共享 API、控制平面还是 gateway 组件。

另一种方案是 `istioctl install`，它会选择一个安装配置档案并应用整合后的 Istio 配置。它不是 Helm release。对于同一组资源，应指定一种权威管理方式。在有计划的迁移过程中，请遵循 Istio 文档中的接管或迁移指南，备份相关资源，并在变更前审查归属方面的影响。

```oca-lab
{
  "id": "ica-l-002-helm-order-branch",
  "type": "branch",
  "title": "按依赖顺序安装 Helm 组件",
  "prompt": "根据记录的 release、命名空间和就绪状态证据，选择下一步受控管理操作。",
  "start": "sequence",
  "nodes": {
    "sequence": {
      "prompt": "变更工单要求安装新的 v1.26。`istio-base` 尚不存在，也没有建立任何 Istio CRD。运维人员首先应做什么？",
      "choices": [
        {
          "label": "将匹配的 `istio/base` chart 安装为 base release，然后在安装 `istiod` 前验证其 Helm 状态和 CRD。",
          "verdict": "best",
          "outcome": "先建立基础定义，再创建依赖它们的控制平面资源",
          "explain": "Base chart 提供后续 Istio 资源所需的 CRD。进入控制平面安装前，先核实固定的 chart 版本、release 名称、命名空间和 CRD 的 Established 状态。",
          "next": "controlplane"
        },
        {
          "label": "先安装 `istiod`，如果 Kubernetes 报告未知类型，再安装 base chart。",
          "verdict": "avoid",
          "outcome": "依赖顺序被颠倒",
          "explain": "控制平面可能依赖 Istio API 定义。先安装控制平面可能因可预见的依赖问题而失败，也会增加诊断难度。"
        }
      ]
    },
    "controlplane": {
      "prompt": "Base release 已部署，所需 CRD 的状态为 Established。`istiod` release 仍不存在。下一步是什么？",
      "choices": [
        {
          "label": "安装 gateway chart，因为 gateway 会创建 `istiod` 使用的 API 定义。",
          "verdict": "avoid",
          "outcome": "把可选流量组件误当成前置条件",
          "explain": "Gateway 是单独选择的组件，不能替代 base chart 提供的 CRD。请遵循所选安装方式的文档化 chart 顺序。"
        },
        {
          "label": "在计划的命名空间中安装匹配的 `istiod` chart，然后检查 Helm 状态和 Deployment 就绪状态。",
          "verdict": "best",
          "outcome": "控制平面在已验证的 base release 之后安装",
          "explain": "Base release 和 CRD 已就绪。安装匹配的控制平面，并在添加可选组件前验证 Helm release 状态和 Kubernetes 工作负载就绪状态。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **在 base chart 之前安装 `istiod`。** 所需的 API 定义可能缺失；应等到 base release 部署后再继续。
- **认为 Helm 状态意味着每个 Pod 都正常。** 应分别检查部署、Pod、服务和近期事件，以获取不同方面的证据。
- **没有需求却安装 gateway。** 将 gateway 视为可选组件，单独决定是否需要对外暴露以及如何配置。
- **使用不匹配的 chart 版本。** 固定版本系列，并在安装前检查每个 chart 版本。
- **同时使用 Helm 和 `istioctl` 管理同一批资源。** 选择一个权威管理器，或采用有文档记录的迁移计划。
- **不检查遗留资源就重试失败的安装。** 重试前检查 release 状态和 Kubernetes 资源。
:::

:::exam-lens 考试重点
- 说明为什么 Istio base chart 必须先于控制平面 chart 安装。
- 识别 Helm release 名称、命名空间和状态命令。
- 区分 base、控制平面和可选 gateway 组件。
- 当基于 chart 的生命周期跟踪符合运维模型时，选择 Helm。
- 同时验证 Helm release 状态和 Kubernetes 工作负载就绪情况。
:::

:::predict 安装 `istiod` chart 时报告 Istio 自定义资源类型未知，但 Kubernetes API 运行正常。Helm 显示目标命名空间中没有已部署的 `istio-base` release。下一步应如何纠正？
先安装匹配版本的 Istio base chart，并确认其 CRD 已建立；然后使用相同的固定版本和目标命名空间安装或重试 `istiod`。证据指向 API 定义缺失，而不是控制平面参数错误或 API 整体故障。继续操作前确认 CRD 和 release 状态。
:::

## 总结

- Helm 将 Istio 作为多个独立组件 release 安装。
- 在 `istiod` 之前安装 base 资源，以确保所需 API 定义存在。
- 仅在设计需要时添加 gateway 或 CNI，并遵循文档规定的顺序。
- 使 chart 版本与所选 Istio 版本保持一致。
- Helm release 已部署只是其中一项检查，不能作为完整的健康证据。
- 避免 Helm 与 `istioctl` 对同一批资源产生相互竞争的归属。
