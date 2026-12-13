---
id: cka-l-1.4b
exam: cka
lang: zh-hans
title: "使用 Kustomize overlay 管理环境差异"
summary: "使用 Kustomize base 和 overlay 渲染各环境的清单，无需 Helm chart。"
---

## 场景

三个环境需要使用相同的 deployment，但副本数、镜像和资源限制各不相同。复制 YAML 目录会在几周内产生配置偏差。管理员保留一个 base，为每个环境建立精简 overlay，再用 overlay patch 调整副本数、镜像和命名空间。Kustomize 是纯 YAML 工具，已集成在 kubectl 中。对于不以 Helm chart 作为打包标准的集群，课程会用它管理这些环境差异。

## 需要了解的内容

### Base 保存共享定义

Base 是包含 kustomization.yaml 的目录，其中列出 Deployment、Service 和 ConfigMap 等资源清单。Base 应与环境无关，不写 production 副本数或 staging 主机名。`kubectl apply -k directory` 会将 base 和 overlay 渲染为最终对象。Kustomize 已包含在 kubectl 中，考试环境无需额外安装二进制文件。Base 像代码一样进行版本管理，在 pull request 中审查，并供所有 overlay 重用。不同环境引用同一组文件，而非各自维护可能悄悄分叉的副本，配置偏差因此减少。

一个 base，多种 overlay。复制会产生偏差，引用共享文件则不会。

### Overlay 只修改差异

Overlay 目录会引用 ../base，并添加 patch，例如设置不同环境的副本数、镜像标签、资源请求、命名空间和 ConfigMap 值。Strategic merge patch 和 JSON6902 patch 可以调整字段，无需重写整个对象。每个 overlay 还可添加名称前缀和通用标签，但名称前缀可能使硬编码对象名的脚本失效。Staging overlay 可修改三个字段，production overlay 则使用不同值。由于只包含差异，审查 diff 更简单。应用前运行 `kubectl kustomize overlay` 可查看渲染结果，延续 Helm 中先渲染、再安装的做法。

应用前先渲染 overlay。小型 patch diff 容易审查，完整副本则不容易。

### Patch 根据 kind 和名称定位对象

Patch 条目会选择 kind 和名称，再提供要合并的内容。较新的 Kustomize 版本也可以按标签 selector 选择目标。Image transformer 可以统一改写镜像仓库和标签，适用于 staging 使用 pull-through registry 的情况。Replicas transformer 可清晰调整副本数。场景中的管理员只需在 overlay 的一个配置段中，把 API Deployment 镜像改为 staging registry mirror，而不必编辑 base YAML。渲染阶段如果 patch 目标不匹配就会明确报错，比悄悄应用到错误对象更好。

在渲染时发现 patch 错误，好过运行时才发现改错对象。

### Kustomize 和 Helm 以不同方式打包

Helm 使用 values 为模板化 chart 设置参数，并在集群中保存 release 历史。Kustomize 则在纯清单上叠加 YAML patch，不使用模板语言，也不记录 release 历史。复杂 chart 生态和回滚历史适合 Helm，纯清单工作流和 GitOps patching 则适合 Kustomize。CKA 课程同时列出两者，因为生产集群中经常都会使用。要能判断何时选哪个：自有清单的环境差异使用 overlay；需要升级历史的第三方组件使用 chart。

按资源归属选择：打包组件用 chart，自有清单用 overlay。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。部署三个环境 overlay 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把三个环境 overlay 部署视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

渲染 base、staging 和 production overlay，并安全应用 staging 结果。

1. 创建包含 Deployment、Service、ConfigMap 和 kustomization.yaml 的 base 目录。
2. 创建 staging 和 production overlay，分别 patch 副本数、镜像和资源配置。
3. 使用 kubectl kustomize 渲染每个 overlay，并比较输出。
4. 将 staging overlay 应用到 staging 命名空间，并验证 rollout。
5. 确认 production overlay 只在指定字段上与 staging 不同。

```bash
kubectl kustomize overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/api -n staging
kubectl diff -k overlays/production/
```

渲染结果会显示 API server 收到的确切对象。Staging overlay 在不修改通用 base 的情况下，调整副本数、镜像仓库镜像源和资源限制。kubectl diff 会把 production 变更与实时状态比较，避免意外替换。还要观察 rollout status，因为 apply 成功不代表 Pod 已经收敛。

| 层级 | 内容 | 环境差异 |
|---|---|---|
| Base | 共享清单 | 不包含环境专属配置 |
| Overlay | Patch 和命名空间 | 副本数、镜像、资源 |
| 渲染结果 | 最终 YAML | apply 实际创建的对象 |

## 常见错误

- **每个环境复制一份目录。** 配置立即开始分叉。引用同一个 base。
- **在 base 中写入环境专属值。** 所有 overlay 都会继承错误值。Base 应保持通用。
- **不审查渲染结果。** Patch 错误可能把字段改错后仍成功应用。先输出渲染的 YAML。
- **名称前缀使脚本意外失效。** 生成的对象名会破坏硬编码引用。除非调用方有预期，否则不加前缀。
- **Helm 和 Kustomize 同时修改同一对象。** 两种管理方式会争抢字段。每个对象只由一个工具管理。

## 考试重点

- 使用 kustomization.yaml 构建 base 和 overlay。
- 按环境 patch 镜像、副本数和资源。
- 应用 overlay 前先渲染并比较差异。
- 区分 Kustomize overlay 和 Helm release。

## 小结

- 部署三个环境 overlay 前，先读取当前集群状态，再做变更。
- **Base 保存共享定义：** Base 是列出资源清单的 kustomization 目录。
- **Overlay 只修改差异：** Overlay 引用 ../base，并增加环境所需 patch。
- **Patch 根据 kind 和名称定位对象：** Patch 条目会选择 kind 和名称，再提供合并内容。
- **Kustomize 和 Helm 以不同方式打包：** Helm 将模板化 chart、values 和 release 历史结合起来管理。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
