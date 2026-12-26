---
id: ica-l-006
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-3
lang: zh-hans
title: 使用 Helm values 自定义 chart 设置
summary: 查找受支持的 chart values，将覆盖项保存在 values 文件中，并在升级 release 前检查渲染后的资源。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/install/helm/
  title: Install with Helm (Istio)
  checked: '2026-12-13'
  expect:
  - custom values file
  - helm show values
  - helm template
- url: https://istio.io/latest/docs/setup/additional-setup/customize-installation/
  title: Customizing the installation configuration (Istio)
  checked: '2026-12-13'
  expect:
  - complete API for customizing the configuration
  - Customize Kubernetes settings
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
一家媒体公司通过 Helm 运行 Istio，并在容量评审后需要提高 `istiod` CPU 请求。此前一位运维人员在命令行中设置了该值，但团队的部署仓库没有记录这条命令。下一个维护窗口需要一个持久的覆盖项、可供评审的渲染结果，以及对现有 Helm release 的更新，而不是手动替换安装。
:::

## 需要了解的内容

### Helm values 可自定义 chart release

Istio 的 Helm 安装由多个 chart 组成，包括用于集群范围自定义资源定义的 base chart，以及用于发现服务的 `istiod` chart。Helm release 名称用于标识某个命名空间中的 chart 安装。Values 用于自定义该 chart 的默认值。Helm 接受单独的 `--set` 参数或 values 文件。如果一项更改包含多个相关设置，或必须在不同环境中一致地重复应用，使用文件更便于评审。

Chart 是 values 的模式边界。某个看似合理的键不一定受当前使用的 chart 版本支持。请先查看计划使用的 chart 的 `helm show values`。确认该值的路径、类型和默认值，然后将其与已安装 release 的 values 进行比较。这样可以避免应用过时参数，或意外更改无关的默认值。

Istio 安装自定义指南还介绍了更高层级的 `IstioOperator` API，用于管理通过 `istioctl` 设置的配置。该 API 为组件启用状态和资源请求等 Kubernetes 设置提供了经过验证的字段。它还提供 Helm 透传选项，用于仍保留在 chart values 中的设置。如果某项设置可通过更高层级 API 直接配置，请在 `IstioOperator` 配置中优先使用该字段。如果直接管理 Helm release，请使用相关 chart 支持的 values，并确保 chart 版本与维护计划一致。

### 预览并更新同一个 release

`helm template` 在本地渲染 chart。它适用于检查即将发送到集群的资源。传入安装或升级时将使用的同一个 chart、命名空间和 values 文件。使用不同输入进行的渲染无法验证拟议的更改。

对于现有 release，Helm 的升级工作流会将新 values 应用到指定名称的 release。请谨慎确认 release 名称和命名空间。在不同名称下更新 release 可能会创建另一个安装，而不是修改团队原本打算更改的控制平面。继续之前，请检查 `helm list` 和 `helm status`，确认 release 及其当前状态。

Values 文件通常只指定所需的覆盖项。请查看 Helm 对现有 values 的处理方式，以及团队选用的确切命令标志。不要将 values 文件当作完整的默认值转储。如果团队在仓库中存储每个默认值，那么未来升级 chart 时可能会无意中继续固定旧默认值。较小的覆盖文件可以更清楚地显示有意设置的差异。

| 方法 | 最适用的情况 | 评审要点 |
|---|---|---|
| `--set key=value` | 临时调整一个值且改动较小 | 确认键的准确名称和 shell 引号 |
| `--values file.yaml` | 可重复应用的多项设置更改 | 一并评审文件和 chart 版本 |
| `helm show values` | 查找 chart 默认值和受支持的键 | 针对相同的 chart 版本运行 |
| `helm template` | 检查本地渲染的 Kubernetes 对象 | 使用升级时的确切输入进行渲染 |
| `helm upgrade` | 更改现有的具名 Helm release | 确认 release 名称和命名空间 |

## 实际操作方式

平台团队会在准备覆盖项前核实已安装的 chart 和 release。它可以使用以下命令检查 chart 默认值和当前 release 元数据：

```sh
helm show values istio/istiod
helm list -n istio-system
helm status istiod -n istio-system
```

假设受支持的 chart values 显示存在一个 `pilot.resources` 映射，并且拟议的更改仅调整 CPU 请求。团队会在 `istiod-values.yaml` 中记录该值：

```yaml
pilot:
  resources:
    requests:
      cpu: 750m
```

该值是 chart 覆盖项示例，必须根据为集群选定的确切 chart 版本进行核实。不要未经检查就将它复制到另一个 release。应用之前，使用相同的 release、chart、命名空间和文件进行渲染：

```sh
helm template istiod istio/istiod \
  --namespace istio-system \
  --values istiod-values.yaml > istiod-rendered.yaml
```

评审者会检查渲染后的 `istiod` Deployment 是否包含预期的请求，并确认该文件不会意外更改其他字段。团队还会根据其 Kubernetes 集群检查渲染结果中的 API 版本，并将输出与当前 release 配置进行比较。渲染有助于发现意外输出，但不能证明集群能够调度生成的 pod。

在变更窗口期间，运维人员使用已批准的文件更新现有 release：

```sh
helm upgrade istiod istio/istiod \
  --namespace istio-system \
  --values istiod-values.yaml \
  --wait
```

