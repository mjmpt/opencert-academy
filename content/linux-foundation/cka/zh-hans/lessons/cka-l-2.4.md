---
id: cka-l-2.4
exam: cka
lang: zh-hans
title: "自我修复原语：Probe 和重启策略"
summary: "结合 liveness、readiness、startup probe 和重启策略，保持 deployment 稳定。"
---

## 场景

一个死锁容器通过了 TCP 检查，却持续返回错误；其 Pod 也一直留在负载轮转中。用户持续受影响，但 Kubernetes 仍认为一切正常。管理员添加 HTTP readiness 和 liveness probe，检查能反映真实依赖状态的健康 endpoint。自我修复原语是 CKA 课程中的明确用语，合理设计 probe 才能区分健康节点和僵尸 Pod。

## 需要了解的内容

### Readiness 决定流量成员资格

Readiness probe 决定 Pod 是否接收 Service 流量。检查失败时，Pod 会从 endpoint 中移除，但容器继续运行以便恢复。不同检查类型包括 exec、HTTP GET、TCP socket 和 gRPC。Readiness 应确认应用能否实际提供服务；合适时也应检查关键依赖是否健康。场景中的应用在健康 endpoint 上 readiness 检查失败，因此先退出流量轮转，然后 liveness 才可能重启容器。Probe 时序由 initialDelaySeconds、periodSeconds、timeoutSeconds、successThreshold 和 failureThreshold 控制，在检测速度与稳定性之间取舍。

Readiness 决定是否接收流量。应诚实反映应用能否提供服务。

### Liveness 会重启损坏的容器

Liveness probe 失败时，kubelet 会按 restartPolicy 重启容器。Liveness 应识别进程内部死锁，而不是下游依赖暂时不可用；否则一个依赖故障就可能导致所有 Pod 反复重启。管理员让 liveness 检查浅层内部健康 endpoint，readiness 则检查更深入的依赖状态。Pod 级 restart policy 控制 Job 和独立 Pod 行为：Deployment 通常使用 Always，Job 主要使用 OnFailure 或 Never。Describe 输出中的容器重启次数可以揭示 liveness 活动。

Liveness 会终止并重启容器。检查应局限于内部状态，避免重启风暴。

### Startup probe 保护启动缓慢的应用

Java 虚拟机或缓存需要较长时间预热时，若 probe 时序设置不合理，应用尚未完成启动便会触发 liveness。Startup probe 会在首次成功前暂停 liveness 和 readiness，从而提供由 period 乘以 failureThreshold 决定的启动宽限期。场景中的 API 因慢速连接池初始化而反复重启，因此添加 startup probe。组合使用时，startup probe 会先于其他 probe 工作，成功后才开放后续检查。考试可能要求配置 Pod probe 字段，再通过日志和 describe 输出验证重启行为。

启动缓慢的应用需要先用 startup probe 提供宽限，再由 liveness 判断。

### Probe 使用的 endpoint 必须真实反映状态

一直返回静态 OK 的健康 endpoint 会使所有 probe 失去作用。Endpoint 应根据用途诚实地检查死锁标记、依赖可达性或队列饱和程度。Exec probe 调用的应用脚本必须存在于镜像中，且运行要快。Probe 超时如果刚好遇到较慢依赖，也会造成状态抖动。管理员应让 endpoint 语义与 probe 角色匹配，并通过负载测试检查故障检测时间。自我修复依赖真实检测和控制器动作，不是仅仅在 YAML 中设置字段。

静态 OK endpoint 会让 probe 流于形式。Endpoint 应反映真实存活和就绪状态。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查死锁僵尸 Pod 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把死锁僵尸 Pod 的处置视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

根据应用行为添加 startup、readiness 和 liveness probe。

1. 为启动缓慢的应用设置宽松的 startup probe failure threshold。
2. 添加检查依赖健康状态的 HTTP readiness probe。
3. 只用较浅的内部检查来检测死锁并设置 liveness probe。
4. 破坏应用健康状态，观察其先退出 endpoint，再触发重启。
5. 恢复健康，并确认 endpoint 和重启次数趋于稳定。

```yaml
readinessProbe:
  httpGet: {path: /ready, port: 8080}
  periodSeconds: 5
  failureThreshold: 3
livenessProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 10
  failureThreshold: 3
startupProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 2
  failureThreshold: 30
```

三个 probe 使用同一端口，但路径和时序不同。Startup probe 允许最多六十秒预热，其他 probe 才开始判断。Readiness 检查较快，因为流量接收状态需要及时变化。Liveness 检查较慢且范围较浅，因为重启代价较高。Describe 输出和重启次数能证明每层 probe 是否按设计触发。

| Probe | 失败时的动作 | Endpoint 应反映的状态 |
|---|---|---|
| startup | 延迟其他 probe | 最终完成应用引导 |
| readiness | 从 Service 移除 endpoint | 当前能否处理真实流量 |
| liveness | 重启容器 | 进程内部是否健康 |

## 常见错误

- **健康 endpoint 始终返回 OK。** Probe 无法检测故障。根据用途返回实际状态。
- **Liveness 检查下游依赖。** 依赖故障时可能引发重启风暴。只检查内部状态。
- **启动慢的应用没有 startup probe。** 应用就绪前会进入重启循环。提供引导宽限期。
- **慢 endpoint 使用过短的周期。** 超时会导致流量成员资格抖动。按检查耗时设置时序。
- **Readiness 和 liveness 使用同一信号。** 两者决策不同。应分别设计语义。

## 考试重点

- 配置 startup、readiness 和 liveness probe。
- 根据应用行为选择 probe 类型和时序。
- 为不同 probe 角色设计真实健康 endpoint。
- 故障后检查重启次数和 endpoint 成员情况。

## 小结

- 处理死锁僵尸 Pod 前，先读取当前集群状态，再做变更。
- **Readiness 决定流量成员资格：** Readiness probe 决定 Pod 是否接收 Service 流量。
- **Liveness 会重启损坏的容器：** Liveness probe 失败后，kubelet 会根据 restartPolicy 重启容器。
- **Startup probe 保护启动缓慢的应用：** 对启动时间较长的应用，如果时序设置不当，liveness 可能在引导完成前就触发。
- **Probe 使用的 endpoint 必须真实反映状态：** 永远返回静态 OK 的健康 endpoint 会让所有 probe 失效。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
