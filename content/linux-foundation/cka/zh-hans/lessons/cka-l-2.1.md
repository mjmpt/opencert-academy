---
id: cka-l-2.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: zh-hans
title: "Deployment 与滚动更新"
summary: "创建 Deployment，理解 ReplicaSet 管理机制，并在控制可用性的前提下执行滚动更新。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_status/
    title: "kubectl rollout status command reference"
    checked: 2026-12-23
    expect: ["--revision", "--timeout", "--watch"]
  - url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
    title: "Liveness, Readiness, and Startup Probes (Kubernetes)"
    checked: 2026-12-23
    expect: ["readiness probe", "endpointslice"]
  - url: https://hub.docker.com/_/nginx
    title: "NGINX Docker Official Image"
    checked: 2026-12-23
    expect: ["official build of nginx", "stable-alpine"]
---

:::brief 发布工单：新的 Web Pod 始终无法就绪
团队在 `stage` 命名空间用三个副本运行一个小型内部站点。最新镜像无法启动，但流水线在 API 接纳变更后就立即将发布标记为完成。值班管理员需要在保留原有就绪副本的同时定位失败修订版。变更工单需要来自 Deployment、其 ReplicaSet 以及受影响 Pod 的证据。
:::

## 顺着 Deployment 追踪到 Pod 的所有权

Deployment 声明了期望副本数、Pod 模板和选择器。其控制器管理 ReplicaSet，ReplicaSet 再管理 Pod；如果某个 Pod 消失，ReplicaSet 会重建替代品。当变更修改了 Pod 模板时，Deployment 控制器会使用对应模板的 ReplicaSet 并管理从旧副本的切换。例如 `kubectl set image` 会更新 Pod 模板中的容器镜像并触发发布；而 `kubectl scale` 只修改期望副本数，不改变 Pod 模板，因此扩缩容本身不会产生新的发布修订版。

对于 `apps/v1` Deployment，选择器必须匹配 Pod 模板的标签。请选择能够标识该工作负载且跨版本保持稳定的标签，不要选中由其他控制器拥有的 Pod。即使其他环境中也存在同名 Deployment，也务必在目标命名空间执行命令。修改镜像之前，先确认当前激活的命名空间、kubeconfig context 以及 Deployment 当前的镜像与就绪状态。

## 设置发布限制并让就绪状态可观测

[Kubernetes v1.37 Deployment 文档](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/)使用 NGINX Deployment 演示控制器如何创建 ReplicaSet 并执行滚动更新。下方示例改用 NGINX 官方镜像的 `stable-alpine` 标签用于可丢弃的测试集群，配置三个副本、显式发布限制以及 HTTP readiness 检查。真实部署应使用固定的获准镜像摘要（digest），避免标签在环境之间漂移。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rollout-demo
  namespace: stage
spec:
  replicas: 3
  minReadySeconds: 5
  progressDeadlineSeconds: 120
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: rollout-demo
  template:
    metadata:
      labels:
        app: rollout-demo
    spec:
      containers:
        - name: web
          image: nginx:stable-alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /
              port: 80
            periodSeconds: 5
