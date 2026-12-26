---
id: ckad-l-2.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.4
lang: zh-hans
title: 使用 Kustomize 叠加环境更改
summary: 使用 Kustomize 叠加环境更改。进行有意的更改，检查生成的资源，并验证结果。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
  title: Declarative management with Kustomize
  checked: '2026-12-12'
  expect:
  - kubectl apply with --kustomize or -k flag
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects are persistent entities in the Kubernetes system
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
一个医疗软件团队将同一个 Web 服务部署到测试环境和生产环境。基础清单应保持通用，而生产环境需要不同的副本数、镜像标签和公共主机名。部署工单要求您使用 Kustomize，让环境专属的更改便于审查，也避免分叉维护整套清单。
:::

## 您需要了解的内容

Kustomize 可从 YAML 定制 Kubernetes 对象，无需模板语言。kustomization.yaml 文件会列出资源，并描述转换或补丁。基础目录保存通用资源。叠加目录引用基础目录，并添加环境专属的更改。这种组织方式清晰展现二者关系：生产环境由相同的应用定义构建而来，另外加上一小组明确的差异。

kubectl 命令直接支持 Kustomize。kubectl kustomize 会渲染目录，但不会应用更改。kubectl apply -k 会构建并应用该目录。审查时先渲染很有价值，因为您可以看到经过补丁、名称前缀、标签和镜像替换后的最终对象。输出仍是普通的 Kubernetes YAML，提交时会由 API 服务器进行验证。

资源条目可以指向清单文件，也可以指向另一个包含自身 kustomization 文件的目录。基础目录应描述可复用的资源，不应包含仅供生产环境使用的决策。叠加目录可以设置命名空间、添加通用标签、更改镜像，或应用战略合并补丁或 JSON 补丁。选择能修改目标字段的最小补丁。复制整个对象的大型补丁会掩盖基础定义，并可能在基础定义演进时产生偏差。

Kustomize 转换会操作 Kubernetes 结构化字段。images 转换器可以更新镜像引用，而无需编辑原始 Deployment。补丁可以更改副本数或 Service 字段。namePrefix 可以区分资源名称，但对象之间的引用必须保持一致。Kustomize 能识别许多内置 API 类型。对于自定义资源架构，可能需要配置补丁行为，因为合并语义取决于资源结构。

Kustomize 不会安装软件包仓库，也不会维护类似 Helm 的发布历史。它会根据目录中的文件构建一组期望的清单。随后 Kubernetes 控制器会协调这些对象。因此，Kustomize 适用于声明式环境叠加。这也意味着回滚通常依赖版本控制或之前渲染的配置，而不是 Kustomize 的发布回滚命令。

## 实际操作方式

```text
apps/catalog/base/kustomization.yaml
apps/catalog/base/deployment.yaml
apps/catalog/base/service.yaml
apps/catalog/overlays/production/kustomization.yaml
apps/catalog/overlays/production/replicas-patch.yaml
```

基础目录的 kustomization 会列出通用资源。生产叠加目录可以引用 `../../base`、设置命名空间、更改镜像并应用副本补丁。例如：

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: production
bases:
  - ../../base
images:
  - name: example.invalid/catalog
    newTag: "2.8.4"
patches:
  - path: replicas-patch.yaml
