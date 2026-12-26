---
id: kcn-l-fund-1c
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: zh-hans
title: 工作负载、服务和配置对象
summary: Deployment 通过 ReplicaSet 管理可互换的副本和滚动更新。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects
  - labels
  - selectors
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-12'
  expect:
  - kubelet
  - container runtime
  - Service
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
一家零售分析团队的 Deployment 中，Pod 均已就绪，但在清理标签后，仪表板无法访问应用。另一个工单询问非机密端点设置应存放在哪里。运维人员必须区分工作负载控制器与面向网络的对象，并为配置选择合适的 API 资源。
:::

## 您需要了解的内容


### 工作负载控制器表达生命周期意图

Pod 是 Kubernetes 调度的最小可部署单元。它包含一个或多个共享网络身份且可以共享卷的容器。Pod 通常由更高级别的工作负载控制器管理，因为单个 Pod 可以被替换。Deployment 适用于无状态的副本应用，并在滚动更新期间管理 ReplicaSet。StatefulSet 专为需要稳定身份或稳定存储关联的应用而设计。DaemonSet 会在选定节点上放置 Pod，通常用于节点级代理。Job 运行任务直至完成，CronJob 则按计划创建 Job。

根据生命周期需求选择控制器。具有可互换副本的 Web API 通常适合使用 Deployment。每个工作节点都需要运行的日志收集器适合使用 DaemonSet。应当运行完成的架构迁移适合使用 Job。具有有序身份和每副本存储声明的数据库可能需要 StatefulSet，不过该控制器本身并不会使应用成为分布式应用，也不会保证其安全。考试考查的是对预期行为的识别，而不是宣称某一种控制器在所有情况下都更优。

Deployment 的 Pod 模板是新建副本的来源。更改模板会创建新修订版本并推动滚动更新。编辑正在运行的 Pod 通常只是暂时的，因为控制器会恢复模板中的设置。就绪探针会影响 Pod 是否被视为可以接收服务流量；它应代表应用处理请求的能力，而不应仅表示某个进程存在。

副本数是期望值。控制器会尽力维持该数量，但容量、调度规则、镜像可用性和应用健康状况都可能成为阻碍。扩缩 Deployment 会更改目标副本数，但不能确保每个副本都能正常发挥作用。请监控就绪状态，以及依赖就绪 Pod 的服务端点。

### Service 提供稳定的服务发现

Pod IP 并不是持久的应用地址。Service 定义稳定的虚拟端点，并通过标签选择器选取后端 Pod。Service 控制器和集群网络实现会在匹配的 Pod 符合条件时更新端点数据。ClusterIP Service 提供集群内部地址。NodePort 和 LoadBalancer 类型通过额外的网络机制公开服务访问，具体方式取决于集群环境。对象类型描述了所请求的公开行为，但外部可达性仍取决于基础设施和策略。

Service 选择器与端口映射是两回事。选择器用于选择 Pod。`port` 是客户端使用的 Service 端口，而 `targetPort` 指定所选 Pod 上的目标端口。即使 Service 的选择器正确，如果流量被发送到应用未监听的端口，服务仍可能无法正常工作。无头 Service 使用 `clusterIP: None`，为所选端点提供 DNS 记录，而不是集群虚拟 IP。

DNS 服务发现让客户端使用名称，而无需依赖 Pod 地址。Service DNS 名称包含 Service 和命名空间，这使工作负载可以在不硬编码临时 Pod IP 的情况下相互通信。DNS 无法让空端点列表变得健康。排查问题时，请同时验证名称解析和端点成员关系。

Service 选择器通常使用基于相等关系的标签匹配。请直接检查选择器和标签。Deployment 可能已完全就绪，但由于 Service 的标签键或值发生偏差而未被选中。这很可能就是零售事件的边界：应用健康状态与服务发现相关，但属于不同的检查项。

### 配置和敏感数据

ConfigMap 将非机密配置存储为键值数据或文件。Pod 可以通过环境变量、命令参数或挂载卷使用其中的值。这样，运维人员就能将环境设置与镜像分开。Secret 用于表示凭据等敏感数据，但它的存在并不自动提供静态加密或安全访问。集群配置必须控制访问并保护存储；应用和运维人员应避免在日志或命令输出中暴露 Secret 值。

