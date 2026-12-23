---
id: cka-l-1.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: zh-hans
title: "CustomResourceDefinition: 扩展 Kubernetes API"
summary: "使用 CustomResourceDefinition 声明自定义资源，理解模式校验与版本管理。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-23
    expect: ["operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 平台工单: 定义带校验规则的 Application 资源类型
平台工程团队希望业务团队通过单个名为 `Application` 的自定义对象声明服务的镜像、副本数和环境层级，而不是维护大量样板清单。在编写控制器逻辑前，需要先向 Kubernetes API 服务器注册一个命名空间作用域的 `CustomResourceDefinition`(CRD)，用于校验必填字段、约束最小副本数，并直接复用标准的 RBAC 与 ResourceQuota。
:::

## CRD 向 API 服务器注册新资源类型

**CustomResourceDefinition**(`apiextensions.k8s.io/v1`)无需重新编译或重启 `kube-apiserver`，即可动态扩展 Kubernetes API。应用 CRD 清单后，API 服务器会暴露新的 REST 端点，校验提交的实例并持久化到 `etcd`，执行 RBAC 权限检查，并使其立即可被 `kubectl` 发现和操作。

CRD 定义了四个核心身份属性:

- `spec.group`: API 组名称(例如 `platform.example.com`)。CRD 的 `metadata.name` **必须**严格符合 `<plural>.<group>` 格式，如 `applications.platform.example.com`。
- `spec.scope`: 分为 `Namespaced`(对象位于命名空间内，遵循命名空间 RBAC 与配额)或 `Cluster`(集群级对象，适合存储类或集群策略等平台定义)。
- `spec.names`: 包含 `kind`(大驼峰单数，如 `Application`)、`plural`(用于 API URL 的小写复数，如 `applications`)、可选 `singular` 以及便于 CLI 快捷查询的 `shortNames`(如 `["myapp"]`)。
- `spec.versions`: 该资源支持的 API 版本列表(如 `v1alpha1`、`v1beta1`、`v1`)。

务必记住一个核心区分: **注册 CRD 只创建存储和 API 端点，不会自动产生运行时行为**。如果在部署监听它的控制器或 Operator 之前创建 `Application` 自定义资源，Kubernetes 只会把 YAML 存入 etcd，不会做任何其他事。将自定义资源调谐为真实 Pod、Service、ConfigMap 的工作由控制器承担。

## 结构化模式在应用时校验自定义资源

在 `apiextensions.k8s.io/v1` 中，每个对外提供的版本(`served: true`)都**必须**定义结构化的 **OpenAPIV3 模式**(`schema.openAPIV3Schema`)。结构化模式可以在控制器读取对象之前，于 API 边界直接拦截非法或类型错误的字段。

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
    singular: application
    shortNames:
      - myapp
  versions:
    - name: v1beta1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          required: ["spec"]
          properties:
            spec:
              type: object
              required: ["image", "replicas"]
              properties:
                image:
                  type: string
                replicas:
                  type: integer
                  minimum: 1
                  maximum: 20
                tier:
                  type: string
                  enum: ["dev", "staging", "prod"]
      additionalPrinterColumns:
        - name: Image
          type: string
          jsonPath: .spec.image
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
```

添加 `additionalPrinterColumns` 可以优化日常运维体验，使 `kubectl get applications` 直接显示镜像和副本数，而不止显示 `NAME` 和 `AGE`。

| CRD 字段 | 用途 | 常见错误 |
|---|---|---|
| `metadata.name` | CRD 唯一标识 | 必须严格等于 `<spec.names.plural>.<spec.group>` |
| `spec.scope` | `Namespaced` 或 `Cluster` | 将团队资源设为 `Cluster` 会破坏命名空间隔离 |
| `versions[].served` | 开关该版本的 HTTP 访问 | 设为 `false` 会阻止客户端读取该版本 |
| `versions[].storage` | 标记写入 `etcd` 的版本 | 列表中**必须且只能有 1 个**版本设为 `storage: true` |
| `openAPIV3Schema` | API 服务器输入校验 | 遗漏 `required` 或 `minimum` 会放行非法实例 |

## 安全管理多版本演进

随着平台 API 演进，CRD 可以同时提供 `v1beta1` 与新的 `v1` 版本，让现有团队无中断迁移。在 `spec.versions` 中允许多个条目设为 `served: true`，但任何时刻**只能有 1 个**条目设为 `storage: true`。

Kubernetes 使用标有 `storage: true` 的版本将对象持久化到 etcd。客户端请求其他 `served` 版本时，API 服务器会实时转换(模式兼容时采用默认 `None` 转换，字段结构变化时调用转换 webhook)。从 CRD 中移除旧版本前，务必先将所有已存对象迁移到新存储版本并安全更新 `status.storedVersions`。

## 创建与检查自定义资源实例

应用 CRD 并看到条件显示 `Established=True` 后，验证新类型已注册并创建实例:

```bash
kubectl apply -f application-crd.yaml
kubectl get crd applications.platform.example.com
kubectl api-resources | grep -i platform.example.com
kubectl apply -f sample-app.yaml
kubectl get myapp -n payments
```

如果提交的清单中 `replicas: 0` 或 `tier: "sandbox"`，API 服务器会立即返回明确报错，指出违反的模式规则。

:::warning 删除 CRD 会连带删除全部自定义资源实例
运行 `kubectl delete crd applications.platform.example.com` 不仅移除 API 定义，还会**自动回收所有命名空间下的全部 `Application` 对象**。生产环境操作前请先导出现有实例清单，并确认没有活跃的 Operator 或应用依赖该 CRD。
:::

:::predict 若某 CRD 定义了两个版本: `v1beta1`(`served: true`, `storage: true`)和 `v1`(`served: true`, `storage: true`)，执行 `kubectl apply` 会发生什么？
API 服务器会拒绝该 CRD。每个 `CustomResourceDefinition` 必须**有且仅有一个**版本标记 `storage: true`，确保 etcd 拥有唯一的存储格式。
:::

## 作用域、RBAC 与考试发现命令

RBAC 不会自动为普通用户授予新建 CRD 的访问权限。管理员需要针对新的 `apiGroups`(例如 `platform.example.com`)和 `resources`(复数名 `applications`)创建 Role 或 ClusterRole，或利用聚合标签将读取权限并入 `view`。

自定义资源同样支持标准的标签、注解、`ownerReferences`、`finalizers` 以及 `-l` 选择器和 `-o jsonpath`。实例清单中的 `apiVersion` 由 `spec.group` 与版本名拼成(`platform.example.com/v1beta1`)，`kind` 匹配 `spec.names.kind`(`Application`)。许多生产 CRD 还会开启 `subresources.status: {}`，避免控制器更新 `.status` 时覆盖用户编写的 `.spec`。

面对陌生集群时，使用发现命令而非猜测资源名或版本:

- `kubectl get crds` 列出集群中所有已注册的 CustomResourceDefinition。
- `kubectl api-resources --api-group=<group>` 显示精确的复数名、shortNames、API 版本以及是否为命名空间级资源。
- `kubectl explain <resource>.spec --recursive` 直接从实时 API 服务器打印 OpenAPIV3 模式。
- `kubectl get <plural> -A` 在不确定所属命名空间时跨命名空间查找实例。

应用新 CRD 后，先用 `kubectl describe crd <name>` 确认 `Established=True` 再创建实例，因为 API 服务器需要片刻来暴露新端点。若出现 `NamesAccepted=False`，查看消息中是否与同一 API 组或 `shortNames` 里的已有资源重名。

审计时还要关注 `kubectl get crd <name> -o yaml` 中的 `status.storedVersions`。若切换 `storage: true` 到新版本后旧版本仍残留在列表中，说明 etcd 中的历史对象尚未按新版本重写。

:::exam-lens 善用 kubectl explain 并核对 CRD 作用域
CKA 考试可能要求检查现有 CRD、提取版本或模式字段、跨命名空间列出自定义资源，或编写简单的 `CustomResourceDefinition` 清单。借助 `kubectl get crds`、`kubectl api-resources` 和 `kubectl explain` 核实精确字段名、复数规则以及 `Namespaced`/`Cluster` 作用域。
:::
