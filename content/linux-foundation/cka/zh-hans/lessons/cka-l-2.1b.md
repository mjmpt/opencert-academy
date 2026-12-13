---
id: cka-l-2.1b
exam: cka
lang: zh-hans
title: "回滚 Deployment 并查看 rollout 历史"
summary: "使用 kubectl rollout undo 撤销失败的 rollout、检查 revision 历史并安全暂停 rollout。"
---

## 场景

Canary 镜像通过 readiness 检查，却在真实流量下返回错误响应。发布负责人需要在几分钟内恢复前一版本，而不是重新构建镜像。kubectl rollout history 显示 revision 3 是故障版本，revision 2 状态良好。Undo 会通过相同的滚动更新机制恢复 revision 2。熟练回滚可以让故障处理保持冷静，避免慌乱重建。

## 需要了解的内容

### 历史记录保留每次 rollout revision

每次修改模板都会创建一个 revision，其中记录 ReplicaSet 快照。`kubectl rollout history` 会列出 revision；如果通过 annotation 或 set 命令记录了变更原因，也会显示原因。Revision 编号单调增加，回滚本身也会创建新 revision，其模板状态指向旧版本。Controller 默认通过 revisionHistoryLimit 保留十个 ReplicaSet，限制 etcd 和对象数量。历史记录是连接发布与运行模板的审计轨迹。及时添加变更原因的团队，几个月后发生事故时也能读懂历史。

历史记录可作为发布审计证据。趁细节还清楚时添加变更原因。

### Undo 会重新应用已知可用的模板

`kubectl rollout undo deployment/name` 会恢复到上一个 revision。如果前一版本也有问题，可用 `--to-revision=N` 指定目标。Undo 会按普通滚动更新方式恢复旧模板，仍遵守策略和 readiness gate。Pod 不会瞬间替换，收敛仍需等待 readiness。场景中 revision 3 的容器健康检查通过，但业务探测失败，因此管理员回滚至 revision 2。观察 rollout status 可确认旧 Pod 恢复、endpoint 稳定。Undo 会恢复整个已记录模板，包括资源和 probe，通常比手动修改镜像安全。

Undo 恢复整个模板，而不只是镜像。优先使用它，而不是手工改 image。

### Pause 会冻结进行中的 rollout

`kubectl rollout pause` 会暂停 controller 在 rollout 中的推进，可用于检查只更新了一部分的节点或排查 probe 故障。Resume 会继续协调到目标模板。Pause 不会回滚，只会冻结。配合 undo 使用，管理员可以先稳定混合版本的集群，再做决定。Deployment status condition 会标记 Progressing 和暂停状态。考试任务可能要求暂停、检查 ReplicaSet，然后恢复或回滚，考查的是对 controller 状态的理解，而非死记命令。

Pause 是冻结，undo 是回退。混淆两者会浪费故障处理时间。

### 失败的 rollout 会停在 condition 中

Progress deadline exceeded condition 表示 ReplicaSet 无法收敛，常见原因包括镜像拉取失败、probe 失败或 Pod 无法调度。流水线中的 `kubectl rollout status` 会等待到超时并报告停滞。Describe 输出列出原因，Pod 事件可解释故障。修复 probe 或镜像后，同一 rollout 可继续；undo 则放弃当前变更。场景追踪发现 readiness probe 超时导致停滞。由于应用变更本身有误，团队选择 undo。理解 condition 有助于在限时环境中决定修复前进还是回滚。

Deadline condition 告诉你进度已停。Pod 事件说明停滞原因。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。回滚故障 Canary 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把故障 Canary 回滚视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

回滚故障版本，并验证旧模板重新提供正确响应。

1. 为发布质量较高的 Deployment 记录变更原因 annotation。
2. 部署一个响应错误的故障镜像。
3. 查看 rollout 历史，确定上一个健康 revision。
4. Undo 至该 revision，并观察 rollout status 收敛。
5. 验证 endpoint 返回正确响应，且历史中出现回滚 revision。

```bash
kubectl rollout history deployment/api
kubectl rollout history deployment/api --revision=2
kubectl rollout undo deployment/api --to-revision=2
kubectl rollout status deployment/api
kubectl get rs -n production
```

执行回滚前，先从历史中确认 revision 2 使用健康模板。revision 3 有问题，因此要明确指定目标。Rollout status 会等待 readiness gate 通过并完成收敛。列出 ReplicaSet 可确认旧模板 Pod 已恢复到目标数量，从而证明服务恢复。

| 命令 | 效果 | 使用场景 |
|---|---|---|
| rollout history | 列出 revision 和变更原因 | 做回滚决定之前 |
| rollout undo | 恢复到之前的模板 | 线上发布有故障时 |
| rollout undo --to-revision | 指定目标 revision | 前一 revision 也不健康时 |
| rollout pause/resume | 冻结或继续 rollout | 检查版本混杂的集群时 |

## 常见错误

- **手动改镜像回滚。** 整个模板会偏离历史记录。使用 undo。
- **不查看历史就 undo。** 前一版也可能有问题。先找到健康 revision。
- **期待 Pod 立即切换。** 回滚仍须通过 probe 并完成收敛。观察 status。
- **不记录变更原因。** 之后很难还原历史。发布时添加 annotation。
- **发现故障却只暂停 rollout。** 冻结的错误模板仍在提供流量。确认故障后应回滚。

## 考试重点

- 检查 rollout 历史和变更原因。
- 将 Deployment 回滚到前一个或指定 revision。
- 暂停和恢复 rollout 以便检查。
- 根据 condition 和事件诊断停滞的 rollout。

## 小结

- 回滚故障 Canary 前，先读取当前集群状态，再做变更。
- **历史记录保留每次 rollout revision：** 每次模板变更都会创建记录 ReplicaSet 快照的 revision。
- **Undo 会重新应用已知可用的模板：** kubectl rollout undo deployment/name 会恢复到前一 revision。
- **Pause 会冻结进行中的 rollout：** kubectl rollout pause 会停止 controller 推进，可用于检查部分更新的节点或排查 probe 故障。
- **失败的 rollout 会停在 condition 中：** Progress deadline exceeded 表示 ReplicaSet 无法收敛，常见原因有镜像拉取错误、probe 失败或 Pod 无法调度。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
