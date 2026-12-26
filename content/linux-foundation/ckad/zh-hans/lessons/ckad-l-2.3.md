---
id: ckad-l-2.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.3
lang: zh-hans
title: 使用 Helm 安全部署 chart
summary: 使用 Helm 安全部署 chart。谨慎执行变更，检查生成的资源，并验证结果。
origin: ai-draft
sources:
- url: https://helm.sh/docs/intro/using_helm/
  title: Using Helm
  checked: '2026-12-12'
  expect:
  - This guide assumes you are familiar with charts, repositories, and releases
- url: https://kubernetes.io/docs/reference/tools/
  title: Kubernetes tools reference
  checked: '2026-12-12'
  expect:
  - Helm is a tool for managing packages
- url: https://kubernetes.io/docs/reference/glossary/
  title: Kubernetes glossary
  checked: '2026-12-12'
  expect:
  - a reproducible way of creating and sharing Kubernetes applications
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
一家区域性软件公司已统一其 API 容器，但各团队仍在手动编写 Kubernetes 清单。平台团队为暂存环境的发布选定了一个现有 Helm chart。你的任务是使用明确的 release 名称安装该软件包，检查渲染后的资源，并使用相同配置进行推广，同时避免混淆 chart 与正在运行的 release。
:::

## 需要了解的内容

Helm 将 Kubernetes 资源打包成 chart。一个 chart 包含模板、默认值、元数据，有时还包含依赖项。release 是一个已安装的 chart 实例，具有名称和修订历史。区分二者很重要，因为暂存环境和生产环境可以安装同一个 chart，但使用不同的 release 名称和值，因此升级其中一个不会自动改变另一个。CKAD 考试目标要求你使用 Helm 部署现有软件包，而不是编写 chart 或操作 chart 仓库。

首先确认平台团队提供的 chart 来源和版本。仓库是分发 chart 的端点，而 chart 名称用于标识其中的软件包。刷新仓库元数据可让 Helm 获取当前版本。在受控变更中，应固定 chart 版本，避免之后更新仓库时选中不同的软件包。软件包版本和应用版本可能不同。审查变更时应记录两者。

values 文件用于覆盖 chart 默认值。如果 chart 提供相应设置，可用它配置特定环境的副本数、镜像标签、Service 类型或资源请求等。只有 chart 模板使用某个 values 键时，该键才会生效。在假设某个键受支持之前，先检查 chart 文档和渲染结果。避免将凭据放入普通 values 文件。Kubernetes Secret 有自己的保护要求，Helm release 数据也可能保留所提供的值。

release 名称是用于操作的标识。应在 list、status、history、upgrade 和 rollback 命令中保持名称一致。安装成功表示 Helm 已提交渲染后的资源，但这并不能证明 Pod 已变为 Ready，也不能证明应用正在提供流量。应继续检查 rollout，并单独检查 Service 或应用健康状态。软件包操作与工作负载健康状态的区别，是实践中常见的重要区分。

为了确保部署可重复，应在变更记录中保留 chart 版本、values 文件、namespace 和 release 名称。应有意选择 namespace。chart 可能会在其中创建命名空间范围的对象，但集群范围的资源和 chart hook 可能产生更广泛的影响。部署到生产环境之前，应检查 chart 内容和所需权限。升级 release 可能一次更改许多对象，因此审查时应比较拟采用的 values 和渲染后的清单。

## 实际操作方式

```sh
helm repo add platform https://charts.example.invalid/platform
helm repo update
helm show chart platform/catalog --version 4.2.1
helm install catalog-staging platform/catalog --version 4.2.1 \
  --namespace staging --create-namespace -f values-staging.yaml
helm status catalog-staging -n staging
kubectl rollout status deployment/catalog -n staging
helm history catalog-staging -n staging
```

上面的仓库 URL 是占位符，不是来源引用。实际任务中，应使用管理员提供的仓库。该命令固定 chart 版本为 4.2.1，并在需要时创建 staging namespace。release 名称是 catalog-staging。其他环境应使用自己的 release 名称和 values 文件。安装前先检查 chart 元数据，避免根据相似名称推断软件包身份。

如果 release 已存在，可使用 `helm upgrade catalog-staging platform/catalog --version 4.2.1 -n staging -f values-staging.yaml`。操作后检查 `helm status` 和 `helm history`。然后检查实际工作负载类型，并等待相应的 rollout 完成。如果 chart 安装的是 Job 或 StatefulSet，应使用相应的状态字段，而不是这里展示的 Deployment 命令。

