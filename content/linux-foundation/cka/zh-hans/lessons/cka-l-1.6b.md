---
id: cka-l-1.6b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: zh-hans
title: "Operator: 调谐自定义资源的控制器"
summary: "安装与配置 Operator，理解控制器如何将自定义资源调谐为集群状态。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-23
    expect: ["operator"]
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://postgres-operator.readthedocs.io/en/latest/reference/cluster_manifest/
    title: "Zalando Postgres Operator cluster manifest reference"
    checked: 2026-12-23
    expect: ["numberOfInstances", "Cluster manifest reference"]
  - url: https://helm.sh/docs/chart_best_practices/custom_resource_definitions/
    title: "Helm custom resource definition handling"
    checked: 2026-12-23
    expect: ["Custom Resource Definitions", "upgrading or deleting CRDs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 发布工单: 部署数据库 Operator 并排查卡住的实例
数据平台团队希望通过 YAML 自助申请 PostgreSQL 数据库，而不必每次提工单配置存储和备份计划。你通过 Helm 将 PostgreSQL Operator 安装到了 `operators` 命名空间，并在 `databases` 命名空间应用了示例自定义资源。几分钟后仍未看到数据库 Pod 或 PVC。请逐层核验 Operator 安装状态，沿控制器日志和 RBAC 追踪调谐循环，最终让实例变为 `Ready`。
:::

## Operator 模式基于控制循环构建

Kubernetes 内置控制器(如 Deployment 和 ReplicaSet 控制器)持续运行**控制循环**: 观测当前集群状态，与 `.spec` 中声明的期望状态比较，采取行动缩小差距，并将进度写回 `.status`。

**Operator** 将完全相同的控制循环应用到代表有状态或复杂应用的自定义资源上。与其让工程师为每套数据库重复执行清单(创建 Secret、按序制备 PVC、初始化主从 Pod、绑定 Service、配置自动备份和编排次版本升级)，不如让 Operator 监听 `Postgresql` 等自定义资源并自动执行这些运维规则。

掌握四阶段调谐循环(reconcile loop)后，即便从未接触过某厂商 Operator，也能快速排查故障:

1. **Watch & fetch**: 接收 API 服务器事件并读取自定义资源实例。
2. **Compare**: 检查该实例拥有的子对象(StatefulSet、Service、PVC、Secret)，并与 `.spec` 对比。
3. **Act**: 遵守应用顺序约束，创建、更新或删除子资源以逼近期望状态。
4. **Update status & requeue**: 将 `Progressing`、`Ready`、`Degraded` 等条件写入 `.status`，未收敛或出错时重新入队。

## 安装 Operator 实际部署了什么

无论通过 Helm Chart、Kustomize 还是原始 YAML，安装 Operator 都会向集群交付三个紧密耦合的层级:

| 层级 | 安装的 Kubernetes 对象 | 健康核验方法 |
|---|---|---|
| **API 扩展** | 一个或多个 `CustomResourceDefinition` | 用 `kubectl wait --for=condition=Established crd/postgresqls.acid.zalan.do --timeout=30s` 确认 API 已注册 |
| **权限** | 专用 `ServiceAccount`、`Role`/`ClusterRole` 与绑定 | Operator 日志无 `forbidden` 错误；用 `kubectl auth can-i` 核验 |
| **控制器** | Operator `Deployment`(多副本通常启用 leader election) | `kubectl get pods -n operators` 显示 `Running` 且 `Ready` |

使用 Helm 安装 Operator 时，注意部分 Chart 将 CRD 安装分离，或要求传入类似 `--set installCRDs=true` 的参数。安装前先用 `helm template --include-crds` 审查渲染结果，清楚它将管理哪些 CRD、ClusterRole 和命名空间。

## 通过自定义资源 spec 管理应用

Operator 控制器 Pod 就绪后，业务团队只通过自定义资源对象与数据库交互，而不直接编辑底层的 Pod 或 StatefulSet。

本示例假定已安装 Zalando Postgres Operator，由它管理 `databases` 下的练习集群 `sample-db`，团队 ID 为 `sample`。文档中的 `spec.numberOfInstances` 和 `spec.volume.size` 与 Deployment 字段不同。批准变更前先检查资源架构以及 Operator 的存储和升级说明。直接修改受管 StatefulSet 可能在下一次调谐时被覆盖。

删除自定义资源实例时，许多 Operator 会附加 **finalizer**(`metadata.finalizers`)，在连接排空、最终备份或释放外部云资源等清理动作完成前暂停删除。只有 Operator 完成清理并移除 finalizer 后，Kubernetes 才会从 etcd 真正删除该对象。

:::warning 切勿盲目移除 finalizer 强行删除
用 `kubectl patch` 删除 `metadata.finalizers` 虽然能让对象从 etcd 消失，但会留下孤立的云盘、外部 DNS 记录或失管子工作负载。请先查看 Operator 日志查明清理等待的原因。
:::

## 分步排查卡住的自定义资源

当自定义资源停在 `Pending` 且未创建预期 Pod 或 PVC 时，不要猜测，按从 Operator 向下的顺序排查:

```bash
kubectl api-resources | grep -i postgres
kubectl get pods -n operators
kubectl logs -n operators deploy/pg-operator --tail=50
kubectl describe postgresqls.acid.zalan.do sample-db -n databases
kubectl get events -n databases --sort-by='.lastTimestamp' | tail -20
```

在日志和事件中重点留意三类典型根因:

- **Operator 日志出现 RBAC `forbidden` 错误**: Operator 的 ServiceAccount 缺少创建或监听所需子资源(`statefulsets`、`persistentvolumeclaims`、`events` 等)的权限。检查绑定命名空间与 `apiGroups`。
- **`.spec` 引用了无效或不存在的对象**: 自定义资源指向了集群中不存在的 `StorageClass`、`Secret` 或备份桶。修复 `.spec` 后观察下一轮调谐。
- **控制器未运行或监听范围不匹配**: 部分 Operator 默认仅监听单一命名空间，需显式配置才会监听全部命名空间。如果它忽略了新命名空间中的实例，检查其环境变量或启动参数。

:::predict Operator Pod 处于 `Running` 且 `Ready`，但在 `databases` 命名空间创建新自定义资源后没有生成子 StatefulSet，日志提示 `cannot create resource "statefulsets" in API group "apps" in the namespace "databases"`。问题出在哪里？
Operator 的 RBAC 权限不完整。需要在 `databases` 内通过 `Role`/`RoleBinding`(或集群级 `ClusterRole`/`ClusterRoleBinding`)为 Operator 的 ServiceAccount 授予 `apps` API 组中 `statefulsets` 的 `create`(通常还包括 `get`、`list`、`watch`、`update`、`patch`)权限。
:::

## 安全升级与下线

Operator 涉及两条独立生命周期: 升级 **Operator 控制器本身**以及升级**被管工作负载实例**。升级控制器版本时可能还需同步更新 CRD 模式。记住 `helm upgrade` 不会自动更新 Chart `crds/` 目录下的 CRD，务必仔细阅读升级说明。

升级生产 Operator 前核实三项保障: 新版本支持当前所有已部署的自定义资源 API 版本、有状态数据已备份、并已在预发环境用代表性实例完成测试。上线后立即观察日志，确认没有模式转换警告或意外重启健康数据库 Pod。

下线 Operator 时，务必**先删除自定义资源实例**，等待 finalizer 与子对象清理完成，再卸载 Operator 控制器 Deployment 与 RBAC，最后在确认无数据依赖后考虑删除 CRD。颠倒顺序会留下无人接管的 StatefulSet 和 PVC，或在优雅关闭前直接删掉全部实例。

将 Chart 版本、监听命名空间范围、CRD 版本及备份位置记录在团队运维手册中，方便下一位值班工程师快速排障。故障期间可将 Operator Deployment 缩容至 0 副本，在不删除现有数据库 Pod 的前提下安全暂停调谐，赢得排查窗口。

:::exam-lens 按 CRD、RBAC、控制器日志与子对象顺序排查
Operator 排障遵循固定路径: 确认 CRD 存在(`kubectl get crd`)、确认控制器 Pod 为 `Ready`、读取控制器日志查看 `forbidden` 或调谐报错、`kubectl describe` 检查自定义资源，最后查看子对象(`StatefulSet`、`PVC`、`Service`)事件。修改期望状态务必通过 `.spec`，不要手动编辑 Operator 托管的子对象。
:::
