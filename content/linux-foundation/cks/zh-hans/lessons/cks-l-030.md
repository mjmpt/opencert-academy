---
id: cks-l-030
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.3
lang: zh-hans
title: 使用 Kubernetes 命名空间和沙箱运行时隔离租户
summary: 根据租户风险组合使用控制平面授权和工作负载隔离。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/multi-tenancy/
  title: Multi-tenancy
  checked: '2026-12-13'
  expect:
  - The most important type of isolation for the control plane is authorization
  - Sandboxing provides a way to isolate workloads running in a shared cluster
- url: https://kubernetes.io/docs/concepts/containers/runtime-class/
  title: Runtime Class
  checked: '2026-12-13'
  expect:
  - you can specify a runtimeClassName in the Pod spec to use it
  - If no runtimeClassName is specified, the default RuntimeHandler will be used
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
一家软件公司在一个 Kubernetes 集群中为多个产品团队托管内部构建任务。大多数任务运行经过审查的代码，但有一个团队会接受客户提供的插件，并在构建过程中执行这些插件。命名空间边界有助于团队管理 API 对象，但安全审查需要确认该边界是否足以隔离不可信代码，以及如何在不影响普通服务的情况下选择更强的隔离方式。
:::


:::predict 某租户的命名空间 Role 范围很窄，网络策略也已强制执行，但租户仍可创建 RuntimeClass 对象，客户插件作业还共用普通节点运行时。哪项管理修正能处理已显示的缺口？
收紧创建 RuntimeClass 的集群级授权，并为不受信任的客户插件作业配置经批准的隔离运行时。命名空间 Role 和网络策略无法限制集群级 RuntimeClass 创建，也不能提供运行时隔离。
:::

## 需要了解的内容

### 根据租户风险选择边界

Kubernetes 多租户可以指多个独立团队、应用的多个独立实例，也可以指多个客户共享基础设施。首先要确定每个租户可以执行哪些操作、可以访问哪些数据，以及需要哪些集群级资源。Kubernetes 没有内置的 Tenant 对象可以自动提供完整的隔离边界。运维人员需要组合使用命名空间、授权、配额、网络策略、存储方案，有时还需要虚拟化控制平面或专用集群。

命名空间为许多 API 对象提供逻辑作用域。它允许团队重复使用对象名称，也让管理员能够应用命名空间作用域的 Role、RoleBinding 和 NetworkPolicy。命名空间还可用于设置配额和策略。命名空间隔离很有用，但无法隔离 CustomResourceDefinitions、StorageClasses 和准入 Webhook 等集群作用域资源。能够修改共享集群作用域对象的租户可能会影响其他租户。

授权是控制平面的关键边界。仅授予每个团队管理其所负责命名空间的权限。集群范围的管理权限应仅由少数受信任的人员持有。确保租户无法修改或禁用用于约束他们的策略。命名空间必须配合数据平面控制：Kubernetes 文档指出，网络策略需要受支持的网络插件才能生效；资源配额有助于限制嘈杂邻居对资源的消耗，但无法保护所有共享资源。

### 选择命名空间、虚拟控制平面或集群隔离

每个工作负载使用一个命名空间，可以精细调整策略。每个租户使用一个命名空间，可以简化通用配额和委派管理，但可能降低针对特定工作负载的策略控制能力。这些方案可以与命名和生命周期规范结合使用。当租户需要控制集群范围的 API 资源，或需要强力隔离控制平面变更时，可以考虑为每个租户提供虚拟控制平面。这会增加运维成本，而且无法消除共享工作节点上的数据平面风险。

专用集群可以提供更清晰的管理边界和故障边界，但需要更多基础设施和维护工作。决策时应权衡租户信任程度、法规义务、影响范围、运维能力和兼容性。不要声称命名空间等同于虚拟机或独立集群。命名空间限定 API 对象的作用域，但不会创建独立内核。

### 沙箱容器和 RuntimeClass

普通容器使用操作系统级隔离，并共享主机内核。对于不可信代码或需要更强边界的工作负载，可以使用沙箱将每个 Pod 放入独立的执行环境，例如虚拟机或用户空间内核。这会增加开销，也可能影响兼容性。仅在威胁模型证明其成本合理时，才选择性地应用沙箱。

RuntimeClass 允许 Pod 请求已配置的容器运行时处理程序。集群运维人员必须在节点上配置运行时，并创建相应的 RuntimeClass 对象。Pod 使用 `runtimeClassName` 选择该运行时。此字段本身不会安装或配置沙箱。如果对应的类不存在，或节点运行时无法处理该请求，Pod 就会失败。Pod 省略此字段时，会使用默认运行时。

如果只有部分节点支持某个运行时，应配置 RuntimeClass 调度约束，使 Pod 被调度到兼容节点上。适当情况下，应在调度时考虑运行时开销。保护 RuntimeClass 的创建和更新权限，因为更改集群范围的运行时映射可能影响其他命名空间中的工作负载。将生产工作负载迁移到该运行时之前，应使用有代表性的镜像和探针进行测试。