| 操作 | Helm 操作 | 可确认的内容 |
|---|---|---|
| 首次安装 | `helm install` | 从 chart 创建一个具名 release |
| 更改现有 release | `helm upgrade` | 应用新的 chart 或 values 修订 |
| 检查 release | `helm status` | 显示 release 状态和说明 |
| 工作负载健康状态 | `kubectl get` 和 rollout 检查 | 显示 Kubernetes 对象是否已收敛 |

下面的命令序列假定平台团队已配置名为 platform 的可信 chart 仓库，并提供了 values 文件。chart 和版本是示例软件包标识，请替换为实际获批的 chart。先检查可用版本和 chart 元数据，再安装到目标 namespace。--create-namespace 选项会在 namespace 不存在时创建它，但不会创建 chart 可能需要的所有前置条件。

安装后，应分别查询 Helm 和 Kubernetes。Helm status 描述 release 状态和说明。kubectl rollout status 报告 Deployment 是否已收敛。chart 可能包含 StatefulSet 或 Job，因此应检查实际资源类型，不要假定每个软件包都是 Deployment。更改 release 之前先查看 Helm history。修订历史有助于在后续变更失败时确定要回滚到哪个修订。

升级时应沿用相同的 release 标识和 chart 引用。如果希望完整声明配置保持明确，应再次提供目标 values 文件。Helm 支持 reuse-values 行为，但依赖隐藏的先前状态会增加审查难度。回滚会恢复先前的 release 修订，但不会撤销数据库迁移或已发送消息等外部副作用。将回滚用于事件响应之前，应验证应用兼容性。

下面的比较区分了软件包对象和运行时证据。Helm 适用于软件包生命周期管理。kubectl 仍适用于检查对象及其控制器状态。这两个命令都不能替代应用级检查。生产运行手册通常会结合使用它们，以同时验证软件包操作和用户可见的服务。

考试中常见的一种判断题，是选择对现有 chart 执行操作的命令。install 创建具名 release。upgrade 更改现有 release。list 和 status 用于检查 release。get values 和 get manifest 用于查看生效配置或渲染后的对象。如果任务要求部署现有软件包，不要选择创建 chart 的命令。不要把仓库别名与 release 名称混淆。

应用 chart 前，应检查 namespace、release 名称、chart 版本和 values 文件。应用后，应同时验证 Helm 的 release 状态和 Kubernetes 资源。如果 Pod 处于 pending 状态，应调查调度、镜像拉取和资源限制，而不是反复重新安装 chart。如果渲染出的对象不正确，应修正 values 或 chart 版本，然后执行 upgrade。将变更限制在请求的软件包和 namespace 范围内。

在事件复盘中，应区分 Helm 命令失败和应用失败。模板渲染错误发生在 Kubernetes 收到对象之前。API 验证错误发生在 Kubernetes 拒绝一个或多个对象时。Pod pending 或就绪检查失败则发生在对象创建之后。读取命令输出，然后检查指定资源。对已存在的 release 重复执行 install 可能产生不同错误，但无法解决 chart 或工作负载的根本故障。

当通过自动化部署 chart 时，Helm values 的优先级很重要。提供的 values 文件和明确的命令行覆盖项都可能改变默认值。在条件允许时，应将最终输入保存在受版本控制的文件中，确保内容可见。不要把 Secret 值复制到 shell 历史记录中。审查输出时，应将生效的 values 和清单与获批配置进行比较，并确认 chart 版本与变更记录中指定的版本完全一致。

namespace 用于组织命名空间范围的资源和访问边界，但并不会隔离所有集群能力。chart 可能会通过 ClusterRole、webhook 或自定义资源请求集群范围的权限。安装前应审查这些资源。如果任务只要求部署命名空间范围的应用，应避免授予无关的集群权限。每个 namespace 中的 release 名称也应保持唯一，以免与现有安装冲突。

使用 history 了解变更顺序。如果 revision 三更改了 Deployment 镜像并导致失败，revision 二可能是一个有用的配置回滚点。回滚前，应检查 chart 更改了哪些内容，并考虑持久卷或外部数据库是否已经发生变化。恢复 Kubernetes 配置无法撤销数据转换。对于有状态软件包，应根据应用兼容性计划协调回滚。