```

仅在已存在 `stage` 命名空间的获准沙盒中应用本示例。该清单只创建 Deployment，不会将 Service 暴露到集群外部。示例中 `maxSurge: 1` 允许控制器在发布期间额外申请第四个副本，`maxUnavailable: 0` 则防止发布过程有意将可用副本数降到三个以下。因此集群需要有空闲调度容量，且正在终止的 Pod 在退出完成前仍可能占用资源。节点故障、错误的就绪探针或路由问题依然可能引发服务中断，因此应通过应用级检查验证实际可用性。

| 设置 | 运维人员控制的维度 | 在本例中的效果 |
|---|---|---|
| `maxSurge` | 滚动更新期间额外申请的副本数 | 三个旧副本保持可用时，新 ReplicaSet 可先启动一个替代副本 |
| `maxUnavailable` | 发布期间最多允许减少多少可用副本 | 替换旧副本期间不允许降低可用数 |
| `minReadySeconds` | Pod 必须持续就绪多久才算可用 | Pod 需持续就绪 5 秒 |
| `progressDeadlineSeconds` | 控制器多久后报告发布进度停滞 | 若在配置间隔内没有进展，Deployment 会报告 `ProgressDeadlineExceeded` |

使用百分比时，Kubernetes 会对 `maxSurge` 向上取整，对 `maxUnavailable` 向下取整，两者默认值均为 25%。对于三个期望副本，25% 会分别取整为 1 个激增副本和 0 个不可用副本。整数设置则不随副本数变化。如果工作负载不能容忍新旧 Pod 版本同时运行且服务允许计划中断，可使用 `Recreate`。变更工单应依据应用兼容性和容量选择策略。

## 根据证据诊断停滞的发布

[上游发布示例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)演示了选择集群无法拉取的镜像标签后发布卡住的场景。下方浏览器实验对 `rollout-demo` 执行相同的诊断步骤并返回模拟输出，不会连接真实集群或修改资源。先检查状态，区分新旧 ReplicaSet，再通过 Pod 事件区分镜像拉取故障与就绪探针失败。

```oca-lab
{
  "id": "cka-l-2-1-rollout-evidence",
  "type": "terminal",
  "title": "在 stage 命名空间诊断镜像发布故障",
  "prompt": "检查发布状态、列出匹配的 ReplicaSet 并查看失败的 Pod。三条命令均使用 stage 命名空间。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "promptText": "stage-admin$",
  "hostTitle": "Kubernetes 发布实验",
  "envBadge": "kubectl v1.37 模拟",
  "welcome": "模拟的 stage 命名空间。rollout-demo Deployment 仍有三个原有就绪副本，但一个新 Pod 无法拉取镜像。可点击提示查看本练习支持的确切命令。",
  "helpText": "本控制台支持任务提示中展示的 stage 命名空间 rollout status、get rs 和 describe pod 命令。",
  "commands": {
    "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s": "Waiting for deployment \"rollout-demo\" rollout to finish: 1 out of 3 new replicas have been updated...\nerror: timed out waiting for the condition",
    "kubectl -n stage get rs -l app=rollout-demo": "NAME                      DESIRED   CURRENT   READY   AGE\nrollout-demo-67d56f9bdc   3         3         3       22m\nrollout-demo-bf85b58fd    1         1         0       58s",
    "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg": "Name: rollout-demo-bf85b58fd-cm4lg\nNamespace: stage\nControlled By: ReplicaSet/rollout-demo-bf85b58fd\nContainers:\n  web:\n    Image: nginx:invalid-training-tag\n    State: Waiting\n      Reason: ImagePullBackOff\nEvents:\n  Warning  Failed   kubelet  Error: ErrImagePull\n  Normal   BackOff  kubelet  Back-off pulling image \"nginx:invalid-training-tag\""
  },
  "tasks": [
    {
      "id": "watch",
      "prompt": "使用 10 秒客户端超时检查 stage 中 Deployment 的发布状态。",
      "hint": "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s",
      "accept": ["^kubectl -n stage rollout status deployment/rollout-demo --timeout=10s$"],
      "success": "监视在 Deployment 完成前超时结束，旧 Pod 仍可能保持健康。"
    },
    {
      "id": "replicasets",
      "prompt": "列出 stage 中带有 app=rollout-demo 标签的 ReplicaSet。",
      "hint": "kubectl -n stage get rs -l app=rollout-demo",
      "accept": ["^kubectl -n stage get rs -l app=rollout-demo$"],
      "success": "旧 ReplicaSet 有三个就绪 Pod，新 ReplicaSet 有一个 Pod 且就绪数为零。"
    },
    {
      "id": "pod-events",
      "prompt": "查看 stage 中新 Pod rollout-demo-bf85b58fd-cm4lg 的 describe 详情。",
      "hint": "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg",
      "accept": ["^kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg$"],
      "success": "Pod 卡在镜像拉取阶段。修改就绪探针前先检查镜像标签与仓库访问权限。"
    }
  ]
}
```

在控制台中，`kubectl rollout status --timeout=10s` 只限定客户端的等待时间，不会设置 Deployment 的 progress deadline，也不会撤销更新。达到 progress deadline 的 Deployment 会报告一个状态条件供发布系统处置，Kubernetes 会继续调谐且不会自动回滚到旧修订版。决定修复镜像还是回滚之前，先检查最新的 Deployment 条件与 Pod 事件。

查看实际 Pod 状态。处于 `ImagePullBackOff` 的 Pod 尚未成功拉取镜像，修改 HTTP readiness 探针没有任何帮助。已经运行但持续未就绪的 Pod 则指向另一层：检查探针路径与端口、应用日志以及健康检查响应。`kubectl describe` 提供 kubelet 证据，`kubectl rollout status` 汇总 Deployment 状态，变更前应将两者对照查看。

:::predict 一个 Deployment 的期望副本数为 3。旧 ReplicaSet 仍有 3 个就绪 Pod，新 ReplicaSet 有 1 个处于 `ImagePullBackOff` 的 Pod。在 `maxUnavailable: 0` 时，为什么发布不会继续推进？
新 Pod 无法变为可用状态。此时缩减旧 ReplicaSet 会使可用副本数低于 3，因此滚动更新不会主动移除旧的就绪 Pod。
:::

## 验证恢复并记录正确的修订版

在目标命名空间修正镜像后，持续监视新发布直至完成。重新读取当前状态，确认三个副本都已更新且可用。检查活跃 ReplicaSet 并确认它拥有预期 Pod。如果 Deployment 后方接入了 Service，还需验证 EndpointSlices 并通过真实路径发出应用级请求，因为即使 Service 选择器有误，Deployment 仍可能显示可用。将镜像、修订版、验证结果与更新命令一并记录。

在沙盒测试完成后，使用与 Deployment 相同的标签选择器查看哪些 Pod 支撑着新 ReplicaSet。用 `kubectl rollout history` 确认镜像修正生成了新修订版。历史记录证明模板发生了变化，发布状态与当前副本数则表明该修订版是否完成替换。若可能有其他运维人员并发发布，status 命令通常跟踪最新修订版；工单需要观测指定版本时使用 `--revision`，若被后续发布覆盖则会报错。

```bash
kubectl -n stage rollout history deployment/rollout-demo
kubectl -n stage rollout status deployment/rollout-demo --timeout=2m
kubectl -n stage get deployment rollout-demo
kubectl -n stage get pods -l app=rollout-demo
```

如果状态成功但请求仍失败，应检查 Service 和应用。切勿仅凭副本数宣布服务恢复。记录发出的请求以及发起测试的网络位置，以便其他运维人员复现。

:::exam-lens 根据证据区分操作类型
修改 Pod 模板会触发发布，扩缩容则只改变期望数量。如果考试任务同时包含两者，请应用全部指定变更并通过实时读取验证镜像、副本数、就绪状态与命名空间。直接编辑受管 Pod 之前先确认其所有者。
:::
