---
id: ica-l-001
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-1
lang: zh-hans
title: 使用 istioctl 安装 Istio，谨慎变更集群
summary: 准备目标上下文，选择配置文件，使用已保存的配置进行安装，并验证生成的控制平面。
origin: ai-draft
sources:
- url: https://istio.io/v1.26/docs/setup/install/istioctl/
  title: Install with Istioctl
  checked: '2026-12-13'
  expect:
  - istioctl install
  - default profile
- url: https://istio.io/v1.26/docs/setup/additional-setup/config-profiles/
  title: Installation Configuration Profiles
  checked: '2026-12-13'
  expect:
  - default
  - minimal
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
某区域医疗网络已批准在一个暂存集群中部署服务网格。平台工单注明了集群、版本、配置文件和一项必需的网格设置。此前的一次变更曾将测试配置文件安装到了错误的上下文中，因此变更经理现在要求操作员在接触 API 服务器之前证明目标正确，并检查渲染后的配置。
:::

## 需要了解的内容

### CLI 会安装到 Kubernetes 上下文所指向的集群

`istioctl` 是 Istio 命令行安装程序和诊断客户端。它的安装命令会针对当前 Kubernetes 上下文所选定的集群执行操作。因此，上下文选择是一项操作控制，而非表面细节。即使命令语法正确，如果 kubeconfig 上下文指向生产集群，命令仍可能修改该集群。

安装前，请检查当前上下文并与工单核对。`kubectl config current-context` 会打印所选上下文的名称。`kubectl cluster-info` 有助于确认 API 端点。不过，上下文名称只是标签。团队还应使用常规访问控制验证账户、集群身份和变更环境。不要从暂存环境的操作手册中复制命令后，就假定 shell 中仍是相同的上下文。

CLI 随附与其版本匹配的图表。Istio 安装指南将这些编译进 CLI 的图表称为默认图表。这种配套关系降低了操作员意外将 CLI 二进制文件与无关图表文件组合使用的可能性。版本归档还包含可供检查和自定义的清单。在变更记录中固定 Istio 版本，并使用该版本文档中的语法。本课程示例使用 v1.26。不要仅凭较新版本的示例就认定 v1.26 支持某个标志。

### 配置文件决定初始组件集

配置文件是一组有名称的安装默认值。默认配置文件是许多生产安装的实用起点。demo 配置文件会启用更广泛的功能集，适合评估，不是通常的生产起点。minimal 配置文件包含控制平面，并将网关等数据平面组件留待单独配置。配置文件只是基线，不能取代对最终设置或特定集群设计的审查。

配置文件的选择应符合所需架构。如果任务要求采用常规控制平面并在后续配置网关，minimal 可能合适。如果请求要求标准安装，通常应选择 default。demo 可能适用于一次性实验环境，但额外的组件和设置会增加资源使用，也可能掩盖生产设计实际需要的内容。不要仅因 demo 这个名称听起来很完整就选择它。

### 让生产配置便于审查

安装程序接受简短的 `--set` 覆盖项，也可通过 `-f` 使用配置文件。命令行覆盖项适合简短演示，但配置文件更便于审查、版本管理、比较和附加到变更记录中。即使安装由 `istioctl` 驱动，该配置资源使用的 API kind 仍是 IstioOperator。若支持的配置接口已有相应安装设置，请避免手动编辑生成的 Kubernetes 对象。

安装命令还支持生成供检查的清单。清单生成是离线渲染步骤。它不会执行相同的、面向集群的安装行为，并且在命名空间创建、验证资源、资源排序和清理方面存在注意事项。仅在工作流确实需要渲染后的清单时使用，并妥善安排这些职责。对于直接交互式安装，`istioctl install` 是更简单的控制路径。

### 验证不只是命令成功

命令完成表示所请求的安装操作已完成。这本身并不能证明每个 Pod 都已就绪、集群有足够容量，或工作负载已加入网格。命令执行后，请检查 Istio 命名空间、部署和 Pod。确认控制平面已就绪，并将实时状态与计划采用的配置文件和配置进行比较。然后只测试预期范围，例如指定的暂存工作负载，再将工单标记为完成。

| 方法 | 最适用场景 | 审查注意事项 |
|---|---|---|
| 使用默认值的 `istioctl install` | 使用与版本匹配的图表进行直接安装 | 确认上下文和预期配置文件 |
| `istioctl install -f` | 使用经过审查的设置进行可重复安装 | 确保文件与版本一致 |
| `istioctl install --set` | 小型临时示例或明确的一次性覆盖项 | 确保所有覆盖项都记录在变更记录中 |
| `istioctl manifest generate` | 离线渲染以供检查，或采用基于清单的交付路径 | 明确处理命名空间、验证、排序和清理 |

