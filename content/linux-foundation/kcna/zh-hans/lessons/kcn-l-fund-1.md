---
id: kcn-l-fund-1
exam: kcna
lang: zh-hans
title: Kubernetes 对象描述期望的应用状态
summary: Deployment 的副本数是请求的状态，而其状态信息反映了控制器的进展。
---

## 场景

一家区域医疗服务提供商正将预约服务从手动管理的虚拟机迁移到 Kubernetes。首次部署期间，一名操作员手动修改了正在运行的 Pod，但下一次滚动更新将其替换，修复也随之消失。平台团队需要一种可靠的方式来描述应该运行什么，并了解由哪个 Kubernetes 组件负责持续协调并保持该状态。

## 您需要了解的内容


### 对象是 API 持久的表达方式

Kubernetes 对象是记录意图和当前状态的持久化记录。Pod、Service、Deployment、Namespace 和 ConfigMap 都有 API 接受的特定 kind 和字段。API server 会验证请求并存储已接受的对象。控制器会观察这些记录并采取行动，使实际集群状态与请求的状态相匹配。因此，对象不只是命令执行结果，它是操作员、控制器和客户端都可以读取的共享记录。

大多数对象描述都包含元数据和规范。元数据用于标识和组织对象。spec 表达该类型对象的期望状态。API 提供 status 时，它会报告观察到的状态。对于 Deployment，spec 中的 replicas 是请求的副本数，而 status 会报告控制器观察到的可用或就绪副本数。两者不一致是有用的运维证据：这表明协调尚未完成，并不表示 API 忘记了请求。

清单是序列化的对象描述，通常采用 YAML 格式。`apiVersion` 选择 API 组和版本，`kind` 选择资源类型，`metadata` 为其命名并确定作用范围，`spec` 则包含该类型特有的设置。对象是否符合架构要求以及引用的资源是否被接受，最终由 API server 决定。文件可能是语法有效的 YAML，但仍可能无法通过 API 验证，或者描述了无法就绪的工作负载。

Labels 和 annotations 都会附加元数据，但用途不同。Labels 可供查询，通常由 selector 用来关联对象。Annotations 用于存放供工具或人员使用的额外非标识数据。Service selector 与 Pod labels 匹配后建立的是实时关系，而不是对 Deployment 名称的引用。如果 labels 不匹配，Service 仍可以成功创建，但不会路由到任何 Pod。

### 控制器协调声明

控制器会不断比较观察到的状态和对象的期望状态，并采取行动缩小差异。Deployment controller 管理 ReplicaSet，ReplicaSet controller 维护请求的 Pod 数量。这样的分工让 Deployment 可以表达滚动更新意图，同时由较低层级的控制器负责创建副本。操作员通常会修改 Deployment，而不是编辑生成的 Pod，因为控制器会根据父对象模板重新创建受管理的 Pod。

协调是异步的。`kubectl apply` 成功表示 API 已接受请求。这并不表示镜像已拉取、进程已启动、就绪探针已通过，或流量已到达新 Pod。在控制器和 kubelet 执行操作期间，对象可能会经历多个状态。写入后请检查相关状态和事件。对于 Deployment，请检查滚动更新状态以及它管理的 Pod。对于 Service，请检查 EndpointSlices 或 endpoints，并从合适的客户端测试名称解析。

声明式管理会记录期望的配置，并要求 Kubernetes 使其生效。命令式命令也可以创建或修改对象，适合用于简短调查或生成清单。两者的区别体现在运维方式上：书面声明可以审查、比较差异、与应用代码一同保存，并可重复应用。一次性命令可能不会留下持久说明，解释运行状态为何与预期状态不同。团队通常会先生成一个命令式的起始版本，进行检查，然后以声明式方式管理生成的清单。

`kubectl apply` 会从文件创建或更新资源。`kubectl diff` 会在客户端和配置支持的情况下，预览文件与实时对象之间的差异。`kubectl get -o yaml` 会显示 API 中存储的对象，包括默认值和 status。这些视图回答的问题各不相同。本地清单是您提出的配置，实时 spec 是 API 当前保存的配置，而 status 是控制器报告的观察结果。

### 名称、命名空间、labels 和 selectors

名称会在其作用范围内标识对象。不同命名空间中可以存在同名的命名空间级对象，而 Node 等集群级资源不属于任何命名空间。命名空间为命名空间级资源提供分区，也便于组织和实施策略。命名空间本身并不保证网络隔离，也不会阻止访问。访问控制和网络策略需要单独配置。

Labels 让对象集合可以被寻址。Deployment 的 Pod 模板 labels 会复制到 Pod 上，Service selector 可以选中由此生成的 Pod。Labels 应描述应用名称、组件等稳定属性。请避免将机密或冗长描述放在 labels 中。对于变更工单引用等非 selector 元数据，annotation 是更合适的位置。

Selector 是一种可执行的关系。如果操作员将 Pod 模板上的 `app: booking` 改为 `app: appointments`，却没有更新 Service selector，那么 Deployment 可能运行正常，但 Service 将没有后端。更改 labels 前，请检查所有使用者。`kubectl get pods --show-labels` 和 `kubectl get service -o yaml` 可以显示关系的两端。`kubectl get endpointslice -l kubernetes.io/service-name=booking` 可以显示端点发现是否找到了匹配的后端。

