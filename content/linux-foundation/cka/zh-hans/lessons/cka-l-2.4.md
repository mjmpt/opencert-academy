---
id: cka-l-2.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.4]
lang: zh-hans
title: "自愈原语：探针与重启策略"
summary: "使用 liveness、readiness、startup 探针以及重启策略提升 Deployment 的健壮性。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/probes/
    title: "Liveness, readiness, and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["EndpointSlices", "failureThreshold"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
    title: "Configure liveness, readiness and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Protect slow starting containers", "failureThreshold"]
---

:::brief 故障：初始化缓慢导致 reporting API 不断重启
reporting API 的新版本需要最多 75 秒来加载索引。进程仍在准备 HTTP 监听器时，kubelet 就已开始执行 liveness 检查，结果容器在完成启动前就被重启。发布恢复后，团队还希望在应用暂时无法接受报表请求时停止导入流量。修改探针配置之前，先区分启动、流量准入和重启这三类决策。
:::

## 为每种探针分配单一职责

kubelet 会对容器执行探针。startup 探针判断初始化是否完成，配置后会在其成功之前门控 liveness 和 readiness 探针。readiness 探针判断容器是否准备好接收流量；liveness 探针判断容器是否足够健康以继续运行还是应当重启。由于回答的问题不同，三者可以使用不同的端点或命令。

| 探针 | 信号示例 | 持续失败的效果 |
|---|---|---|
| `startupProbe` | 启动初始化已完成 | kubelet 将容器视为不健康并按重启策略重启 |
| `readinessProbe` | 进程可以接收并响应请求 | Pod 被移出普通 Service 流量，探针不会杀死容器 |
| `livenessProbe` | 启动后进程仍能正常推进 | kubelet 终止不健康容器并应用重启策略 |

Deployment 的 Pod 模板使用 `restartPolicy: Always`。liveness 探针失败会重启现有 Pod 内的受影响容器；而控制器创建新 Pod 是另一类事件，拥有新的 Pod 身份。将故障描述为发布之前，先核查 Pod 名称、历史和重启次数。Pod 可以处于 Running 状态而其中容器处于 unready，这正是为什么 Service 停止发送常规流量时，进程仍能输出日志和健康诊断信息。

探针端点应轻量且可靠。liveness 应当识别重启容器可能修复的故障，例如进程卡死；如果把不稳定的外部依赖放进 liveness，外部故障就会扩散为本地反复重启。readiness 可以包含处理目标流量所需的依赖，但也需评估所有 Pod 同时失活时的后果。如果部分降级服务是安全的，围绕应用仍能处理的请求设计健康信号并验证其行为。

## 改写上游启动保护示例

