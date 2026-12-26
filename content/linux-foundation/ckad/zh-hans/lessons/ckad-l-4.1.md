---
id: ckad-l-4.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.1
lang: zh-hans
title: 使用自定义资源及其控制器时确保安全
summary: 使用自定义资源及其控制器时确保安全。采用基于可观测 Kubernetes 状态的可重复工作流程。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources (Kubernetes)
  checked: 2026-12-12
  expect:
  - resource types added to Kubernetes through API extensions
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/
  title: API extensions (Kubernetes)
  checked: 2026-12-12
  expect:
  - The CustomResourceDefinition (CRD) mechanism allows you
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
一家媒体公司在测试集群中安装了一个已批准的证书 Operator。该 Operator 添加了一个 `CertificateRequest` 自定义资源。开发人员提交了一个请求，但它一直处于等待状态，也没有生成 Secret。变更工单要求应用团队手动创建 CRD。平台工程师必须确定该 API 类型是否存在、是否已安装控制器，以及 Operator 需要哪个命名空间和哪些字段。
:::

## 您需要了解的内容

### Kubernetes API 可以扩展

Kubernetes 通过 API 提供 Pod、Service 和 Deployment 等内置资源类型。自定义资源定义（CRD）会向 API 服务器注册一种额外的资源类型。CRD 建立后，客户端便可使用熟悉的操作，例如 `get`、`describe`、`create` 和 `delete`，但仍须遵守授权规则。自定义资源是该已注册类型的一个实例。它包含符合 CRD 架构的数据，并通过 Kubernetes API 存储。

CRD 为该类型定义组、名称、作用域、版本和架构。组名和复数资源名构成 API 路径的一部分。命名空间级资源属于某个命名空间；集群级资源则不属于任何命名空间。架构可以验证字段并描述版本。如果对象违反架构，API 服务器可以在任何控制器采取行动之前拒绝该对象。因此，清单被拒绝时，发现架构是一个实用的第一步。

### CRD 不会实现行为

CRD 提供 API 结构。控制器提供行为。Operator 通常会将一种或多种自定义资源类型与控制器组合起来，由控制器观察这些对象并协调相关资源。证书请求对象本身不会签发证书。Operator 必须正在运行，具有所需权限，并且已配置为联系或使用其后端签发者。

控制器使用协调循环。它们会比较 API 中的期望状态与观测到的状态，并采取行动缩小差异。状态字段和事件会报告进度或错误，但具体字段因 API 而异。自定义对象即使已存在，对控制器来说仍可能无效、缺少引用的签发者，或受到策略阻止。请阅读已安装 CRD 和 Operator 自身的文档，不要假设熟悉的字段名称在所有场景中都具有相同含义。

### 创建对象前先发现资源类型

`kubectl api-resources` 会列出资源名称、API 组、作用域和支持的操作。`kubectl get crd` 会列出已安装的定义。如果 API 架构公开了字段，`kubectl explain` 可以显示这些字段。这些命令回答的问题各不相同：CRD 可能已安装但尚未建立；资源可能可被发现，但您的身份无权访问；字段可能被 API 接受，但其语义由 Operator 决定。

先检查 API 发现结果，再检查 CRD，然后查看现有示例或 Operator 的官方文档。对自定义资源使用 `kubectl describe` 查看状态和事件。如果对象已被接受但没有进展，请检查控制器 Deployment 及其日志。不要仅仅为了让任务中缺失的类型出现，就在生产集群中安装 Operator。CRD 和控制器会影响共享 API 面及集群权限。

### 谨慎处理版本和生命周期

CRD 可以提供一个或多个 API 版本。`served` 和 `storage` 设置决定 API 提供和存储哪些版本。如果不同版本的架构不同，可能需要进行转换。移除 CRD 会移除其 API 类型，并可能导致无法再通过该 API 访问相应的自定义对象。请将 CRD 升级和删除视为生命周期变更，而不是无害的清理操作。

Operator 的作用域和权限很重要。有些控制器只监视一个命名空间，另一些则监视整个集群。它们的安装清单可能会创建集群角色、Webhook 和其他 CRD。在应用安装清单之前，请审查官方安装源和实际资源。在限时任务中，通常需要正确使用已安装的扩展，而不是引导安装未经审查的控制器。

## 实际操作方式

团队需要在 `media-test` 中创建一个命名空间级的 `CertificateRequest`。发现 API 时，不要预先假设复数形式或组名：

```sh
kubectl get crd
kubectl api-resources --api-group=certificates.example.io
kubectl get crd certificaterequests.certificates.example.io -o yaml
kubectl explain certificaterequest --api-version=certificates.example.io/v1
```

上面的示例组名仅用于说明。在实际集群中，请替换为发现到的组名和资源名称。请从 CRD 中确认作用域和已提供的版本。然后检查命名空间和控制器：

```sh
kubectl get certificaterequests -A
kubectl -n media-test describe certificaterequest checkout-tls
kubectl -n operator-system get deploy,pods
kubectl -n operator-system logs deploy/certificate-controller --tail=80
```