## 实际运作方式

对于构建服务，为团队创建一个命名空间，将其运维人员绑定到命名空间资源，添加配额和网络控制，并为客户插件任务指定沙箱运行时。以下 RuntimeClass 假设名为 `sandboxed` 的容器运行时处理程序已在符合条件的节点上配置：

```yaml
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: sandboxed
handler: sandboxed
```

Pod 可以在其 spec 中选择该类：

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: plugin-runner
  namespace: build-customer-a
spec:
  runtimeClassName: sandboxed
  serviceAccountName: plugin-runner
  automountServiceAccountToken: false
  containers:
    - name: runner
      image: registry.example.invalid/build/runner:2.4.1
      resources:
        requests:
          cpu: 250m
          memory: 256Mi
        limits:
          cpu: '1'
          memory: 1Gi
```

此处的镜像引用仅用于示例。应根据组织的供应链策略，使用经过批准的镜像仓库和固定的镜像摘要。只有在任务不需要访问 Kubernetes API 时，才适合禁用服务账号令牌的自动挂载；在强制实施前，应测试构建工作流。不要将主机路径或特权设置作为解决沙箱不兼容问题的变通方法。如果工作负载确实需要特权主机访问，应重新评估它是否适合放入这个共享租户池。

在准入前，确认每个可能运行该 Pod 的节点都存在运行时配置。然后检查 RuntimeClass 处理程序是否映射到预期运行时，检查调度事件，并通过经批准的节点可观测性工具确认 Pod 确实使用预期的节点运行时启动。清单中指定一个类只是向集群提出请求，并不能证明运行时已安装，也不能证明工作负载已获得预期的安全边界。

分别使用租户身份和服务账号检查访问权限。例如，检查团队是否只能在自己的命名空间中列出 Pod，以及是否可以创建特权 Pod 或更改 RuntimeClass 对象。检查有效的 RoleBinding 和集群绑定，然后使用有代表性的身份进行测试。确保命名空间管理员无法通过集群作用域绑定为自己授予受保护命名空间的访问权限。

最后，验证网络和存储方面的假设。如果构建工作节点只需要访问源代码管理系统和制品服务，就应使用能够强制执行 NetworkPolicy 的网络插件相应定义出口流量。将租户数据保存在作用域适当的声明中，并避免使用可能导致一个租户访问另一个租户数据的节点本地存储模式。配置配额后可以限制 CPU、内存或对象数量，但配额不能证明租户无法观察彼此的流量或内核状态。

## 比较

| 隔离选项 | 提供的边界 | 运维注意事项 |
| --- | --- | --- |
| 使用 RBAC 和策略的命名空间 | 命名空间作用域的 API 对象和委派访问权限 | 需要协调授权、网络、配额和存储控制 |
| 虚拟控制平面 | 租户专属的 API 控制平面和集群作用域 API 资源 | 需要运维更多组件；共享工作节点的数据平面风险仍然存在 |
| 沙箱运行时 | 为选定 Pod 提供更强的执行边界 | 需要配置运行时、提供调度支持并进行兼容性测试 |
| 专用集群 | 独立的集群管理范围和故障范围 | 基础设施和维护成本较高 |

:::warning 常见陷阱
- 将命名空间视为完整的安全边界。应添加授权和数据平面控制。
- 授予租户管理员访问集群作用域对象的权限。共享策略和运行时配置应由中央团队管理。
- 认为 RuntimeClass 会创建运行时。应先在节点上配置兼容的 CRI 处理程序。
- 设置 `runtimeClassName` 时不检查节点支持情况。应使用调度约束并检查 Pod 事件。
- 未评估开销和兼容性就对所有工作负载应用沙箱。应针对不可信代码的执行路径使用沙箱。
- 认为虚拟控制平面可以隔离共享工作节点。应添加数据平面控制，或针对这类风险使用专用节点或集群。
:::

:::exam-lens 考试重点
- 区分 API 控制平面隔离与工作负载数据平面隔离。
- 选择命名空间隔离以限定 API 访问范围，然后添加网络和资源共享方面的配套控制。
- 识别何时应使用虚拟控制平面或独立集群，例如集群作用域对象或租户控制需求所致。
- 说明为什么不可信代码可能需要在普通容器隔离之外使用沙箱执行。
- 了解 RuntimeClass 用于选择已配置的处理程序，并且需要节点提供支持。
:::

## 总结

- Kubernetes 多租户是一种由多项控制组合而成的设计。
- 命名空间限定许多 API 对象的作用域，但无法隔离集群作用域资源或主机内核。
- 授权是基础，因为能够更改策略的租户可以绕过这些策略。
- 沙箱运行时可以为选定的高风险 Pod 加强执行隔离。
- RuntimeClass 引用已配置的节点运行时处理程序；缺少支持时可能导致失败。
