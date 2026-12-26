---
id: ica-l-005
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-3
lang: zh-hans
title: 使用经过审查的配置自定义 Istio 安装
summary: 使用有版本控制的安装配置，有意调整 Istio 控制平面、网格和组件。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/install/istioctl/
  title: Install with Istioctl (Istio)
  checked: '2026-12-13'
  expect:
  - strongly recommended for production
  - manifest generate
- url: https://istio.io/latest/docs/reference/config/istio.operator.v1alpha1/
  title: IstioOperator Options (Istio)
  checked: '2026-12-13'
  expect:
  - desired installed state of Istio components
  - customization of the default profile values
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
某区域医疗网络正在为 Istio 部署准备生产集群。平台团队需要将访问日志发送到标准输出，并希望通过同一项经过审查的变更启用入口网关。一名运维人员提议使用一系列命令行覆盖项，但变更委员会需要一个可重复使用、能在安装前检查的配置工件。
:::

## 需要了解的内容

### 安装配置表示期望状态

Istio 安装包含一个基准配置文件和有意进行的自定义设置。使用 `istioctl` 时，配置输入可以是一个 `IstioOperator` YAML 资源。其 `spec` 描述 Istio 组件期望的安装状态，并自定义所选配置文件提供的值。空的规范会产生默认组件值，因此不应将省略的设置理解为已禁用。请根据目标环境选择配置文件，然后只设置该环境所需的差异。

`istioctl install` 命令会将所选配置应用到当前 Kubernetes 上下文所指向的集群。因此，选择上下文也是变更审查的一部分。运维人员运行安装命令前，请确认集群、命名空间、发行版本和获批的配置修订版本。文件有效但指向了错误的集群，仍然属于操作失败。请将配置文件与变更理由和审查记录一同纳入版本控制。

### 选择正确的配置层

安装设置按其功能分组。`meshConfig` 包含控制平面组件内部使用的设置，例如访问日志配置。`components` 控制安装组件及其 Kubernetes 资源设置，包括是否启用某个组件。`values` 是经过验证的图表值透传字段，但安装 API 中已有直接表示的设置应放在相应的高层字段中。这样可以让配置更易读，并减少对底层图表名称的依赖。

设置应放在拥有其含义的配置层。例如，启用出口网关属于组件决策。配置全网格的访问日志路径属于网格配置。Kubernetes 资源请求或限制应放在该组件的资源设置中。将所有设置都当作不透明的图表值，会增加审查难度，还可能掩盖 API 已直接建模的字段。

`istioctl` 也接受 `--set` 参数，供短期实验使用。文档说明，命令行覆盖项和文件是表达设置的等效方式，同时建议生产环境使用 `-f`。文件能为审查者提供完整工件，并减少重复安装对 shell 历史记录的依赖。请将短期探索与用于管理生产网格的配置分开。

### 应用前检查生成的资源

配置描述用户意图。生成的清单则显示该意图与所选发行版附带的图表最终生成哪些 Kubernetes 资源。`istioctl manifest generate` 可以渲染清单，以供检查和跟踪变更。请使用计划用于安装的相同配置文件和覆盖项，否则渲染结果就无法代表提议的变更。

请检查生成的输出，留意意外资源、缺失的组件、命名空间假设，以及发行版更新带来的变化。配置有助于跟踪预期设置。渲染后的清单还包含图表级输出，即使用户配置没有变化，这些输出也可能改变。因此，在升级期间，以及需要清晰审计记录的控制平面变更中，审查清单很有价值。

| 工件或设置 | 表达的内容 | 审查用途 |
|---|---|---|
| 配置文件 | Istio 组件和值的基准集合 | 确认其适用于目标环境 |
| `IstioOperator` 规范 | 用户选择的安装自定义设置 | 在源代码管理中审查预期差异 |
| 生成的清单 | 根据所选输入渲染出的 Kubernetes 资源 | 检查实际资源并跟踪渲染变化 |
| `--set` 覆盖项 | 命令中传递的单项设置 | 适合简短测试，单独审计较困难 |

## 实际操作方式

对于该医疗网络，团队将网格和组件决策保存在一个小型配置文件中。此示例启用入口网关，并将访问日志发送到标准输出。它不会更改默认配置文件或无关的组件值。