对象引用也可以连接资源，例如 Pod 使用 ConfigMap，或者 Deployment 的 selector 用于标识其 ReplicaSet。引用通常不会复制被引用的数据。如果被引用的 ConfigMap 缺少某个键，即使两个对象都存在，Pod 也可能无法启动。排查资源关系时，请沿着使用方的引用进行检查，并确认同一命名空间中的被引用对象。

### 为什么这对变更控制很重要

对于这家医疗服务提供商，正确的事实来源是经过版本控制的 Deployment 清单。值班操作员不应将修补受管理的 Pod 作为最终修复。直接修补受管理的 Pod 时，若涉及不可变字段，操作可能会失败；或者当其所有者替换 Pod 时，修补内容会被覆盖。正确做法是更新 Deployment 中的 Pod 模板、审查差异并观察滚动更新。这样会留下可审计的记录，也能让控制器执行替换。

变更前，请确认对象类型及其所有者。`kubectl get pod appointment-api-... -n production -o yaml` 会在存在时包含所有者引用。`kubectl describe` 会补充事件和易读的摘要。然后检查所属的 Deployment 及其模板。如果 Pod 是直接创建的，没有更高层级的控制器，请记录这一点，因为删除它不会触发替换。检查所有权可以避免一种常见的事件响应错误：修改子对象，而父对象却持续重新创建旧配置。

应用变更后，请分别验证期望值和观察到的值。Deployment 可能报告了预期的副本数，但可用副本数仍然较低。Pod 可能因调度、镜像拉取失败或缺少配置而处于 Pending 状态。进行第二次变更前，请查看事件和 Pod conditions。不了解失败条件就反复应用清单会增加噪声，还可能掩盖最初的原因。

经过审查的清单也有助于制定回滚计划。请保留之前已知良好的版本，或使用 Deployment 的滚动更新历史执行受控回滚。回滚不能代替对新版本失败原因的检查。如果底层 ConfigMap 或镜像标签仍有问题，创建另一个版本可能会再次导致服务中断。请在变更工单中记录确切的版本和证据。

## 实际操作

针对一张服务变更工单，团队负责管理 `clinic-prod` 命名空间中包含三个副本的 Deployment。下面的清单定义了工作负载和一个用于选择其 Pod 的 Service。镜像标签固定下来以供审查，并且 Pod 模板与 Service selector 中的 labels 保持一致。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  replicas: 3
  selector:
    matchLabels:
      app: appointment-api
  template:
    metadata:
      labels:
        app: appointment-api
    spec:
      containers:
        - name: api
          image: registry.example.org/clinic/appointment-api:2.4.1
          ports:
            - containerPort: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  selector:
    app: appointment-api
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

先在本地验证文件格式，然后请 API server 预览并应用清单。以下命令使用相同的命名空间，以便检查资源及其 selector 关系。

```bash
kubectl diff -f appointment-api.yaml
kubectl apply -f appointment-api.yaml
kubectl rollout status deployment/appointment-api -n clinic-prod
kubectl get deployment,pods,service -n clinic-prod -l app=appointment-api
kubectl get endpointslice -n clinic-prod -l kubernetes.io/service-name=appointment-api
kubectl get deployment appointment-api -n clinic-prod -o yaml
```

只有在发现端点后，Service 才会路由到选中的 Pod。如果端点列表为空，请先比较 selector 和就绪 Pod 上的 labels，再更改端口。匹配的 selector 决定成员关系，端口设置决定选中的流量被发送到哪里。Deployment 滚动更新状态用于检查控制器的进展，而 EndpointSlice 检查用于验证服务发现的结果。两者都能帮助您区分正在运行的应用和可访问的应用。

## 对比

| 项目 | 记录的内容 | 验证方法 |
|---|---|---|
| 清单 | 提议的对象配置 | 审查文件并运行 `kubectl diff` |
| 实时 spec | 已接受的期望字段 | `kubectl get ... -o yaml` |
| Status | 控制器观察到的进展 | `kubectl get` 和滚动更新状态 |
| Labels | 可查询的对象属性 | `kubectl get --show-labels` |
| Selector | 对象之间的成员关系规则 | 比较 selector 和 labels，然后检查 endpoints |

## 常见问题

- **把编辑受控制器管理的 Pod 当作最终修复。** 请修改所属工作负载的模板。
- **把 API 接受请求视为已就绪。** 请检查 conditions、滚动更新状态和事件。
- **认为命名空间本身就能提供网络隔离或访问隔离。** 请分别配置相关策略。
- **更改 labels 时未检查 selectors。** 滚动更新前请检查 Services 和其他使用者。
- **混淆 annotations 和 labels。** Selectors 匹配 labels，不匹配任意 annotation 值。

## 考试重点

- 说明 spec、status、metadata 和控制器协调循环。
- 当变更需要审查并可重复执行时，选择声明式清单。
- 修改或删除 Pod 前，追踪其所有权关系。
- 使用 labels 和 selectors 说明对象关系及 Service 后端。

## 总结

- Deployment 的副本数是请求的状态，而其 status 反映了控制器的进展。
- 没有选中任何 Pod 的 Service 可以是有效的 API 状态，但仍可能导致应用流量路径故障。
- 可重复执行的变更包括经过审查的清单，以及应用后对观察状态的检查。
- 对象所有权会告诉您应在哪个资源上进行持久的工作负载变更。