## 实际操作方式

平台工程师已获批 v1.26 版本制品和暂存 kubeconfig。所请求的安装使用 default 配置文件，并将访问日志输出到标准输出。示例使用文件，以便审查者查看完整的预期设置。

首先确认目标。以下命令只检查本地 Kubernetes 配置和集群身份：

```sh
kubectl config current-context
kubectl cluster-info
istioctl version
```

将上下文和 API 端点与工单核对。确认 `istioctl` 客户端属于获批版本。如果集群身份不明确，请勿继续。生产操作手册还可以在执行任何写入操作前记录变更 ID、操作员身份和预期命名空间状态。

编写一份精简的配置文件：

```yaml
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: default
  meshConfig:
    accessLogFile: /dev/stdout
```

检查文件中是否存在非预期设置。`profile` 字段确定基线。`meshConfig` 条目更改网格访问日志的输出目标。此示例不会尝试配置网关或应用注入。这些属于部署计划中的其他部分。

若要直接安装，请运行：

```sh
istioctl install -f istio-staging.yaml
```

阅读终端输出中的拟议变更，并按照变更流程处理任何确认提示。如果已安装版本在该版本的文档中提供了试运行或清单渲染工作流，请酌情将其用于预检。不要从较新版本臆造命令选项。安装后检查资源：

```sh
kubectl get pods -n istio-system
kubectl get deployments -n istio-system
kubectl get services -n istio-system
```

操作员应等待控制平面部署变为可用状态。如果 Pod 一直处于 Pending 状态，请先检查调度事件和集群容量，再重试。如果出现 webhook 或 API 错误，请记录错误信息，并与安装先决条件进行比较。初始故障原因尚未查明时，不要反复应用变更。验证观察到的资源与预期配置文件一致，并确认没有误用其他上下文。

仅在一次性演示集群中，可以直接在命令中选择配置文件：

```sh
istioctl install --set profile=demo
```

这种简洁形式便于探索配置文件，但不能替代将生产环境选择保存到经过审查的文件中。对于仅供审查的渲染路径，`istioctl manifest generate` 可以生成 Kubernetes YAML，但操作员必须另外规划命名空间创建和生命周期管理。不要将此命令与直接安装程序混淆。

:::warning 常见陷阱
- **只相信上下文名称，而不检查端点。** 写入前，请根据变更记录确认当前上下文和集群身份。
- **在生产集群中选择 demo。** 根据架构选择配置文件，没有需求时避免添加评估组件。
- **混用来自不同版本的 `istioctl` 二进制文件和外部图表。** 使用版本匹配的制品并验证客户端版本。
- **在未记录的命令行中设置大量选项。** 使用经过审查的文件，以便重复执行和审计变更。
- **将生成的清单当作直接安装。** 使用离线渲染时，应规划验证、排序、命名空间和清理行为。
- **安装程序提示成功后就停止。** 关闭变更前，检查控制平面资源和就绪状态。
:::

:::exam-lens 考试重点
- 识别 `istioctl install` 会将目标设为 Kubernetes 配置所选定的集群。
- 区分 default、demo 和 minimal 配置文件的预期用途。
- 选择配置文件以实现可重复且便于审查的安装。
- 了解清单生成是单独的离线工作流，并承担额外的生命周期管理职责。
- 安装后验证控制平面，而不能只依赖命令完成信息。
:::

:::predict 工单注明目标为暂存环境，但 `kubectl config current-context` 输出 `prod-west`；`cluster-info` 也显示生产 API 端点。已保存的 Istio 配置和配置文件均通过审查。操作员在渲染或安装前必须做什么？
在运行任何会更改集群的命令前停止操作，切换到获批的暂存上下文，并使用团队可信的集群清单核实集群身份。然后使用固定版本的 Istio 渲染并检查已审查的配置。配置有效并不能消除目标集群错误的风险，仅凭上下文名称也不足以证明目标正确。
:::

## 总结

- 每次安装前都检查 Kubernetes 上下文和集群身份。
- 使用版本匹配的 `istioctl` 和安装制品。
- 将配置文件视为初始组件集，并确保其符合设计要求。
- 将生产设置保存在经过审查的配置文件中。
- 只有在规划好额外职责时才使用清单生成。
- 确认已安装的控制平面已就绪，并符合获批的变更。