```yaml
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: default
  meshConfig:
    accessLogFile: /dev/stdout
  components:
    ingressGateways:
    - name: istio-ingressgateway
      enabled: true
```

首先，检查当前上下文以及集群安装流程所要求的命名空间。然后在版本控制中审查该文件。`profile` 字段确定基准配置。`meshConfig.accessLogFile` 设置网格的日志目标。组件条目明确启用指定的网关。这是一项针对性自定义设置，无关的配置文件值仍采用发行版默认值。

应用前，请使用相同的输入渲染清单，并将输出与变更证据一同保存：

```sh
kubectl config current-context
istioctl manifest generate -f istio-install.yaml > rendered-istio.yaml
```

检查渲染后的文件，确认其中包含网关资源和预期的控制平面对象。还要将其与上次获批的渲染结果进行比较。渲染输出发生变化，可能是因为显式修改了配置，也可能是因为 Istio 发行包中的图表发生了变化。如果清单符合预期，请使用经过审查的配置进行安装：

```sh
istioctl install -f istio-install.yaml
```

安装后，检查生成的工作负载并确认网关可用。如果验证或安装报告了无效设置，不要用未记录的 `--set` 值来补救。请修正已检入的源文件，重新生成清单，然后重复审查流程。这样可以确保只有一份说明集群当前配置如何形成的记录。

团队会在变更工单中记录配置提交、所选 Kubernetes 上下文、渲染后的清单、安装输出和安装后检查结果。清单是证据，不能替代对集群运行状况的验证。资源即使语法有效，调度或权限问题仍可能导致其工作负载无法就绪。

请确保文件只包含由 Istio 安装管理的设置。应用团队可能需要为其工作负载、流量规则或授权策略单独编写清单。将这些应用资源混入安装工件，可能会模糊控制平面变更的审批者与服务行为的负责人。审查者应能从工件的用途判断其影响范围。如果一项变更同时涉及平台安装和应用路由，请将审查拆分为彼此关联的变更，并明确执行顺序和回滚步骤。

如果组织需要比较升级情况，请将生成的输出作为有版本控制的证据保留。差异可能揭示新增的集群范围资源，或小型覆盖文件中未体现的容器参数变化。当所选配置文件或捆绑图表在不同发行版之间发生变化时，差异尤其有用。差异本身无法说明实际操作影响，因此应将每项重大资源变化与发行说明及服务负责人的维护计划关联起来。

:::warning 常见问题
- **在未经验证的上下文中应用配置。** 运行任何安装命令前，请确认当前集群。
- **将配置文件视为生产环境的保证。** 配置文件只是基准。请检查其中的组件，并只自定义工作负载所需的设置。
- **将所有值都放在 `values` 下。** 如果安装 API 中有直接字段，应优先使用该字段；只有不存在更高层字段的图表设置才使用透传字段。
- **审查使用不同输入生成的清单。** 请在渲染命令中包含所有预期的配置文件值和覆盖项。
- **只保留命令历史记录。** 请将生产环境选择保存在经过审查的文件中，以便其他运维人员复现。
:::

:::exam-lens 考试重点
- 将请求的安装变更对应到配置文件、网格配置或组件配置层。
- 说明为什么生产安装使用配置文件比零散的命令行覆盖项更有利。
- 区分用户配置与渲染后的 Kubernetes 清单。
- 验证目标上下文，并在应用变更前检查生成的输出。
:::

:::predict 经过审查的 IstioOperator 文件启用了 ingress gateway，但生成的 manifest 中没有预期的 gateway Deployment。当前配置文件是 `minimal`，且该文件的 `spec.values` 设置的是无关的 access log 字段。操作员首先应检查哪些证据？
检查渲染后的组件配置，并在 `components` 部分显式启用 gateway。minimal 配置文件不会安装所有组件，而无关的 values 透传设置也不会启用 gateway。将 access log 设置保留在适当的网格配置层，重新生成 manifest，并在应用前比较目标资源。
:::

## 总结

- `IstioOperator` 配置记录 Istio 安装的期望状态和配置文件自定义设置。
- 使用与设置用途相符的配置字段。
- `istioctl manifest generate` 有助于在安装前检查和跟踪渲染后的资源。
- 确保配置文件、覆盖项、上下文和渲染证据与经过审查的变更保持一致。
