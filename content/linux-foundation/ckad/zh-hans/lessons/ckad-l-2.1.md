---
id: ckad-l-2.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.1
lang: zh-hans
title: 使用 Service 实现蓝绿部署和金丝雀发布
summary: 使用 Deployment 创建候选 Pod，并通过 Service 选择器控制流量发送到哪个版本。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
  - maxUnavailable
- url: https://kubernetes.io/docs/concepts/workloads/pods/
  title: Pods (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Pods are the smallest deployable units of computing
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
一家零售团队准备在繁忙的促销时段前替换结账 API。发布经理希望能快速切回旧版本，以便在新版本出故障时恢复服务，之后还计划推出一次发布，让一小部分测试用户使用候选版本。集群只有 Kubernetes 原语，因此这项变更使用单独的 Deployment 和 Service，并设置明确的标签。本课将区分完整的蓝绿切换与金丝雀发布，并说明 Kubernetes 不会自动提供哪些功能。
:::

## 您需要了解的内容

### 一个 Deployment 管理一个期望的 Pod 模板

Deployment 声明期望的副本数和 Pod 模板。随着模板发生变化，其控制器会创建和管理 ReplicaSet。对于可以替换，且身份不与特定卷绑定的无状态应用副本，Deployment 很有用。Pod 模板包含标签、镜像、端口、探针和资源设置。Service 根据标签选择 Pod，并提供稳定的网络端点。这些对象各自承担不同职责：Deployment 协调副本，Service 选择端点。

标签构成了流量控制契约。匹配 `app: checkout` 和 `track: stable` 的 Service 选择器，只会选择同时带有这两个标签的 Pod。如果它只选择共享的应用标签，就可能把流量发送到所有版本。变更前，请检查选择器和现有 Pod 上的标签。拼写错误可能导致 Service 没有端点，也可能让所有客户端意外访问候选 Pod。

### 蓝绿部署使用两个并行版本并进行切换

在蓝绿部署设计中，当前的 Deployment 是蓝色版本，替换它的 Deployment 是绿色版本。两个版本可以同时运行。Service 选择当前生效的颜色。操作人员通过单独的测试 Service 或受控请求路径验证绿色版本，然后将生产 Service 的选择器改为绿色。如果新版本出现异常，只要蓝色 Pod 仍然可用，就可以将选择器改回蓝色，恢复流量路由。

这种机制只负责切换路由。它不会安全迁移数据库架构，不会立即排空所有连接，也不能证明绿色版本运行正常。就绪探针会将未就绪的 Pod 排除在 Service 端点之外，但就绪状态的判断质量取决于探针的实现。两个版本同时运行期间，版本间兼容性很重要。如果架构变更导致蓝色版本无法读取绿色版本写入的记录，那么即使切换选择器很简单，流量回滚仍可能不安全。

### 金丝雀发布只开放一部分流量，但需要设计流量路由

金丝雀发布将有限比例的流量发送给候选版本，同时由稳定版本继续处理其余流量。Kubernetes Service 会选择端点，但基础 Service 选择器不会为每个 Deployment 分配精确的流量百分比。如果 Service 同时选择稳定版和金丝雀 Pod，普通的端点选择并不意味着流量会按配置的业务百分比拆分。副本数不相等，也无法在所有客户端和连接模式下构成可靠的百分比策略。

金丝雀发布可以使用面向测试用户群的单独 Service、支持加权路由的网关或 Ingress 功能，或者其他流量管理层。所选机制应明确说明请求如何分配，以及如何比较指标。如果只有核心原语可用，学习者可以创建候选 Deployment 并用标签隔离它，但如果没有实现权重的流量控制器，就不应声称可以确定性地按权重逐步发布。

### 回滚要求旧版本继续保持可用

对于蓝绿部署，只有在旧 Deployment 及其兼容依赖仍然可用时，回滚才能快速完成。切换后立即将蓝色版本缩容到零，会移除快速切回所需的就绪端点。对于金丝雀发布，回滚意味着停止向候选版本发送流量，并将流量恢复到稳定版本，然后进行调查。在发布窗口结束且满足健康标准之前，应保留旧版本。

数据库和外部副作用也属于发布的一部分，即使它们不在 Pod 规范中也是如此。扩展再收缩的架构变更方式，可以让旧版和新版应用在切换期间共存。不可逆的消息格式变更、单向迁移或外部 API 变更，都可能使流量回滚失效。将生产流量切换之前，变更计划应说明回滚触发条件、切换操作和依赖兼容性假设。

## 实际工作方式

使用特定于版本的标签，使生产 Service 只选择一种颜色。保留第二个 Service，用于检查候选版本。应用两个 Deployment，并在更改生产选择器之前检查其标签和就绪副本。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: checkout-green
  namespace: shop
spec:
  replicas: 3
  selector:
    matchLabels:
      app: checkout
      color: green
  template:
    metadata:
      labels:
        app: checkout
        color: green
    spec:
      containers:
        - name: api
          image: registry.example.invalid/shop/checkout:v8
          ports:
            - containerPort: 8080
```

可以先让活动 Service 选择蓝色版本，等绿色版本通过健康检查后再更新它。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: shop
spec:
  selector:
    app: checkout
    color: blue
  ports:
    - port: 80
      targetPort: 8080
```

```bash
kubectl -n shop get deploy,pod,svc
kubectl -n shop get endpointslice -l kubernetes.io/service-name=checkout
kubectl -n shop patch service checkout --type=merge -p '{"spec":{"selector":{"app":"checkout","color":"green"}}}'
kubectl -n shop get endpointslice -l kubernetes.io/service-name=checkout
```

切换前，请通过隔离路径验证绿色版本，并确认它有就绪端点。应用补丁后，检查 EndpointSlice 和应用指标。如果达到已定义的错误率或延迟阈值，只要蓝色版本仍然就绪且与架构兼容，就应恢复原选择器。要按百分比进行金丝雀发布，请使用明确支持加权的路由组件，不要只根据副本数推断百分比。

| 策略 | Kubernetes 原语模式 | 主要运维要求 |
|---|---|---|
| 蓝绿部署 | 两个 Deployment；Service 选择一种颜色 | 在回滚窗口结束前保持旧颜色就绪 |
| 金丝雀发布 | 稳定版和候选版 Deployment；受控的部分流量路由 | 网关或流量层必须定义候选版本的流量范围 |
| 滚动更新 | 一个 Deployment 逐步替换旧 Pod | 调整可用性和超额创建行为，然后观察发布过程 |

蓝绿部署提供了清晰的选择器切换方式，但会暂时同时运行两组 Pod。金丝雀发布支持逐步开放流量，但前提是明确指定请求路由和指标评估方式。两种策略都需要健康信号和回滚规则。绿色 Pod 进入 Running 状态，并不足以证明用户可见的功能正常；请检查就绪状态、日志、指标和有代表性的请求。

发布策略也取决于流量如何到达 Pod。在 rolling update 期间，Service selector 可能同时匹配两个 ReplicaSet 的 Pod。blue-green 设计通常会等新版本就绪后，再切换 Service selector。普通 Kubernetes Service 不提供内置的按百分比分配流量的 canary 控制。若团队需要固定流量比例，应使用合适的 Ingress controller、service mesh 或其他流量管理组件，并核实该组件的行为。观察窗口结束且回滚路径经过验证之前，应保留旧版本。扩大用户范围前，比较 readiness、错误率和关键应用指标。Deployment controller 管理 Pod 的发布状态，但不会判断应用是否满足业务发布条件。

:::predict 绿色 checkout Deployment 有三个 Ready Pod，其隔离 Service 返回了正确的测试响应。生产 Service 的 selector 仍为 `color: blue`，发布工单要求进行 10% 的 canary。将 selector 改为 `color: green`，算是 10% 的 canary 吗？
不算。这样切换 selector 会让 Service 整体转发到绿色端点，属于 blue-green 切换。现有证据只能证明候选版本已就绪，不能证明流量按权重分配。在配置好支持明确权重的路由层之前，让生产环境继续使用蓝色版本；或者批准完整切换，并设定回滚触发条件且保留蓝色版本的容量。
:::

```oca-lab
{
  "id": "ckad-2-1-checkout-release-decision",
  "type": "branch",
  "title": "选择结账服务的发布路径",
  "prompt": "根据端点和应用证据，决定如何向用户开放候选版本。",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "绿色版本有三个 Ready Pod，并通过了隔离的结账测试。生产环境仍选择蓝色版本。工单要求逐步开放流量。运维人员接下来应核实什么？",
      "choices": [
        {"label": "检查已安装的 ingress 或 gateway 是否支持加权路由，然后定义并观察候选版本所需的流量占比。", "next": "observe", "verdict": "best", "outcome": "已确认真实的渐进式流量开放机制", "explain": "绿色 Pod 就绪证明候选版本可用，但基础 Service 选择器无法表达流量百分比。流量拆分必须由路由层控制，并提供证据证明目标用户群收到相应流量。"},
        {"label": "在九个蓝色副本旁增加一个绿色副本，并声称恰好有百分之十的请求会到达绿色版本。", "verdict": "avoid", "outcome": "把副本数量误当成请求比例保证", "explain": "端点数量无法保证精确的请求占比，因为客户端连接和路由行为都会影响分布。应使用支持权重的组件，并确认实际观测到的流量分布。"}
      ]
    },
    "observe": {
      "prompt": "已配置加权路由。在观察窗口内，绿色版本的结账错误增加，而蓝色版本仍然健康。下一步应采取什么行动？",
      "choices": [
        {"label": "由于绿色 Pod 仍处于 Ready 状态，保持候选版本的流量占比不变，直到计划的复查时间。", "verdict": "avoid", "outcome": "忽略了应用故障证据", "explain": "就绪状态并不能完整反映发布质量。结账错误增加已触及观察期间需要关注的问题，因此不应继续维持当前流量占比。"},
        {"label": "将候选版本权重设为零，确认生产流量已返回蓝色版本，并保留绿色版本的日志和指标用于诊断。", "verdict": "best", "outcome": "停止开放流量，同时保留事件证据", "explain": "蓝色版本仍然健康时，可以通过路由控制撤回候选版本。变更后应验证端点和请求行为，然后调查已记录的绿色版本错误，再尝试发布。"}
      ]
    }
  }
}
```

:::warning 常见问题
- **一个选择器意外匹配了两种颜色。** 在生产选择器中加入版本或颜色标签。
- **把副本数相同称为固定的金丝雀百分比。** 请求分布取决于路由层和连接行为。
- **切换后立即移除蓝色版本。** 在发布窗口期间保留回滚容量。
- **只用就绪状态作为发布测试。** 浅层探针可能通过，但结账功能仍可能出故障。
- **忽略数据库兼容性。** 流量切换无法撤销不兼容的数据写入。
- **更改标签却不检查端点。** 在补丁应用前后，验证 Service 选中的端点集合。
:::

:::exam-lens 考试重点
- 区分并行运行的蓝绿部署与逐步开放流量的金丝雀发布。
- 使用标签和 Service 选择器控制哪些 Pod 可以成为端点。
- 了解基础 Service 无法表示精确的流量权重。
- 在满足回滚条件之前，保持上一版本可用。
- 将健康证据和数据兼容性纳入发布决策。
:::

## 总结

- Deployment 为每个版本协调期望的副本。
- Service 根据标签将流量路由到选中的 Pod；选择器必须准确。
- 蓝绿部署在并行版本之间切换活动选择器。
- 金丝雀发布需要明确的流量分配机制。
- 回滚计划需要考虑数据兼容性和旧版本容量。