```

请使用已安装 kubectl 版本和当前 Kustomize 文档支持的 API 版本与字段。先运行 `kubectl kustomize apps/catalog/overlays/production` 进行渲染。检查名称、命名空间、选择器标签、副本数和镜像标签。审查通过后，运行 `kubectl apply -k apps/catalog/overlays/production`。确认目标上下文，然后检查发布状态。渲染不会写入 API，应用操作则会写入。

小型补丁可以将 Deployment 的 `spec.replicas: 4` 设为指定值。补丁应绑定到正确的资源类型和资源名称。如果目录没有有效的 kustomization 文件，构建就无法确定要包含哪些资源。不要用生产环境副本替换基础文件，否则会失去共享源文件的关系。

| 方式 | 主要输入 | 适用场景 |
|---|---|---|
| Kustomize 基础目录和叠加目录 | YAML 资源和 kustomization 文件 | 各环境共享资源，仅有少量差异 |
| Helm 发布 | Chart 模板和 values | 现有打包 Chart 具有生命周期 |
| 直接应用清单 | 单个 YAML 文件 | 一小组无需定制的对象已足够 |

示例使用共享基础目录和生产叠加目录。将目录结构保存在版本控制中。基础目录包含 Deployment 和 Service。叠加目录会增加副本数、更改镜像标签并设置生产标签。渲染叠加目录是只读操作。将其应用到生产上下文之前，请审查渲染结果。

使用 kubectl config current-context 和 kubectl config view --minify 确认目标集群和命名空间。Kustomize 可以在配置中指定命名空间，但 kubeconfig 上下文仍决定目标集群。运行 kubectl kustomize overlays/production 进行渲染，并检查最终元数据、选择器、容器镜像、端口和副本数。然后运行 kubectl apply -k overlays/production 进行应用。

应用后，使用 kubectl rollout status deployment/web 和 kubectl get services 检查资源是否收敛。如果补丁更改了选择器，请确保它仍与 Pod 模板标签匹配。如果镜像标签有误，渲染后的清单应能在 API 请求前暴露问题。如果服务主机名由其他控制器管理，Kustomize 只会设置对象字段，不会保证外部 DNS 传播完成。

对比表区分了 Kustomize 与相邻工作流。它不是软件包管理器，也不会替代控制器。基础目录和叠加目录用于组织源文件。渲染后的 YAML 是提交给 API 的期望配置。控制器状态则代表运行时结果。将这些层次分开可以加快故障排查。

常见任务用语包括定制、叠加、补丁或应用某个目录。这些线索通常指向 kubectl -k 或 kubectl kustomize。如果要求在不更改集群的情况下检查配置，只需渲染。如果要求部署，则应用叠加目录。路径必须包含有效的 kustomization 文件；使用 -k 指向任意 YAML 文件会失败，因为该标志要求传入 Kustomize 目录。

检查补丁是否意外扩大了作用范围。若配置为包含选择器字段，通用标签转换可能影响选择器。更改 Deployment 选择器可能会因字段不可变而遭到拒绝。命名空间转换不会将集群范围的资源移入某个命名空间。资源生成器可能会创建 ConfigMap 或 Secret，因此请检查最终输出中的生成名称和引用。

安全的工作流程是确定的：选择环境目录，渲染配置，审查最终对象，应用同一目录，然后检查控制器状态。叠加目录应保持足够精简，让审查者能快速看清差异。当某个仅供生产使用的值变为通用配置时，应有意将其移入基础目录并删除冗余补丁。这样可以避免出现相互竞争的事实来源。

Kustomize 生成器可以根据字面值或文件创建 ConfigMap 和 Secret。生成的名称可能包含内容哈希，有助于工作负载在配置引用更新后检测到配置更改。如果任务指定了确切的对象名称，请检查生成器选项和渲染输出。生成的对象仍然是 Kubernetes API 对象，因此 RBAC 和命名空间规则依然适用。

补丁选择会影响可维护性。战略合并补丁通过部分对象来表达更改，并根据 Kubernetes 架构对内置类型中的列表进行合并。JSON 补丁则会对路径应用明确的操作。只需更改镜像时，使用 images 字段比替换整个容器列表更清晰。需要精确更新字段时，小型补丁更易于审查意图。始终通过渲染确认最终结果。

Kustomize 基础目录可以嵌套，但应避免过深的链式引用，以免难以追踪最终配置。叠加目录应说明其值为何不同。如果测试环境和生产环境仅在镜像和副本数方面有差异，应直接表示这些更改。如果它们需要根本不同的架构，分开定义资源可能比使用复杂的补丁集更清晰。

应用 Kustomize 时，会使用 kubectl 的常规身份验证、上下文、准入和 API 验证行为。构建不会绕过策略。创建特权 Pod 的补丁仍可能被准入机制拒绝。命名空间不匹配仍可能将命名空间范围的对象发送到非预期目标。应用之前，请同时审查转换后的 YAML 和当前 kubeconfig 上下文。

如需回滚，请将叠加目录恢复到已知的先前提交并重新应用，或使用部署系统既定的修订机制。Kustomize 本身不会保存发布历史。除非团队有意审查生成的工件，否则不要将生成输出纳入源代码管理。事实来源是能够重新生成输出的基础目录、叠加目录和引用的补丁。

如果 apply 报告没有更改，表示对于该操作，期望对象表示形式与 API 状态匹配。这并不能证明应用运行正常。请查看 Deployment 的条件、Pod 事件和 Service 端点。如果渲染后的清单正确但运行行为异常，应排查调度、镜像可用性、配置和就绪状态，而不是反复编辑叠加目录。

:::predict staging overlay 渲染出了预期的副本数，但输出也把命名空间改成了 production。副本值正确，下一步就应该应用 overlay 吗？
不应该。渲染后的命名空间明确表明 overlay 指向了错误环境。检查 base 和 overlay 的转换设置，重新渲染 staging，并在应用前确认命名空间及所有变更字段。副本数正确不能让错误的目标环境变得安全。
:::

:::warning 常见问题
- 只有一个环境需要更改，却编辑了基础目录。请使用针对性的叠加目录。
- 未审查渲染输出就进行应用。请先渲染目标目录并检查最终对象。
- 将渲染视为部署。只有任务要求更改集群时才使用 apply。
- 误以为叠加目录会选择集群。请确认 kubectl 上下文和命名空间。
- 为小改动替换整个对象。请限制补丁范围并检查选择器。
:::

:::exam-lens 考试重点
- 识别 kustomization 目录，并选择 kubectl kustomize 或 kubectl apply -k。
- 说明可复用基础目录与环境叠加目录之间的关系。
- 应用之前先渲染并审查最终清单。
- API 接受对象后，验证控制器是否已收敛。
:::

## 摘要

- Kustomize 根据 YAML 构建定制的 Kubernetes 对象。
- 基础目录保存共享资源，叠加目录保存环境差异。
- 渲染是只读操作；应用会提交渲染后的对象。
- Kustomize 不提供类似 Helm 的发布历史。