Pod 通过其规范引用配置。若引用的 ConfigMap 或 Secret 不存在，具体取决于引用声明方式，启动可能会受阻。卷挂载可以将键投影为文件。容器启动时会读取环境变量，因此更改底层对象不会改写已经填充的进程环境。挂载数据更新取决于 Kubernetes 的投影行为以及应用是否支持重新加载。滚动更新通常是明确应用配置的可预测方式。

ConfigMap 和 Secret 都属于命名空间级资源。Pod 和被引用的对象必须位于同一命名空间。这可能导致某个清单在开发命名空间中正常工作，但在生产环境中失败，因为配置对象未在那里创建。请检查 Pod 事件和对象规范中的确切命名空间与键名。

明确配置对象的职责。对于功能标志或非机密服务端点，适合使用 ConfigMap。对于密码、令牌或密钥，Secret 是更合适的 API 表示方式，同时还应配置访问控制和存储保护。这两种对象都不是通用应用数据库，也不能替代受管理的 Secret 生命周期。

### 资源请求和限制会影响执行

容器可以声明 CPU 和内存请求值与限制值。请求值会告知调度器，并表示工作负载希望 Kubernetes 在放置决策时为其预留的资源。限制值则根据相应资源的强制执行行为约束资源使用。如果节点容量无法满足请求，即使历史平均使用量看起来很低，Pod 也可能一直处于 Pending 状态。调度器会将声明的请求值作为放置决策的一部分，因此在排查副本未能调度时应检查这些值。

CPU 是可压缩资源：容器超过 CPU 限制时可能会被限流。内存则无法以同样的方式压缩；超过内存限制可能会因内存不足而导致终止。资源设置应反映实际测得的需求和运维目标。将所有限制都设为任意的小值可能导致限流或重启，而不设置请求值会让放置和容量规划更难预测。

命名空间可以定义资源配额和默认策略，以约束总体使用量。若请求创建的对象会超过命名空间配置的额度，就会出现配额错误。这与节点容量不同：配额是 API 层面的命名空间约束，而能否调度取决于符合条件的节点资源及其他放置条件。更改工作负载请求值之前，请先阅读错误或事件。

对于小型分析服务，请根据测得的基线和负载行为设置请求值，然后在具有代表性的流量下进行测试。确切数值取决于具体应用，因此不要从考试目标中推断数值。KCNA 考查的概念是请求值、限制值与调度之间的关系，以及如何识别阻碍进展的约束。

## 实际工作原理

团队首先对比 Service 选择器与 Pod 标签，然后检查目标端口和端点列表。此示例使用 Deployment 和内部 Service。ConfigMap 保存非机密的功能设置；凭据应放入具有适当访问控制的 Secret 中。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: dashboard-settings
  namespace: retail-analytics
data:
  REPORT_MODE: "summary"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  replicas: 2
  selector:
    matchLabels:
      app: dashboard-api
  template:
    metadata:
      labels:
        app: dashboard-api
    spec:
      containers:
        - name: api
          image: registry.example.org/retail/dashboard-api:1.8.0
          ports:
            - containerPort: 8080
          env:
            - name: REPORT_MODE
              valueFrom:
                configMapKeyRef:
                  name: dashboard-settings
                  key: REPORT_MODE
---
apiVersion: v1
kind: Service
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  selector:
    app: dashboard-api
  ports:
    - port: 80
      targetPort: 8080