随后，运维人员检查 `helm status istiod -n istio-system` 以及 `istiod` Deployment 的就绪状态。如果升级失败，请先收集 Helm 状态和 Kubernetes 事件，再进行其他更改。不要因为控制平面 release 问题而重新安装 base chart。Base chart 的作用不同，它负责管理集群范围的 CRD；运维人员应遵循该 release 的文档化安装和升级顺序。

工单会保留 values 文件版本、chart 引用、渲染后的清单、确切命令和变更后的状态。这样，即使运维人员轮岗或离开团队，之后仍可进行评审。这也有助于区分预期的 values 与较新 chart 版本提供的默认值。

当多个集群使用相同的 release 模式时，应明确记录各环境之间的差异。共享的基准 values 文件可以描述通用设置，而较小的环境专用文件可以描述已批准的差异。运维人员应按照一致的顺序传入这些文件，并以相同的顺序进行渲染。否则，两位运维人员查看相同的单个文件时，评审的有效 values 可能并不相同。在变更记录中记下最终命令或自动化输入。

资源请求也需要进行容量检查。提高 CPU 请求可以让控制平面的调度更可预测，但如果集群节点没有足够的可分配容量，也可能导致 pod 处于等待状态。请将拟议的请求与当前节点容量及现有工作负载进行比较。升级后，检查 Deployment rollout 和 pod 事件。Helm 操作完成只能证明 Helm 已完成其操作；Kubernetes 就绪状态才能确认工作负载是否按预期提供服务。

```oca-lab
{
  "id": "ica-l-006-helm-values-branch",
  "type": "branch",
  "title": "升级 istiod 前评审 Helm values",
  "prompt": "根据记录的 release、命名空间和就绪状态证据，选择下一步受控管理操作。",
  "start": "key",
  "nodes": {
    "key": {
      "prompt": "工单要求更改 CPU request。针对固定版本 chart 运行 `helm show values` 后发现受支持的资源路径，但团队旧文件使用了另一个键。评审者应怎么做？",
      "choices": [
        {
          "label": "保留旧键，因为该 release 以前接受过这个文件。",
          "verdict": "avoid",
          "outcome": "过去曾接受该设置，并不能证明当前 chart 支持这个键",
          "explain": "Chart schema 和版本都很重要。渲染前，将覆盖项与固定版本 chart 的确切 values 及当前 release 配置进行比较。"
        },
        {
          "label": "将精简覆盖项更新为固定版本 chart 所示的受支持路径，然后使用确切的 release 输入进行渲染。",
          "verdict": "best",
          "outcome": "覆盖项与正在评审的 chart 相匹配",
          "explain": "Chart 版本决定其支持哪些 values。修正后的最小覆盖项便于评审预期更改，也能避免保留过时的键。",
          "next": "render"
        }
      ]
    },
    "render": {
      "prompt": "修正后的渲染结果包含所需 CPU 值，但由于加入了第二个 values 文件，也更改了一个无关的 gateway 字段。变更窗口前应怎么做？",
      "choices": [
        {
          "label": "移除或说明非预期的覆盖项，按最终 values 文件的确切顺序重新渲染，并评审差异。",
          "verdict": "best",
          "outcome": "已评审的产物符合预期更改",
          "explain": "Helm 会合并各项 values 输入，因此文件顺序和所有传入文件都会影响最终设置。修正来源后重新渲染，并确认只保留已批准的更改。"
        },
        {
          "label": "继续操作，因为渲染后的 Deployment 中包含所需 CPU 值。",
          "verdict": "avoid",
          "outcome": "一个字段正确，并不代表无关更改是安全的",
          "explain": "渲染结果显示存在未经批准的差异。升级具名 release 前先解决该差异，之后再验证状态和就绪情况。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- **猜测 chart 键。** 创建覆盖项前，先检查确切 chart 和 release 的 values。
- **将 values 应用到错误的 release。** 运行升级前，使用 Helm 确认名称和命名空间。
- **使用与升级输入不同的内容进行渲染。** 两个步骤都使用相同的命名空间、chart 和 values 文件。
- **将所有默认值复制到覆盖文件中。** 除非明确决定要固定默认值，否则只保留有意更改的内容。
- **认为渲染成功就代表控制平面健康。** 操作完成后，验证升级后的 release 和 Kubernetes 工作负载就绪状态。
:::

:::exam-lens 考试重点
- 对于可重复的 chart 自定义，选择 values 文件，并通过 chart 默认值查找有效键。
- 说明为什么评审和升级时 chart 版本、release 名称及命名空间必须一致。
- 区分 Helm chart values 与用于组件和 Kubernetes 设置的 `IstioOperator` 字段。
- 使用本地渲染，在更改正在运行的安装之前检查资源。
:::

:::predict 渲染后的 Helm manifest 包含预期的 CPU request，但现有 `istiod` release 位于 `istio-system` 命名空间，拟议的 upgrade 命令却指向 `mesh-system`。渲染正确就可以执行升级吗？
不可以。资源值正确只是证据的一部分。先通过 Helm 确认现有 release 名称和命名空间，再用升级计划中的准确输入重新渲染。目标命名空间不同可能会创建或指向另一个 release，导致预期的控制平面保持不变。
:::

## 总结

- Helm values 用于自定义具名的 Istio chart release。
- 编写值覆盖项前，先查询目标 chart 的默认值。
- 使用计划更新 release 时的相同输入进行渲染。
- 应用自定义项后，验证 Helm release 状态和工作负载就绪状态。