假设对象报告找不到所引用的签发者。API 服务器已接受其架构，因此这并非 CRD 注册失败。请检查签发者资源的作用域和确切名称，然后根据 Operator 文档更正引用。确认必填字段后，再应用精简的清单：

```yaml
apiVersion: certificates.example.io/v1
kind: CertificateRequest
metadata:
  name: checkout-tls
  namespace: media-test
spec:
  issuerRef:
    name: internal-test
    kind: Issuer
  dnsNames:
    - checkout.test.example
```

此示例用于说明工作流程，并非通用的 CertificateRequest 架构。组、种类和字段会因已安装的扩展而异。应用后，请检查 `status`、事件和预期输出资源。如果控制器仍未采取行动，请确认其运行状况和监视范围，而不要反复重新创建自定义对象。

| 组件 | 职责 | 诊断问题 |
|---|---|---|
| CRD | 注册类型和架构 | API 发现结果是否列出了该类型和版本？ |
| 自定义资源 | 存储一项期望配置 | 该对象是否有效，且作用域是否正确？ |
| 控制器或 Operator | 协调期望状态 | 是否有运行正常的控制器在监视此对象？ |
| 生成的资源 | 由协调过程创建的输出 | 控制器是否创建或更新了预期对象？ |

应将 Custom Resource 视为具有独立生命周期的 API contract。应用示例 manifest 前，先检查已安装 CRD 提供的版本、scope 和 schema。资源可能是 namespaced 或 cluster-scoped，不能仅凭对象名称判断其 scope。确认 Operator 已安装且运行正常，创建 Custom Resource 后再查看其 status conditions 和 events。CRD 让 API server 识别该类型，负责观察对象并执行协调的是 controller。如果 controller 缺失或故障，API 仍可能接受对象，但对象不会产生预期效果。规划升级时，应查看 Operator 对兼容性和版本转换的说明。

:::warning 常见问题
- **误以为 CRD 就是控制器。** API 类型可能存在，但没有进程实现其行为。
- **猜测 API 组名或复数资源名。** 请先发现资源并检查 CRD。
- **认为所有自定义资源都属于命名空间级。** 选择命名空间前，请查看 CRD 的作用域。
- **复制其他 Operator 版本的示例。** 请检查已安装的服务版本和架构。
- **为了清理一个对象而删除 CRD。** 这可能会影响该类型的所有自定义对象。
- **协调受阻时重新创建已被接受的对象。** 请检查状态、事件、控制器运行状况和引用对象。
:::

:::exam-lens 考试重点
- 区分 CRD、自定义资源和对其采取行动的控制器。
- 使用 kubectl 发现资源组、复数名称、作用域和版本。
- 解释为什么已被接受的对象仍可能未得到协调。
- 更改扩展安装之前，先检查状态和控制器运行状况。
:::

:::predict 一个命名空间范围的 report 自定义资源已被接受，但 status 没有更新；控制器日志记录了对该资源类型的 forbidden update。管理员接下来应检查什么？
('检查控制器 ServiceAccount 所绑定的 Role 或 ClusterRole，确认其对 report 资源具有特定的 update 权限，并尽可能限定在对应命名空间。', 'status')
:::

```oca-lab
{
  "id": "ckad-41-report-controller-triage",
  "type": "branch",
  "title": "追查停滞的 report 资源",
  "start": "accepted",
  "nodes": {
    "accepted": {"prompt": "report 自定义资源已创建，但 status 没有变化。控制器正在运行。提出变更前应收集什么证据？", "choices": [
      {"label": "检查已存储对象、事件和控制器日志，确认它们对应同一对象和时间点", "verdict": "best", "outcome": "你可以区分验证、协调和下游故障。", "explain": "请求被接受并不能证明协调已完成。关联对象状态、事件和控制器输出，可以定位停止的阶段。", "next": "forbidden"},
      {"label": "立即删除并重新创建自定义资源", "verdict": "avoid", "outcome": "故障可能再次发生，而且有用证据可能丢失。", "explain": "重新创建无法诊断延迟或被拒绝的协调过程。应先收集当前证据。"}
    ]},
    "forbidden": {"prompt": "控制器日志指出，对 report 类型执行 status update 时被拒绝。哪项后续操作合适？", "choices": [
      {"label": "授予控制器 cluster-admin 权限，使协调过程能够继续", "verdict": "avoid", "outcome": "这会授予无关权限，并掩盖具体缺少的权限。", "explain": "一次操作被拒绝并不能证明需要广泛权限。应确认 ServiceAccount、verb、resource 和作用范围。"},
      {"label": "检查 ServiceAccount 绑定，确认范围最小的 status update 权限，然后提出经过审查的限定范围修正", "verdict": "best", "outcome": "调查依据明确的授权失败，并遵循最小范围原则收集证据。", "explain": "核实绑定和资源范围，然后观察经批准修正后同一对象是否完成协调。"}
    ]}
  }
}
```

## 总结

- CRD 扩展 API 发现能力，并定义类型的架构。
- 自定义资源是该类型的实例。
- 控制器提供协调行为，并可能以 Operator 的形式打包。
- 发现、架构验证、授权和协调是不同阶段。
- 请将扩展安装和 CRD 移除视为集群生命周期变更。