```

请读取并核对对象之间的关系，而不要假设这三个文档彼此一致：

```bash
kubectl get pods -n retail-analytics --show-labels
kubectl get service dashboard-api -n retail-analytics -o yaml
kubectl get endpointslice -n retail-analytics -l kubernetes.io/service-name=dashboard-api
kubectl get configmap dashboard-settings -n retail-analytics -o yaml
kubectl describe deployment dashboard-api -n retail-analytics
```

如果 EndpointSlice 中没有地址，请检查 Pod 就绪状态和选择器标签。如果其中包含地址，请验证 Service 端口和应用监听端口。事件处理中避免打印 Secret 数据；请检查名称、键是否存在以及访问策略，不要在工单备注中暴露其值。

## 对比

| Resource | Primary use | Typical lifetime or relationship |
|---|---|---|
| Deployment | Replicated stateless workload and rollout | Manages ReplicaSets and Pods |
| StatefulSet | Workload needing stable identity or storage association | Maintains ordinal identity and claim relationships |
| DaemonSet | Node-level workload on selected nodes | Places Pods according to node selection |
| Job | Run-to-completion work | Tracks completion of Pods |
| Service | Stable network endpoint and Pod selection | Tracks eligible matching endpoints |
| ConfigMap | Non-confidential settings | Referenced by Pods in the same namespace |
| Secret | Sensitive configuration representation | Access and storage protection remain necessary |

```oca-lab
{
  "id": "kcna-fund1c-retail-selector-config-branch",
  "type": "branch",
  "title": "恢复仪表板服务发现和配置",
  "prompt": "解决 Service 后端缺失问题，然后将报表设置放入合适的对象。",
  "start": "selector",
  "nodes": {
    "selector": {
      "prompt": "清理 labels 后，两个仪表板 Pod 处于 Ready 状态，但 EndpointSlice 中没有地址。下一步应检查什么？",
      "choices": [
        {
          "label": "比较 Service selector 与当前 Pod labels，并检查 EndpointSlice 条件，然后再更改应用代码。",
          "next": "setting",
          "verdict": "best",
          "outcome": "从选择关系追查后端集合为空的原因",
          "explain": "Ready Pod 只有匹配 selector 并满足端点资格条件，才会成为 Service 端点。EndpointSlice 证实该 Service 当前没有地址。"
        },
        {
          "label": "由于 Pod 未列为 Service 端点，将 Deployment 替换为 StatefulSet。",
          "verdict": "avoid",
          "outcome": "更改工作负载生命周期无法解决 selector 证据所指向的问题",
          "explain": "稳定身份无法修复 Service selector 与 Pod labels 不匹配的问题。应检查空 EndpointSlice 已指向的关系。"
        }
      ]
    },
    "setting": {
      "prompt": "应用还需要一个非机密的 REPORT_MODE 值。操作人员应在哪里定义它？",
      "choices": [
        {
          "label": "在 Pod 所属命名空间的 ConfigMap 中设置 REPORT_MODE，并在 Pod 模板中引用该键。",
          "verdict": "best",
          "outcome": "将非机密配置与镜像分开管理",
          "explain": "ConfigMap 用于保存非机密设置，Pod 可以使用其中的配置。对象应与引用它的工作负载位于同一命名空间。"
        },
        {
          "label": "将公开的模式值存入 Secret，并为方便起见把内容复制到工单中。",
          "verdict": "avoid",
          "outcome": "错误的数据分类增加了处理风险",
          "explain": "公开的功能设置属于非机密信息，适合存入 ConfigMap。不要在工单备注中暴露 Secret 值。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **将 Pod IP 用作永久端点。** 对于会变化的副本，请使用 Service 服务发现。
- **认为就绪的 Pod 会自动被每个 Service 选中。** 请对比标签和选择器。
- **将密码放入 ConfigMap。** 请使用 Secret，并配置访问控制和存储保护。
- **期望 ConfigMap 更新后，正在运行的进程中的环境变量也会刷新。** 请规划重启或使用受支持的重新加载方式。
- **仅仅因为工作负载存储数据就选择 StatefulSet。** 请确认是否确实需要稳定身份和存储关联。
- **将配额拒绝与节点容量不足混为一谈。** 请阅读确切的错误和事件。
:::

:::predict Dashboard Deployment 有两个 Ready Pod，但清理标签后，Service 的 EndpointSlice 中没有地址。团队还需要一个非敏感的报告模式设置。针对这两个问题应检查或使用哪些对象？
先检查 Service selector、Pod 标签和 EndpointSlice，找出为何没有匹配的后端地址。报告模式属于非敏感配置，可以放在 ConfigMap 中，并由 Pod 引用。不要把普通配置误放入 Secret，也不要把敏感值写入 ConfigMap。两个问题属于不同对象关系：Service 端点依赖选择器与符合条件的 Pod，应用设置则通过配置对象提供。
:::

:::exam-lens 考试重点
- 根据生命周期行为选择常见的工作负载资源。
- 说明 Service 选择器和端口如何将客户端连接到 Pod。
- 区分 ConfigMap 与 Secret，并识别命名空间要求。
- 联系资源请求值和限制值与放置及运行时行为之间的关系。
:::

## 总结

- Deployment 通过 ReplicaSet 管理可互换的副本和滚动更新。
- Service 使用 Pod 标签选择端点，并提供稳定的服务发现。
- ConfigMap 保存非机密配置；Secret 需要访问控制和存储保护。
- 请求值会影响放置，限制值则约束容器的资源使用。