在临时集群或有记录的实验环境中练习命令模式。添加仓库，刷新索引，检查 chart 版本，安装固定版本，并查询 release。然后渲染或检查已安装的清单，并观察相关工作负载。使用无害的测试软件包和 namespace。学习重点是选择命令并验证结果，而不是记住某个 chart 仓库 URL。

限时考试中，输入命令前先阅读要求的结果。如果题目要求部署现有软件包，应确定合适的 Helm 操作，并保留指定的 chart 和 release 详情。避免更改无关资源。包含最终状态检查的简洁命令序列更安全，因为每一步都会单独显示错误，并为修正留出时间。

:::predict Helm 报告 release `catalog-staging` 已部署，但 Deployment 没有 Ready 副本，Pod 报告镜像拉取错误。Helm 操作成功是否证明应用已成功发布？
不能。Helm 记录了 release 操作，但 Kubernetes 工作负载证据表明镜像无法拉取。检查渲染后的镜像引用、registry 访问权限和 Pod 事件。对同一 release 重复安装无法修复错误或无法访问的镜像。修正问题后，升级同一 release，并单独验证控制器是否已收敛。
:::

```oca-lab
{
  "id": "ckad-2-3-catalog-helm-triage",
  "type": "branch",
  "title": "排查 Chart 发布问题",
  "prompt": "区分 Helm release 状态与 Kubernetes 运行时证据。",
  "start": "release",
  "nodes": {
    "release": {
      "prompt": "Helm status 显示已部署，但 catalog Deployment 没有 Ready 副本。Pod 事件显示渲染后的镜像出现 ImagePullBackOff。首先应调查什么？",
      "choices": [
        {"label": "检查渲染后的镜像名称和标签，然后核实获批的 registry 访问权限以及准确的 Pod 事件消息。", "next": "fix", "verdict": "best", "outcome": "直接调查发生故障的运行时层", "explain": "release 已存在，但 Kubernetes 无法获取镜像。渲染后的配置和 Pod 事件可以帮助区分镜像名称错误或缺少标签，与 registry 授权或可用性问题。"},
        {"label": "使用相同的 release 名称和值文件反复运行 helm install，直到 Pod 变为 Ready。", "verdict": "avoid", "outcome": "观测到的镜像拉取故障仍未查明", "explain": "重复安装不会修正无效的镜像引用或访问故障，而且该 release 名称已经存在。更改 release 之前，应先诊断报告的镜像拉取问题。"}
      ]
    },
    "fix": {
      "prompt": "Chart values 中包含已过时的镜像标签。平台团队已批准标签 4.2.1。应如何修正并检查现有的 staging release？",
      "choices": [
        {"label": "修改获批的 values 输入，使用固定的 Chart 版本升级现有 release，然后检查 Helm 状态和 Deployment rollout。", "verdict": "best", "outcome": "同一 release 获得可审查的修正", "explain": "升级会保留 release 标识，并明确记录预期的 values 变更。随后确认 Ready 副本数量和有代表性的 staging 响应，因为 Helm 状态与应用健康需要分别检查。"},
        {"label": "删除 namespace 并创建新的 release，但不记录所用的 Chart 版本或 values。", "verdict": "avoid", "outcome": "无关资源和变更证据面临风险", "explain": "删除 namespace 的影响范围远大于修正一个镜像值，还可能移除无关对象。未固定版本的新安装也会降低可复现性。"}
      ]
    }
  }
}
```

:::warning 常见问题
- 安装前没有检查 chart 版本。固定并记录获批的软件包版本。
- 在错误的 namespace 中重复使用 release 名称。检查目标 namespace 和现有 release。
- 认为 Helm 成功就代表 Pod 已就绪。验证 Kubernetes rollout 和应用健康状态。
- 在普通 values 文件中存储凭据。使用获批的 Secret 处理方式。
- 将回滚视为撤销数据库副作用。应先检查应用兼容性。
:::

:::exam-lens 考试重点
- 根据安装、升级、检查或回滚选择对应的 Helm 命令。
- 区分 chart 软件包和具名 release。
- 固定 chart 版本，并提供目标 values 和 namespace。
- 分别验证 release 状态和 Kubernetes 工作负载健康状态。
:::

## 总结

- chart 包含模板和默认值，release 是已安装的实例。
- 使用 install 创建新 release，使用 upgrade 更新现有 release。
- 检查版本、namespace、values 和渲染后的资源。
- Helm 报告 release 操作完成后，确认控制器已收敛。