Kubernetes [startup 探针示例](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#protect-slow-starting-containers-with-startup-probes)将 startup 与 liveness 检查配对使用。下方改写示例将 readiness 独立出来，使用命名端口，并为 reporting API 预留约 120 秒启动预算。镜像和路径仅作演示，请替换为实际工作负载的获准镜像和健康端点，并通过获准沙盒中的 Deployment 清单应用，不要单独创建这段片段。

```yaml
containers:
  - name: reports
    image: registry.example.com/reports/api:v2
    ports:
      - name: http
        containerPort: 8080
    startupProbe:
      httpGet:
        path: /health/startup
        port: http
      periodSeconds: 5
      failureThreshold: 24
    readinessProbe:
      httpGet:
        path: /health/ready
        port: http
      periodSeconds: 5
      failureThreshold: 2
    livenessProbe:
      httpGet:
        path: /health/live
        port: http
      periodSeconds: 10
      failureThreshold: 3
```

规划估算时可根据失败阈值和检测间隔计算启动预算。实际运行中，初始延迟设置、请求超时和 kubelet 调度时机也会影响停止容器的时间。startup 检查成功后启动阶段即结束，不会覆盖后续 liveness 和 readiness 运行期间出现的故障。如果应用确实需要超过旧预算的启动时间，先在有负载的节点上实测初始化耗时，再设定新阈值，同时保持足够快的失败响应以暴露真正卡死的初始化。

## 解读检查失败期间发生的变化

```oca-lab
{
  "id": "cka-l-2-4-probe-decisions",
  "type": "branch",
  "title": "诊断探针失败的 Pod",
  "prompt": "选择与故障记录状态相符的处置动作。",
  "trademark": "基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start": "initialize",
  "nodes": {
    "initialize": {
      "prompt": "进程需要 75 秒启动，而 liveness 检查在 30 秒后就将其杀掉。哪项变更能让进程在 liveness 和 readiness 开始前完成初始化？",
      "choices": [
        {
          "label": "使用带有实测启动预算的 startup 探针",
          "next": "traffic",
          "verdict": "best",
          "outcome": "startup 检查通过",
          "explain": "此后 liveness 和 readiness 可以独立运行。"
        },
        {
          "label": "仅靠 readiness 来阻止 liveness 重启",
          "verdict": "avoid",
          "outcome": "重启仍在继续",
          "explain": "readiness 失败仅影响流量，不会在启动阶段后推迟 liveness 检查。"
        }
      ]
    },
    "traffic": {
      "prompt": "启动后进程本身健康，但暂时无法接受报表请求。探针应如何表现？",
      "choices": [
        {
          "label": "让 readiness 失败而 liveness 继续通过",
          "verdict": "best",
          "outcome": "进程保持存活，Pod 进入 unready 状态",
          "explain": "readiness 恢复后 Pod 可以继续承接流量。"
        },
        {
          "label": "每次报表请求失败都让 liveness 失败",
          "verdict": "avoid",
          "outcome": "反复重启可能干扰健康进程",
          "explain": "应将 liveness 失败保留给不重启就无法恢复的故障。"
        }
      ]
    }
  }
}
```

错误的路径、命名端口或响应状态即使在进程正常时也会导致探针失败。对比配置的 HTTP 端口与容器内的监听器；`containerPort` 只是声明端口，不会替应用打开套接字。除状态码外还要关注响应时间。如果阈值合理但在繁忙节点上响应过慢，需排查端点实现或节点容量。

## 修改延迟之前先收集证据

```bash
kubectl -n stage get pods -l app=reports
pod_name="reports-example"
kubectl -n stage describe pod "$pod_name"
kubectl -n stage logs "pod/$pod_name" -c reports --previous
kubectl -n stage get endpointslices -l kubernetes.io/service-name=reports
```

运行前请将示例 `pod_name` 替换为第一条命令返回的实际名称。`describe` 会显示哪类探针失败及时间。如果存在先前的已终止容器实例，`logs --previous` 有助于回收证据。检查选择该应用的 Service 时可查看 EndpointSlice；带有错误标签的 Ready Pod 同样不会出现在目标后端集合中，因此应同时核对端点条件和 Service 选择器。

确认 startup 探针成功、重启次数不再增长且 Pod 变为 Ready。通过 Service 发出原始报表请求并记录结果。如果 Pod 处于 unready 但应用进程仍存活，应查阅 readiness 证据，不要把没有流量当作重启的证明。分别验证启动、端点与请求，才能让修复始终聚焦于观察到的故障。

## 修复后验证失败路径

发布成功只验证了新配置能启动，并不证明三个探针能按设计响应对应故障。在沙盒中向应用团队索取文档化的测试钩子或准备受控测试构建。先测试缓慢启动场景，确认进程能够在不被反复重启的情况下完成初始化，且在 unready 期间 Service 不发送常规流量；就绪后再确认正常请求可用。

接着测试进程本身未阻塞但暂时拒绝新工作的场景，例如正在排空或达到内部并发上限。预期 readiness 失败而 liveness 保持健康。全程观察 EndpointSlice 的 ready 条件和容器重启次数，单纯的 readiness 问题不应增加重启计数。解除测试条件后，确认 readiness 恢复并再次验证服务请求。

最后，如果有受控的 liveness 故障方式，确认出现容器重启且同一 Pod 最终重新就绪，并尽量留存前一个容器的日志。不要把根本无法启动的进程解读为应用级 liveness 契约失败，应先检查镜像、命令和 startup 探针。反过来，过长的启动预算也不应掩盖已经开始提供流量后变得无响应的进程。

记录探针类型、预期响应、观察到的状态转换以及测试时间。如果应用没有安全的故障触发方式，就收集相关场景的运维记录并在变更报告中注明未测试。时间预算和重启证据都应来自实际使用的测试配置。

:::exam-lens 选择与症状匹配的控制手段
缓慢初始化使用 startup 保护，流量准入使用 readiness，需要介入的卡死进程使用 liveness。变更后查看容器状态与事件，确认实际发生了哪类动作。
:::
